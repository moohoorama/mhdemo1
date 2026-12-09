package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/sprite"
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

func TestFogVisionBlocksHiddenEnemyInteraction(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.battle(d.g.S.Data.Stages[0].ID); err != nil {
		t.Fatal(err)
	}
	g := d.g
	snap := g.S.Engine.Snapshot()
	snap.Weather = "fog"
	e, err := core.Restore(g.S.Engine.Data(), snap)
	if err != nil {
		t.Fatal(err)
	}
	g.S.Engine = e
	o := e.Observe()
	g.ensureField(o)
	g.sync(o)
	g.updateFogVision(o)

	// Find an enemy outside ally reach vision
	var hiddenEnemy *struct{ id string; x, y int }
	for _, u := range o.UnitViews {
		if u.Faction != "ally" && u.HP > 0 && g.fogHiddenUnit(o, u) {
			hiddenEnemy = &struct{ id string; x, y int }{u.ID, u.X, u.Y}
			break
		}
	}
	if hiddenEnemy == nil {
		t.Skip("no enemy outside ally reach in stage 0")
	}

	g.hover = hoverCell{x: hiddenEnemy.x, y: hiddenEnemy.y, ok: true}
	assert.Nil(t, g.hoveredUnit(o), "hidden enemy must not show in hoveredUnit / brief")

	g.mapClick(hiddenEnemy.x, hiddenEnemy.y)
	assert.Empty(t, g.selected, "hidden enemy must not be selectable by mapClick")

	for _, p := range g.threatUnion(o) {
		assert.False(t, g.fogHiddenCell(o, p.X, p.Y), "threatUnion must exclude fog-hidden enemies")
	}
}

func TestFogShroudAndEnemyFadeTransitions(t *testing.T) {
	u := &unitVis{fogHidden: true, art: &sprite.Art{}}
	u.update(1.0 / 60)
	assert.Equal(t, 1.0, u.fogFade, "initial hidden unit snaps to faded out")
	assert.False(t, u.visible())

	// Enemy steps into visible range: fades in smoothly over 0.30s
	u.fogHidden = false
	u.update(0.15)
	assert.InDelta(t, 0.5, u.fogFade, 1e-6)
	assert.True(t, u.visible())
	u.update(0.15)
	assert.InDelta(t, 0.0, u.fogFade, 1e-6)

	// Field fog mask transition retains prev cells for 0.45s
	var f Field
	c1 := []content.Point{{X: 1, Y: 1}, {X: 2, Y: 1}}
	c2 := []content.Point{{X: 2, Y: 1}, {X: 3, Y: 1}}
	f.SetFogVisionCells(c1, 10.0)
	assert.Nil(t, f.weather.fogPrevCells)
	f.SetFogVisionCells(c2, 12.0)
	assert.Equal(t, c1, f.weather.fogPrevCells)
	assert.Equal(t, c2, f.weather.fogCells)
	assert.InDelta(t, 0.45, f.weather.fogTransDur, 1e-9)
}
