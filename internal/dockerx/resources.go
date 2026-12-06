package dockerx

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Image es una imagen local. InUse cuenta los contenedores (también parados)
// que la usan: Docker no deja borrar una imagen en uso sin forzar.
type Image struct {
	ID      string
	Tags    []string
	Size    int64
	Created int64
	InUse   int
}

// Dangling: sin ninguna etiqueta (las que muestra `docker images` como <none>).
func (i Image) Dangling() bool { return len(i.Tags) == 0 }

type Volume struct {
	Name       string
	Driver     string
	Mountpoint string
	Created    string
	Project    string // proyecto de Compose
	Size       int64  // -1 si el daemon no lo informa
	InUse      int    // contenedores que lo montan
}

type Network struct {
	ID         string
	Name       string
	Driver     string
	Scope      string
	Internal   bool
	Subnets    []string
	Project    string
	Containers int // contenedores conectados
}

// Builtin: las tres redes que Docker crea siempre y no se pueden borrar.
func (n Network) Builtin() bool { return n.Name == "bridge" || n.Name == "host" || n.Name == "none" }

type NetworkEndpoint struct{ Name, IPv4, IPv6, MAC string }

type NetworkDetail struct {
	Network
	Gateways  []string
	Created   string
	Labels    map[string]string
	Options   map[string]string
	Endpoints []NetworkEndpoint
}

// PullEvent es un mensaje del flujo de `docker pull`.
type PullEvent struct {
	ID      string // capa
	Status  string
	Current int64
	Total   int64
	Err     string
}

// Resources agrupa lo que no son contenedores. SDK lo implementa; los tests usan simulacros.
type Resources interface {
	Images(ctx context.Context) ([]Image, error)
	PullImage(ctx context.Context, ref string, onEvent func(PullEvent)) error
	RemoveImage(ctx context.Context, id string) error
	Volumes(ctx context.Context) ([]Volume, error)
	RemoveVolume(ctx context.Context, name string) error
	Networks(ctx context.Context) ([]Network, error)
	InspectNetwork(ctx context.Context, id string) (NetworkDetail, error)
	RemoveNetwork(ctx context.Context, id string) error
}

var (
	refRe   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/:@-]{0,254}$`)
	imageRe = regexp.MustCompile(`^(sha256:)?[a-f0-9]{12,64}$`)
	volRe   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,254}$`)
)

// ValidRef valida una referencia de imagen para descargar (nginx:1.27, ghcr.io/x/y@sha256:…).
// No puede empezar por «-»: así nunca se interpreta como opción.
func ValidRef(r string) bool { return refRe.MatchString(r) }

// ValidImageID acepta el ID de una imagen local, con o sin «sha256:».
func ValidImageID(id string) bool { return imageRe.MatchString(id) }

func ValidVolume(n string) bool { return volRe.MatchString(n) }

// ShortID acorta un ID de imagen o red a 12 caracteres, sin «sha256:».
func ShortID(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// PullTracker agrega el progreso por capa en un porcentaje global.
type PullTracker struct {
	layers map[string]*[2]int64 // id → {actual, total}
	Status string               // último estado informativo
}

func NewPullTracker() *PullTracker { return &PullTracker{layers: map[string]*[2]int64{}} }

func (t *PullTracker) Update(e PullEvent) {
	if e.Status != "" {
		t.Status = e.Status
		if e.ID != "" {
			t.Status = e.ID + ": " + e.Status
		}
	}
	if e.ID == "" || e.Total <= 0 {
		return
	}
	l := t.layers[e.ID]
	if l == nil {
		l = new([2]int64)
		t.layers[e.ID] = l
	}
	l[0], l[1] = min(e.Current, e.Total), e.Total
}

// Percent devuelve 0–100 según los bytes descargados de las capas conocidas.
func (t *PullTracker) Percent() float64 {
	var cur, tot int64
	for _, l := range t.layers {
		cur += l[0]
		tot += l[1]
	}
	if tot == 0 {
		return 0
	}
	return float64(cur) / float64(tot) * 100
}

// Limpieza: solo se ofrece borrar lo que nada usa, y se borra elemento a
// elemento (sin force). Así lo que muestra la confirmación es exactamente lo
// que se elimina, y nunca algo que haya pasado a estar en uso entre medias.

type Prunable struct {
	ID    string // identificador para borrar
	Label string // texto para mostrar
	Size  int64  // bytes liberados; -1 si se desconoce
}

func UnusedImages(in []Image) []Prunable {
	var out []Prunable
	for _, i := range in {
		if i.Dangling() && i.InUse == 0 {
			out = append(out, Prunable{ID: i.ID, Label: ShortID(i.ID), Size: i.Size})
		}
	}
	return out
}

func UnusedVolumes(in []Volume) []Prunable {
	var out []Prunable
	for _, v := range in {
		if v.InUse == 0 {
			out = append(out, Prunable{ID: v.Name, Label: v.Name, Size: v.Size})
		}
	}
	return out
}

func UnusedNetworks(in []Network) []Prunable {
	var out []Prunable
	for _, n := range in {
		if !n.Builtin() && n.Containers == 0 {
			out = append(out, Prunable{ID: n.ID, Label: n.Name, Size: -1})
		}
	}
	return out
}

// TotalSize suma los tamaños conocidos y dice si alguno faltaba.
func TotalSize(items []Prunable) (total int64, exact bool) {
	exact = true
	for _, p := range items {
		if p.Size < 0 {
			exact = false
			continue
		}
		total += p.Size
	}
	return total, exact
}

// Pick devuelve de `avail` solo los elementos cuyo ID está en `ids`.
func Pick(avail []Prunable, ids []string) []Prunable {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	var out []Prunable
	for _, p := range avail {
		if want[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

func SortImages(in []Image) {
	sort.Slice(in, func(a, b int) bool {
		if (in[a].InUse > 0) != (in[b].InUse > 0) {
			return in[a].InUse > 0
		}
		return in[a].Created > in[b].Created
	})
}

func errBadID(kind, v string) error { return fmt.Errorf("%s no válido: %q", kind, v) }
