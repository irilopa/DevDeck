package dockerx

import (
	"slices"
	"testing"

	"github.com/docker/docker/api/types/container"
)

func TestValidID(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"8d63080925e5", true},
		{"superset-talleres-db-1", true},
		{"my_app.v2", true},
		{"", false},
		{"-rf", false},
		{"a b", false},
		{"a;rm -rf /", false},
		{"$(id)", false},
		{"../etc", false},
		{"nombre/con/barra", false},
	}
	for _, tc := range tests {
		if got := ValidID(tc.in); got != tc.want {
			t.Errorf("ValidID(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestFormatPorts(t *testing.T) {
	tests := []struct {
		name string
		in   []container.Port
		want []string
	}{
		{"sin puertos", nil, []string{}},
		{"solo expuesto", []container.Port{{PrivatePort: 5432, Type: "tcp"}}, []string{"5432/tcp"}},
		{"publicado IPv4+IPv6 se deduplica", []container.Port{
			{IP: "0.0.0.0", PrivatePort: 80, PublicPort: 8080, Type: "tcp"},
			{IP: "::", PrivatePort: 80, PublicPort: 8080, Type: "tcp"},
		}, []string{"8080→80/tcp"}},
		{"IP concreta se conserva", []container.Port{
			{IP: "127.0.0.1", PrivatePort: 5432, PublicPort: 5432, Type: "tcp"},
		}, []string{"127.0.0.1:5432→5432/tcp"}},
		{"orden por puerto interno", []container.Port{
			{PrivatePort: 443, PublicPort: 443, Type: "tcp", IP: "0.0.0.0"},
			{PrivatePort: 80, PublicPort: 80, Type: "tcp", IP: "0.0.0.0"},
			{PrivatePort: 53, PublicPort: 53, Type: "udp", IP: "0.0.0.0"},
		}, []string{"53→53/udp", "80→80/tcp", "443→443/tcp"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatPorts(tc.in); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestContainerFrom(t *testing.T) {
	c := ContainerFrom(container.Summary{
		ID: "8d63080925e5abcdef", Names: []string{"/superset-talleres-db-1"}, Image: "postgres:16-alpine",
		State: "running", Status: "Up 1 hour (healthy)",
		Labels: map[string]string{"com.docker.compose.project": "superset-talleres"},
	})
	if c.Name != "superset-talleres-db-1" || c.Project != "superset-talleres" || c.State != "running" {
		t.Fatalf("%+v", c)
	}
	anon := ContainerFrom(container.Summary{ID: "0123456789abcdef"})
	if anon.Name != "0123456789ab" {
		t.Fatalf("sin nombre debe usar el ID corto, got %q", anon.Name)
	}
}

func statsWith(cpu, preCPU, sys, preSys uint64, online uint32) container.StatsResponse {
	var s container.StatsResponse
	s.CPUStats.CPUUsage.TotalUsage = cpu
	s.PreCPUStats.CPUUsage.TotalUsage = preCPU
	s.CPUStats.SystemUsage = sys
	s.PreCPUStats.SystemUsage = preSys
	s.CPUStats.OnlineCPUs = online
	return s
}

func TestCPUPercent(t *testing.T) {
	tests := []struct {
		name string
		s    container.StatsResponse
		want float64
	}{
		{"un núcleo al 50 %", statsWith(150, 100, 1100, 1000, 1), 50},
		{"cuatro CPUs, el contenedor usa 1 núcleo entero", statsWith(200, 100, 500, 100, 4), 100},
		{"puede superar 100 con varios núcleos", statsWith(500, 100, 500, 100, 4), 400},
		{"sin delta de sistema", statsWith(150, 100, 1000, 1000, 2), 0},
		{"contador que retrocede", statsWith(90, 100, 1100, 1000, 2), 0},
		{"primera muestra sin pre", statsWith(100, 0, 1000, 0, 2), 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CPUPercent(tc.s); got < tc.want-0.001 || got > tc.want+0.001 {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCPUPercentFallsBackToPercpuLen(t *testing.T) {
	s := statsWith(200, 100, 500, 100, 0)
	s.CPUStats.CPUUsage.PercpuUsage = []uint64{1, 2}
	if got := CPUPercent(s); got != 50 {
		t.Fatalf("got %v, want 50", got)
	}
}

func TestMemUsageSubtractsInactiveCache(t *testing.T) {
	tests := []struct {
		name     string
		stats    map[string]uint64
		wantUsed uint64
	}{
		{"cgroup v2", map[string]uint64{"inactive_file": 200}, 800},
		{"cgroup v1", map[string]uint64{"total_inactive_file": 300}, 700},
		{"v1 antiguo", map[string]uint64{"cache": 100}, 900},
		{"sin desglose", nil, 1000},
		{"caché mayor que el uso no desborda", map[string]uint64{"inactive_file": 5000}, 1000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var s container.StatsResponse
			s.MemoryStats.Usage, s.MemoryStats.Limit, s.MemoryStats.Stats = 1000, 4000, tc.stats
			used, limit, pct := MemUsage(s)
			if used != tc.wantUsed || limit != 4000 {
				t.Fatalf("used=%d limit=%d", used, limit)
			}
			if want := float64(tc.wantUsed) / 4000 * 100; pct != want {
				t.Fatalf("pct=%v want %v", pct, want)
			}
		})
	}
	var noLimit container.StatsResponse
	noLimit.MemoryStats.Usage = 10
	if _, _, pct := MemUsage(noLimit); pct != 0 {
		t.Fatal("sin límite no debe dividir por cero")
	}
}

func TestStatFromSumsNetworks(t *testing.T) {
	var s container.StatsResponse
	s.Networks = map[string]container.NetworkStats{
		"eth0": {RxBytes: 10, TxBytes: 1},
		"eth1": {RxBytes: 5, TxBytes: 2},
	}
	st := StatFrom(s)
	if st.NetRx != 15 || st.NetTx != 3 {
		t.Fatalf("%+v", st)
	}
}

func TestParseLogLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		err  bool
		want LogLine
	}{
		{"con marca de tiempo", "2026-12-06T14:00:00.123456789Z hola mundo\n", false,
			LogLine{TS: "2026-12-06T14:00:00.123456789Z", Text: "hola mundo"}},
		{"stderr", "2026-12-06T14:00:00Z fallo", true,
			LogLine{TS: "2026-12-06T14:00:00Z", Err: true, Text: "fallo"}},
		{"sin marca válida", "ERROR algo pasó", false, LogLine{Text: "ERROR algo pasó"}},
		{"línea vacía", "\n", false, LogLine{}},
		{"conserva espacios internos", "2026-12-06T14:00:00Z  indentado  ", false,
			LogLine{TS: "2026-12-06T14:00:00Z", Text: " indentado  "}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseLogLine(tc.in, tc.err); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
