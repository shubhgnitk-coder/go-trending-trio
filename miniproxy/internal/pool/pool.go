// Package pool manages a set of backends with health tracking and
// round-robin selection of healthy ones.
package pool

import (
	"net/url"
	"sync"
	"sync/atomic"
)

// Backend is one upstream target.
type Backend struct {
	URL   *url.URL
	alive atomic.Bool
}

// SetAlive marks health.
func (b *Backend) SetAlive(v bool) { b.alive.Store(v) }

// Alive reports health.
func (b *Backend) Alive() bool { return b.alive.Load() }

// Pool is a thread-safe set of backends.
type Pool struct {
	mu       sync.RWMutex
	backends []*Backend
	counter  uint64
}

// New builds a Pool from raw target URLs. All start as alive.
func New(targets []string) (*Pool, error) {
	p := &Pool{}
	for _, t := range targets {
		u, err := url.Parse(t)
		if err != nil {
			return nil, err
		}
		b := &Backend{URL: u}
		b.SetAlive(true)
		p.backends = append(p.backends, b)
	}
	return p, nil
}

// Backends returns the full list (for health checks).
func (p *Pool) Backends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]*Backend, len(p.backends))
	copy(out, p.backends)
	return out
}

// Next returns the next healthy backend using round-robin, or nil if none.
func (p *Pool) Next() *Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()
	n := len(p.backends)
	if n == 0 {
		return nil
	}
	start := int(atomic.AddUint64(&p.counter, 1))
	for i := 0; i < n; i++ {
		b := p.backends[(start+i)%n]
		if b.Alive() {
			return b
		}
	}
	return nil
}

// HealthyCount returns how many backends are alive.
func (p *Pool) HealthyCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	c := 0
	for _, b := range p.backends {
		if b.Alive() {
			c++
		}
	}
	return c
}
