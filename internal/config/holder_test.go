package config

import (
	"sync"
	"testing"
)

func TestHolderConcurrent(t *testing.T) {
	h := NewHolder(Default())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); h.Update(func(c *Config) { c.LastTab = "docker" }) }()
		go func() { defer wg.Done(); _ = h.Get().RefreshSeconds }()
	}
	wg.Wait()
	if h.Get().LastTab != "docker" {
		t.Fatal("update perdido")
	}
}

func TestHolderUpdateNormalizes(t *testing.T) {
	h := NewHolder(Default())
	got := h.Update(func(c *Config) { c.RefreshSeconds = 500 })
	if got.RefreshSeconds != MaxRefresh {
		t.Fatalf("got %d", got.RefreshSeconds)
	}
}
