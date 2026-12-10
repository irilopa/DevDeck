package dockerx

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
)

// Pruebas contra un daemon real. Solo se ejecutan con DEVDECK_DOCKER_TESTS=1.
// Con los contenedores existentes solo leen (listar, estadísticas, logs). Para
// probar acciones y eventos crean UN contenedor propio con la etiqueta
// devdeck-test, a partir de una imagen que ya esté en local, y lo borran al terminar.

func integrationClient(t *testing.T) *SDK {
	t.Helper()
	if os.Getenv("DEVDECK_DOCKER_TESTS") != "1" {
		t.Skip("DEVDECK_DOCKER_TESTS=1 para ejecutar pruebas contra un daemon real")
	}
	c, err := NewSDK()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		t.Skipf("daemon no disponible: %v (%s)", err, Classify(err).Code)
	}
	return c
}

func TestIntegrationListStatsLogs(t *testing.T) {
	c := integrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	list, err := c.Containers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var running *Container
	for i := range list {
		if list[i].Name == "" || len(list[i].ID) < 12 || list[i].State == "" {
			t.Fatalf("contenedor mal parseado: %+v", list[i])
		}
		if list[i].State == "running" && running == nil {
			running = &list[i]
		}
	}
	t.Logf("%d contenedores", len(list))
	if running == nil {
		t.Skip("no hay contenedores en marcha para probar estadísticas y logs")
	}

	rc, err := c.StatsStream(ctx, running.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	var s container.StatsResponse
	// La primera muestra no trae precpu; se lee la segunda, que ya permite calcular.
	dec := json.NewDecoder(rc)
	for i := 0; i < 2; i++ {
		if err := dec.Decode(&s); err != nil {
			t.Fatal(err)
		}
	}
	st := StatFrom(s)
	t.Logf("%s: cpu=%.2f%% mem=%d/%d (%.1f%%)", running.Name, st.CPU, st.MemUsed, st.MemLimit, st.MemPercent)
	if st.MemLimit == 0 || st.MemUsed == 0 || st.MemPercent <= 0 || st.MemPercent > 100 {
		t.Fatalf("memoria implausible: %+v", st)
	}
	if st.CPU < 0 || st.CPU > 100*64 {
		t.Fatalf("cpu implausible: %v", st.CPU)
	}

	lr, err := c.Logs(ctx, running.ID, 5)
	if err != nil {
		t.Fatal(err)
	}
	defer lr.Close()
	got := make(chan LogLine, 1)
	go func() {
		l, err := lr.Next()
		if err == nil {
			got <- l
		}
		close(got)
	}()
	select {
	case l, ok := <-got:
		if ok {
			t.Logf("primera línea de log: ts=%q err=%v text=%.60q", l.TS, l.Err, l.Text)
			if l.TS == "" {
				t.Error("se pidieron marcas de tiempo y la línea no tiene")
			}
		}
	case <-time.After(5 * time.Second):
		t.Log("el contenedor no ha escrito logs recientes (válido)")
	}
}

func TestIntegrationLifecycleAndEvents(t *testing.T) {
	c := integrationClient(t)

	// debian:trixie ya está en local en este equipo; si no, se omite en vez de descargar.
	if err := exec.Command("docker", "image", "inspect", "debian:trixie").Run(); err != nil {
		t.Skip("falta la imagen local debian:trixie")
	}
	name := "devdeck-test-" + strings.ReplaceAll(time.Now().Format("150405.000"), ".", "")
	out, err := exec.Command("docker", "create", "--name", name, "--label", "devdeck-test=1", "debian:trixie", "sleep", "300").Output()
	if err != nil {
		t.Fatalf("docker create: %v", err)
	}
	id := strings.TrimSpace(string(out))
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", id).Run() })

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	sig := Watch(ctx, c, WatchConfig{Debounce: 50 * time.Millisecond, Reconnect: time.Second})
	time.Sleep(300 * time.Millisecond) // deja que la suscripción se establezca

	state := func() string {
		list, err := c.Containers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range list {
			if x.ID == id {
				return x.State
			}
		}
		return "ausente"
	}
	expectSignal := func(step string) {
		t.Helper()
		select {
		case <-sig:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: no llegó ningún evento", step)
		}
	}
	step := func(a Action, want string) {
		t.Helper()
		if err := c.Do(ctx, id, a); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
		expectSignal(string(a))
		if got := state(); got != want {
			t.Fatalf("tras %s el estado es %q, want %q", a, got, want)
		}
	}
	if got := state(); got != "created" {
		t.Fatalf("estado inicial %q", got)
	}
	step(ActStart, "running")
	step(ActPause, "paused")
	step(ActUnpause, "running")
	step(ActRestart, "running")
	step(ActStop, "exited")
	step(ActRemove, "ausente")

	if err := c.Do(ctx, "a;rm -rf /", ActStart); err == nil {
		t.Fatal("un identificador malicioso debe rechazarse antes de llegar al daemon")
	}
}

// Solo lectura: lista imágenes, volúmenes, redes y proyectos de Compose reales.
func TestIntegrationResourcesReadOnly(t *testing.T) {
	if os.Getenv("DEVDECK_DOCKER_TESTS") != "1" {
		t.Skip("define DEVDECK_DOCKER_TESTS=1 para usar el daemon real")
	}
	sdk, err := NewSDK()
	if err != nil {
		t.Fatal(err)
	}
	defer sdk.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	imgs, err := sdk.Images(ctx)
	if err != nil {
		t.Fatal(err)
	}
	vols, err := sdk.Volumes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	nets, err := sdk.Networks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := sdk.Containers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("imágenes=%d volúmenes=%d redes=%d contenedores=%d", len(imgs), len(vols), len(nets), len(cs))
	for _, p := range Projects(cs) {
		t.Logf("compose %s: %d/%d en marcha, dir=%s ficheros=%v servicios=%v", p.Name, p.Running, p.Total, p.WorkingDir, p.ConfigFiles, p.Services)
	}
	t.Logf("limpiables: imágenes=%d volúmenes=%d redes=%d", len(UnusedImages(imgs)), len(UnusedVolumes(vols)), len(UnusedNetworks(nets)))
	du, err := sdk.DiskUsage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if du.Images.Total != len(imgs) || du.Volumes.Total != len(vols) || du.Containers.Total != len(cs) {
		t.Fatalf("system df no cuadra con los listados: %+v", du)
	}
	t.Logf("disco: %+v", du)
	for _, n := range nets {
		if n.Name == "bridge" {
			d, err := sdk.InspectNetwork(ctx, n.ID)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("bridge: subredes=%v gateways=%v endpoints=%d", d.Subnets, d.Gateways, len(d.Endpoints))
		}
	}
	if err := sdk.RemoveImage(ctx, "--force"); err == nil {
		t.Fatal("ID malicioso aceptado")
	}
}
