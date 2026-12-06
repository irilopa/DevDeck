package sysmon

import "testing"

func TestFilterDisks(t *testing.T) {
	in := []Disk{
		{Device: "/dev/nvme0n1p5", Mount: "/", FSType: "ext4", Total: 100},
		{Device: "/dev/nvme0n1p5", Mount: "/var/lib/docker/x", FSType: "ext4", Total: 100},
		{Device: "/dev/nvme0n1p1", Mount: "/boot/efi", FSType: "vfat", Total: 5},
		{Device: "tmpfs", Mount: "/dev/shm", FSType: "tmpfs", Total: 10},
		{Device: "/dev/loop3", Mount: "/snap/core/1", FSType: "squashfs", Total: 50},
		{Device: "/dev/sdb1", Mount: "/media/usb", FSType: "exfat", Total: 0},
		{Device: "/dev/nvme0n1p5", Mount: "/home/ivan/bind", FSType: "ext4", Total: 100},
		{Device: "/dev/sdc1", Mount: "/run/media/ivan/x", FSType: "ext4", Total: 10},
	}
	got := FilterDisks(in)
	if len(got) != 2 || got[0].Mount != "/" || got[1].Mount != "/boot/efi" {
		t.Fatalf("got %+v", got)
	}
}
