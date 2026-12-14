package gui

import (
	"sync"
)

// preloadCall deduplicates concurrent loads of the same asset key (singleflight).
type preloadCall struct {
	done chan struct{}
	val  any
	err  error
}

type preloadReq struct {
	key  string
	fn   func() (any, error)
	call *preloadCall
}

// Preloader decodes CPU-heavy assets (.spr, PNG RGBA, scene maps) in background worker goroutines.
// Any asset requested via Urgent is pushed to urgentCh and always serviced ahead of queued
// background work, with singleflight deduplication so the same key is never decoded twice.
type Preloader struct {
	urgentCh chan preloadReq
	bgCh     chan preloadReq
	stopCh   chan struct{}
	stopOnce sync.Once

	mu       sync.Mutex
	cache    map[string]any
	inflight map[string]*preloadCall
}

// NewPreloader starts n background worker goroutines (default 2).
func NewPreloader(workers int) *Preloader {
	if workers < 1 {
		workers = 2
	}
	p := &Preloader{
		urgentCh: make(chan preloadReq, 64),
		bgCh:     make(chan preloadReq, 512),
		stopCh:   make(chan struct{}),
		cache:    map[string]any{},
		inflight: map[string]*preloadCall{},
	}
	for range workers {
		go p.worker()
	}
	return p
}

func (p *Preloader) worker() {
	for {
		// Always drain urgent requests before touching background work.
		select {
		case <-p.stopCh:
			return
		case req := <-p.urgentCh:
			p.exec(req)
			continue
		default:
		}
		select {
		case <-p.stopCh:
			return
		case req := <-p.urgentCh:
			p.exec(req)
		case req := <-p.bgCh:
			p.exec(req)
		}
	}
}

func (p *Preloader) exec(req preloadReq) {
	val, err := req.fn()
	p.mu.Lock()
	if err == nil {
		p.cache[req.key] = val
	}
	delete(p.inflight, req.key)
	req.call.val, req.call.err = val, err
	close(req.call.done)
	p.mu.Unlock()
}

// Enqueue schedules a low-priority background decode for key if not already cached or in flight.
func (p *Preloader) Enqueue(key string, fn func() (any, error)) {
	if p == nil {
		return
	}
	p.mu.Lock()
	if _, ok := p.cache[key]; ok {
		p.mu.Unlock()
		return
	}
	if _, ok := p.inflight[key]; ok {
		p.mu.Unlock()
		return
	}
	c := &preloadCall{done: make(chan struct{})}
	p.inflight[key] = c
	p.mu.Unlock()

	select {
	case p.bgCh <- preloadReq{key: key, fn: fn, call: c}:
	default:
		// Background queue full: drop quietly; Urgent will still decode on demand.
		p.mu.Lock()
		if p.inflight[key] == c {
			delete(p.inflight, key)
			close(c.done)
		}
		p.mu.Unlock()
	}
}

// Urgent returns the cached value for key, or pushes key to urgentCh so a worker decodes it
// ahead of all background tasks and blocks until ready.
func (p *Preloader) Urgent(key string, fn func() (any, error)) (any, error) {
	if p == nil {
		return fn()
	}
	p.mu.Lock()
	if v, ok := p.cache[key]; ok {
		p.mu.Unlock()
		return v, nil
	}
	if c, ok := p.inflight[key]; ok {
		p.mu.Unlock()
		<-c.done
		return c.val, c.err
	}
	c := &preloadCall{done: make(chan struct{})}
	p.inflight[key] = c
	p.mu.Unlock()

	select {
	case p.urgentCh <- preloadReq{key: key, fn: fn, call: c}:
		<-c.done
		return c.val, c.err
	default:
		// If urgentCh is somehow full, decode directly on caller without deadlock.
		p.exec(preloadReq{key: key, fn: fn, call: c})
		return c.val, c.err
	}
}

// Close stops background workers cleanly.
func (p *Preloader) Close() {
	if p == nil {
		return
	}
	p.stopOnce.Do(func() { close(p.stopCh) })
}
