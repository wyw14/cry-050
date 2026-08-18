package application

import (
	"context"
	"sync"
)

type idempotencyGate struct {
	mu      sync.Mutex
	entries map[string]*gateEntry
}

type gateEntry struct {
	wait chan struct{}
	refs int
}

func newIdempotencyGate() *idempotencyGate {
	return &idempotencyGate{entries: make(map[string]*gateEntry)}
}

func (g *idempotencyGate) enter(ctx context.Context, key string) (func(), error) {
	for {
		g.mu.Lock()
		entry, exists := g.entries[key]
		if !exists {
			entry = &gateEntry{wait: make(chan struct{}), refs: 1}
			g.entries[key] = entry
			g.mu.Unlock()
			return func() { g.leave(key, entry) }, nil
		}
		entry.refs++
		wait := entry.wait
		g.mu.Unlock()

		select {
		case <-ctx.Done():
			g.dropWaiter(key, entry)
			return nil, ctx.Err()
		case <-wait:
			g.dropWaiter(key, entry)
		}
	}
}

func (g *idempotencyGate) leave(key string, entry *gateEntry) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.entries[key] != entry {
		return
	}
	delete(g.entries, key)
	close(entry.wait)
}

func (g *idempotencyGate) dropWaiter(key string, entry *gateEntry) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.entries[key] == entry && entry.refs > 1 {
		entry.refs--
	}
}
