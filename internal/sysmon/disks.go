package sysmon

import (
	"slices"
	"strings"
)

var pseudoFS = []string{"tmpfs", "devtmpfs", "squashfs", "overlay", "proc", "sysfs", "cgroup", "cgroup2", "efivarfs", "ramfs", "fuse.portal", "fuse.gvfsd-fuse"}

// FilterDisks descarta sistemas de ficheros virtuales, montajes de snap y de
// Docker, y bind mounts repetidos del mismo dispositivo, que solo añaden ruido.
func FilterDisks(in []Disk) []Disk {
	seen := map[string]bool{}
	var out []Disk
	for _, d := range in {
		if slices.Contains(pseudoFS, d.FSType) || d.Total == 0 {
			continue
		}
		if strings.HasPrefix(d.Mount, "/snap/") || strings.HasPrefix(d.Mount, "/var/lib/docker") ||
			strings.HasPrefix(d.Mount, "/run/") || strings.HasPrefix(d.Mount, "/sys/") || strings.HasPrefix(d.Mount, "/proc/") {
			continue
		}
		if seen[d.Device] {
			continue
		}
		seen[d.Device] = true
		out = append(out, d)
	}
	return out
}
