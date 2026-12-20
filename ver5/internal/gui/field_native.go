package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"srpg/internal/content"
	"srpg/internal/scenemap"
)

func (f *Field) small(x, y int) byte {
	v := f.Map.Visual
	if x < v[0] || y < v[1] || x >= v[0]+v[2] || y >= v[1]+v[3] {
		return '~'
	}
	return f.Map.SmallTiles[y-v[1]][x-v[0]]
}
func (f *Field) eachSmall(fn func(int, int, byte, float64, float64)) {
	v := f.Map.Visual
	for y := v[1]; y < v[1]+v[3]; y++ {
		for x := v[0]; x < v[0]+v[2]; x++ {
			px, py := f.mapCenter((float64(x)+.5)/2-.5, (float64(y)+.5)/2-.5)
			fn(x, y, f.small(x, y), px, py)
		}
	}
}

// shown is small tile (x, y) as it stands now: a pass and an open gate are castle floor under their open gatehouse.
func (f *Field) shown(x, y int) byte {
	t := f.small(x, y)
	if t == 'g' || t == 'm' && f.look(floorDiv(x, 2), floorDiv(y, 2)) == "open" {
		return 'i'
	}
	return t
}

// smallBlock picks the raised-block sprite (wall or cliff) whose open faces look at the
// neighbours outside the block.
func (f *Field) smallBlock(x, y int) string {
	t := f.small(x, y)
	mask := 0
	for i, d := range [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} {
		if !sameBlock(t, f.small(x+d[0], y+d[1])) {
			mask |= 1 << i
		}
	}
	return blockVariant(t, mask, x, y)
}

// Floors and bridges must be drawn after animated water so wet atlas fragments cannot cover them; bridges go
// after the banks too, which run on under their ends.
func (f *Field) makeNativeFloors() {
	f.eachSmall(func(x, y int, t byte, px, py float64) {
		if t == 'i' || t == 'm' || t == 'g' {
			s := f.A.Structures["floor"]
			f.nativeGround = append(f.nativeGround, drawItem{rect: f.mapRect(s, px, py), draw: func() {
				if f.shown(x, y) == 'i' { // a gate shows its floor once open
					f.blitMap(f.Canvas, s, px, py, nil)
				}
			}})
		}
		if t == 'b' {
			name := "bridge_u"
			if f.small(x, y-1) == 'b' || f.small(x, y+1) == 'b' {
				name = "bridge_v"
			}
			s := f.A.Props[name].Sprite
			at := image.Pt(content.FloorHalf(x), content.FloorHalf(y))
			f.bridges = append(f.bridges, drawItem{rect: f.mapRect(s, px, py), draw: func() {
				if f.shows("bridge-deck") {
					f.nativeProp(f.Canvas, f.bridgeSprite(name, at, s), px, py)
				}
			}})
			f.bridges = append(f.bridges, f.bridgeEdges(x, y, at, px, py)...)
		}
	})
	for _, k := range []struct {
		glyph byte
		name  string
	}{{'u', "bt_knoll_%02d"}, {'U', "bt_knoll_d_%02d"}, {'r', "bt_knoll_%02d"}} {
		f.eachGameCell(k.glyph, func(x, y int, px, py float64) {
			s := f.A.Props[fmt.Sprintf(k.name, f.knollMask(x, y))].Sprite
			f.nativeGround = append(f.nativeGround, drawItem{rect: f.mapRect(s, px/K, py/K), draw: func() { f.blit(f.Canvas, s, px, py, nil) }})
			if k.glyph == 'r' {
				f.addMountainTrail(x, y, px, py)
			}
		})
	}
}

// isKnoll reports a rolling hill: u on grass, U on wasteland, r for mountain trail on grass hill.
func isKnoll(t byte) bool { return t == 'u' || t == 'U' || t == 'r' }

// isTrailExit reports a flat passable ground/structure glyph that a mountain trail (r) explicitly descends to.
func isTrailExit(t byte) bool {
	switch t {
	case 'l', 'd', 'i', 'v', 'k', 'o', 'g', 'b':
		return true
	}
	return false
}

// knollMask has bit i set when the game cell next to (x, y) at side i (-u, -v, +u, +v) is any rolling hill (u, U, r).
func (f *Field) knollMask(x, y int) int {
	mask := 0
	for i, d := range [4][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} {
		if isKnoll(f.small(2*(x+d[0]), 2*(y+d[1]))) {
			mask |= 1 << i
		}
	}
	return mask
}

// addMountainTrail overlays beaten-earth ridge arms (bt_trail_hi_*) toward adjacent trail cells, stone-stepped
// sloped arms (bt_trail_lo_*) descending onto adjacent flat exits, and the crest hub (bt_trail_hub).
func (f *Field) addMountainTrail(x, y int, px, py float64) {
	dirs := [4][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}}
	var nbs [4]byte
	var hiMask, loMask int
	rCount, onlyR := 0, -1
	for i, d := range dirs {
		nb := f.small(2*(x+d[0]), 2*(y+d[1]))
		nbs[i] = nb
		if nb == 'r' {
			hiMask |= 1 << i
			rCount++
			onlyR = i
		} else if isTrailExit(nb) {
			loMask |= 1 << i
		}
	}
	// If a trail ends at open grassland ('.') with no explicit road/settlement exit, step straight down onto the grass.
	if rCount == 1 && loMask == 0 {
		opp := (onlyR + 2) % 4
		if nbs[opp] == '.' {
			loMask |= 1 << opp
		} else {
			for _, side := range [2]int{(onlyR + 1) % 4, (onlyR + 3) % 4} {
				if nbs[side] == '.' {
					loMask |= 1 << side
					break
				}
			}
		}
	}
	put := func(name string) {
		pr, ok := f.A.Props[name]
		if !ok || pr.Sprite.Image == nil {
			return
		}
		s := pr.Sprite
		f.nativeGround = append(f.nativeGround, drawItem{rect: f.mapRect(s, px/K, py/K), draw: func() { f.blit(f.Canvas, s, px, py, nil) }})
	}
	// Draw hub first so each arm's interior cleanly opens the hub's dark rim without circular beads.
	put("bt_trail_hub")
	for i := 0; i < 4; i++ {
		if loMask&(1<<i) != 0 {
			put(fmt.Sprintf("bt_trail_lo_%d", i))
		}
	}
	for i := 0; i < 4; i++ {
		if hiMask&(1<<i) != 0 {
			put(fmt.Sprintf("bt_trail_hi_%d", i))
		}
	}
}

// knollLift is how high a unit on a rolling hill (u, U) stands: the crest of its picture (tools/worldmap/gen_terrain.py
// KNOLL). Only the unit rises; its cell's marks stay on the ground (markLift).
const knollLift = 7

// eachGameCell calls fn with every game cell of the picture whose small tiles are all glyph t, and its canvas centre.
func (f *Field) eachGameCell(t byte, fn func(x, y int, px, py float64)) {
	v := f.Map.Visual
	for y := v[1] / 2; y < (v[1]+v[3])/2; y++ {
		for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {
			if f.small(2*x, 2*y) == t && f.small(2*x+1, 2*y+1) == t {
				px, py := f.Center(float64(x), float64(y))
				fn(x, y, px, py)
			}
		}
	}
}

// cellMask has bit i set when the game cell next to (x, y) at side i (-u, -v, +u, +v) is glyph t too.
func (f *Field) cellMask(x, y int, t byte) int {
	mask := 0
	for i, d := range [4][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} {
		if f.small(2*(x+d[0]), 2*(y+d[1])) == t {
			mask |= 1 << i
		}
	}
	return mask
}

// mountainDepth is how many cells of mountain lie between (x, y) and open ground: 0 on a range's rim, up to 3.
func (f *Field) mountainDepth(x, y int) int {
	for d := 1; d <= 3; d++ {
		for j := -d; j <= d; j++ {
			for i := -d; i <= d; i++ {
				if t := f.small(2*(x+i), 2*(y+j)); t != 'n' && t != 'N' {
					return d - 1
				}
			}
		}
	}
	return 3
}

// nativeMountains covers the mountain cells (n; N on wasteland, the same pieces with earth for grass: mtd_*) and
// the cliff cells (h) with painted pieces (tools/mountains).
// Mountains: well inside a range some 3 x 3 cells take a knot of summits (mtn_h*); where 2 x 2 cells are all
// mountain a massif (mtn_b*) stands on the four, or on a range's rim mostly a
// low ridge or wooded hill (mtn_l*); some blocks are passed over so the big pieces do not line up, and every cell
// left gets a small one (mtn_s*). Cliffs, the shoulders of a pass, are twice as tall: a cliff-faced massif (mtn_cb*)
// on every 2 x 2 and a crag (mtn_cs*) on the rest.
func (f *Field) nativeMountains(items *[]drawItem) {
	count := func(format string) int {
		n := 0
		for f.A.Props[fmt.Sprintf(format, n)].Sprite.Image != nil {
			n++
		}
		return n
	}
	seed := scenemap.NewSeed(f.Map.ID)
	used := map[image.Point]bool{}
	put := func(name string, u, v float64) {
		pr := f.A.Props[name]
		s := pr.Sprite
		px, py := f.Center(u, v)
		*items = append(*items, drawItem{y: py, rect: f.mapRect(s, px/K, py/K),
			shadow: func() { f.castNativeShadow(pr.Shadow, px, py) },
			draw:   func() { f.blit(f.Canvas, s, px, py, nil) }})
	}
	cell := func(x, y int) byte { return f.small(2*x, 2*y) }
	lay := func(t byte, huge, big, low, small string, gaps bool) {
		nh, nb, nl, ns := count(huge), count(big), count(low), count(small)
		free := func(x, y int) bool {
			return cell(x, y) == t && f.small(2*x+1, 2*y+1) == t && !used[image.Pt(x, y)]
		}
		v := f.Map.Visual
		// a knot of the range on 3 x 3 cells, well inside it and on about one such place in three
		for y := v[1] / 2; nh > 0 && y < (v[1]+v[3])/2; y++ {
			for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {
				h := int(seed.Hash(x, y, 410) % 97)
				if h%3 != 0 || f.mountainDepth(x+1, y+1) < 2 {
					continue
				}
				all := true
				for j := range 3 {
					for i := range 3 {
						all = all && free(x+i, y+j)
					}
				}
				if !all {
					continue
				}
				for j := range 3 {
					for i := range 3 {
						used[image.Pt(x+i, y+j)] = true
					}
				}
				put(fmt.Sprintf(huge, h%nh), float64(x+1), float64(y+1))
			}
		}
		for y := v[1] / 2; nb > 0 && y < (v[1]+v[3])/2; y++ {
			for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {
				if !free(x, y) || !free(x+1, y) || !free(x, y+1) || !free(x+1, y+1) {
					continue
				}
				h := int(seed.Hash(x, y, 411) % 97)
				if gaps && (h%10 < 2 || (x+y)%2 != 0 && h%10 < 5) {
					continue
				}
				name := fmt.Sprintf(big, h%nb)
				rim := min(f.mountainDepth(x, y), f.mountainDepth(x+1, y), f.mountainDepth(x, y+1), f.mountainDepth(x+1, y+1)) == 0
				if rim && nl > 0 && h%3 != 0 {
					name = fmt.Sprintf(low, h%nl)
				}
				for _, c := range []image.Point{{x, y}, {x + 1, y}, {x, y + 1}, {x + 1, y + 1}} {
					used[c] = true
				}
				put(name, float64(x)+.5, float64(y)+.5)
			}
		}
		f.eachGameCell(t, func(x, y int, _, _ float64) {
			if ns > 0 && !used[image.Pt(x, y)] {
				put(fmt.Sprintf(small, int(seed.Hash(x, y, 412)%uint32(ns))), float64(x), float64(y))
			}
		})
	}
	lay('n', "mtn_h%d", "mtn_b%d", "mtn_l%d", "mtn_s%d", true)
	lay('N', "mtd_h%d", "mtd_b%d", "mtd_l%d", "mtd_s%d", true)
	lay('h', "", "mtn_cb%d", "", "mtn_cs%d", false)
}

func (f *Field) castNativeShadow(sh Sprite, x, y float64) {
	if sh.Image != nil {
		f.blit(f.shadows, sh, x, y, &ebiten.DrawImageOptions{Blend: maxBlend})
	}
}

func (f *Field) nativeObjects(items *[]drawItem) {
	f.eachSmall(func(u, v int, t byte, x, y float64) {
		if t != 'c' && t != 'm' && t != 'g' {
			return
		}
		blockName := f.smallBlock(u, v)
		s := f.A.Structures[blockName]
		wallSh := f.A.Props["wall_clean_"+blockName[len("wall_"):]].Shadow
		if t == 'c' {
			*items = append(*items, drawItem{y: y * K, rect: f.mapRect(s, x, y), hides: true,
				shadow: func() { f.castNativeShadow(wallSh, x*K, y*K) },
				draw:   func() { f.blitMap(f.Canvas, s, x, y, nil) }})
			return
		}
		closed, closedSh := f.gateSprite(u, v, s, wallSh, "closed")
		open, openSh := f.gateSprite(u, v, s, wallSh, "open")
		*items = append(*items, drawItem{y: y * K, rect: f.mapRect(closed, x, y).Union(f.mapRect(open, x, y)), hides: true,
			shadow: func() {
				if f.shown(u, v) == 'm' {
					f.castNativeShadow(closedSh, x*K, y*K)
				} else {
					f.castNativeShadow(openSh, x*K, y*K)
				}
			},
			draw: func() {
				if f.shown(u, v) == 'm' {
					f.blitMap(f.Canvas, closed, x, y, nil)
				} else {
					f.blitMap(f.Canvas, open, x, y, nil)
				}
			}})
	})
	f.nativeSites(items)
	f.nativeMountains(items)
	f.nativeFences(items)
	if f.A.Scenery != nil {
		f.nativeForest(items)
		return
	}
	// Preserve the number and native size of forest clusters, including exterior forests.
	v := f.Map.Visual
	for y := v[1] / 2; y < (v[1]+v[3])/2; y++ {
		for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {

			forest := false
			for j := 0; j < 2; j++ {
				for i := 0; i < 2; i++ {
					forest = forest || f.small(2*x+i, 2*y+j) == 'f'
				}
			}
			if !forest {
				continue
			}
			n := ((x*7+y*3)%4 + 4) % 4
			pr := f.A.Props[fmt.Sprintf("forest_%d", n)]
			s := pr.Sprite
			px, py := f.Center(float64(x), float64(y))
			at := image.Pt(x, y)
			*items = append(*items, drawItem{y: py + .1, rect: f.mapRect(s, px/K, py/K),
				shadow: func() {
					if burnt, ok := f.A.Props[fmt.Sprintf("burnt_forest_%d", n)]; ok && f.look(at.X, at.Y) == "soot" {
						f.castNativeShadow(burnt.Shadow, px, py)
						return
					}
					f.castNativeShadow(pr.Shadow, px, py)
				},
				draw: func() {
					if burnt, ok := f.A.Props[fmt.Sprintf("burnt_forest_%d", n)]; ok && f.look(at.X, at.Y) == "soot" {
						f.blit(f.Canvas, burnt.Sprite, px, py, nil)
						return
					}
					f.blit(f.Canvas, s, px, py, nil)
				}})
		}
	}
}

// siteSprite names the strongpoint sprite of each one-cell site tile, a picture of sites.png or of the prop
// sheets (the granary is extra.png's raised storehouse).
var siteSprite = map[byte]string{'k': "camp", 'v': "village", 'o': "castle", 'B': "beacon", 'G': "granary_raised"}

// burntSite names the picture a site burns down to; the castle does not burn.
var burntSite = map[byte]string{'k': "burnt_camp", 'v': "burnt_village", 'G': "burnt_granary"}

// siteVariants is how many pictures a site has, named <name>_0, _1, ...: a cell takes picture (x + 2y) mod n, so
// with four pictures its eight neighbours all take another one than it does.
var siteVariants = map[byte]int{'v': 4}

// nativeSites draws one strongpoint per game cell, at the characters' scale like the forests. A cell is a
// site when most of its small tiles are.
func (f *Field) nativeSites(items *[]drawItem) {
	cellHas := func(x, y int, t byte) int {
		n := 0
		for j := 0; j < 2; j++ {
			for i := 0; i < 2; i++ {
				if f.small(2*x+i, 2*y+j) == t {
					n++
				}
			}
		}
		return n
	}
	v := f.Map.Visual
	for y := v[1] / 2; y < (v[1]+v[3])/2; y++ {
		for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {
			var site byte
			best := 0
			for _, t := range []byte{'k', 'v', 'o', 'B', 'G'} {
				if n := cellHas(x, y, t); n > best {
					site, best = t, n
				}
			}
			if site == 0 {
				continue
			}
			name, burntName := siteSprite[site], burntSite[site]
			if site == 'v' {
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					if f.small(2*(x+d[0]), 2*(y+d[1])) == 'i' {
						name, burntName = "city_house", "burnt_city_house"
						break
					}
				}
			}
			s := f.A.Sites[name]
			if n := siteVariants[site]; n > 0 {
				k := fmt.Sprintf("_%d", ((x+2*y)%n+n)%n)
				name, burntName = name+k, burntName+k
			}
			if p, ok := f.A.Props[name]; ok { // the pixel-kit picture replaces sites.png's
				s = p.Sprite
			}
			px, py := f.Center(float64(x), float64(y))
			at := image.Pt(x, y)
			still := func() { f.blit(f.Canvas, s, px, py, nil) }
			if f.A.Scenery != nil {
				if life, ok := f.A.Scenery.sites[name]; ok {
					still = func() { f.drawSite(s, life, px, py, x, y) }
				}
			}
			*items = append(*items, drawItem{y: py - .1, rect: f.mapRect(s, px/K, py/K), draw: func() {
				if f.look(at.X, at.Y) == "lit" || (site == 'B' && f.look(at.X, at.Y) == "flame" && f.beaconStyle != 1) {
					if lit, ok := f.A.Props[name+"_lit"]; ok {
						f.blit(f.Canvas, lit.Sprite, px, py, nil)
						f.tintSite(lit.Sprite, px, py, at, 1)
						return
					}
				}
				if burnt, ok := f.A.Props[burntName]; ok && f.look(at.X, at.Y) == "soot" {
					f.blit(f.Canvas, burnt.Sprite, px, py, nil)
					f.tintSite(burnt.Sprite, px, py, at, 1)
					return
				}
				still()
				f.tintSite(s, px, py, at, 1)
			}})
		}
	}
}

// tintSite lays the highlight of cell at (move range, targets) over the village, camp or castle standing on it,
// drawn k times its size with its pivot on canvas point (x, y): the tint on the ground lies under the picture.
func (f *Field) tintSite(s Sprite, x, y float64, at image.Point, k float64) {
	col, ok := f.siteMarks[at]
	if !ok {
		return
	}
	var cm colorm.ColorM
	cm.Scale(0, 0, 0, float64(col.A)/255*siteTint)
	cm.Translate(float64(col.R)/255, float64(col.G)/255, float64(col.B)/255, 0)
	op := &colorm.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round(x-s.PivotX), math.Round(y-s.PivotY))
	if f.renderZoom > 0 {
		op.GeoM.Translate(-f.renderX, -f.renderY)
		op.GeoM.Scale(f.renderZoom, f.renderZoom)
	}
	colorm.DrawImage(f.Canvas, s.Image, cm, op)
}

// siteTint is how strongly a cell's highlight colours the site on it, against its strength on bare ground.
const siteTint = .8

func (f *Field) drawNativeWater(dst *ebiten.Image, ms float64) {
	water := f.A.Animations["water"]
	frame := water.Frames[int(ms/float64(water.MS))%len(water.Frames)]
	for _, t := range f.nativeWater {
		if !f.DrawBounds.Empty() && !f.mapRect(f.A.Tiles[frame], f.OriginX+float64(t.X), f.OriginY+float64(t.Y)).Overlaps(f.DrawBounds) {
			continue
		}
		for _, id := range t.Layers {
			if id == 0 {
				id = frame
			}
			f.blitMap(dst, f.A.Tiles[id], f.OriginX+float64(t.X), f.OriginY+float64(t.Y), nil)
		}
	}
}
func colorScaleWhite() ebiten.ColorScale {
	var c ebiten.ColorScale
	c.ScaleWithColor(color.White)
	return c
}

func (f *Field) nativeProp(dst *ebiten.Image, s Sprite, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	f.shadeScenery(dst, op, x*K, y*K)
	op.GeoM.Scale(.5, .5)
	op.GeoM.Translate(x*K-s.PivotX*.5, y*K-s.PivotY*.5)
	f.renderOp(dst, op)
	dst.DrawImage(s.Image, op)
}
func (a *Assets) pattern() *ebiten.Image {
	if a.groundPattern != nil {
		return a.groundPattern
	}
	im := ebiten.NewImage(64, 32)
	s := a.Tiles[23]
	for y := -8; y < 40; y += 4 {
		for x := -8; x < 80; x += 16 {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+(y/4&1)*8)-s.PivotX, float64(y)-s.PivotY)
			im.DrawImage(s.Image, op)
		}
	}
	a.groundPattern = im
	return im
}
func (f *Field) fillGround(dst *ebiten.Image) {
	pattern := f.A.pattern()
	for y := 0; y < dst.Bounds().Dy(); y += 32 {
		for x := 0; x < dst.Bounds().Dx(); x += 64 {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x), float64(y))
			dst.DrawImage(pattern, op)
		}
	}
}
func (f *Field) background(dst *ebiten.Image, r image.Rectangle, z, ox, oy float64, bright bool) {
	p := f.A.pattern()
	w, h := 64*z, 32*z
	startX := float64(r.Min.X) + math.Mod(ox-float64(r.Min.X), w) - w
	startY := float64(r.Min.Y) + math.Mod(oy-float64(r.Min.Y), h) - h
	for y := startY; y < float64(r.Max.Y); y += h {
		for x := startX; x < float64(r.Max.X); x += w {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(z, z)
			op.GeoM.Translate(x, y)
			if !bright {
				op.ColorScale.Scale(.45, .45, .45, 1)
			}
			drawScaled(dst, p, op)
		}
	}
}

// bridgeSprite is the bridge a cell shows: whole, damaged or broken by its state.
func (f *Field) bridgeSprite(name string, at image.Point, whole Sprite) Sprite {
	switch f.look(at.X, at.Y) {
	case "damaged", "broken":
		if p, ok := f.A.Props[name+"_"+f.look(at.X, at.Y)]; ok {
			return p.Sprite
		}
	}
	return whole
}

// gateSprite is small tile (u, v)'s piece of the gatehouse over its game cell in a picture set ("closed", "open"), turned to
// the wall line the cell sits in. A piece is named by its place in the cell, du + 2dv.
func (f *Field) gateSprite(u, v int, wall, wallSh Sprite, set string) (Sprite, Sprite) {
	isWall := func(t byte) bool { return t == 'c' || t == 'm' || t == 'g' }
	x, y := 2*floorDiv(u, 2), 2*floorDiv(v, 2)
	axis := "v"
	if isWall(f.small(x-1, y)) || isWall(f.small(x+2, y)) {
		axis = "u"
	}
	name := fmt.Sprintf("gatehouse_%s_%s_%d", set, axis, u-x+2*(v-y))
	if p, ok := f.A.Props[name]; ok {
		return p.Sprite, p.Shadow
	}
	return wall, wallSh
}

// nativeFences puts a fence on each fenced game cell, joined to the fences next to it.
func (f *Field) nativeFences(items *[]drawItem) {
	v := f.Map.Visual
	fence := func(x, y int) bool { return f.small(2*x, 2*y) == 'z' }
	for y := v[1] / 2; y < (v[1]+v[3])/2; y++ {
		for x := v[0] / 2; x < (v[0]+v[2])/2; x++ {
			if !fence(x, y) {
				continue
			}
			mask := 0
			for i, d := range [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} { // nw, ne, se, sw
				if fence(x+d[0], y+d[1]) {
					mask |= 1 << i
				}
			}
			s, ok := f.A.Props[fmt.Sprintf("fence_%02d", mask)]
			if !ok {
				continue
			}
			px, py := f.Center(float64(x), float64(y))
			sprite, sh := s.Sprite, s.Shadow
			*items = append(*items, drawItem{y: py, rect: f.mapRect(sprite, px/K, py/K),
				shadow: func() { f.castNativeShadow(sh, px, py) },
				draw:   func() { f.blit(f.Canvas, sprite, px, py, nil) }})
		}
	}
}

// floorDiv is a / b rounded down, so small tiles left of or above the origin fall in the right cell.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
