package gui

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/mapedit"
	"srpg/internal/scenes"
)

func init() { demos["suigong"] = demoSuigong }

// The three-second flood's ground (tools/floodsim.py simulates the same layout): the river, six cells wide, runs
// down the v axis from the screen's upper right to its lower left. Its two places lie too far apart to show
// together: up the river a gorge of the map's own cliff tiles with the dam of planks and earth across it (the dam
// is the baked surge's), far down it the ford where the army wades across.
const (
	suigongW, suigongH = 48, 44
	suigongRiver       = 12 // the river's first column
	suigongWidth       = 6  // its columns
	suigongDam         = 8  // the row the dam stands across; the gorge's cliffs are the rows above it and the dam's two
	suigongFord        = 30 // the ford's first row, and every row below it
	suigongCliffs      = 3  // columns of cliff on the left of the river; on its right they run to the map's end of the gorge
)

// suigongGround is the ground letter of cell (u, v).
func suigongGround(u, v int) byte {
	du := u - suigongRiver
	switch {
	case du >= 0 && du < suigongWidth && v >= suigongFord:
		return 's'
	case du >= 0 && du < suigongWidth:
		return 'w'
	case v <= suigongDam+1 && (du >= -suigongCliffs && du < 0 || du >= suigongWidth && du < suigongWidth+5):
		return 'h'
	}
	return 'g'
}

// suigongFordCam is the cell the ford shot looks at; suigongOpenCam the cell the first shot looks at, down the river
// from it, so that the open ground the host walks in over lies to the lower right of the ford. The shots are at
// suigongZoom.
const (
	suigongFordCamU, suigongFordCamV = suigongRiver + suigongWidth/2, suigongFord + .8
	suigongOpenCamU, suigongOpenCamV = suigongRiver - 2, suigongFord + 3
	suigongZoom                      = 2
)

// The army marches up the river's width (NW, toward lower u) as a scene's walkers do: cell after cell, each in
// stepTime with the walk motion at its own pace and a footstep or hoof beat as each cell begins (marchCell). It
// marches while the ford is on screen: in the first shot it walks in from off the screen to the lower right
// (suigongOpening) until its front wades into the river and the screen sinks to black; in the dark it walks on out
// of sight, so that when the view cuts back to the ford it stands on its cells of suigongArmy, mid-ford, and marches
// on at the same pace until the water takes each soldier or it cries out.
const (
	marchSpeed = 1 / stepTime
	marchAfter = 4.6 // seconds of marching after the cut that the cells entering the screen are counted for (the ford shot, fordSecs)
)

// marchPhase is how far into its first cell the soldier starting on (u, v) begins: the rows apart, and each soldier
// a little apart from the others of its row, never by half a cell, so that none closes on the one ahead.
func marchPhase(u, v int) float64 { return float64(v*7%10)/22 + .4*marchNoise(u, v) }

// marchNoise is a number in [0, 1) fixed for the pair (a, b).
func marchNoise(a, b int) float64 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA77
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 13
	h *= 0x297A2D39
	h ^= h >> 16
	return float64(h) / (1 << 32)
}

// marchKeeps tells whether the cell (u, v) of the cut holds a soldier. Each row runs in blocks of four cells, starting
// at a different cell on each row, and keeps two of each block (three on the ford's first two rows, where the front
// breaks on the army), picked by marchNoise, so the ranks close up and open out unevenly; the criers always stand.
func marchKeeps(u, v int) bool {
	shift := int(marchNoise(v, -1) * 4)
	block, at := (u+shift)/4, (u+shift)%4
	keep := 2
	if v < suigongFord+2 {
		keep = 3
	}
	rank := func(i int) int {
		r := 0
		for j := range 4 {
			if marchNoise(block*4+j, v) < marchNoise(block*4+i, v) {
				r++
			}
		}
		return r
	}
	for _, c := range suigongCries {
		if cu := c.u + shift; c.v == v && cu/4 == block {
			if cu%4 == at {
				return true
			}
			if rank(cu%4) >= keep { // the crier takes one of the block's places
				keep--
			}
		}
	}
	return rank(at) < keep
}

// suigongSoldier is a soldier of the army: the cell it stands on when the view cuts back to the ford, and whether
// it rides.
type suigongSoldier struct {
	u, v  int
	rides bool
}

// suigongLeader is the cell the army's leader stands on at the cut, mid-ford.
const suigongLeaderU, suigongLeaderV = suigongRiver + 2, suigongFord + 1

// suigongArmy are the soldiers at the cut back to the ford: the cells marchKeeps keeps of the ford's rows that the
// 4x ford shot shows (and a little past its left and bottom edges, where the heads of the soldiers below it still
// rise into view), and of those that march into it before the flood, so that the screen holds the north-east corner
// of a host that goes on beyond it.
func suigongArmy() []suigongSoldier {
	var out []suigongSoldier
	seen := func(u float64, v int) bool {
		dx, dy := (u-suigongFordCamU-(float64(v)-suigongFordCamV))*16, (u-suigongFordCamU+(float64(v)-suigongFordCamV))*8
		return math.Abs(dx) <= 206 && dy >= -136 && dy <= 176
	}
	for v := suigongFord; v < suigongH; v++ {
		for u := -suigongW / 4; u < suigongW; u++ {
			if u == suigongLeaderU && v == suigongLeaderV || !marchKeeps(u, v) {
				continue
			}
			ok := false
			for k := 0.0; k <= 1; k += .125 { // along its march from the cut to marchAfter seconds past it
				ok = ok || seen(float64(u)-marchSpeed*marchAfter*k, v)
			}
			if ok {
				out = append(out, suigongSoldier{u, v, (u*7+v*13)%9 == 0})
			}
		}
	}
	return out
}

// suigongOpening is the cell each soldier of army sets out from as the first shot fades in, and the leader's, all
// off the screen that shot shows: every row of the host comes on spaced as it stands at the cut, its first soldier a
// cell or two (marchNoise) past the row's last cell on the screen at the show's zoom and the game's screen size,
// the leader a cell before the first of his row, so that the host walks in from the lower right.
func (g *Game) suigongOpening(army []suigongSoldier) (open []int, leader int) {
	cx, cy := g.field.Center(suigongOpenCamU, suigongOpenCamV)
	hw, hh := float64(worldW)/2/suigongZoom, float64(worldH)/2/suigongZoom
	shown := func(u, v int) bool { // with room below the bottom edge for a rider standing under it
		x, y := g.field.Center(float64(u), float64(v))
		return math.Abs(x-cx) <= hw+24 && y-cy >= -hh-8 && y-cy <= hh+72
	}
	first := map[int]int{}
	for _, s := range army {
		if f, ok := first[s.v]; !ok || s.u < f {
			first[s.v] = s.u
		}
	}
	front := func(v int) int {
		last, ok := 0, false
		for u := -suigongW; u < 3*suigongW; u++ {
			if shown(u, v) {
				last, ok = u, true
			}
		}
		if !ok { // the row never shows in the first shot: it sets out where it stands at the cut
			return first[v]
		}
		return last + 2 + int(marchNoise(v, 3)*2)
	}
	fronts := map[int]int{}
	for v := range first {
		fronts[v] = front(v)
	}
	for _, s := range army {
		open = append(open, fronts[s.v]+s.u-first[s.v])
	}
	if f, ok := fronts[suigongLeaderV]; ok {
		return open, f - 1
	}
	return open, front(suigongLeaderV) - 1
}

// suigongCries are what the soldiers who see the water coming shout, turning up the river: where each stands (cell
// of the army), when (seconds from the front breaking on the army, the baked spray's start) and what.
var suigongCries = []struct {
	u, v int
	at   float64
	text string
}{
	{suigongRiver + 1, suigongFord, -1.4, "물이다!"},
	{suigongRiver + 4, suigongFord + 1, -1.1, "피해라!"},
}

// The flood's timeline, in seconds of the capture (60 frames a second). The ford shows first, the host walking in
// onto it from the lower right until its front wades in, sinks to black, and the screen comes back on 관우 on the
// cliff, who orders the dam broken (the scene's Say of 관우 is at tOrder); once his bubble has gone the view scrolls
// to the dam in scrollSecs, the screen shakes under the sound of a boulder, flashes white at the burst and clears in
// flashSecs as the dam goes; from the burst on everything plays surgeRate times as fast as the surge was baked
// (floodsim.py SLOW): the dam for the surge's own cut (2.5 s baked, 1.25 s shown), then the ford for the rest of the
// surge (fordSecs) while the water comes down the river onto the army and the white and the sound of the flood swell:
// the white takes the last fordWhite of the water and is full as the water's last picture shows.
const (
	tFadeOut                  = 5.0
	tBlack, tFadeIn           = tFadeOut + .7, tBlack + .7
	tOrder                    = tFadeIn + .2
	tHush                     = tOrder + 2.5       // the order's bubble is dropped (it fades over speechFade)
	tScroll                   = tHush + speechFade // the view starts to scroll to the dam
	scrollSecs                = 2.0
	tShake                    = tScroll + scrollSecs // the screen shakes and the boulder sounds
	shakeSecs                 = 1.8
	tBurst                    = tShake + shakeSecs // the white flash, the dam bursts, the water sounds
	flashSecs                 = .3
	aftershock                = .6  // seconds the shaking dies away after the burst
	surgeBreak                = 1.0 // the surge's own seconds the standing dam shows before it bursts
	surgeRate                 = 2.0 // the surge's own seconds that pass in one second from the burst on
	fordWhite                 = .6  // seconds the white takes to fill the screen: the last moving picture of the water shows white
	fordHold                  = .8  // seconds the white stays after
)

// demoSuigong plays the flood (suigongDemoGroup) as a battle's first picture, on a battle map (the story plays it in a
// scene, the step "Surge"), in two shots at twice zoom
// that never show the same ground: the ford, onto which the army walks in from the lower right and wades, then the
// dam and 관우 on the cliff over it, who
// orders it broken; the view scrolls to the dam, which shakes, flashes and bursts; the view cuts to the ford, where
// the army's north-east corner fills the left and bottom of the screen and soldiers turn and cry out as the water
// comes down on them, and the screen goes white. Its timeline is the constants above. -stage B25 (신야), 60 frames
// a second, with the sound's trace for tools/sfx/dub.py:
//
//	SRPG_SFX_TRACE=reports/uidemo/suigong.sfx go run ./cmd/_uidemo-vm -ui suigong -stage B25 -frames 1270 -mp4 reports/uidemo/suigong.mp4
//	python3 tools/sfx/dub.py reports/uidemo/suigong.sfx reports/uidemo/suigong.mp4 reports/uidemo/suigong_dub.mp4 --no-music
func demoSuigong(d *Demo) error {
	g := d.g
	name, group := g.suigongDemoGroup()
	if name == "" {
		return fmt.Errorf("suigong: no scene plays a flood")
	}
	var leader string
	for _, st := range group {
		if st.Kind == "surge" {
			leader = st.Unit
		}
	}
	err := d.battleWith(d.stage, func(doc *mapedit.Document) { // the flood's own ground in place of the stage's map
		data := g.S.Data
		if err := doc.Resize(mapedit.Rect{X: 0, Y: 0, W: suigongW, H: suigongH}); err != nil {
			panic(err)
		}
		G, S, T := byte(content.LayerGround), byte(content.LayerStructure), byte(content.LayerState)
		doc.Visual = mapedit.Rect{X: -4, Y: -4, W: suigongW + 8, H: suigongH + 8}
		for y := -4; y < suigongH+4; y++ {
			for x := -4; x < suigongW+4; x++ {
				doc.Paint(data, x, y, S, '-')
				doc.Paint(data, x, y, T, '-')
				doc.Paint(data, x, y, G, suigongGround(x, y))
			}
		}
		doc.Props, doc.Decorations = nil, nil
		doc.Stage.Events, doc.Stage.Duels, doc.Stage.Recommend, doc.Stage.Areas, doc.Stage.Sub, doc.Stage.Groups = nil, nil, nil, nil, nil, nil
		doc.Stage.Forced, doc.Stage.Night = true, false
		doc.Stage.Allies = nil
		for i := range 10 {
			doc.Stage.Allies = append(doc.Stage.Allies, content.Point{X: suigongW - 1 - i%3, Y: suigongH - 1 - i/3})
		}
		for i := range doc.Stage.Enemies { // the stage's goals keep its officers; they and the soldiers stand off the flood's shots
			e := &doc.Stage.Enemies[i]
			e.X, e.Y, e.Policy, e.GoalArea, e.Group = suigongW-1-i%3, i/3, "hold", 0, ""
		}
		if !slices.ContainsFunc(doc.Stage.Enemies, func(e content.Spawn) bool { return e.Character == leader }) {
			doc.Stage.Enemies = append(doc.Stage.Enemies, content.Spawn{Character: leader, X: suigongRiver - 1, Y: suigongFord, Facing: "NW", Policy: "hold"})
		}
	})
	if err != nil {
		return err
	}
	g.beginSuigong(name, group)
	if g.show == nil {
		msg := ""
		for _, t := range g.toasts {
			msg += t.text
		}
		return fmt.Errorf("suigong: the flood did not begin: %s", msg)
	}
	return nil
}

// marchCell sends the soldier who started on cell (from, its row) on toward the next cell NW as a scene's walker
// goes: in stepTime a cell, a footstep (a hoof beat for a rider) as it begins, and the share the last cell ran over
// carried into this one. On its start cell it begins marchPhase of the way into its first cell, and whenever it
// sets off (at the start, and again after the cliff's shots) its walk motion begins at its own point, so that no
// two soldiers step as one.
func (g *Game) marchCell(u *unitVis, from float64) {
	su, sv := int(from), int(u.v)
	over, first, fresh := u.over, u.u == from, u.anim != u.walking()
	if first {
		u.u -= marchPhase(su, sv)
	}
	cue := "step"
	if u.mounted {
		cue = "hoof"
	}
	g.sfxVolAtCell(cue, u.u, u.v, 1)
	to := math.Floor(u.u - 1e-6)
	g.walkTo(u, to, u.v)
	if dist := u.u - to; dist < 1 {
		u.walk.dur = dist * stepTime
	}
	u.walk.t = over * math.Max(u.walk.dur, stepTime*math.Min(1, u.walk.dur))
	if fresh {
		u.animT = marchNoise(sv, su) * u.art.Length(u.anim)
	}
}

// suigongDemoGroup is the flood of the story's scene (the step "Surge" of the scenes) as the cast of a battle
// cutscene's group, for the dev demo on a battle map: the step's actor leads the army, the rest of the scene's cast
// stand on the cliff, and the scene's Say steps are the bubbles at their After seconds.
func (g *Game) suigongDemoGroup() (string, []core.CutStep) {
	for _, sc := range g.scenes.Scenes {
		for _, lines := range sc.Beats {
			for _, groups := range lines {
				for _, group := range groups {
					for _, st := range group {
						if st.Surge == "" {
							continue
						}
						id := func(key string) string { id, _, _ := g.character(scenes.Base(key)); return id }
						out := []core.CutStep{{Kind: "surge", Unit: id(st.Actor), Text: st.Surge}}
						for _, key := range slices.Sorted(maps.Keys(sc.Cast)) {
							if key != st.Actor && !scenes.Extra(key) {
								out = append(out, core.CutStep{Kind: "face", Unit: id(key), Facing: sc.Cast[key].Face, NoFocus: true})
							}
						}
						for _, say := range group {
							if say.Say != "" {
								out = append(out, core.CutStep{Kind: "say", Unit: id(say.Actor), Text: say.Say, Seconds: say.After, NoFocus: true})
							}
						}
						return st.Surge, out
					}
				}
			}
		}
	}
	return "", nil
}
