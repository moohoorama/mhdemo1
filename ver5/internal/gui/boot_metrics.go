package gui

import (
	"context"
	"log"
	"sync"
	"time"

	"srpg/internal/cloudsave"
)

// BootTracker records the duration of each startup phase and reports the completed
// boot timeline asynchronously to the cloud telemetry endpoint on the first rendered frame.
type BootTracker struct {
	mu         sync.Mutex
	platform   string
	device     string
	coldUnpack bool
	onStep     func(label string)
	steps      []cloudsave.BootStep
	curName    string
	curStart   time.Time
	extraMs    int64
	startAt    time.Time
	reported   bool
}

// NewBootTracker creates a tracker for the given platform ("android", "desktop", ...).
func NewBootTracker(platform, device string, onStep func(label string)) *BootTracker {
	return &BootTracker{
		platform: platform,
		device:   device,
		onStep:   onStep,
		startAt:  time.Now(),
	}
}

// RecordPreStep records a phase that already finished before the tracker was created (e.g. Android unpackAssets).
func (b *BootTracker) RecordPreStep(name string, ms int64, coldUnpack bool) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if ms < 0 {
		ms = 0
	}
	b.coldUnpack = b.coldUnpack || coldUnpack
	b.extraMs += ms
	b.steps = append(b.steps, cloudsave.BootStep{Name: name, Ms: ms})
}

// Step closes any in-progress step, begins a new named step, and notifies the loading UI.
func (b *BootTracker) Step(name, label string) {
	if b == nil {
		return
	}
	now := time.Now()
	b.mu.Lock()
	if b.curName != "" {
		b.steps = append(b.steps, cloudsave.BootStep{Name: b.curName, Ms: now.Sub(b.curStart).Milliseconds()})
	}
	b.curName = name
	b.curStart = now
	cb := b.onStep
	b.mu.Unlock()
	if cb != nil && label != "" {
		cb(label)
	}
}

// FinishAndReport closes the final step and posts the report asynchronously once.
func (b *BootTracker) FinishAndReport(endpoint string) {
	if b == nil {
		return
	}
	now := time.Now()
	b.mu.Lock()
	if b.reported {
		b.mu.Unlock()
		return
	}
	b.reported = true
	if b.curName != "" {
		b.steps = append(b.steps, cloudsave.BootStep{Name: b.curName, Ms: now.Sub(b.curStart).Milliseconds()})
		b.curName = ""
	}
	total := b.extraMs + now.Sub(b.startAt).Milliseconds()
	report := cloudsave.BootReport{
		Platform:   b.platform,
		Device:     b.device,
		BuildRef:   BuildRef,
		BuildTime:  BuildTime,
		ColdUnpack: b.coldUnpack,
		TotalMs:    total,
		Steps:      append([]cloudsave.BootStep(nil), b.steps...),
	}
	b.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		if err := cloudsave.ReportBoot(ctx, endpoint, report); err != nil {
			log.Printf("boot telemetry: %v", err)
		}
	}()
}

// SetBootTracker attaches a startup tracker to g so the first rendered frame reports boot timing.
func (g *Game) SetBootTracker(b *BootTracker) {
	g.boot = b
	if b != nil {
		g.platformName = b.platform
		g.deviceName = b.device
	}
}

func (g *Game) reportFirstFrame() {
	if g.boot != nil {
		g.boot.FinishAndReport(cloudsave.DefaultEndpoint)
		g.boot = nil
	}
}
