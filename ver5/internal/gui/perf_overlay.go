package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	buildStampHoldSeconds = 0.8
	perfSampleInterval    = 500 * time.Millisecond
)

// perfMonitor holds the long-press state on the title build stamp and the runtime
// FPS / CPU / memory stats drawn in the upper-left corner once unlocked.
type perfMonitor struct {
	enabled bool
	holdT   float64
	fired   bool

	lastSample time.Time
	lastCPU    float64
	hasCPU     bool

	fps        float64
	tps        float64
	cpuPct     float64
	cpuValid   bool
	allocMB    float64
	sysMB      float64
	numGC      uint32
	goroutines int
}

func (p *perfMonitor) sampleNow(now time.Time) {
	p.fps = ebiten.ActualFPS()
	p.tps = ebiten.ActualTPS()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	p.allocMB = float64(ms.Alloc) / (1024 * 1024)
	p.sysMB = float64(ms.Sys) / (1024 * 1024)
	p.numGC = ms.NumGC
	p.goroutines = runtime.NumGoroutine()

	if cpu, ok := processCPUSeconds(); ok {
		if p.hasCPU && !p.lastSample.IsZero() {
			if dt := now.Sub(p.lastSample).Seconds(); dt > 0.05 {
				pct := (cpu - p.lastCPU) / dt * 100
				if pct < 0 {
					pct = 0
				}
				p.cpuPct = pct
				p.cpuValid = true
			}
		}
		p.lastCPU = cpu
		p.hasCPU = true
	}
	p.lastSample = now
}

func (g *Game) updatePerfMetrics() {
	if !g.perf.enabled {
		return
	}
	now := time.Now()
	if g.perf.lastSample.IsZero() || now.Sub(g.perf.lastSample) >= perfSampleInterval {
		g.perf.sampleNow(now)
	}
}

// buildStampRect returns the generous touch/click hit area around the bottom-right build stamp.
func (g *Game) buildStampRect() image.Rectangle {
	stamp := buildStamp()
	if stamp == "" {
		return image.Rectangle{}
	}
	const size = 14.0
	tw := int(math.Ceil(g.width(stamp, size)))
	th := int(math.Ceil(size * 1.45))
	right := uiW - 20
	bottom := uiH - 12
	if !safe.Empty() {
		right = min(right, safe.Max.X-16)
		bottom = min(bottom, safe.Max.Y-10)
	}
	// Expand to a comfortable touch target at the bottom-right corner.
	padX, padY := 16, 14
	hitW := max(tw+padX*2, 180)
	hitH := max(th+padY*2, 48)
	return image.Rect(right+padX-hitW, bottom+padY-hitH, min(uiW, right+padX), min(uiH, bottom+padY))
}

func (g *Game) updateBuildStampLongPress(dt float64) {
	if !g.onTitle() || g.overlay() != "" || g.titlePreviewOnly {
		g.perf.holdT = 0
		g.perf.fired = false
		return
	}
	hit := g.buildStampRect()
	if hit.Empty() {
		return
	}
	x, y := cursorPos()
	inside := image.Pt(x, y).In(hit)
	if mousePressed(ebiten.MouseButtonLeft) && inside {
		if !g.perf.fired {
			g.perf.holdT += dt
			if g.perf.holdT >= buildStampHoldSeconds {
				g.perf.fired = true
				g.perf.enabled = !g.perf.enabled
				g.sfx("ui-select")
				if g.perf.enabled {
					g.perf.lastSample = time.Time{}
					g.perf.hasCPU = false
					g.perf.cpuValid = false
					g.perf.sampleNow(time.Now())
					g.toast("모든 타이틀 배경 해금 · 성능 표시 켜짐", gold)
				} else {
					g.toast("성능 표시 꺼짐 (진행도 해금 복귀)", muted)
				}
			}
		}
		return
	}
	g.perf.holdT = 0
	g.perf.fired = false
}

func perfOverlayHeight() int { return 42 }

// drawPerfOverlay draws the compact top-left runtime performance readout (FPS, CPU%, memory, goroutines, GC).
func (g *Game) drawPerfOverlay(dst *ebiten.Image) {
	if !g.perf.enabled {
		return
	}
	const sz = 12.0
	fpsText := fmt.Sprintf("FPS %4.1f", g.perf.fps)
	cpuText := "CPU --.-%"
	if g.perf.cpuValid {
		cpuText = fmt.Sprintf("CPU %4.1f%%", g.perf.cpuPct)
	}
	line1 := fpsText + "  " + cpuText
	line2 := fmt.Sprintf("MEM %.1f/%.1fMB  G:%d  GC:%d", g.perf.allocMB, g.perf.sysMB, g.perf.goroutines, g.perf.numGC)

	w1 := g.width(line1, sz)
	w2 := g.width(line2, sz)
	padX, padY := 9, 5
	boxW := int(math.Ceil(max(w1, w2))) + padX*2
	boxH := perfOverlayHeight()
	x, y := 10, 8
	if !safe.Empty() {
		x = max(x, safe.Min.X+10)
		y = max(y, safe.Min.Y+8)
	}

	rect(dst, float32(x), float32(y), float32(boxW), float32(boxH), color.NRGBA{R: 12, G: 10, B: 8, A: 205})
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(boxW)-1, float32(boxH)-1, 1, color.NRGBA{R: 196, G: 158, B: 92, A: 145})

	fpsCol := color.NRGBA{R: 128, G: 224, B: 146, A: 255}
	if g.perf.fps > 0 && g.perf.fps < 30 {
		fpsCol = color.NRGBA{R: 238, G: 108, B: 96, A: 255}
	} else if g.perf.fps > 0 && g.perf.fps < 50 {
		fpsCol = gold
	}
	g.label(dst, fpsText, float64(x+padX), float64(y+padY), sz, fpsCol)
	g.label(dst, cpuText, float64(x+padX)+g.width(fpsText+"  ", sz), float64(y+padY), sz, color.NRGBA{R: 224, G: 214, B: 196, A: 255})
	g.label(dst, line2, float64(x+padX), float64(y+padY+17), sz, color.NRGBA{R: 186, G: 178, B: 164, A: 255})
}
