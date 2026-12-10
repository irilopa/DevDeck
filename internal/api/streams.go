package api

import (
	"context"
	"fmt"
	"strconv"
	"sync"

	"github.com/ivan/devdeck/internal/dockerx"
)

// streamSet gestiona flujos de líneas (registros de servicios) que viven hasta
// que se piden parar o termina la aplicación, con un máximo simultáneo.
type streamSet struct {
	mu     sync.Mutex
	prefix string
	max    int
	next   int
	live   map[string]context.CancelFunc
}

func newStreamSet(prefix string, max int) *streamSet {
	return &streamSet{prefix: prefix, max: max, live: map[string]context.CancelFunc{}}
}

func (ss *streamSet) start(s *Service, tail int, open func(context.Context, int) (dockerx.LogReader, error)) (string, error) {
	parent := s.rootCtx()
	if tail <= 0 {
		tail = defaultTail
	}
	tail = min(tail, maxLogTail)

	ss.mu.Lock()
	if len(ss.live) >= ss.max {
		ss.mu.Unlock()
		return "", fmt.Errorf("demasiados registros abiertos a la vez (máximo %d)", ss.max)
	}
	ss.next++
	id := ss.prefix + strconv.Itoa(ss.next)
	ctx, cancel := context.WithCancel(parent)
	ss.live[id] = cancel
	ss.mu.Unlock()

	reader, err := open(ctx, tail)
	if err != nil {
		cancel()
		ss.drop(id)
		return "", err
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.pumpLogs(ctx, id, reader)
		cancel()
		ss.drop(id)
	}()
	return id, nil
}

func (ss *streamSet) drop(id string) {
	ss.mu.Lock()
	delete(ss.live, id)
	ss.mu.Unlock()
}

// stop cancela un flujo; devuelve false si no era de este conjunto.
func (ss *streamSet) stop(id string) bool {
	ss.mu.Lock()
	cancel, ok := ss.live[id]
	delete(ss.live, id)
	ss.mu.Unlock()
	if ok {
		cancel()
	}
	return ok
}

// stopAll cancela todos los flujos abiertos de este conjunto.
func (ss *streamSet) stopAll() {
	ss.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(ss.live))
	for id, c := range ss.live {
		cancels = append(cancels, c)
		delete(ss.live, id)
	}
	ss.mu.Unlock()
	for _, c := range cancels {
		c()
	}
}
