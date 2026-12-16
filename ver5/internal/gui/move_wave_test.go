package gui

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMoveWaveColorCycleAndOutwardRipple(t *testing.T) {
	base := color.RGBA{60, 140, 235, 115}

	// 1-second (60-frame at 60fps) exact period.
	for _, cost := range []int{0, 1, 2, 4} {
		c0 := moveWaveColor(base, cost, 0.35)
		c1 := moveWaveColor(base, cost, 1.35)
		assert.Equal(t, c0, c1, "cost %d should repeat every 1 second", cost)
	}

	// Outward ripple: cost 0 peaks at t = 0.25s (quarter cycle = 15 frames),
	// cost 1 peaks 8 frames (8/60 s) later, cost 2 peaks 16 frames (16/60 s) later.
	peak0 := moveWaveColor(base, 0, 15.0/60.0)
	trough0 := moveWaveColor(base, 0, 45.0/60.0)
	assert.Greater(t, peak0.A, base.A, "peak should be brighter/more opaque than base")
	assert.Less(t, trough0.A, base.A, "trough should be slightly darker/less opaque than base")
	assert.GreaterOrEqual(t, trough0.A, uint8(100), "trough should stay clearly distinct from impassable tiles")
	assert.Greater(t, peak0.G, base.G)
	assert.Less(t, trough0.G, base.G)

	assert.Equal(t, peak0, moveWaveColor(base, 1, (15.0+8.0)/60.0), "cost 1 should reach the same peak 8 frames after cost 0")
	assert.Equal(t, peak0, moveWaveColor(base, 2, (15.0+16.0)/60.0), "cost 2 should reach the same peak 16 frames after cost 0")
}
