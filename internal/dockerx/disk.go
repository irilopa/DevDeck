package dockerx

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types"
)

// DiskItem resume una categoría de `docker system df`.
type DiskItem struct {
	Total       int   // elementos
	Active      int   // en uso (imágenes con contenedores, contenedores en marcha…)
	Size        int64 // bytes ocupados
	Reclaimable int64 // bytes que se liberarían borrando lo que no se usa
}

// DiskUsage es el equivalente de `docker system df`.
type DiskUsage struct {
	Images, Containers, Volumes, BuildCache DiskItem
}

// DiskUsager lo implementan los clientes que saben preguntar al daemon por el
// uso de disco. Es opcional para no obligar a los simulacros de los tests.
type DiskUsager interface {
	DiskUsage(ctx context.Context) (DiskUsage, error)
}

var _ DiskUsager = (*SDK)(nil)

func (s *SDK) DiskUsage(ctx context.Context) (DiskUsage, error) {
	du, err := s.cli.DiskUsage(ctx, types.DiskUsageOptions{})
	if err != nil {
		return DiskUsage{}, fmt.Errorf("consultar el uso de disco: %w", err)
	}
	return SummarizeDiskUsage(du), nil
}

// SummarizeDiskUsage calcula los totales con las mismas reglas que `docker system df`.
func SummarizeDiskUsage(du types.DiskUsage) DiskUsage {
	var out DiskUsage

	// Imágenes: las capas compartidas cuentan una vez (LayersSize). Lo que
	// usan las imágenes activas es su tamaño propio, sin la parte compartida.
	var usedImg int64
	for _, i := range du.Images {
		if i == nil {
			continue
		}
		out.Images.Total++
		if i.Containers > 0 {
			out.Images.Active++
			if i.Size >= 0 && i.SharedSize >= 0 {
				usedImg += i.Size - i.SharedSize
			}
		}
	}
	out.Images.Size = du.LayersSize
	out.Images.Reclaimable = max(0, du.LayersSize-usedImg)

	// Contenedores: su capa de escritura; se recupera la de los parados.
	for _, c := range du.Containers {
		if c == nil {
			continue
		}
		out.Containers.Total++
		running := c.State == "running" || c.State == "paused" || c.State == "restarting"
		if running {
			out.Containers.Active++
		}
		out.Containers.Size += c.SizeRw
		if !running {
			out.Containers.Reclaimable += c.SizeRw
		}
	}

	// Volúmenes: los que no monta ningún contenedor.
	for _, v := range du.Volumes {
		if v == nil {
			continue
		}
		out.Volumes.Total++
		u := v.UsageData
		if u == nil {
			continue
		}
		if u.RefCount > 0 {
			out.Volumes.Active++
		}
		if u.Size > 0 {
			out.Volumes.Size += u.Size
			if u.RefCount == 0 {
				out.Volumes.Reclaimable += u.Size
			}
		}
	}

	// Caché de compilación: lo compartido no se cuenta, lo que no está en uso se recupera.
	for _, b := range du.BuildCache {
		if b == nil {
			continue
		}
		out.BuildCache.Total++
		if b.InUse {
			out.BuildCache.Active++
		}
		if !b.Shared {
			out.BuildCache.Size += b.Size
			if !b.InUse {
				out.BuildCache.Reclaimable += b.Size
			}
		}
	}
	return out
}
