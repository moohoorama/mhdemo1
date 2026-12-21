package gui

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestTitleXiangyang(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titlexiangyang"})
	require.NoError(t, err)
	g := d.g
	require.False(t, g.field.night.on)
	require.NotNil(t, g.field.Map.SceneMap)
	require.Greater(t, len(g.scene.actors), 200)
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	clock := g.clockMS
	type pose struct {
		u, v, seconds float64
		anim          string
	}
	sample := func(tick int) map[string]pose {
		d.frame = tick
		d.overlay(dst)
		require.Equal(t, clock, g.clockMS)
		require.NotEmpty(t, g.scene.arrows)
		result := make(map[string]pose)
		for name, a := range g.scene.actors {
			result[name] = pose{a.u, a.v, a.animT, a.anim}
		}
		return result
	}
	start := sample(0)
	data, err := readAssetFile(filepath.Join(g.assets.dir, "title", "xiangyang", "shot.json"))
	require.NoError(t, err)
	var shot xiangyangShot
	require.NoError(t, json.Unmarshal(data, &shot))
	t.Run("individual bow clocks", func(t *testing.T) {
		releases := [xiangyangFrames]int{}
		periods := map[int]bool{}
		count := 0
		for i, p := range shot.Troops {
			if p.Role != "bow" && p.Role != "wall" && p.Role != "siege" {
				continue
			}
			count++
			art := g.scene.actors[p.Name].art
			first, last := -1, -1
			for frame := range xiangyangFrames {
				tick, age := xiangyangBowClock(frame, i, art)
				next, again := xiangyangBowClock(frame+xiangyangFrames, i, art)
				if tick != next || age != again {
					t.Fatalf("%s clock at %d", p.Name, frame)
				}
				if age != 0 {
					continue
				}
				releases[frame]++
				if first < 0 {
					first = frame
				}
				last = frame
			}
			require.Greater(t, last, first)
			period := xiangyangFrames - last + first
			require.Zero(t, xiangyangFrames%period)
			periods[period] = true
		}
		peak := 0
		for _, n := range releases {
			peak = max(peak, n)
		}
		require.Len(t, periods, 3)
		require.Less(t, peak, count/5)
		t.Logf("%d archers, peak %d releases per frame", count, peak)
	})
	t.Run("open lane between fronts", func(t *testing.T) {
		for _, p := range shot.Troops {
			if shot.Scene.Cast[p.Name].Faction != "shu" || p.Role == "climb" {
				continue
			}
			line := p.Y + p.X/2
			require.True(t, line <= 492 || line >= 625, "%s blocks the lane", p.Name)
		}
	})
	t.Run("shield impacts and lodged arrows", func(t *testing.T) {
		poses := sample(62)
		// Individual bowmen may leave quiet gaps between shield impacts.
		for frame := 63; frame < 303; frame += 10 {
			found := false
			for _, a := range g.scene.stuck {
				if a.at != "" {
					found = true
					break
				}
			}
			if found {
				break
			}
			poses = sample(frame)
		}
		blocked, lodged := 0, 0
		for _, a := range g.scene.stuck {
			if a.at == "" {
				lodged++
				continue
			}
			require.Equal(t, "block", poses[a.at].anim)
			blocked++
		}
		require.Positive(t, blocked)
		require.Positive(t, lodged)
		require.NotEmpty(t, g.assets.Anims["flame_t"].Frames)
		ranks := map[string]int{}
		for _, p := range shot.Troops {
			if p.Role == "shield" {
				ranks[shot.Scene.Cast[p.Name].Face]++
			}
		}
		require.Positive(t, ranks["NW"])
		require.Positive(t, ranks["SE"])
	})
	t.Run("fixed west ladders", func(t *testing.T) {
		require.Len(t, shot.Ladders, 3)
		for _, ladder := range shot.Ladders {
			var climber, defender string
			for _, p := range shot.Troops {
				if p.Delay != ladder[2] {
					continue
				}
				switch p.Role {
				case "climb":
					climber = p.Name
					require.Equal(t, ladder[0]-34, p.X)
					require.Equal(t, ladder[1]+125, p.Y)
				case "repel":
					defender = p.Name
					a := g.scene.actors[p.Name]
					require.EqualValues(t, 120, g.field.groundLift(a.u, a.v))
				}
			}
			require.NotEmpty(t, climber)
			require.NotEmpty(t, defender)
			attack := sample(240 - ladder[2] + 156)
			require.Equal(t, "attack", attack[climber].anim)
			require.Equal(t, "block", attack[defender].anim)
			counter := sample(240 - ladder[2] + 192)
			require.Equal(t, "hit", counter[climber].anim)
			require.Equal(t, "attack", counter[defender].anim)
		}
		for step := range 13 {
			x, y, _ := xiangyangClimb(step * 11)
			a, b, _ := xiangyangClimb(step*11 + 4)
			require.Equal(t, x, a)
			require.Equal(t, y, b)
			_, next, _ := xiangyangClimb(step*11 + 9)
			require.Greater(t, next, y)
		}
	})
	t.Run("paired decks", func(t *testing.T) {
		require.Equal(t, 2, shot.Pairs)
		for i := range shot.Pairs {
			for frame := range xiangyangFrames {
				x, y := shot.shipPoint(frame, i, 0)
				u, v := shot.shipPoint(frame, i, 1)
				require.Equal(t, 40, u-x)
				require.Equal(t, 20, y-v)
			}
		}
	})
	t.Run("breach and reserves", func(t *testing.T) {
		reserves, assault, defenders := 0, 0, 0
		samples := []map[string]pose{sample(32), sample(78), sample(141), sample(240)}
		for _, p := range shot.Troops {
			switch p.Role {
			case "reserve", "support":
				reserves++
				for _, poses := range samples {
					a := poses[p.Name]
					require.Equal(t, start[p.Name].u, a.u)
					require.Equal(t, start[p.Name].v, a.v)
					require.Equal(t, "idle", a.anim)
				}
			case "hold":
				defenders++
				require.Equal(t, "NW", shot.Scene.Cast[p.Name].Face)
			case "breach":
				assault++
				require.Equal(t, "SE", shot.Scene.Cast[p.Name].Face)
				matches := 0
				for _, q := range shot.Troops {
					if q.Role == "hold" && q.Delay == p.Delay && q.X-p.X == 20 && q.Y-p.Y == 10 {
						matches++
					}
				}
				require.Equal(t, 1, matches)
				base := 240 - p.Delay
				strike := sample(base + 20)[p.Name]
				counter := sample(base + 100)[p.Name]
				require.Greater(t, counter.u, strike.u)
				require.Equal(t, "attack", strike.anim)
				require.Equal(t, "block", counter.anim)
			}
		}
		require.Positive(t, reserves)
		require.Equal(t, 2, assault)
		require.Equal(t, 2, defenders)
		for frame := range xiangyangFrames {
			tick := frame % 240
			x := xiangyangPush(tick)
			require.GreaterOrEqual(t, x, 0)
			require.LessOrEqual(t, x, 4)
			require.InDelta(t, x, xiangyangPush((tick+1)%240), 1)
		}
	})
	require.Equal(t, start, sample(xiangyangFrames))
}
