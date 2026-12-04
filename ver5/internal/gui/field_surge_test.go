package gui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuigongDemo(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "suigong", Stage: "B25", Frames: 10})
	require.NoError(t, err)
	f := d.g.field
	require.NotNil(t, f.Surge)

	t.Run("the army fills the ford shot's left and bottom, the cliffs flank the gorge", func(t *testing.T) {
		assert.Greater(t, len(suigongArmy()), 60)
		assert.EqualValues(t, 'h', suigongGround(suigongRiver-1, suigongDam))
		assert.EqualValues(t, 'h', suigongGround(suigongRiver+suigongWidth, suigongDam))
		assert.EqualValues(t, 'w', suigongGround(suigongRiver+suigongWidth-1, suigongDam), "the river is six cells wide")
		assert.EqualValues(t, 'g', suigongGround(suigongRiver-1, suigongFord), "the cliffs end below the dam")
	})
	t.Run("the dam holds until it bursts", func(t *testing.T) {
		f.SurgeT = 0
		assert.Zero(t, f.surgeDepth(suigongRiver+1, suigongFord+1), "the ford is only wet before the flood")
		assert.NotEmpty(t, f.surgeItems(), "the gorge's rock and the water behind the dam")
	})
	t.Run("관우 and 미축 stand on the cliff over the dam, looking down the river", func(t *testing.T) {
		_, group := d.g.suigongDemoGroup()
		var stands []string
		for _, st := range group {
			if st.Kind == "face" {
				stands = append(stands, st.Unit)
			}
		}
		require.Len(t, stands, 2)
		for i, id := range stands {
			p := suigongStands[i]
			u := d.g.vis[id]
			require.NotNil(t, u, id)
			assert.Equal(t, [2]float64{float64(p.X), float64(p.Y)}, [2]float64{u.u, u.v}, id)
			assert.Equal(t, float64(d.g.field.A.CliffRise), u.lift, id)
			assert.Equal(t, "SW", u.dir, id)
		}
	})
	t.Run("the flood stands over the ford at the end", func(t *testing.T) {
		f.SurgeT = f.Surge.Length()
		assert.Greater(t, f.surgeDepth(suigongRiver+1, suigongFord+1), 5.0)
		assert.Zero(t, f.surgeDepth(suigongRiver+suigongWidth+4, suigongFord+1), "the bank far from the river stays dry")
	})
}

func TestSuigongMarch(t *testing.T) {
	for _, r := range suigongArmy() {
		assert.True(t, r.u < suigongW && r.v >= suigongFord && r.v < suigongH, "cut cell (%d,%d) is on the ford's rows", r.u, r.v)
	}
	d, err := NewDemo("../..", DemoOptions{Name: "suigong", Stage: "B25", Frames: 10})
	require.NoError(t, err)
	show := d.g.show
	require.NotNil(t, show)
	t.Run("the host sets out off the first shot's screen, to the lower right", func(t *testing.T) {
		cx, cy := d.g.field.Center(suigongOpenCamU, suigongOpenCamV)
		hw, hh := float64(worldW)/2/suigongZoom, float64(worldH)/2/suigongZoom
		for id, m := range show.marches {
			x, y := d.g.field.Center(m.open, d.g.vis[id].v)
			assert.True(t, x-cx > hw || y-cy > hh+48, "%s sets out from (%v,%v), on the screen", id, m.open, d.g.vis[id].v)
		}
	})
	var soldier *unitVis
	for _, u := range d.g.vis {
		if strings.HasPrefix(u.id, "surge#") && !u.mounted && (soldier == nil || u.id < soldier.id) { // a footman of the army the show made
			soldier = u
		}
	}
	require.NotNil(t, soldier)
	from, fed := soldier.u, d.g.sfxCalls
	const secs = 3
	for f := 0; f < 60*secs; f++ {
		walks := map[string]*walkState{}
		for id, u := range d.g.vis {
			walks[id] = u.walk
		}
		before := d.g.sfxCalls
		d.g.advance(1.0 / 60)
		began := 0
		for id, u := range d.g.vis {
			x, y := d.g.field.Center(u.u, u.v)
			heard := distanceGain((x-d.g.camX)*d.g.zoom/(float64(worldW)/2), (y-d.g.camY)*d.g.zoom/(float64(worldH)/2)) > 0
			if u.walk != nil && u.walk != walks[id] && heard {
				began++
			}
		}
		require.Equal(t, began, d.g.sfxCalls-before, "frame %d: every cell a soldier begins within earshot sounds one footstep or hoof beat, and only those do", f)
		assert.Equal(t, "walk", soldier.anim)
		assert.Equal(t, "NW", soldier.dir)
	}
	moved := from - soldier.u
	assert.InDelta(t, secs*marchSpeed, moved, 1, "it walks a cell in stepTime, not at some other pace")
	assert.Greater(t, d.g.sfxCalls-fed, 300, "a crowd of footsteps, the host walking in")
	assert.Greater(t, soldier.animT, 0.0)
}

func TestSuigongPlace(t *testing.T) {
	s := &suigongShow{damPlace: "백하 · 상류", tCut: 12}
	for _, c := range []struct {
		at   float64
		want string
	}{{0, ""}, {tFadeOut, ""}, {tBlack, "백하 · 상류"}, {11.9, "백하 · 상류"}, {12, ""}, {15, ""}} {
		s.clock = c.at
		assert.Equal(t, c.want, s.place(), "at %.2f s the corner names the dam only while the shots are up there", c.at)
	}
}
