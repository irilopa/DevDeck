package dockerx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

// SDK implementa Client sobre el daemon real. DOCKER_HOST y el resto de
// variables estándar se respetan mediante FromEnv; la versión de API se
// negocia para funcionar con daemons más antiguos o más nuevos que el SDK.
type SDK struct{ cli *client.Client }

func NewSDK() (*SDK, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("crear cliente de Docker: %w", err)
	}
	return &SDK{cli: cli}, nil
}

func (s *SDK) Close() error { return s.cli.Close() }

func (s *SDK) Ping(ctx context.Context) error {
	_, err := s.cli.Ping(ctx)
	return err
}

func (s *SDK) Containers(ctx context.Context) ([]Container, error) {
	list, err := s.cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("listar contenedores: %w", err)
	}
	out := make([]Container, 0, len(list))
	for _, c := range list {
		out = append(out, ContainerFrom(c))
	}
	return out, nil
}

func (s *SDK) Diagnose(ctx context.Context, id string) (ContainerDiagnosis, error) {
	if !ValidID(id) {
		return ContainerDiagnosis{}, fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	info, err := s.cli.ContainerInspect(ctx, id)
	if err != nil {
		return ContainerDiagnosis{}, fmt.Errorf("inspeccionar %s: %w", id, err)
	}
	if info.ContainerJSONBase == nil || info.State == nil {
		return ContainerDiagnosis{}, fmt.Errorf("Docker no devolvió el estado del contenedor %s", id)
	}
	state := info.State
	result := ContainerDiagnosis{
		State: state.Status, RestartCount: info.RestartCount,
		OOMKilled: state.OOMKilled, Error: state.Error,
	}
	if state.Health != nil {
		result.Health = state.Health.Status
	}
	switch state.Status {
	case container.StateExited, container.StateDead, container.StateRestarting:
		result.ExitCode = &state.ExitCode
	}
	return result, nil
}

func (s *SDK) Do(ctx context.Context, id string, a Action) error {
	if !ValidID(id) {
		return fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	var err error
	switch a {
	case ActStart:
		err = s.cli.ContainerStart(ctx, id, container.StartOptions{})
	case ActStop:
		err = s.cli.ContainerStop(ctx, id, container.StopOptions{})
	case ActRestart:
		err = s.cli.ContainerRestart(ctx, id, container.StopOptions{})
	case ActPause:
		err = s.cli.ContainerPause(ctx, id)
	case ActUnpause:
		err = s.cli.ContainerUnpause(ctx, id)
	case ActRemove:
		// Sin Force: un contenedor en marcha debe pararse antes, y los volúmenes se conservan.
		err = s.cli.ContainerRemove(ctx, id, container.RemoveOptions{})
	default:
		return fmt.Errorf("acción desconocida %q", a)
	}
	if err != nil {
		return fmt.Errorf("%s %s: %w", a, id, err)
	}
	return nil
}

func (s *SDK) StatsStream(ctx context.Context, id string) (io.ReadCloser, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	r, err := s.cli.ContainerStats(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("estadísticas de %s: %w", id, err)
	}
	return r.Body, nil
}

func (s *SDK) Events(ctx context.Context) (<-chan Event, <-chan error) {
	msgs, errs := s.cli.Events(ctx, events.ListOptions{})
	out := make(chan Event, 16)
	go func() {
		defer close(out)
		for m := range msgs {
			select {
			case out <- Event{Type: string(m.Type), Action: string(m.Action), ID: m.Actor.ID}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, errs
}

func (s *SDK) Logs(ctx context.Context, id string, tail int) (LogReader, error) {
	if !ValidID(id) {
		return nil, fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	info, err := s.cli.ContainerInspect(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("inspeccionar %s: %w", id, err)
	}
	tailArg := "all"
	if tail > 0 {
		tailArg = strconv.Itoa(tail)
	}
	body, err := s.cli.ContainerLogs(ctx, id, container.LogsOptions{
		ShowStdout: true, ShowStderr: true, Timestamps: true, Follow: true, Tail: tailArg,
	})
	if err != nil {
		return nil, fmt.Errorf("logs de %s: %w", id, err)
	}
	tty := info.Config != nil && info.Config.Tty
	return newLogReader(body, tty), nil
}

// logReader convierte el flujo de logs en líneas. Con TTY el flujo es texto
// plano; sin TTY, Docker lo multiplexa con cabeceras de 8 bytes que stdcopy
// separa en stdout y stderr.
type logReader struct {
	body io.ReadCloser
	ch   chan LogLine
	done chan struct{}
}

func newLogReader(body io.ReadCloser, tty bool) *logReader {
	r := &logReader{body: body, ch: make(chan LogLine, 256), done: make(chan struct{})}
	go func() {
		defer close(r.ch)
		out := &lineWriter{emit: r.push(false)}
		if tty {
			_, _ = io.Copy(out, body)
			out.Flush()
			return
		}
		errW := &lineWriter{emit: r.push(true)}
		_, _ = stdcopy.StdCopy(out, errW, body)
		out.Flush()
		errW.Flush()
	}()
	return r
}

func (r *logReader) push(isErr bool) func(string) {
	return func(line string) {
		select {
		case r.ch <- ParseLogLine(line, isErr):
		case <-r.done:
		}
	}
}

func (r *logReader) Next() (LogLine, error) {
	l, ok := <-r.ch
	if !ok {
		return LogLine{}, io.EOF
	}
	return l, nil
}

func (r *logReader) Close() error {
	select {
	case <-r.done:
	default:
		close(r.done)
	}
	return r.body.Close()
}

const maxLine = 1 << 20 // 1 MiB: una línea sin salto no puede crecer sin límite

// lineWriter acumula bytes y emite una línea por cada '\n'.
type lineWriter struct {
	buf  bytes.Buffer
	emit func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			w.buf.Write(p)
			if w.buf.Len() >= maxLine {
				w.Flush()
			}
			break
		}
		w.buf.Write(p[:i])
		w.Flush()
		p = p[i+1:]
	}
	return n, nil
}

func (w *lineWriter) Flush() {
	if w.buf.Len() == 0 {
		return
	}
	w.emit(strings.TrimRight(w.buf.String(), "\r"))
	w.buf.Reset()
}
