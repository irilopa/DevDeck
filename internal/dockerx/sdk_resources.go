package dockerx

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
)

var _ Resources = (*SDK)(nil)

// imageUsage cuenta contenedores por ID de imagen y por red.
func (s *SDK) usage(ctx context.Context) (imgs, nets map[string]int, err error) {
	list, err := s.cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, nil, fmt.Errorf("listar contenedores: %w", err)
	}
	imgs, nets = map[string]int{}, map[string]int{}
	for _, c := range list {
		imgs[c.ImageID]++
		if c.NetworkSettings != nil {
			for _, ep := range c.NetworkSettings.Networks {
				nets[ep.NetworkID]++
			}
		}
	}
	return imgs, nets, nil
}

func (s *SDK) Images(ctx context.Context) ([]Image, error) {
	list, err := s.cli.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar imágenes: %w", err)
	}
	used, _, err := s.usage(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Image, 0, len(list))
	for _, i := range list {
		var tags []string
		for _, t := range i.RepoTags {
			if t != "<none>:<none>" {
				tags = append(tags, t)
			}
		}
		out = append(out, Image{ID: i.ID, Tags: tags, Size: i.Size, Created: i.Created, InUse: used[i.ID]})
	}
	SortImages(out)
	return out, nil
}

type pullMsg struct {
	ID             string `json:"id"`
	Status         string `json:"status"`
	Error          string `json:"error"`
	ProgressDetail struct {
		Current int64 `json:"current"`
		Total   int64 `json:"total"`
	} `json:"progressDetail"`
}

func (s *SDK) PullImage(ctx context.Context, ref string, onEvent func(PullEvent)) error {
	if !ValidRef(ref) {
		return errBadID("referencia de imagen", ref)
	}
	body, err := s.cli.ImagePull(ctx, ref, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("descargar %s: %w", ref, err)
	}
	defer func() { _ = body.Close() }()
	return readPull(body, onEvent)
}

// readPull decodifica el flujo JSON (un objeto por línea) de ImagePull.
func readPull(r io.Reader, onEvent func(PullEvent)) error {
	dec := json.NewDecoder(bufio.NewReader(r))
	for {
		var m pullMsg
		if err := dec.Decode(&m); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("leer progreso de la descarga: %w", err)
		}
		if m.Error != "" {
			return errors.New(m.Error)
		}
		onEvent(PullEvent{ID: m.ID, Status: m.Status, Current: m.ProgressDetail.Current, Total: m.ProgressDetail.Total})
	}
}

func (s *SDK) RemoveImage(ctx context.Context, id string) error {
	if !ValidImageID(id) {
		return errBadID("ID de imagen", id)
	}
	// Sin Force: si la usa un contenedor, el daemon se niega y el usuario lo ve.
	if _, err := s.cli.ImageRemove(ctx, id, image.RemoveOptions{PruneChildren: true}); err != nil {
		return fmt.Errorf("eliminar imagen %s: %w", ShortID(id), err)
	}
	return nil
}

func (s *SDK) Volumes(ctx context.Context) ([]Volume, error) {
	var vols []*volume.Volume
	// /system/df es la única vía que informa del tamaño y del número de usos.
	if du, err := s.cli.DiskUsage(ctx, types.DiskUsageOptions{Types: []types.DiskUsageObject{types.VolumeObject}}); err == nil {
		vols = du.Volumes
	} else {
		resp, lerr := s.cli.VolumeList(ctx, volume.ListOptions{})
		if lerr != nil {
			return nil, fmt.Errorf("listar volúmenes: %w", lerr)
		}
		vols = resp.Volumes
	}
	out := make([]Volume, 0, len(vols))
	for _, v := range vols {
		if v == nil {
			continue
		}
		vv := Volume{Name: v.Name, Driver: v.Driver, Mountpoint: v.Mountpoint, Created: v.CreatedAt,
			Project: v.Labels["com.docker.compose.project"], Size: -1, InUse: 0}
		if u := v.UsageData; u != nil {
			vv.Size, vv.InUse = u.Size, int(u.RefCount)
		} else {
			vv.InUse = -1 // desconocido: nunca se ofrece para limpiar
		}
		out = append(out, vv)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

func (s *SDK) RemoveVolume(ctx context.Context, name string) error {
	if !ValidVolume(name) {
		return errBadID("nombre de volumen", name)
	}
	if err := s.cli.VolumeRemove(ctx, name, false); err != nil {
		return fmt.Errorf("eliminar volumen %s: %w", name, err)
	}
	return nil
}

func netFrom(n network.Inspect, used map[string]int) Network {
	var subnets []string
	for _, c := range n.IPAM.Config {
		if c.Subnet != "" {
			subnets = append(subnets, c.Subnet)
		}
	}
	return Network{ID: n.ID, Name: n.Name, Driver: n.Driver, Scope: n.Scope, Internal: n.Internal,
		Subnets: subnets, Project: n.Labels["com.docker.compose.project"], Containers: max(used[n.ID], len(n.Containers))}
}

func (s *SDK) Networks(ctx context.Context) ([]Network, error) {
	list, err := s.cli.NetworkList(ctx, network.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar redes: %w", err)
	}
	_, used, err := s.usage(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Network, 0, len(list))
	for _, n := range list {
		out = append(out, netFrom(n, used))
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Builtin() != out[b].Builtin() {
			return out[a].Builtin()
		}
		return out[a].Name < out[b].Name
	})
	return out, nil
}

func (s *SDK) InspectNetwork(ctx context.Context, id string) (NetworkDetail, error) {
	if !ValidID(id) {
		return NetworkDetail{}, errBadID("ID de red", id)
	}
	n, err := s.cli.NetworkInspect(ctx, id, network.InspectOptions{})
	if err != nil {
		return NetworkDetail{}, fmt.Errorf("inspeccionar red: %w", err)
	}
	d := NetworkDetail{Network: netFrom(n, nil), Created: n.Created.Format("2006-01-02 15:04"), Labels: n.Labels, Options: n.Options}
	for _, c := range n.IPAM.Config {
		if c.Gateway != "" {
			d.Gateways = append(d.Gateways, c.Gateway)
		}
	}
	for _, e := range n.Containers {
		d.Endpoints = append(d.Endpoints, NetworkEndpoint{Name: e.Name, IPv4: e.IPv4Address, IPv6: e.IPv6Address, MAC: e.MacAddress})
	}
	slices.SortFunc(d.Endpoints, func(a, b NetworkEndpoint) int {
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		}
		return 0
	})
	return d, nil
}

func (s *SDK) RemoveNetwork(ctx context.Context, id string) error {
	if !ValidID(id) {
		return errBadID("ID de red", id)
	}
	if err := s.cli.NetworkRemove(ctx, id); err != nil {
		return fmt.Errorf("eliminar red: %w", err)
	}
	return nil
}
