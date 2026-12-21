package dockerx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"

	"github.com/ivan/devdeck/internal/devenv"
)

// SDK implementa Client sobre el daemon real. DOCKER_HOST y el resto de
// variables estándar se respetan mediante FromEnv; la versión de API se
// negocia para funcionar con daemons más antiguos o más nuevos que el SDK.
type SDK struct {
	cli  *client.Client
	host string
}

func NewSDK() (*SDK, error) {
	return NewSDKWithHost(ResolveHost())
}

func NewSDKWithHost(host string) (*SDK, error) {
	opts := []client.Opt{client.FromEnv, client.WithAPIVersionNegotiation()}
	if os.Getenv("DOCKER_HOST") == "" && host != "" {
		opts = append(opts, client.WithHost(host))
	}
	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, fmt.Errorf("crear cliente de Docker: %w", err)
	}
	return &SDK{cli: cli, host: host}, nil
}

func (s *SDK) Host() string { return s.host }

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
		logs := state.Health.Log
		if len(logs) > 3 {
			logs = logs[len(logs)-3:]
		}
		for _, entry := range logs {
			if entry == nil {
				continue
			}
			out := strings.TrimSpace(entry.Output)
			if len([]rune(out)) > 240 {
				out = string([]rune(out)[:240]) + "…"
			}
			result.HealthLog = append(result.HealthLog, HealthCheckLog{
				ExitCode: entry.ExitCode,
				Output:   out,
			})
		}
	}
	if state.StartedAt != "" && !strings.HasPrefix(state.StartedAt, "0001-") {
		result.StartedAt = state.StartedAt
	}
	if state.FinishedAt != "" && !strings.HasPrefix(state.FinishedAt, "0001-") {
		result.FinishedAt = state.FinishedAt
	}
	if info.Path != "" || (info.Config != nil && len(info.Config.Cmd) > 0) {
		var parts []string
		if info.Path != "" {
			parts = append(parts, info.Path)
			parts = append(parts, info.Args...)
		} else if info.Config != nil {
			parts = append(parts, info.Config.Entrypoint...)
			parts = append(parts, info.Config.Cmd...)
		}
		result.Command = strings.Join(parts, " ")
	}
	for _, m := range info.Mounts {
		src := m.Source
		if src == "" {
			src = m.Name
		}
		result.Mounts = append(result.Mounts, MountSummary{
			Source:      src,
			Destination: m.Destination,
			Type:        string(m.Type),
			RW:          m.RW,
		})
	}
	if info.NetworkSettings != nil {
		for name, ep := range info.NetworkSettings.Networks {
			if ep == nil {
				continue
			}
			result.Networks = append(result.Networks, NetIPSummary{
				Network: name,
				IPv4:    ep.IPAddress,
				IPv6:    ep.GlobalIPv6Address,
			})
		}
		sort.Slice(result.Networks, func(i, j int) bool { return result.Networks[i].Network < result.Networks[j].Network })
	}
	if info.Config != nil && len(info.Config.Env) > 0 {
		result.Env = devenv.Env(info.Config.Env)
	}
	switch state.Status {
	case container.StateExited, container.StateDead, container.StateRestarting:
		result.ExitCode = &state.ExitCode
	}
	return result, nil
}

// ProbeShell devuelve "bash" si el contenedor dispone de /bin/bash o /usr/bin/bash,
// y "sh" en caso contrario. Se usa en Windows para abrir el terminal sin operadores de shell.
func (s *SDK) ProbeShell(ctx context.Context, id string) string {
	if !ValidID(id) {
		return "sh"
	}
	for _, p := range []string{"/bin/bash", "/usr/bin/bash"} {
		if _, err := s.cli.ContainerStatPath(ctx, id, p); err == nil {
			return "bash"
		}
	}
	return "sh"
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
			case out <- Event{Type: string(m.Type), Action: string(m.Action), ID: m.Actor.ID, Attributes: maps.Clone(m.Actor.Attributes)}:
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
