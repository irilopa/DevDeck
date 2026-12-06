package dockerx

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
)

// idRe acepta IDs hexadecimales y nombres válidos de Docker. Se valida antes de
// pasar el valor a cualquier comando o URL.
var idRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func ValidID(id string) bool { return idRe.MatchString(id) }

func ContainerFrom(s container.Summary) Container {
	name := ""
	if len(s.Names) > 0 {
		name = strings.TrimPrefix(s.Names[0], "/")
	}
	if name == "" && len(s.ID) >= 12 {
		name = s.ID[:12]
	}
	return Container{
		ID: s.ID, Name: name, Image: s.Image, State: s.State, Status: s.Status,
		Ports: FormatPorts(s.Ports), Project: s.Labels["com.docker.compose.project"], Created: s.Created,
		Service:     s.Labels["com.docker.compose.service"],
		WorkingDir:  s.Labels["com.docker.compose.project.working_dir"],
		ConfigFiles: splitFiles(s.Labels["com.docker.compose.project.config_files"]),
	}
}

// FormatPorts devuelve "8080→80/tcp" o "127.0.0.1:5432→5432/tcp". Docker
// informa cada publicación dos veces (IPv4 e IPv6); se deduplica.
func FormatPorts(ports []container.Port) []string {
	type key struct {
		pub, priv uint16
		proto, ip string
	}
	seen := map[key]bool{}
	type item struct {
		priv uint16
		s    string
	}
	var items []item
	for _, p := range ports {
		ip := p.IP
		if ip == "0.0.0.0" || ip == "::" {
			ip = ""
		}
		k := key{p.PublicPort, p.PrivatePort, p.Type, ip}
		if seen[k] {
			continue
		}
		seen[k] = true
		var s string
		switch {
		case p.PublicPort == 0:
			s = fmt.Sprintf("%d/%s", p.PrivatePort, p.Type)
		case ip != "":
			s = fmt.Sprintf("%s:%d→%d/%s", ip, p.PublicPort, p.PrivatePort, p.Type)
		default:
			s = fmt.Sprintf("%d→%d/%s", p.PublicPort, p.PrivatePort, p.Type)
		}
		items = append(items, item{p.PrivatePort, s})
	}
	slices.SortStableFunc(items, func(a, b item) int { return int(a.priv) - int(b.priv) })
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.s
	}
	return out
}

// CPUPercent replica el cálculo de `docker stats`: delta de uso del contenedor
// entre delta de uso del sistema, por el número de CPUs.
func CPUPercent(s container.StatsResponse) float64 {
	cpuDelta := float64(s.CPUStats.CPUUsage.TotalUsage) - float64(s.PreCPUStats.CPUUsage.TotalUsage)
	sysDelta := float64(s.CPUStats.SystemUsage) - float64(s.PreCPUStats.SystemUsage)
	if cpuDelta <= 0 || sysDelta <= 0 {
		return 0
	}
	cpus := float64(s.CPUStats.OnlineCPUs)
	if cpus == 0 {
		cpus = float64(len(s.CPUStats.CPUUsage.PercpuUsage))
	}
	if cpus == 0 {
		cpus = 1
	}
	return cpuDelta / sysDelta * cpus * 100
}

// MemUsage descuenta la caché de páginas inactiva, igual que `docker stats`,
// porque Usage la incluye y exagera el consumo real.
func MemUsage(s container.StatsResponse) (used, limit uint64, pct float64) {
	used = s.MemoryStats.Usage
	cache := uint64(0)
	for _, k := range []string{"inactive_file", "total_inactive_file", "cache"} {
		if v, ok := s.MemoryStats.Stats[k]; ok {
			cache = v
			break
		}
	}
	if cache < used {
		used -= cache
	}
	limit = s.MemoryStats.Limit
	if limit > 0 {
		pct = float64(used) / float64(limit) * 100
	}
	return used, limit, pct
}

func StatFrom(s container.StatsResponse) Stat {
	used, limit, pct := MemUsage(s)
	var rx, tx uint64
	for _, n := range s.Networks {
		rx += n.RxBytes
		tx += n.TxBytes
	}
	return Stat{CPU: CPUPercent(s), MemUsed: used, MemLimit: limit, MemPercent: pct, NetRx: rx, NetTx: tx}
}

// ParseLogLine separa la marca de tiempo que Docker antepone cuando se pide
// Timestamps=true. Si el prefijo no es una fecha válida, toda la línea es texto.
func ParseLogLine(raw string, isErr bool) LogLine {
	raw = strings.TrimRight(raw, "\r\n")
	if i := strings.IndexByte(raw, ' '); i > 0 {
		if _, err := time.Parse(time.RFC3339Nano, raw[:i]); err == nil {
			return LogLine{TS: raw[:i], Err: isErr, Text: raw[i+1:]}
		}
	}
	return LogLine{Err: isErr, Text: raw}
}

func splitFiles(v string) []string {
	var out []string
	for _, f := range strings.Split(v, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}
