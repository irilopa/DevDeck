package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ivan/devdeck/internal/dockerx"
)

const (
	EventDockerStatus     = "docker:status"
	EventDockerContainers = "docker:containers"
	EventDockerStats      = "docker:stats"
	EventDockerLogs       = "docker:logs"
	EventDockerLogsEnd    = "docker:logs:end"
	EventDockerChanged    = "docker:changed" // algo cambió en el daemon: recargar la lista visible

	maxLogStreams = 4
	maxLogTail    = 5000
	defaultTail   = 500
)

// Platform son las operaciones del sistema que dependen del entorno gráfico
// (diálogos, portapapeles, emulador de terminal, navegador). main.go las implementa con Wails.
type Platform interface {
	SaveText(suggestedName, content string) (path string, err error)
	CopyText(text string) error
	// OpenTerminal ejecuta argv en un emulador de terminal. argv va separado:
	// nunca se concatena en una cadena de shell.
	OpenTerminal(argv []string) error
	OpenDirTerminal(dir string) error
	OpenFolder(dir string) error
	OpenURL(rawURL string) error
}

type dockerState struct {
	client  dockerx.Client
	res     dockerx.Resources // nil si el cliente no gestiona imágenes, volúmenes ni redes
	compose dockerx.Compose   // nil hasta EnableCompose
	plat    Platform

	busy  map[string]bool // proyectos con una operación de Compose en curso
	pulls map[string]context.CancelFunc

	// tiempos inyectables para los tests
	watchCfg   dockerx.WatchConfig
	statsEvery time.Duration
	pingRetry  time.Duration

	refresh chan struct{} // F5 / tras una acción: fuerza releer la lista

	mu      sync.Mutex
	ctx     context.Context // contexto de la pestaña Docker activa; nil si no lo está
	logs    map[string]context.CancelFunc
	nextLog int
}

// EnableDocker habilita la pestaña Docker. Sin llamarlo, la pestaña informa
// de que no está disponible.
func (s *Service) EnableDocker(c dockerx.Client, p Platform) {
	res, _ := c.(dockerx.Resources)
	s.docker = &dockerState{
		client: c, res: res, plat: p,
		busy: map[string]bool{}, pulls: map[string]context.CancelFunc{},
		watchCfg: dockerx.DefaultWatch, statsEvery: time.Second, pingRetry: 5 * time.Second,
		refresh: make(chan struct{}, 1),
		logs:    map[string]context.CancelFunc{},
	}
	s.starters["docker"] = s.dockerLoop
}

type hostProvider interface{ Host() string }

func (s *Service) dockerHost() string {
	if s.docker != nil {
		if hp, ok := s.docker.client.(hostProvider); ok {
			if h := hp.Host(); h != "" {
				return h
			}
		}
	}
	return dockerx.ResolveHost()
}

func (s *Service) emitStatus(code dockerx.StatusCode, detail string) {
	s.emit.Emit(EventDockerStatus, DockerStatusDTO{Code: string(code), Detail: detail, Host: s.dockerHost()})
}

// dockerLoop vive mientras la pestaña Docker es visible. Mientras el daemon no
// responde, reintenta con calma para que al arrancarlo la interfaz se recupere sola.
func (s *Service) dockerLoop(ctx context.Context) {
	d := s.docker
	d.mu.Lock()
	d.ctx = ctx
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		d.ctx = nil
		d.mu.Unlock()
		s.stopAllLogs()
	}()

	for ctx.Err() == nil {
		pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := d.client.Ping(pctx)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			st := dockerx.Classify(err)
			s.log.Warn("docker no disponible", "code", st.Code, "err", err)
			s.emitStatus(st.Code, st.Detail)
			select {
			case <-ctx.Done():
				return
			case <-time.After(d.pingRetry):
			}
			continue
		}
		s.emitStatus(dockerx.StatusOK, "")
		s.dockerSession(ctx)
	}
}

// dockerSession mantiene lista y estadísticas al día mientras el daemon responde.
// Vuelve cuando el contexto termina o cuando una lectura falla (daemon caído).
func (s *Service) dockerSession(ctx context.Context) {
	d := s.docker
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	hub := dockerx.NewHub(d.client)
	defer hub.Stop()

	refresh := func() bool {
		list, err := d.client.Containers(sctx)
		if sctx.Err() != nil {
			return false
		}
		if err != nil {
			st := dockerx.Classify(err)
			s.log.Warn("listar contenedores", "code", st.Code, "err", err)
			s.emitStatus(st.Code, st.Detail)
			return false
		}
		var running []string
		for _, c := range list {
			if c.State == "running" {
				running = append(running, c.ID)
			}
		}
		hub.Reconcile(sctx, running)
		s.emit.Emit(EventDockerContainers, toContainerDTOs(list))
		return true
	}
	if !refresh() {
		return
	}

	changes := dockerx.Watch(sctx, d.client, d.watchCfg)
	ticker := time.NewTicker(d.statsEvery)
	defer ticker.Stop()
	for {
		select {
		case <-sctx.Done():
			return
		case _, ok := <-changes:
			if !ok || !refresh() {
				return
			}
			s.emit.Emit(EventDockerChanged, nil)
		case <-d.refresh:
			if !refresh() {
				return
			}
			s.emit.Emit(EventDockerChanged, nil)
		case <-ticker.C:
			if snap := hub.Snapshot(); len(snap) > 0 {
				s.emit.Emit(EventDockerStats, toStatDTOs(snap))
			}
		}
	}
}

func (s *Service) stopAllLogs() {
	d := s.docker
	if d == nil {
		return
	}
	d.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(d.logs))
	for id, c := range d.logs {
		cancels = append(cancels, c)
		delete(d.logs, id)
	}
	d.mu.Unlock()
	for _, c := range cancels {
		c()
	}
}

var errDockerOff = errors.New("Docker no está activo")

// ---- métodos expuestos a JavaScript ----

// DockerRefresh (F5) relee la lista de contenedores.
func (b *Bridge) DockerRefresh() {
	if d := b.s.docker; d != nil {
		select {
		case d.refresh <- struct{}{}:
		default:
		}
	}
}

type containerDiagnoser interface {
	Diagnose(context.Context, string) (dockerx.ContainerDiagnosis, error)
}

func (b *Bridge) DiagnoseContainer(id string) (ContainerDiagnosisDTO, error) {
	s := b.s
	if s.docker == nil {
		return ContainerDiagnosisDTO{}, errDockerOff
	}
	if !dockerx.ValidID(id) {
		return ContainerDiagnosisDTO{}, fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	client, ok := s.docker.client.(containerDiagnoser)
	if !ok {
		return ContainerDiagnosisDTO{}, errors.New("este cliente de Docker no ofrece diagnósticos")
	}
	s.mu.Lock()
	root := s.root
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(root, 10*time.Second)
	defer cancel()
	result, err := client.Diagnose(ctx, id)
	return toContainerDiagnosisDTO(result), err
}

// ContainerAction ejecuta start, stop, restart, pause, unpause o remove.
// El identificador se valida aquí además de en el cliente.
func (b *Bridge) ContainerAction(id, action string) error {
	d := b.s.docker
	if d == nil {
		return errDockerOff
	}
	a := dockerx.Action(action)
	if !a.Valid() {
		return fmt.Errorf("acción no permitida: %q", action)
	}
	if !dockerx.ValidID(id) {
		return fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	if a == dockerx.ActStop || a == dockerx.ActRemove {
		b.s.markUserStop(id)
	}
	// stop y restart pueden tardar hasta el tiempo de gracia (10 s por defecto) más el arranque.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := d.client.Do(ctx, id, a); err != nil {
		return err
	}
	b.DockerRefresh()
	return nil
}

type containerShellProber interface {
	ProbeShell(ctx context.Context, id string) string
}

func terminalArgv(goos, id string, probe func() string) []string {
	if goos == "windows" {
		shell := "sh"
		if probe != nil {
			if s := probe(); s == "bash" || s == "sh" {
				shell = s
			}
		}
		return []string{"docker", "exec", "-it", id, shell}
	}
	// El script de sh es una constante: no incluye ningún dato del usuario.
	const pick = `command -v bash >/dev/null 2>&1 && exec bash || exec sh`
	return []string{"docker", "exec", "-it", id, "sh", "-c", pick}
}

// OpenTerminal abre `docker exec -it` en el emulador de terminal del sistema,
// con bash si existe y con sh en caso contrario.
func (b *Bridge) OpenTerminal(id string) error {
	d := b.s.docker
	if d == nil {
		return errDockerOff
	}
	if !dockerx.ValidID(id) {
		return fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	var probe func() string
	if sp, ok := d.client.(containerShellProber); ok {
		probe = func() string {
			ctx, cancel := context.WithTimeout(b.s.rootCtx(), 2*time.Second)
			defer cancel()
			return sp.ProbeShell(ctx, id)
		}
	}
	return d.plat.OpenTerminal(terminalArgv(runtime.GOOS, id, probe))
}

func (b *Bridge) ListContainers() ([]ContainerDTO, error) {
	d := b.s.docker
	if d == nil {
		return nil, errDockerOff
	}
	ctx, cancel := context.WithTimeout(b.s.rootCtx(), 5*time.Second)
	defer cancel()
	list, err := d.client.Containers(ctx)
	if err != nil {
		return nil, err
	}
	return toContainerDTOs(list), nil
}

func (b *Bridge) RevealContainerEnv(id, name string) (string, error) {
	s := b.s
	if s.docker == nil {
		return "", errDockerOff
	}
	if !dockerx.ValidID(id) {
		return "", fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	if name == "" {
		return "", errors.New("nombre de variable vacío")
	}
	client, ok := s.docker.client.(containerDiagnoser)
	if !ok {
		return "", errors.New("este cliente de Docker no ofrece diagnósticos")
	}
	ctx, cancel := context.WithTimeout(s.rootCtx(), 10*time.Second)
	defer cancel()
	result, err := client.Diagnose(ctx, id)
	if err != nil {
		return "", err
	}
	for _, v := range result.Env {
		if v.Name == name {
			return v.Value, nil
		}
	}
	return "", fmt.Errorf("variable %q no encontrada", name)
}

func (b *Bridge) CopyText(text string) error {
	if d := b.s.docker; d != nil {
		return d.plat.CopyText(text)
	}
	return errDockerOff
}

func (b *Bridge) SaveText(suggestedName, content string) (string, error) {
	if d := b.s.docker; d != nil {
		return d.plat.SaveText(suggestedName, content)
	}
	return "", errDockerOff
}

// OpenURL abre una URL http/https validada en el navegador del sistema.
func (b *Bridge) OpenURL(rawURL string) error {
	d := b.s.docker
	if d == nil || d.plat == nil {
		return errDockerOff
	}
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return fmt.Errorf("URL no válida: %q", rawURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("solo se permiten direcciones http o https válidas: %q", rawURL)
	}
	return d.plat.OpenURL(u.String())
}

// StartLogs abre un flujo de logs y devuelve su identificador. Las líneas
// llegan por eventos en lotes para no saturar el puente con una llamada por línea.
func (b *Bridge) StartLogs(id string, tail int) (string, error) {
	d := b.s.docker
	if d == nil {
		return "", errDockerOff
	}
	if !dockerx.ValidID(id) {
		return "", fmt.Errorf("identificador de contenedor no válido: %q", id)
	}
	return b.s.startStream(tail, func(ctx context.Context, tail int) (dockerx.LogReader, error) {
		return d.client.Logs(ctx, id, tail)
	})
}

// startStream registra un flujo de líneas (contenedor o proyecto Compose) ligado
// a la pestaña Docker, con límite de flujos simultáneos.
func (s *Service) startStream(tail int, open func(context.Context, int) (dockerx.LogReader, error)) (string, error) {
	d := s.docker
	if tail <= 0 {
		tail = defaultTail
	}
	tail = min(tail, maxLogTail)

	d.mu.Lock()
	parent := d.ctx
	if parent == nil {
		d.mu.Unlock()
		return "", errDockerOff
	}
	if len(d.logs) >= maxLogStreams {
		d.mu.Unlock()
		return "", fmt.Errorf("demasiados registros abiertos a la vez (máximo %d)", maxLogStreams)
	}
	d.nextLog++
	stream := "log-" + strconv.Itoa(d.nextLog)
	lctx, cancel := context.WithCancel(parent)
	d.logs[stream] = cancel
	d.mu.Unlock()

	reader, err := open(lctx, tail)
	if err != nil {
		cancel()
		d.mu.Lock()
		delete(d.logs, stream)
		d.mu.Unlock()
		return "", err
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.pumpLogs(lctx, stream, reader)
		cancel()
		d.mu.Lock()
		delete(d.logs, stream)
		d.mu.Unlock()
	}()
	return stream, nil
}

func (b *Bridge) StopLogs(stream string) {
	if sv := b.s.svc; sv != nil && sv.streams.stop(stream) {
		return
	}
	d := b.s.docker
	if d == nil {
		return
	}
	d.mu.Lock()
	cancel := d.logs[stream]
	delete(d.logs, stream)
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// pumpLogs lee líneas y las emite agrupadas: cada 100 ms o cada 200 líneas.
func (s *Service) pumpLogs(ctx context.Context, stream string, r dockerx.LogReader) {
	lines := make(chan dockerx.LogLine, 256)
	errc := make(chan error, 1)

	// Al volver, el lector queda cerrado y ambas goroutinas auxiliares terminadas:
	// quien espera a s.wg puede fiarse de que no queda ningún flujo abierto.
	ictx, icancel := context.WithCancel(ctx)
	var helpers sync.WaitGroup
	defer func() {
		icancel()
		helpers.Wait()
	}()

	helpers.Add(2)
	go func() {
		defer helpers.Done()
		for {
			l, err := r.Next()
			if err != nil {
				errc <- err
				return
			}
			select {
			case lines <- l:
			case <-ictx.Done():
				return
			}
		}
	}()
	// Next() bloquea sin conocer el contexto: cerrar el lector lo desbloquea.
	go func() {
		defer helpers.Done()
		<-ictx.Done()
		_ = r.Close()
	}()

	var batch []LogLineDTO
	flush := func() {
		if len(batch) > 0 {
			s.emit.Emit(EventDockerLogs, LogBatchDTO{Stream: stream, Lines: batch})
			batch = nil
		}
	}
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case l := <-lines:
			batch = append(batch, LogLineDTO{TS: l.TS, Err: l.Err, Text: l.Text})
			if len(batch) >= 200 {
				flush()
			}
		case <-tick.C:
			flush()
		case err := <-errc:
			// Vacía lo ya leído antes de avisar del final.
			for drain := true; drain; {
				select {
				case l := <-lines:
					batch = append(batch, LogLineDTO{TS: l.TS, Err: l.Err, Text: l.Text})
				default:
					drain = false
				}
			}
			flush()
			end := LogEndDTO{Stream: stream}
			if err != nil && !errors.Is(err, io.EOF) && ctx.Err() == nil {
				end.Error = err.Error()
			}
			s.emit.Emit(EventDockerLogsEnd, end)
			return
		}
	}
}
