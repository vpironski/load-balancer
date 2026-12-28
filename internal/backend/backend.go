package backend

import (
	"net/url"
	"sync"
	"sync/atomic"
)

// Backend represents a single upstream server.
type Backend struct {
	URL    *url.URL
	Weight int

	activeConns int64
	healthy     bool
	mu          sync.RWMutex
}

func New(rawURL string, weight int) (*Backend, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return &Backend{URL: u, Weight: weight, healthy: true}, nil
}

func (b *Backend) IsHealthy() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.healthy
}

func (b *Backend) SetHealthy(healthy bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.healthy = healthy
}

func (b *Backend) ActiveConns() int64 {
	return atomic.LoadInt64(&b.activeConns)
}

func (b *Backend) IncrConns() {
	atomic.AddInt64(&b.activeConns, 1)
}

func (b *Backend) DecrConns() {
	atomic.AddInt64(&b.activeConns, -1)
}
