package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWeatherTimeUsesUnscaledClock(t *testing.T) {
	var f Field
	assert.InDelta(t, 2.5, f.weatherTime(2500), 1e-9, "falls back to clockMS when weather clock is unset")

	f.SetWeatherClock(1.25)
	assert.InDelta(t, 1.25, f.weatherTime(10000), 1e-9, "uses explicit unscaled weather clock once set")
}

func TestWeatherClockIndependentOfGameSpeed(t *testing.T) {
	for _, speed := range []int{1, 2, 4, 8} {
		g := deploymentController(t)
		g.speed = speed
		for range 60 {
			g.advance(1.0 / 60)
		}
		var f Field
		f.SetWeatherClock(g.uiSeconds)
		assert.InDelta(t, float64(speed)*1000, g.clockMS, 1e-6, "speed %dx scales battle clockMS", speed)
		assert.InDelta(t, 1.0, f.weatherTime(g.clockMS), 1e-6, "speed %dx keeps weather time at 1x", speed)
	}
}

func TestWindTimeScaleHalved(t *testing.T) {
	assert.Equal(t, 0.5, windTimeScale)
}

func TestWeatherFadeRampAndSnap(t *testing.T) {
	var f Field
	assert.InDelta(t, 1.0, f.weatherIntensity(0), 1e-9, "default unset weather intensity is 1")

	f.SetWeatherFade("rain:1", 2.0, 10.0)
	assert.Equal(t, "rain", f.weather.kind)
	assert.Equal(t, 1, f.weather.effectiveStyle())
	assert.InDelta(t, 0.0, f.weatherIntensity(10.0), 1e-9, "starts at 0")
	assert.InDelta(t, 0.5, f.weatherIntensity(11.0), 1e-9, "midpoint smoothstep is 0.5")
	assert.InDelta(t, 1.0, f.weatherIntensity(12.0), 1e-9, "reaches 1 at end of fade")

	// Stepping up to rain:2 ramps smoothly from partial intensity to 1
	f.SetWeatherFade("rain:2", 2.0, 12.0)
	assert.Equal(t, 2, f.weather.effectiveStyle())
	assert.Less(t, f.weatherIntensity(12.0), 0.5)
	assert.InDelta(t, 1.0, f.weatherIntensity(14.0), 1e-9)

	// Fade out to clear and snap
	f.SetWeatherFade("none", 3.0, 15.0)
	assert.Equal(t, "rain", f.weather.kind, "keeps kind while fading out")
	assert.InDelta(t, 0.5, f.weatherIntensity(16.5), 1e-9)
	f.SnapWeatherFade()
	assert.Equal(t, "", f.weather.kind, "snap clears kind after fade-out")
	assert.InDelta(t, 0.0, f.weatherIntensity(16.5), 1e-9)
}
