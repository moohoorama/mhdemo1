package gui

import (
	"encoding/json"
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/sprite"
)

func TestTitleYiling(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titleyiling"})
	require.NoError(t, err)
	g := d.g
	require.NotNil(t, g.field.Map.SceneMap)
	require.Equal(t, "wind", g.field.weather.kind)
	require.Equal(t, "E", g.field.weather.windDir)
	require.Equal(t, "flame", g.field.looks[image.Pt(17, 15)])
	require.Equal(t, "ember", g.field.looks[image.Pt(17, 16)])
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	clock := g.clockMS
	type pose struct {
		u, v, age                  float64
		dir, anim, sprite, faction string
	}
	sample := func(tick int) []pose {
		d.frame = tick
		d.overlay(dst)
		require.Equal(t, clock, g.clockMS)
		var result []pose
		for name, a := range g.scene.actors {
			if a.gone {
				continue
			}
			require.Zero(t, a.arriving)
			c := g.scene.def.Cast[name]
			if a.still {
				require.Equal(t, c.At, []float64{a.u, a.v})
			}
			result = append(result, pose{a.u, a.v, a.animT, a.dir, a.anim, a.art.ID, c.Faction})
		}
		return result
	}
	start := sample(0)
	require.NotEmpty(t, start)
	for _, tick := range []int{92, 180, 556, 1200, yilingFrames - 1} {
		require.NotElementsMatch(t, start, sample(tick))
	}
	require.ElementsMatch(t, start, sample(yilingFrames))
}

func TestTitleYilingRoutes(t *testing.T) {
	data, err := readAssetFile("../../assets/graphics/title/yiling/shot.json")
	require.NoError(t, err)
	var s struct {
		yilingShot
		Zones [][4]float64
		Walls [][2]yilingPoint
	}
	require.NoError(t, json.Unmarshal(data, &s))
	require.Len(t, s.Zones, 7)
	type soldier struct {
		xy   yilingPoint
		red  bool
		slot int
	}
	var initial, final []soldier
	last := make([]yilingPoint, len(s.Troops))
	// Immediately before each split the two groups must each have three
	// soldiers per side, already fighting on opposite sides of the road.
	splits := 0
	for _, p := range s.Troops {
		for _, leg := range p.Legs {
			if leg.Dest != 2 || leg.Slot != 0 {
				continue
			}
			tick := int((leg.Start - .25) * 60)
			var teams [2][2]int
			for i := range s.Troops {
				q := &s.Troops[i]
				x, y, zone, slot, _ := s.guidePose(q, tick)
				if zone != 1 {
					continue
				}
				group := slot / 6
				// Signed offset from the 2:1 road through zone 1.
				across := y - s.Zones[0][1] - (x-s.Zones[0][0])/2
				if group == 0 {
					require.Greater(t, across, 0.)
				} else {
					require.Less(t, across, 0.)
				}
				side := 0
				if q.Red {
					side = 1
				}
				teams[group][side]++
			}
			require.Equal(t, [2][2]int{{3, 3}, {3, 3}}, teams)
			splits++
		}
	}
	require.Equal(t, 10, splits)
	var overlap, split, previous int
	occupied := [8]int{}
	side := func(a, b, c yilingPoint) float64 {
		return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	}
	for tick := 0; tick <= yilingFrames; tick++ {
		var filled, origins [8]bool
		var branches [4]int
		for i := range s.Troops {
			p := &s.Troops[i]
			x, y, z, slot, face := s.guidePose(p, tick)
			pt := yilingPoint{x, y}
			prev := last[i]
			last[i] = pt
			if z < 0 {
				if x >= -22 && x <= 1302 && y >= -5 && y <= 890 {
					t.Fatalf("actor hidden inside view at %d: %v", tick, pt)
				}
				continue
			}
			if tick == 0 {
				initial = append(initial, soldier{pt, p.Red, slot})
			}
			if tick == yilingFrames {
				final = append(final, soldier{pt, p.Red, slot})
			}
			src, dest := z, z
			if z == 0 {
				if face == "" || math.Hypot(prev[0]-x, prev[1]-y) > 4 {
					t.Fatalf("invalid movement at %d: %v -> %v", tick, prev, pt)
				}
				for _, wall := range s.Walls {
					a, b := wall[0], wall[1]
					if side(a, b, prev)*side(a, b, pt) < 0 && side(prev, pt, a)*side(prev, pt, b) < 0 {
						t.Fatalf("crossed fence at %d: %v", tick, pt)
					}
				}
				src = p.Home
				for _, l := range p.Legs {
					if l.End > float64(tick)/60 {
						dest = l.Dest
						break
					}
					src = l.Dest
				}
				if src > 0 && x >= 0 && x <= 1280 && y >= 0 && y <= 850 {
					origins[src] = true
				}
				if src == 1 {
					branches[dest]++
				}
			}
			for j, r := range s.Zones {
				dx, dy := (x-r[0])/r[2], (y-r[1])/r[3]
				if dx*dx+dy*dy <= 1 {
					if j+1 != src && j+1 != dest {
						t.Fatalf("crossed unrelated zone %d at %d", j+1, tick)
					}
					filled[j+1] = true
				}
			}
		}
		count, active := 0, 0
		for j := range filled {
			if filled[j] {
				count++
			}
			if origins[j] {
				active++
			}
		}
		if count < 4 || count > 5 {
			t.Fatalf("occupied %d at frame %d", count, tick)
		}
		if tick == yilingFrames {
			break
		}
		occupied[count]++
		if active >= 2 {
			overlap++
		}
		if branches[2] > 0 && branches[3] > 0 {
			if previous == 0 {
				split++
			}
			previous = 1
		} else {
			previous = 0
		}
	}
	require.ElementsMatch(t, initial, final)
	require.Equal(t, 10, split)
	require.Greater(t, overlap, yilingFrames/2)
	t.Logf("four=%d five=%d simultaneous=%d split=%d", occupied[4], occupied[5], overlap, split)
}

func TestTitleYilingMelee(t *testing.T) {
	data, err := readAssetFile("../../assets/graphics/title/yiling/shot.json")
	require.NoError(t, err)
	var s struct {
		yilingShot
		Zones [][4]float64
		Walls [][2]yilingPoint
	}
	require.NoError(t, json.Unmarshal(data, &s))
	s.companies()
	require.NoError(t, s.loadTracks("../../assets/graphics/title/yiling"))
	s.fight()
	require.NoError(t, s.loadContacts("../../assets/graphics/title/yiling"))
	var entry, exit, dead, back, kills int
	motions := map[string]int{}
	var art sprite.Art
	for i := range s.Troops {
		p := &s.Troops[i]
		p.art = &art
		if !p.Red && p.Home == -1 {
			entry++
		}
		if !p.Red && p.death == 0 {
			exit++
		}
		if p.death > 0 {
			dead++
			last := p.moves[len(p.moves)-1]
			require.Equal(t, p.death, last.tick)
			require.Equal(t, "hit", last.anim)
			if last.rear {
				kills++
			}
		}
		for _, m := range p.moves {
			motions[m.anim]++
			if m.anim == "attack" {
				x, y, zone, _, _ := s.pose(p, m.tick)
				require.Positive(t, zone)
				for f := m.tick - m.duration/2; f <= m.tick+m.duration/2; f++ {
					var a unitVis
					s.animate(&a, p, f%yilingFrames)
					if a.anim != "attack" || a.lift != 0 || math.Abs(640+(a.u-a.v)*32-x) > 1e-6 || math.Abs(425+(a.u+a.v-48)*16-y) > 1e-6 {
						t.Fatalf("%s moved during swing at %d", p.Name, f)
					}
				}
			}
			if m.rear {
				back++
				require.Equal(t, "hit", m.anim)
			}
		}
	}
	require.Zero(t, motions["shoot"])
	checkYilingEngagements(t, s.Troops)
	checkYilingPursuit(t, s.Troops)
	t.Logf("Shu in=%d out=%d total fallen=%d rear hits=%d rear kills=%d moves=%v", entry, exit, dead, back, kills, motions)
	require.Greater(t, entry, exit)
	require.Greater(t, kills, 0)
	for _, anim := range []string{"hit", "block", "walk", "attack"} {
		require.Positive(t, motions[anim])
	}
	counts := map[int]int{}
	blockers := [][2]float64{{115, 234}, {164, 538}, {296, 473}, {348, 501}, {426, 100}, {911, 537}, {1012, 733}, {46, 597}}
	closest := make([]float64, len(blockers))
	for i := range closest {
		closest[i] = math.Inf(1)
	}
	walls := map[int]int{}
	var feet []yilingPoint
	gap := math.Inf(1)
	for tickFrame := 0; tickFrame < yilingFrames; tickFrame++ {
		var occupied [7]bool
		feet = feet[:0]
		for i := range s.Troops {
			p := &s.Troops[i]
			tick := p.local(tickFrame)
			if p.death > 0 && tick >= p.death {
				continue
			}
			var a unitVis
			s.animate(&a, p, tickFrame)
			if a.flash != 0 {
				t.Fatalf("unexpected hit flash at %d", tickFrame)
			}
			if a.gone {
				continue
			}
			x, y := 640+(a.u-a.v)*32, 425+(a.u+a.v-48)*16
			for _, other := range feet {
				gap = min(gap, math.Hypot(x-other[0], 1.5*(y-other[1])))
			}
			feet = append(feet, yilingPoint{x, y})
			for j, b := range blockers {
				closest[j] = min(closest[j], math.Hypot(x-b[0], 1.5*(y-b[1])))
			}
			for j, r := range s.Zones {
				dx, dy := (x-r[0])/r[2], (y-r[1])/r[3]
				if dx*dx+dy*dy <= 1 {
					occupied[j] = true
				}
			}
			for _, w := range s.Walls {
				a, b := w[0], w[1]
				if x >= min(a[0], b[0]) && x <= max(a[0], b[0]) && math.Abs(y-a[1]-(x-a[0])*(b[1]-a[1])/(b[0]-a[0])) < 1 {
					walls[i]++
				}
			}
		}
		n := 0
		for _, v := range occupied {
			if v {
				n++
			}
		}
		if n < 4 || n > 5 {
			t.Log(tickFrame, occupied)
		}
		counts[n]++
	}
	t.Log(counts, walls, closest, gap)
	require.GreaterOrEqual(t, gap, 16.)
	for _, gap := range closest {
		require.Greater(t, gap, 14.)
	}
	require.Empty(t, walls)
	require.Equal(t, yilingFrames, counts[4]+counts[5])
}

func TestTitleYilingStride(t *testing.T) {
	s := yilingShot{Paths: [][]yilingPoint{{{100, 200}, {220, 260}}}}
	p := yilingTroop{Home: -1, stride: 20, art: &sprite.Art{}, Legs: []yilingLeg{{End: 2, Dest: 1}}}
	for i := 0; i <= 20; i++ {
		p.Legs[0].track = append(p.Legs[0].track, yilingPoint{100 + 6*float64(i), 200 + 3*float64(i)})
	}
	var a unitVis
	peaks := 0
	for frame := 0; frame < 120; frame++ {
		s.animate(&a, &p, frame)
		require.InDelta(t, 100+frame, 640+(a.u-a.v)*32, 1e-6)
		require.InDelta(t, 200+float64(frame)/2, 425+(a.u+a.v-48)*16, 1e-6)
		require.LessOrEqual(t, a.lift, 2.)
		if frame%10 == 0 {
			require.Zero(t, a.lift)
		}
		if frame%10 == 5 && a.lift == 2 {
			peaks++
		}
	}
	require.Equal(t, 12, peaks)
}

func TestYilingSweptCells(t *testing.T) {
	var g footGrid
	g.layers[0] = []footEdge{{footCell{0, 0}, footCell{3, 0}}}
	// Endpoints are clear, but the two soldiers would swap places.
	require.False(t, g.clear(footCell{3, 0}, footCell{0, 0}, 0))
	require.False(t, g.clear(footCell{3, 0}, footCell{0, 0}, len(g.layers)))
	require.True(t, g.clear(footCell{3, 3}, footCell{0, 3}, 0))
	require.True(t, g.clear(footCell{3, 0}, footCell{0, 0}, 1))
}

// Include the lead-in and tail of each engagement. Count time between
// impacts rather than shortening the measured gaps by animation length.
func checkYilingEngagements(t *testing.T, troops []yilingTroop) {
	t.Helper()
	var longest int
	var fastest float64
	for _, p := range troops {
		for j, l := range p.Legs {
			begin, end := l.steps()
			if p.death != 0 && p.death <= begin*6 {
				break
			}
			for k, b := range l.track[1:] {
				if p.death != 0 && p.death <= (begin+k)*6 {
					break
				}
				a := l.track[k]
				if a[0] >= 0 && a[0] < 380 && a[1] < 182 {
					speed := 10 * math.Hypot(b[0]-a[0], b[1]-a[1])
					fastest = max(fastest, speed)
					if speed > 130 {
						t.Fatalf("%s sprinted near tents at %v: %.1f px/s", p.Name, a, speed)
					}
				}
			}
			if j+1 == len(p.Legs) {
				continue
			}
			depart, _ := p.Legs[j+1].steps()
			last, stop := end*6, depart*6
			if p.death != 0 {
				stop = min(stop, p.death)
			}
			gap := 0
			for _, m := range p.moves {
				if m.tick >= last && m.tick <= stop {
					gap = max(gap, m.tick-last)
					last = m.tick
				}
			}
			gap = max(gap, stop-last)
			longest = max(longest, gap)
			if gap >= 180 {
				t.Errorf("%s idle %d ticks at %d", p.Name, gap, l.Dest)
			}
		}
	}
	t.Logf("longest contact gap %.2fs, peak tent speed %.1f px/s", float64(longest)/60, fastest)
}

// Measure actual reserved positions and times for the three leading files
// of each wing, excluding flank reinforcements and replacement ranks.
func checkYilingPursuit(t *testing.T, troops []yilingTroop) {
	t.Helper()
	var departures, delay, ahead, landings, spread int
	for i := 0; i < len(troops); i++ {
		if troops[i].Home != -1 || troops[i].Slot%6 != 0 {
			continue
		}
		if i+5 >= len(troops) || troops[i+5].Slot != troops[i].Slot+5 {
			continue
		}
		for j, leg := range troops[i].Legs {
			first, last := math.MaxInt, 0
			for k := 0; k < 6; k += 2 {
				a, b := troops[i+k].Legs[j], troops[i+k+1].Legs[j]
				require.Equal(t, leg.Path, a.Path)
				require.Equal(t, a.Path, b.Path)
				if j > 0 {
					start, _ := a.steps()
					follow, _ := b.steps()
					first, last = min(first, start, follow), max(last, start, follow)
					delay += follow - start
					departures++
				}
				if leg.Dest > 0 {
					x, y := a.track[len(a.track)-1], b.track[len(b.track)-1]
					if x[0]+1.5*x[1] < y[0]+1.5*y[1] {
						ahead++
					}
					landings++
				}
			}
			if j > 0 {
				spread += last - first
			}
		}
	}
	require.Positive(t, departures)
	require.Greater(t, delay, departures*5)
	require.Greater(t, spread*3, departures*9)
	require.Greater(t, ahead*10, landings*9)
	t.Logf("mean pursuit delay %.2fs, wing departure span %.2fs, Shu on escape side %d/%d", float64(delay)/float64(departures)/10, float64(spread*3)/float64(departures)/10, ahead, landings)
}
