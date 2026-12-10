package dockerx

import (
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/build"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/volume"
)

func TestSummarizeDiskUsage(t *testing.T) {
	du := types.DiskUsage{
		LayersSize: 1000,
		Images: []*image.Summary{
			{Size: 600, SharedSize: 200, Containers: 1}, // usa 400 propios
			{Size: 300, SharedSize: 200, Containers: 0},
			{Size: 100, SharedSize: -1, Containers: 2}, // sin datos de compartido: no cuenta como usado
			nil,
		},
		Containers: []*container.Summary{
			{State: "running", SizeRw: 10},
			{State: "exited", SizeRw: 30},
			{State: "created", SizeRw: 5},
		},
		Volumes: []*volume.Volume{
			{UsageData: &volume.UsageData{Size: 70, RefCount: 1}},
			{UsageData: &volume.UsageData{Size: 40, RefCount: 0}},
			{UsageData: &volume.UsageData{Size: -1, RefCount: 0}},
			{},
		},
		BuildCache: []*build.CacheRecord{
			{Size: 50, InUse: true},
			{Size: 20},
			{Size: 99, Shared: true},
		},
	}
	got := SummarizeDiskUsage(du)
	want := DiskUsage{
		Images:     DiskItem{Total: 3, Active: 2, Size: 1000, Reclaimable: 600},
		Containers: DiskItem{Total: 3, Active: 1, Size: 45, Reclaimable: 35},
		Volumes:    DiskItem{Total: 4, Active: 1, Size: 110, Reclaimable: 40},
		BuildCache: DiskItem{Total: 3, Active: 1, Size: 70, Reclaimable: 20},
	}
	if got != want {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestSummarizeDiskUsageNeverNegative(t *testing.T) {
	got := SummarizeDiskUsage(types.DiskUsage{LayersSize: 10, Images: []*image.Summary{{Size: 50, SharedSize: 0, Containers: 1}}})
	if got.Images.Reclaimable != 0 {
		t.Fatalf("reclaimable = %d", got.Images.Reclaimable)
	}
}
