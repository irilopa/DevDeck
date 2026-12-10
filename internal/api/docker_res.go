package api

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ivan/devdeck/internal/config"
	"github.com/ivan/devdeck/internal/dockerx"
)

const (
	EventDockerPull    = "docker:pull"
	EventDockerCompose = "docker:compose"
)

type ImageDTO struct {
	ID      string   `json:"id"`
	ShortID string   `json:"shortId"`
	Tags    []string `json:"tags"`
	Size    int64    `json:"size"`
	Created int64    `json:"created"`
	InUse   int      `json:"inUse"`
}

type VolumeDTO struct {
	Name       string `json:"name"`
	Driver     string `json:"driver"`
	Mountpoint string `json:"mountpoint"`
	Created    string `json:"created"`
	Project    string `json:"project"`
	Size       int64  `json:"size"` // -1 desconocido
	InUse      int    `json:"inUse"`
}

type NetworkDTO struct {
	ID         string   `json:"id"`
	ShortID    string   `json:"shortId"`
	Name       string   `json:"name"`
	Driver     string   `json:"driver"`
	Scope      string   `json:"scope"`
	Internal   bool     `json:"internal"`
	Subnets    []string `json:"subnets"`
	Project    string   `json:"project"`
	Containers int      `json:"containers"`
	Builtin    bool     `json:"builtin"`
}

type EndpointDTO struct {
	Name string `json:"name"`
	IPv4 string `json:"ipv4"`
	IPv6 string `json:"ipv6"`
	MAC  string `json:"mac"`
}

type NetworkDetailDTO struct {
	NetworkDTO
	Gateways  []string          `json:"gateways"`
	Created   string            `json:"created"`
	Labels    map[string]string `json:"labels"`
	Options   map[string]string `json:"options"`
	Endpoints []EndpointDTO     `json:"endpoints"`
}

type PullDTO struct {
	Ref     string  `json:"ref"`
	Status  string  `json:"status"`
	Percent float64 `json:"percent"`
	Done    bool    `json:"done"`
	Error   string  `json:"error,omitempty"`
}

type PrunableDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Size  int64  `json:"size"` // -1 desconocido
}

type PrunePreviewDTO struct {
	Kind  string        `json:"kind"`
	Items []PrunableDTO `json:"items"`
	Bytes int64         `json:"bytes"`
	Exact bool          `json:"exact"` // false si algún tamaño era desconocido
}

type PruneFailDTO struct {
	Label string `json:"label"`
	Error string `json:"error"`
}

type PruneResultDTO struct {
	Removed int            `json:"removed"`
	Freed   int64          `json:"freed"`
	Failed  []PruneFailDTO `json:"failed"`
}

// DiskItemDTO es una fila de `docker system df`.
type DiskItemDTO struct {
	Total       int   `json:"total"`
	Active      int   `json:"active"`
	Size        int64 `json:"size"`
	Reclaimable int64 `json:"reclaimable"`
}

type DiskUsageDTO struct {
	Images     DiskItemDTO `json:"images"`
	Containers DiskItemDTO `json:"containers"`
	Volumes    DiskItemDTO `json:"volumes"`
	BuildCache DiskItemDTO `json:"buildCache"`
}

type ComposeDTO struct {
	Name       string   `json:"name"`
	WorkingDir string   `json:"workingDir"`
	Files      []string `json:"files"`
	Services   []string `json:"services"`
	Running    int      `json:"running"`
	Total      int      `json:"total"`
	Busy       bool     `json:"busy"`
	Saved      bool     `json:"saved"` // abierto a mano desde su fichero: se puede quitar de la lista
}

type ComposeEventDTO struct {
	Project string `json:"project"`
	Action  string `json:"action"`
	State   string `json:"state"` // running | ok | error
	Output  string `json:"output,omitempty"`
	Error   string `json:"error,omitempty"`
}

var errNoRes = errors.New("este cliente de Docker no gestiona imágenes, volúmenes ni redes")

func (b *Bridge) resources() (dockerx.Resources, error) {
	d := b.s.docker
	if d == nil {
		return nil, errDockerOff
	}
	if d.res == nil {
		return nil, errNoRes
	}
	return d.res, nil
}

func opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

func (b *Bridge) ListImages() ([]ImageDTO, error) {
	r, err := b.resources()
	if err != nil {
		return nil, err
	}
	ctx, cancel := opCtx()
	defer cancel()
	list, err := r.Images(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ImageDTO, 0, len(list))
	for _, i := range list {
		out = append(out, ImageDTO{ID: i.ID, ShortID: dockerx.ShortID(i.ID), Tags: nonNil(i.Tags), Size: i.Size, Created: i.Created, InUse: i.InUse})
	}
	return out, nil
}

func (b *Bridge) ListVolumes() ([]VolumeDTO, error) {
	r, err := b.resources()
	if err != nil {
		return nil, err
	}
	ctx, cancel := opCtx()
	defer cancel()
	list, err := r.Volumes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]VolumeDTO, 0, len(list))
	for _, v := range list {
		out = append(out, VolumeDTO{Name: v.Name, Driver: v.Driver, Mountpoint: v.Mountpoint, Created: v.Created, Project: v.Project, Size: v.Size, InUse: v.InUse})
	}
	return out, nil
}

func toNetDTO(n dockerx.Network) NetworkDTO {
	return NetworkDTO{ID: n.ID, ShortID: dockerx.ShortID(n.ID), Name: n.Name, Driver: n.Driver, Scope: n.Scope, Internal: n.Internal,
		Subnets: nonNil(n.Subnets), Project: n.Project, Containers: n.Containers, Builtin: n.Builtin()}
}

func (b *Bridge) ListNetworks() ([]NetworkDTO, error) {
	r, err := b.resources()
	if err != nil {
		return nil, err
	}
	ctx, cancel := opCtx()
	defer cancel()
	list, err := r.Networks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]NetworkDTO, 0, len(list))
	for _, n := range list {
		out = append(out, toNetDTO(n))
	}
	return out, nil
}

func (b *Bridge) InspectNetwork(id string) (NetworkDetailDTO, error) {
	r, err := b.resources()
	if err != nil {
		return NetworkDetailDTO{}, err
	}
	if !dockerx.ValidID(id) {
		return NetworkDetailDTO{}, fmt.Errorf("ID de red no válido: %q", id)
	}
	ctx, cancel := opCtx()
	defer cancel()
	d, err := r.InspectNetwork(ctx, id)
	if err != nil {
		return NetworkDetailDTO{}, err
	}
	out := NetworkDetailDTO{NetworkDTO: toNetDTO(d.Network), Gateways: nonNil(d.Gateways), Created: d.Created,
		Labels: d.Labels, Options: d.Options, Endpoints: make([]EndpointDTO, 0, len(d.Endpoints))}
	if out.Labels == nil {
		out.Labels = map[string]string{}
	}
	if out.Options == nil {
		out.Options = map[string]string{}
	}
	for _, e := range d.Endpoints {
		out.Endpoints = append(out.Endpoints, EndpointDTO{Name: e.Name, IPv4: e.IPv4, IPv6: e.IPv6, MAC: e.MAC})
	}
	return out, nil
}

func (b *Bridge) RemoveImage(id string) error {
	r, err := b.resources()
	if err != nil {
		return err
	}
	if !dockerx.ValidImageID(id) {
		return fmt.Errorf("ID de imagen no válido: %q", id)
	}
	ctx, cancel := opCtx()
	defer cancel()
	return r.RemoveImage(ctx, id)
}

func (b *Bridge) RemoveVolume(name string) error {
	r, err := b.resources()
	if err != nil {
		return err
	}
	if !dockerx.ValidVolume(name) {
		return fmt.Errorf("nombre de volumen no válido: %q", name)
	}
	ctx, cancel := opCtx()
	defer cancel()
	return r.RemoveVolume(ctx, name)
}

func (b *Bridge) RemoveNetwork(id string) error {
	r, err := b.resources()
	if err != nil {
		return err
	}
	if !dockerx.ValidID(id) {
		return fmt.Errorf("ID de red no válido: %q", id)
	}
	ctx, cancel := opCtx()
	defer cancel()
	return r.RemoveNetwork(ctx, id)
}

// ---- descarga de imágenes ----

// PullImage inicia la descarga y vuelve enseguida; el progreso llega por eventos.
// Sigue en marcha aunque el usuario cambie de pestaña.
func (b *Bridge) PullImage(ref string) error {
	r, err := b.resources()
	if err != nil {
		return err
	}
	ref = strings.TrimSpace(ref)
	if !dockerx.ValidRef(ref) {
		return fmt.Errorf("referencia de imagen no válida: %q (ejemplo: nginx:1.27)", ref)
	}
	s, d := b.s, b.s.docker
	d.mu.Lock()
	if _, busy := d.pulls[ref]; busy {
		d.mu.Unlock()
		return fmt.Errorf("%s ya se está descargando", ref)
	}
	root := s.rootCtx()
	if root == nil {
		d.mu.Unlock()
		return errDockerOff
	}
	ctx, cancel := context.WithCancel(root)
	d.pulls[ref] = cancel
	d.mu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			cancel()
			d.mu.Lock()
			delete(d.pulls, ref)
			d.mu.Unlock()
		}()
		tr := dockerx.NewPullTracker()
		var last time.Time
		emit := func(done bool, err error) {
			dto := PullDTO{Ref: ref, Status: tr.Status, Percent: tr.Percent(), Done: done}
			if err != nil {
				dto.Error = err.Error()
			}
			s.emit.Emit(EventDockerPull, dto)
		}
		emit(false, nil)
		err := r.PullImage(ctx, ref, func(e dockerx.PullEvent) {
			tr.Update(e)
			if time.Since(last) >= 100*time.Millisecond { // el daemon manda cientos de mensajes por segundo
				last = time.Now()
				emit(false, nil)
			}
		})
		if ctx.Err() != nil && err != nil {
			err = errors.New("descarga cancelada")
		}
		if err == nil {
			tr.Status = "Descarga completada"
		}
		emit(true, err)
	}()
	return nil
}

func (b *Bridge) CancelPull(ref string) {
	d := b.s.docker
	if d == nil {
		return
	}
	d.mu.Lock()
	cancel := d.pulls[strings.TrimSpace(ref)]
	d.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// ---- limpieza ----

var errNoDiskUsage = errors.New("este cliente de Docker no informa del uso de disco")

// DockerDiskUsage resume el espacio que ocupa Docker, como `docker system df`.
// El daemon recorre los volúmenes para medirlos, así que puede tardar unos segundos.
func (b *Bridge) DockerDiskUsage() (DiskUsageDTO, error) {
	d := b.s.docker
	if d == nil {
		return DiskUsageDTO{}, errDockerOff
	}
	du, ok := d.client.(dockerx.DiskUsager)
	if !ok {
		return DiskUsageDTO{}, errNoDiskUsage
	}
	ctx, cancel := opCtx()
	defer cancel()
	u, err := du.DiskUsage(ctx)
	if err != nil {
		return DiskUsageDTO{}, err
	}
	item := func(i dockerx.DiskItem) DiskItemDTO { return DiskItemDTO(i) }
	return DiskUsageDTO{Images: item(u.Images), Containers: item(u.Containers), Volumes: item(u.Volumes), BuildCache: item(u.BuildCache)}, nil
}

func (b *Bridge) unused(kind string) ([]dockerx.Prunable, error) {
	r, err := b.resources()
	if err != nil {
		return nil, err
	}
	ctx, cancel := opCtx()
	defer cancel()
	switch kind {
	case "images":
		l, err := r.Images(ctx)
		return dockerx.UnusedImages(l), err
	case "volumes":
		l, err := r.Volumes(ctx)
		return dockerx.UnusedVolumes(l), err
	case "networks":
		l, err := r.Networks(ctx)
		return dockerx.UnusedNetworks(l), err
	}
	return nil, fmt.Errorf("tipo de limpieza desconocido: %q", kind)
}

// PrunePreview dice exactamente qué se borraría y cuánto espacio se liberaría.
func (b *Bridge) PrunePreview(kind string) (PrunePreviewDTO, error) {
	items, err := b.unused(kind)
	if err != nil {
		return PrunePreviewDTO{}, err
	}
	total, exact := dockerx.TotalSize(items)
	out := PrunePreviewDTO{Kind: kind, Items: make([]PrunableDTO, 0, len(items)), Bytes: total, Exact: exact}
	for _, p := range items {
		out.Items = append(out.Items, PrunableDTO{ID: p.ID, Label: p.Label, Size: p.Size})
	}
	return out, nil
}

// PruneApply borra solo los elementos de ids que siguen sin usarse. Se vuelve
// a consultar el estado: lo que haya pasado a estar en uso desde la vista previa se respeta.
func (b *Bridge) PruneApply(kind string, ids []string) (PruneResultDTO, error) {
	avail, err := b.unused(kind)
	if err != nil {
		return PruneResultDTO{}, err
	}
	r, _ := b.resources()
	res := PruneResultDTO{Failed: []PruneFailDTO{}}
	for _, p := range dockerx.Pick(avail, ids) {
		ctx, cancel := opCtx()
		var rerr error
		switch kind {
		case "images":
			rerr = r.RemoveImage(ctx, p.ID)
		case "volumes":
			rerr = r.RemoveVolume(ctx, p.ID)
		case "networks":
			rerr = r.RemoveNetwork(ctx, p.ID)
		}
		cancel()
		if rerr != nil {
			res.Failed = append(res.Failed, PruneFailDTO{Label: p.Label, Error: rerr.Error()})
			continue
		}
		res.Removed++
		if p.Size > 0 {
			res.Freed += p.Size
		}
	}
	b.DockerRefresh()
	return res, nil
}

// ---- Compose ----

// EnableCompose habilita las operaciones de Docker Compose.
func (s *Service) EnableCompose(c dockerx.Compose) {
	if s.docker != nil {
		s.docker.compose = c
	}
}

func (b *Bridge) composeProject(name string) (dockerx.Compose, dockerx.ComposeProject, error) {
	d := b.s.docker
	if d == nil || d.compose == nil {
		return nil, dockerx.ComposeProject{}, errors.New("Docker Compose no está disponible")
	}
	if !dockerx.ValidProject(name) {
		return nil, dockerx.ComposeProject{}, fmt.Errorf("nombre de proyecto no válido: %q", name)
	}
	ctx, cancel := opCtx()
	defer cancel()
	cs, err := d.client.Containers(ctx)
	if err != nil {
		return nil, dockerx.ComposeProject{}, err
	}
	// Rutas y ficheros salen de las etiquetas de Docker o de los proyectos que
	// el usuario abrió con el diálogo nativo; nunca de la interfaz.
	for _, p := range b.s.composeProjects(cs) {
		if p.Name == name {
			return d.compose, p.ComposeProject, nil
		}
	}
	return nil, dockerx.ComposeProject{}, fmt.Errorf("no existe el proyecto %q", name)
}

type composeEntry struct {
	dockerx.ComposeProject
	saved bool
}

// composeProjects une los proyectos que tienen contenedores con los abiertos
// a mano. Un proyecto guardado aporta sus ficheros si las etiquetas no los
// traen (o ya no existen), y aparece aunque no tenga contenedores.
func (s *Service) composeProjects(cs []dockerx.Container) []composeEntry {
	saved := s.cfg.Get().ComposeFiles
	byName := map[string]config.ComposeFile{}
	for _, f := range saved {
		byName[f.Project] = f
	}
	var out []composeEntry
	seen := map[string]bool{}
	for _, p := range dockerx.Projects(cs) {
		e := composeEntry{ComposeProject: p}
		if f, ok := byName[p.Name]; ok {
			e.saved = true
			if !dockerx.FilesExist(p.ConfigFiles) {
				e.ConfigFiles = []string{f.File}
				if p.WorkingDir == "" {
					e.WorkingDir = filepath.Dir(f.File)
				}
			}
		}
		seen[p.Name] = true
		out = append(out, e)
	}
	for _, f := range saved {
		if seen[f.Project] {
			continue
		}
		out = append(out, composeEntry{saved: true, ComposeProject: dockerx.ComposeProject{
			Name: f.Project, WorkingDir: filepath.Dir(f.File), ConfigFiles: []string{f.File},
		}})
	}
	slices.SortFunc(out, func(a, b composeEntry) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// OpenComposeFile pide un fichero compose con el diálogo nativo y lo guarda
// en la configuración para poder levantarlo aunque no tenga contenedores.
// Devuelve el nombre del proyecto, o "" si el usuario cancela.
func (b *Bridge) OpenComposeFile() (string, error) {
	d := b.s.docker
	if d == nil || d.compose == nil {
		return "", errors.New("Docker Compose no está disponible")
	}
	path, err := d.plat.OpenFile("Abrir proyecto de Compose", "Compose (*.yml, *.yaml)", "*.yml;*.yaml")
	if err != nil || path == "" {
		return "", err
	}
	p, err := dockerx.ProjectFromFile(path)
	if err != nil {
		return "", err
	}
	c := b.s.cfg.Update(func(c *config.Config) {
		list := []config.ComposeFile{{Project: p.Name, File: path}}
		for _, f := range c.ComposeFiles {
			if f.Project != p.Name {
				list = append(list, f)
			}
		}
		c.ComposeFiles = list
	})
	b.s.save(c)
	return p.Name, nil
}

// ForgetCompose quita un proyecto de la lista de abiertos a mano. No toca sus
// contenedores: si los tiene, sigue apareciendo por sus etiquetas.
func (b *Bridge) ForgetCompose(name string) error {
	if !dockerx.ValidProject(name) {
		return fmt.Errorf("nombre de proyecto no válido: %q", name)
	}
	c := b.s.cfg.Update(func(c *config.Config) {
		var list []config.ComposeFile
		for _, f := range c.ComposeFiles {
			if f.Project != name {
				list = append(list, f)
			}
		}
		c.ComposeFiles = list
	})
	b.s.save(c)
	return nil
}

func (b *Bridge) ListCompose() ([]ComposeDTO, error) {
	d := b.s.docker
	if d == nil {
		return nil, errDockerOff
	}
	ctx, cancel := opCtx()
	defer cancel()
	cs, err := d.client.Containers(ctx)
	if err != nil {
		return nil, err
	}
	projects := b.s.composeProjects(cs)
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []ComposeDTO{}
	for _, p := range projects {
		out = append(out, ComposeDTO{Name: p.Name, WorkingDir: p.WorkingDir, Files: nonNil(p.ConfigFiles),
			Services: nonNil(p.Services), Running: p.Running, Total: p.Total, Busy: d.busy[p.Name], Saved: p.saved})
	}
	return out, nil
}

// ComposeAction ejecuta up, down, stop, start, restart o pull sobre un proyecto. Vuelve
// enseguida; el resultado llega por docker:compose. Down no borra volúmenes.
func (b *Bridge) ComposeAction(project, action string) error {
	if !dockerx.ComposeActions[action] {
		return fmt.Errorf("acción de compose no permitida: %q", action)
	}
	c, p, err := b.composeProject(project)
	if err != nil {
		return err
	}
	s, d := b.s, b.s.docker
	d.mu.Lock()
	if d.busy[p.Name] {
		d.mu.Unlock()
		return fmt.Errorf("el proyecto %s ya tiene una operación en curso", p.Name)
	}
	root := s.rootCtx()
	if root == nil {
		d.mu.Unlock()
		return errDockerOff
	}
	d.busy[p.Name] = true
	d.mu.Unlock()

	s.emit.Emit(EventDockerCompose, ComposeEventDTO{Project: p.Name, Action: action, State: "running"})
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ctx, cancel := context.WithTimeout(root, 10*time.Minute)
		defer cancel()
		out, err := c.Run(ctx, p, action)
		d.mu.Lock()
		delete(d.busy, p.Name)
		d.mu.Unlock()
		ev := ComposeEventDTO{Project: p.Name, Action: action, State: "ok", Output: out}
		if err != nil {
			ev.State, ev.Error = "error", err.Error()
		}
		s.emit.Emit(EventDockerCompose, ev)
		b.DockerRefresh()
	}()
	return nil
}

// StartComposeLogs sigue los registros de todo el proyecto, como `compose logs -f`.
func (b *Bridge) StartComposeLogs(project string, tail int) (string, error) {
	c, p, err := b.composeProject(project)
	if err != nil {
		return "", err
	}
	return b.s.startStream(tail, func(ctx context.Context, tail int) (dockerx.LogReader, error) {
		return c.Logs(ctx, p, tail)
	})
}

func (s *Service) rootCtx() context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.root
}
