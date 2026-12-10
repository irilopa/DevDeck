package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ivan/devdeck/internal/dockerx"
)

// fakeFull añade a fakeDocker la gestión de imágenes, volúmenes y redes.
type fakeFull struct {
	*fakeDocker
	rmu       sync.Mutex
	images    []dockerx.Image
	volumes   []dockerx.Volume
	networks  []dockerx.Network
	removed   []string
	removeErr map[string]error
	pullFn    func(ctx context.Context, ref string, on func(dockerx.PullEvent)) error
}

func (f *fakeFull) Images(context.Context) ([]dockerx.Image, error) {
	f.rmu.Lock()
	defer f.rmu.Unlock()
	return slices.Clone(f.images), nil
}
func (f *fakeFull) Volumes(context.Context) ([]dockerx.Volume, error) {
	f.rmu.Lock()
	defer f.rmu.Unlock()
	return slices.Clone(f.volumes), nil
}
func (f *fakeFull) Networks(context.Context) ([]dockerx.Network, error) {
	f.rmu.Lock()
	defer f.rmu.Unlock()
	return slices.Clone(f.networks), nil
}
func (f *fakeFull) rm(kind, id string) error {
	f.rmu.Lock()
	defer f.rmu.Unlock()
	if err := f.removeErr[id]; err != nil {
		return err
	}
	f.removed = append(f.removed, kind+":"+id)
	return nil
}
func (f *fakeFull) RemoveImage(_ context.Context, id string) error  { return f.rm("image", id) }
func (f *fakeFull) RemoveVolume(_ context.Context, id string) error { return f.rm("volume", id) }
func (f *fakeFull) RemoveNetwork(_ context.Context, id string) error {
	return f.rm("network", id)
}
func (f *fakeFull) InspectNetwork(_ context.Context, id string) (dockerx.NetworkDetail, error) {
	return dockerx.NetworkDetail{Network: dockerx.Network{ID: id, Name: "app_default"},
		Endpoints: []dockerx.NetworkEndpoint{{Name: "web-1", IPv4: "172.18.0.2/16"}}}, nil
}
func (f *fakeFull) DiskUsage(context.Context) (dockerx.DiskUsage, error) {
	return dockerx.DiskUsage{
		Images:     dockerx.DiskItem{Total: 5, Active: 2, Size: 900, Reclaimable: 300},
		BuildCache: dockerx.DiskItem{Total: 1, Size: 50, Reclaimable: 50},
	}, nil
}
func (f *fakeFull) PullImage(ctx context.Context, ref string, on func(dockerx.PullEvent)) error {
	return f.pullFn(ctx, ref, on)
}

type fakeCompose struct {
	mu    sync.Mutex
	runs  []string
	last  dockerx.ComposeProject
	out   string
	err   error
	block chan struct{}
	logs  *fakeLogs
}

func (c *fakeCompose) Run(ctx context.Context, p dockerx.ComposeProject, action string) (string, error) {
	c.mu.Lock()
	c.runs = append(c.runs, action+":"+p.Name)
	c.last = p
	c.mu.Unlock()
	if c.block != nil {
		select {
		case <-c.block:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return c.out, c.err
}
func (c *fakeCompose) Logs(context.Context, dockerx.ComposeProject, int) (dockerx.LogReader, error) {
	return c.logs, nil
}

func newFullService(t *testing.T) (*Service, *recorder, *fakeFull, *fakeCompose) {
	t.Helper()
	s, rec, _ := newTestService(t, &fakeSampler{})
	ff := &fakeFull{fakeDocker: newFakeDocker(), removeErr: map[string]error{}}
	fc := &fakeCompose{logs: newFakeLogs()}
	s.EnableDocker(ff, &fakePlatform{})
	s.EnableCompose(fc)
	s.docker.watchCfg = dockerx.WatchConfig{Debounce: 5 * time.Millisecond, Reconnect: 5 * time.Millisecond}
	s.docker.statsEvery = 10 * time.Millisecond
	s.docker.pingRetry = 15 * time.Millisecond
	return s, rec, ff, fc
}

func TestListResourcesMapsDTOs(t *testing.T) {
	s, _, ff, _ := newFullService(t)
	ff.images = []dockerx.Image{{ID: "sha256:" + strings.Repeat("a", 64), Size: 5, InUse: 1}}
	ff.volumes = []dockerx.Volume{{Name: "v", Size: -1}}
	ff.networks = []dockerx.Network{{ID: "abcdef0123456789", Name: "bridge"}, {ID: "n2", Name: "x", Containers: 2}}
	b := s.Bridge()

	imgs, err := b.ListImages()
	if err != nil || len(imgs) != 1 || imgs[0].ShortID != "aaaaaaaaaaaa" || imgs[0].Tags == nil {
		t.Fatalf("%+v %v", imgs, err)
	}
	vols, _ := b.ListVolumes()
	if len(vols) != 1 || vols[0].Size != -1 {
		t.Fatalf("%+v", vols)
	}
	nets, _ := b.ListNetworks()
	if len(nets) != 2 || !nets[0].Builtin || nets[1].Builtin || nets[0].Subnets == nil {
		t.Fatalf("%+v", nets)
	}
	d, err := b.InspectNetwork("abcdef0123456789")
	if err != nil || len(d.Endpoints) != 1 || d.Labels == nil || d.Gateways == nil {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestRemoveValidatesInput(t *testing.T) {
	s, _, ff, _ := newFullService(t)
	b := s.Bridge()
	if err := b.RemoveImage("0123456789ab"); err != nil {
		t.Fatal(err)
	}
	if err := b.RemoveVolume("data_1"); err != nil {
		t.Fatal(err)
	}
	if err := b.RemoveNetwork("net-1"); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{b.RemoveImage("nginx; rm"), b.RemoveImage("--force"), b.RemoveVolume("../x"), b.RemoveVolume(""), b.RemoveNetwork("a b"), b.RemoveNetwork("")} {
		if err == nil {
			t.Error("entrada inválida aceptada")
		}
	}
	if len(ff.removed) != 3 {
		t.Fatalf("solo las válidas llegan al daemon: %v", ff.removed)
	}
	if _, err := b.InspectNetwork("$(id)"); err == nil {
		t.Fatal("inspect con ID inválido")
	}
}

func TestResourcesNeedSupportingClient(t *testing.T) {
	s, _, _, _ := newDockerService(t) // fakeDocker no implementa Resources
	b := s.Bridge()
	if _, err := b.ListImages(); err == nil {
		t.Fatal("debe informar que no hay soporte")
	}
	if err := b.PullImage("nginx"); err == nil {
		t.Fatal("pull")
	}
}

func TestPrunePreviewMatchesWhatIsRemoved(t *testing.T) {
	s, _, ff, _ := newFullService(t)
	ff.images = []dockerx.Image{
		{ID: "sha256:" + strings.Repeat("a", 64), Size: 100},
		{ID: "sha256:" + strings.Repeat("b", 64), Size: 50, InUse: 1},
		{ID: "sha256:" + strings.Repeat("c", 64), Size: 70, Tags: []string{"keep:1"}},
		{ID: "sha256:" + strings.Repeat("d", 64), Size: 25},
	}
	b := s.Bridge()
	pv, err := b.PrunePreview("images")
	if err != nil {
		t.Fatal(err)
	}
	if len(pv.Items) != 2 || pv.Bytes != 125 || !pv.Exact {
		t.Fatalf("%+v", pv)
	}
	ids := make([]string, 0, len(pv.Items))
	for _, it := range pv.Items {
		ids = append(ids, it.ID)
	}
	// Entre la vista previa y la confirmación, una de ellas pasa a estar en uso.
	ff.rmu.Lock()
	ff.images[0].InUse = 1
	ff.rmu.Unlock()
	res, err := b.PruneApply("images", append(ids, "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64)))
	if err != nil {
		t.Fatal(err)
	}
	if res.Removed != 1 || res.Freed != 25 || len(res.Failed) != 0 {
		t.Fatalf("%+v", res)
	}
	if !slices.Equal(ff.removed, []string{"image:sha256:" + strings.Repeat("d", 64)}) {
		t.Fatalf("solo se borra lo previsto y aún sin uso: %v", ff.removed)
	}
}

func TestPruneReportsFailuresAndKinds(t *testing.T) {
	s, _, ff, _ := newFullService(t)
	ff.volumes = []dockerx.Volume{{Name: "ok", Size: 10}, {Name: "bad", Size: 20}, {Name: "used", InUse: 1}, {Name: "?", InUse: -1, Size: -1}}
	ff.removeErr["bad"] = errors.New("volume is in use")
	b := s.Bridge()
	pv, _ := b.PrunePreview("volumes")
	if len(pv.Items) != 2 || pv.Bytes != 30 {
		t.Fatalf("%+v", pv)
	}
	res, _ := b.PruneApply("volumes", []string{"ok", "bad"})
	if res.Removed != 1 || res.Freed != 10 || len(res.Failed) != 1 || res.Failed[0].Label != "bad" || !strings.Contains(res.Failed[0].Error, "in use") {
		t.Fatalf("%+v", res)
	}

	ff.networks = []dockerx.Network{{ID: "1", Name: "bridge"}, {ID: "2", Name: "old"}}
	pv, _ = b.PrunePreview("networks")
	if len(pv.Items) != 1 || pv.Items[0].Label != "old" || pv.Exact {
		t.Fatalf("redes (sin tamaño): %+v", pv)
	}
	if _, err := b.PrunePreview("containers"); err == nil {
		t.Fatal("tipo desconocido")
	}
	if _, err := b.PruneApply("containers", []string{"x"}); err == nil {
		t.Fatal("tipo desconocido")
	}
}

func TestPullEmitsProgressAndFinishes(t *testing.T) {
	s, rec, ff, _ := newFullService(t)
	ff.pullFn = func(ctx context.Context, ref string, on func(dockerx.PullEvent)) error {
		on(dockerx.PullEvent{ID: "l1", Status: "Downloading", Current: 50, Total: 100})
		time.Sleep(120 * time.Millisecond)
		on(dockerx.PullEvent{ID: "l1", Status: "Downloading", Current: 100, Total: 100})
		return nil
	}
	b := s.Bridge()
	if err := b.PullImage("  nginx:1.27 "); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "fin", func() bool {
		evs := rec.all(EventDockerPull)
		return len(evs) > 0 && evs[len(evs)-1].data.(PullDTO).Done
	})
	evs := rec.all(EventDockerPull)
	last := evs[len(evs)-1].data.(PullDTO)
	if last.Ref != "nginx:1.27" || last.Percent != 100 || last.Error != "" {
		t.Fatalf("%+v", last)
	}
	if len(evs) < 3 {
		t.Fatalf("debería haber eventos intermedios: %d", len(evs))
	}
}

func TestPullErrorCancelAndDuplicate(t *testing.T) {
	s, rec, ff, _ := newFullService(t)
	b := s.Bridge()
	for _, bad := range []string{"", "--all", "a b", "x;y"} {
		if err := b.PullImage(bad); err == nil {
			t.Errorf("%q debería rechazarse", bad)
		}
	}

	ff.pullFn = func(context.Context, string, func(dockerx.PullEvent)) error {
		return errors.New("pull access denied for foo")
	}
	_ = b.PullImage("foo")
	waitFor(t, "error", func() bool {
		evs := rec.all(EventDockerPull)
		return len(evs) > 0 && evs[len(evs)-1].data.(PullDTO).Error != ""
	})

	started := make(chan struct{})
	ff.pullFn = func(ctx context.Context, _ string, _ func(dockerx.PullEvent)) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	if err := b.PullImage("big:1"); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := b.PullImage("big:1"); err == nil {
		t.Fatal("la misma imagen no se descarga dos veces a la vez")
	}
	b.CancelPull("big:1")
	waitFor(t, "cancelada", func() bool {
		for _, e := range rec.all(EventDockerPull) {
			if p := e.data.(PullDTO); p.Ref == "big:1" && p.Done && p.Error == "descarga cancelada" {
				return true
			}
		}
		return false
	})
	b.CancelPull("no-existe")
}

func composeContainers() []dockerx.Container {
	return []dockerx.Container{
		{ID: "a", Name: "app-web-1", Project: "app", Service: "web", State: "running", WorkingDir: "/srv/app", ConfigFiles: []string{"/srv/app/compose.yml"}},
		{ID: "b", Name: "app-db-1", Project: "app", Service: "db", State: "exited"},
	}
}

func TestListComposeAndAction(t *testing.T) {
	s, rec, ff, fc := newFullService(t)
	ff.setList(composeContainers(), nil)
	b := s.Bridge()

	list, err := b.ListCompose()
	if err != nil || len(list) != 1 || list[0].Name != "app" || list[0].Running != 1 || list[0].Total != 2 || list[0].Files[0] != "/srv/app/compose.yml" {
		t.Fatalf("%+v %v", list, err)
	}

	fc.out = "Container app-web-1 Started"
	if err := b.ComposeAction("app", "up"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "resultado", func() bool {
		evs := rec.all(EventDockerCompose)
		return len(evs) > 0 && evs[len(evs)-1].data.(ComposeEventDTO).State == "ok"
	})
	evs := rec.all(EventDockerCompose)
	if evs[0].data.(ComposeEventDTO).State != "running" || !strings.Contains(evs[len(evs)-1].data.(ComposeEventDTO).Output, "Started") {
		t.Fatalf("%+v", evs)
	}
	if !slices.Equal(fc.runs, []string{"up:app"}) {
		t.Fatal(fc.runs)
	}
}

func TestComposeActionRejectsBadInputAndUnknownProject(t *testing.T) {
	s, _, ff, fc := newFullService(t)
	ff.setList(composeContainers(), nil)
	b := s.Bridge()
	for _, tc := range [][2]string{{"app", "exec"}, {"app", "down -v"}, {"app", ""}, {"-f", "up"}, {"App", "up"}, {"app; reboot", "up"}, {"otro", "up"}} {
		if err := b.ComposeAction(tc[0], tc[1]); err == nil {
			t.Errorf("%v debería rechazarse", tc)
		}
	}
	if len(fc.runs) != 0 {
		t.Fatalf("nada debe llegar a la CLI: %v", fc.runs)
	}
}

func TestComposeBusyAndFailure(t *testing.T) {
	s, rec, ff, fc := newFullService(t)
	ff.setList(composeContainers(), nil)
	fc.block = make(chan struct{})
	fc.err = errors.New("compose down falló: exit status 1")
	fc.out = "network is busy"
	b := s.Bridge()
	if err := b.ComposeAction("app", "down"); err != nil {
		t.Fatal(err)
	}
	if err := b.ComposeAction("app", "restart"); err == nil {
		t.Fatal("una sola operación a la vez por proyecto")
	}
	if l, _ := b.ListCompose(); !l[0].Busy {
		t.Fatal("el proyecto debe figurar ocupado")
	}
	close(fc.block)
	waitFor(t, "error", func() bool {
		evs := rec.all(EventDockerCompose)
		return evs[len(evs)-1].data.(ComposeEventDTO).State == "error"
	})
	evs := rec.all(EventDockerCompose)
	last := evs[len(evs)-1].data.(ComposeEventDTO)
	if last.Output != "network is busy" || !strings.Contains(last.Error, "falló") {
		t.Fatalf("%+v", last)
	}
	waitFor(t, "libre", func() bool { l, _ := b.ListCompose(); return !l[0].Busy })
	if err := b.ComposeAction("app", "restart"); err != nil {
		t.Fatalf("tras terminar se puede volver a operar: %v", err)
	}
}

func TestComposeLogsStream(t *testing.T) {
	s, rec, ff, fc := newFullService(t)
	ff.setList(composeContainers(), nil)
	b := s.Bridge()
	b.SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })
	stream, err := b.StartComposeLogs("app", 50)
	if err != nil || stream == "" {
		t.Fatalf("%q %v", stream, err)
	}
	fc.logs.ch <- dockerx.LogLine{Text: "[web-1] hola"}
	waitFor(t, "línea", func() bool { return len(rec.all(EventDockerLogs)) > 0 })
	b.StopLogs(stream)
	select {
	case <-fc.logs.closed:
	case <-time.After(time.Second):
		t.Fatal("StopLogs debe cerrar el lector de compose")
	}
	if _, err := b.StartComposeLogs("nada", 1); err == nil {
		t.Fatal("proyecto inexistente")
	}
}

func TestDockerChangedSignalAfterEvent(t *testing.T) {
	s, rec, ff, _ := newFullService(t)
	ff.setList(nil, nil)
	s.Bridge().SetActiveTab("docker")
	waitFor(t, "sesión", func() bool { return lastStatus(rec) == "ok" })
	ff.events <- dockerx.Event{Type: "image", Action: "pull"}
	waitFor(t, "aviso de cambio", func() bool { return len(rec.all(EventDockerChanged)) >= 1 })
}

func TestResourceJSONContract(t *testing.T) {
	check := func(name string, v any, keys ...string) {
		t.Helper()
		m := toMap(t, v)
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: falta %q", name, k)
			}
		}
	}
	check("image", ImageDTO{}, "id", "shortId", "tags", "size", "created", "inUse")
	check("volume", VolumeDTO{}, "name", "driver", "mountpoint", "created", "project", "size", "inUse")
	check("network", NetworkDTO{}, "id", "shortId", "name", "driver", "scope", "internal", "subnets", "project", "containers", "builtin")
	check("netdetail", NetworkDetailDTO{}, "gateways", "created", "labels", "options", "endpoints", "id", "name")
	check("endpoint", EndpointDTO{}, "name", "ipv4", "ipv6", "mac")
	check("pull", PullDTO{}, "ref", "status", "percent", "done")
	check("preview", PrunePreviewDTO{}, "kind", "items", "bytes", "exact")
	check("prunable", PrunableDTO{}, "id", "label", "size")
	check("result", PruneResultDTO{}, "removed", "freed", "failed")
	check("fail", PruneFailDTO{}, "label", "error")
	check("compose", ComposeDTO{}, "name", "workingDir", "files", "services", "running", "total", "busy", "saved")
	check("composeEvent", ComposeEventDTO{}, "project", "action", "state")
	check("disk", DiskUsageDTO{}, "images", "containers", "volumes", "buildCache")
	check("diskItem", DiskItemDTO{}, "total", "active", "size", "reclaimable")
}

func TestDockerDiskUsage(t *testing.T) {
	s, _, _, _ := newFullService(t)
	got, err := s.Bridge().DockerDiskUsage()
	if err != nil {
		t.Fatal(err)
	}
	if got.Images != (DiskItemDTO{Total: 5, Active: 2, Size: 900, Reclaimable: 300}) || got.BuildCache.Reclaimable != 50 {
		t.Fatalf("got %+v", got)
	}

	s2, _, _, _ := newDockerService(t) // fakeDocker no sabe medir el disco
	if _, err := s2.Bridge().DockerDiskUsage(); err == nil {
		t.Fatal("debe informar de que no hay soporte")
	}
}

func TestOpenComposeFileWithoutContainers(t *testing.T) {
	s, rec, ff, fc := newFullService(t)
	ff.setList(composeContainers(), nil)
	plat := s.docker.plat.(*fakePlatform)
	b := s.Bridge()

	plat.pick = "" // cancelado
	if name, err := b.OpenComposeFile(); err != nil || name != "" {
		t.Fatalf("cancelar: %q %v", name, err)
	}

	dir := filepath.Join(t.TempDir(), "tienda")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "compose.yaml")
	if err := os.WriteFile(file, []byte("services:\n  web:\n    image: nginx\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plat.pick = file
	name, err := b.OpenComposeFile()
	if err != nil || name != "tienda" {
		t.Fatalf("abrir: %q %v", name, err)
	}
	if got := s.cfg.Get().ComposeFiles; len(got) != 1 || got[0].File != file {
		t.Fatalf("no se guardó: %+v", got)
	}

	list, err := b.ListCompose()
	if err != nil || len(list) != 2 || list[1].Name != "tienda" || !list[1].Saved || list[1].Total != 0 || list[1].WorkingDir != dir || list[0].Saved {
		t.Fatalf("lista: %+v %v", list, err)
	}

	if err := b.ComposeAction("tienda", "up"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "up", func() bool {
		evs := rec.all(EventDockerCompose)
		return len(evs) > 0 && evs[len(evs)-1].data.(ComposeEventDTO).State == "ok"
	})
	fc.mu.Lock()
	last := fc.last
	fc.mu.Unlock()
	if last.Name != "tienda" || len(last.ConfigFiles) != 1 || last.ConfigFiles[0] != file || last.WorkingDir != dir {
		t.Fatalf("proyecto pasado a compose: %+v", last)
	}

	if err := b.ForgetCompose("tienda"); err != nil {
		t.Fatal(err)
	}
	if list, _ := b.ListCompose(); len(list) != 1 {
		t.Fatalf("tras olvidarlo no debe aparecer: %+v", list)
	}
	if err := b.ForgetCompose("../x"); err == nil {
		t.Fatal("nombre inválido")
	}
}

func TestOpenComposeFileRejectsNonCompose(t *testing.T) {
	s, _, _, _ := newFullService(t)
	plat := s.docker.plat.(*fakePlatform)
	file := filepath.Join(t.TempDir(), "notas.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	plat.pick = file
	if _, err := s.Bridge().OpenComposeFile(); err == nil {
		t.Fatal("debe rechazar un fichero que no es .yml/.yaml")
	}
	if len(s.cfg.Get().ComposeFiles) != 0 {
		t.Fatal("no debe guardar nada")
	}
}
