package sysmon

import (
	"context"
	"testing"
)

func BenchmarkGopsutilProcesses(b *testing.B) {
	s := NewGopsutilSource()
	ctx := context.Background()
	s.Processes(ctx)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Processes(ctx)
	}
}

func BenchmarkGopsutilRest(b *testing.B) {
	s := NewGopsutilSource()
	ctx := context.Background()
	for i := 0; i < b.N; i++ {
		s.CPU(ctx)
		s.Memory(ctx)
		s.Swap(ctx)
		s.Disks(ctx)
		s.Load(ctx)
		s.Uptime(ctx)
	}
}
