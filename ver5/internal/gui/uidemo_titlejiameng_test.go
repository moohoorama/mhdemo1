package gui

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestTitleJiameng(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titlejiameng"})
	require.NoError(t, err)
	g := d.g
	require.True(t, g.field.night.on)
	require.Greater(t, len(g.scene.actors), 250)
	lights := 0
	for _, lamp := range g.field.night.props {
		if lamp.Glow {
			lights++
		}
	}
	require.Greater(t, lights, 20)
	guards := 0
	for name, v := range g.scene.actors {
		if strings.HasPrefix(name, "rampart#") {
			require.EqualValues(t, 120, g.field.groundLift(v.u, v.v)+v.lift, name)
			require.Equal(t, "NE", v.dir)
			guards++
		}
	}
	require.Positive(t, guards)
	story := jiamengStory(g.assets.Duels.Story("b33r-zhangfei-machao", "draw"))
	require.Len(t, story.Beats, 28)
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	hits, dodges, crit := 0, 0, 0
	binds, probes := 0, 0
	require.Len(t, jiamengStance, len(story.Beats))
	prints := jiamengDust(story)
	require.NotEmpty(t, prints)
	require.Equal(t, prints, jiamengDust(story))
	blows := 0
	lastContact, firstContact := -1, -1
	prev, _ := jiamengSample(story, jiamengFrames-1)
	for frame := range jiamengFrames {
		state, _ := jiamengSample(story, frame)
		require.Equal(t, "attack", state.Actors[state.Attacker].Animation)
		x1, y1 := jiamengPoint(state.Actors[0])
		x2, y2 := jiamengPoint(state.Actors[1])
		distance := math.Hypot(x1-x2, y1-y2)
		require.Greater(t, distance, 35.0, "frame %d", frame)
		require.Less(t, distance, 49.0, "frame %d", frame)
		require.Equal(t, "NE", state.Actors[0].Facing)
		require.Equal(t, "SW", state.Actors[1].Facing)
		if state.charge > 0 {
			require.Equal(t, 0, state.Attacker)
		}
		for i, a := range state.Actors[:2] {
			require.NotEqual(t, "idle", a.Animation, "frame %d", frame)
			require.Empty(t, a.Speech)
			x, y := jiamengPoint(a)
			u, v := jiamengPoint(prev.Actors[i])
			require.Less(t, math.Hypot(x-u, y-v), 5.0, "frame %d", frame)
		}
		if story.Beats[state.Index].Kind == "rush-critical-block" && state.Local < .45 && state.Actors[state.Attacker].MS >= 460 && prev.Actors[state.Attacker].MS < 460 {
			require.Equal(t, 1, state.Attacker)
			probes++
		}
		if state.Local >= .56 && prev.Local < .56 {
			if lastContact >= 0 {
				require.LessOrEqual(t, frame-lastContact, 33)
			} else {
				firstContact = frame
			}
			lastContact = frame
			if story.Beats[state.Index].Kind != "dodge" {
				require.Positive(t, state.Impact)
			}
		}
		if state.Impact > 0 && prev.Impact == 0 {
			hits++
			if state.Critical {
				crit++
			}

			if prev.charge > .7 {
				blows++
				require.Equal(t, 0, state.Attacker)
				require.Greater(t, state.Flash, .7)
				after, _ := jiamengSample(story, frame+10)
				require.Greater(t, after.Actors[1].Position-state.Actors[1].Position, 50.0)
				require.Greater(t, after.Actors[0].Position-state.Actors[0].Position, 20.0)
				require.Equal(t, "SW", after.Actors[1].Facing)
			} else if story.Beats[state.Index].Kind == "critical-block" {
				binds++
				require.Equal(t, "attack", state.Actors[1-state.Attacker].Animation)
				require.GreaterOrEqual(t, state.Actors[1-state.Attacker].MS, 460.0)
			} else {
				require.Equal(t, "block", state.Actors[1-state.Attacker].Animation)
			}
			d.frame = frame
			d.overlay(dst)
			require.Equal(t, 2*max(float64(worldW)/Width, float64(worldH)/Height), g.zoom)
			for i, name := range []string{"zhangfei", "machao"} {
				v := g.scene.actors[name]
				require.Equal(t, state.Actors[i].Facing, v.dir)
				require.Equal(t, state.Actors[i].Animation, v.anim)
				require.InDelta(t, state.Actors[i].MS, v.animT*1000, .001)
			}
			t.Logf("frame %d %s", frame, story.Beats[state.Index].Kind)
		}
		if story.Beats[state.Index].Kind == "dodge" {
			require.Zero(t, state.Impact)
			require.Equal(t, "walk", state.Actors[1-state.Attacker].Animation)
			if state.Index != prev.Index {
				dodges++
			}
		}
		prev = state
	}
	require.LessOrEqual(t, firstContact+jiamengFrames-lastContact, 33)
	require.Equal(t, 1, binds)
	require.Equal(t, 2, blows)
	require.Equal(t, 2, probes)

	require.Equal(t, 25, hits)
	require.Equal(t, 3, dodges)
	require.Equal(t, 5, crit)
}
