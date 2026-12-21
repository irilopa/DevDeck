package api

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ivan/devdeck/internal/config"
)

func pinsFromConfig(c config.Config) PinsDTO {
	return PinsDTO{
		Containers: nonNil(slices.Clone(c.PinnedContainers)),
		Compose:    nonNil(slices.Clone(c.PinnedCompose)),
		Services:   nonNil(slices.Clone(c.PinnedServices)),
	}
}

func toggleInSlice(list []string, id string) []string {
	if idx := slices.Index(list, id); idx >= 0 {
		return slices.Delete(slices.Clone(list), idx, idx+1)
	}
	return append(slices.Clone(list), id)
}

// TogglePin fija o desfija un contenedor, proyecto Compose o servicio systemd
// y persiste el cambio en config.json.
func (b *Bridge) TogglePin(kind, id string) (PinsDTO, error) {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 200 {
		return PinsDTO{}, fmt.Errorf("identificador no válido: %q", id)
	}
	next := b.s.cfg.Get()
	switch kind {
	case "containers":
		next.PinnedContainers = toggleInSlice(next.PinnedContainers, id)
	case "compose":
		next.PinnedCompose = toggleInSlice(next.PinnedCompose, id)
	case "services":
		next.PinnedServices = toggleInSlice(next.PinnedServices, id)
	default:
		return PinsDTO{}, fmt.Errorf("tipo de elemento fijado no válido: %q", kind)
	}
	next.Normalize()
	if err := b.s.saveErr(next); err != nil {
		return PinsDTO{}, fmt.Errorf("guardar fijados: %w", err)
	}
	b.s.cfg.Update(func(c *config.Config) { *c = next })
	return pinsFromConfig(next), nil
}
