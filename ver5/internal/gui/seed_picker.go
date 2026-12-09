package gui

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"srpg/internal/content"
)

const (
	seedPlaceW, seedPlaceH     = 920, 580
	seedAdjW, seedAdjH         = 680, 390
	seedOfficerW, seedOfficerH = 820, 456
)

var seedNameCollator = collate.New(language.Korean)

type seedPickerState struct {
	placeLayer  string
	placeRegion string
	placeList   tableList
	mapInit     bool
	mapLon0     float64
	mapLon1     float64
	mapLat0     float64
	mapLat1     float64

	adjCat string

	officerFaction string
	officerRole    string
}

func (g *Game) openSeedPlace() {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	if sp.placeLayer == "" && len(cat.PlaceLayers) > 0 {
		sp.placeLayer = cat.PlaceLayers[0].ID
	}
	if sp.placeRegion == "" && len(cat.PlaceRegions) > 0 {
		sp.placeRegion = cat.PlaceRegions[0].ID
	}
	for _, p := range cat.Places {
		if p.Name == g.randPlace {
			sp.placeLayer = p.Layer
			if p.Region != "" && len(cat.PlaceRegions) > 0 && p.Region != cat.PlaceRegions[0].ID {
				sp.placeRegion = p.Region
			} else if len(cat.PlaceRegions) > 0 {
				sp.placeRegion = cat.PlaceRegions[0].ID
			}
			break
		}
	}
	sp.placeList.top = 0
	sp.mapInit = false
	g.openOverlay("seed_place")
}

func (g *Game) openSeedAdj() {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	if sp.adjCat == "" && len(cat.AdjectiveCategories) > 0 {
		sp.adjCat = cat.AdjectiveCategories[0].ID
	}
	for _, a := range cat.Adjectives {
		if a.Name == g.randAdj {
			sp.adjCat = a.Category
			break
		}
	}
	g.openOverlay("seed_adj")
}

func (g *Game) openSeedOfficer() {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	if sp.officerFaction == "" && len(cat.OfficerFactions) > 0 {
		sp.officerFaction = cat.OfficerFactions[0].ID
	}
	if sp.officerRole == "" && len(cat.OfficerRoles) > 0 {
		sp.officerRole = cat.OfficerRoles[0].ID
	}
	for _, o := range cat.Officers {
		if o.Name == g.randOfficer {
			sp.officerFaction = o.Faction
			break
		}
	}
	g.openOverlay("seed_officer")
}

func (g *Game) seedPlaceWindow(dst *ebiten.Image, x, y, w, h int) {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	allRegionID := ""
	if len(cat.PlaceRegions) > 0 {
		allRegionID = cat.PlaceRegions[0].ID
	}
	regionNames := map[string]string{}
	for _, rg := range cat.PlaceRegions {
		regionNames[rg.ID] = rg.Name
	}

	// Row 1: Layer tabs
	if len(cat.PlaceLayers) > 0 {
		gap := 8
		bw := (w - 48 - gap*(len(cat.PlaceLayers)-1)) / len(cat.PlaceLayers)
		for i, l := range cat.PlaceLayers {
			id := l.ID
			bx := x + 24 + i*(bw+gap)
			on := sp.placeLayer == id
			g.choiceBtn(dst, image.Rect(bx, y+52, bx+bw, y+88), l.Name, on, func() {
				sp.placeLayer = id
				sp.placeList.top = 0
			})
		}
	}

	// Row 2: Region filter & map zoom tabs
	if len(cat.PlaceRegions) > 0 {
		gap := 6
		bw := (w - 48 - gap*(len(cat.PlaceRegions)-1)) / len(cat.PlaceRegions)
		for i, rg := range cat.PlaceRegions {
			id := rg.ID
			bx := x + 24 + i*(bw+gap)
			on := sp.placeRegion == id
			g.choiceBtn(dst, image.Rect(bx, y+96, bx+bw, y+128), rg.Name, on, func() {
				sp.placeRegion = id
				sp.placeList.top = 0
			})
		}
	}

	var filtered []content.RandomSeedPlace
	for _, p := range cat.Places {
		if p.Layer != sp.placeLayer {
			continue
		}
		if sp.placeRegion != "" && sp.placeRegion != allRegionID && p.Region != sp.placeRegion {
			continue
		}
		filtered = append(filtered, p)
	}
	// If a macro/province has no entry for a sub-region filter, show all in that layer while keeping map zoom.
	if len(filtered) == 0 {
		for _, p := range cat.Places {
			if p.Layer == sp.placeLayer {
				filtered = append(filtered, p)
			}
		}
	}

	mapRect := image.Rect(x+24, y+140, x+614, y+h-12)
	listRect := image.Rect(x+626, y+140, x+w-24, y+h-12)

	// Draw right list first so hovering a row highlights the matching pin on the map immediately.
	rect(dst, float32(listRect.Min.X), float32(listRect.Min.Y), float32(listRect.Dx()), float32(listRect.Dy()), chronPanel)
	hoveredPlace := ""
	g.listRows(dst, &sp.placeList, listRect, len(filtered), 38, func(i int, rr image.Rectangle) {
		p := filtered[i]
		picked := p.Name == g.randPlace
		hov := hovered(rr)
		if hov {
			hoveredPlace = p.Name
		}
		rowBack(dst, rr, picked)
		if hov && !picked {
			rect(dst, float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy()-1), color.NRGBA{R: 255, G: 235, B: 190, A: 24})
		}
		fg := ink
		if picked {
			fg = gold
		}
		g.label(dst, p.Name, float64(rr.Min.X+12), float64(rr.Min.Y)+8, 15, fg)
		if rn := regionNames[p.Region]; rn != "" {
			rw := g.width(rn, 12)
			g.label(dst, rn, float64(rr.Max.X)-rw-10, float64(rr.Min.Y)+11, 12, muted)
		}
	}, func(i int) {
		g.randPlace = filtered[i].Name
		g.closeOverlay()
	})
	strokeRect(dst, float32(listRect.Min.X)+.5, float32(listRect.Min.Y)+.5, float32(listRect.Dx())-1, float32(listRect.Dy())-1, 1, goldDim)

	g.seedPlaceMap(dst, mapRect, filtered, hoveredPlace)
}

func (g *Game) seedPlaceMap(dst *ebiten.Image, r image.Rectangle, places []content.RandomSeedPlace, hoveredPlace string) {
	sp := &g.seedPick
	cat := g.S.Data.RandomSeeds
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), chronPanel)
	img, b := g.assets.inkBaseMap()
	if img == nil || b.Lon1 == b.Lon0 {
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, goldDim)
		return
	}

	targetLon0, targetLon1, targetLat0, targetLat1 := b.Lon0, b.Lon1, b.Lat0, b.Lat1
	for _, rg := range cat.PlaceRegions {
		if rg.ID == sp.placeRegion && rg.Bounds != nil {
			targetLon0, targetLon1, targetLat0, targetLat1 = rg.Bounds[0], rg.Bounds[1], rg.Bounds[2], rg.Bounds[3]
			break
		}
	}
	if !sp.mapInit {
		sp.mapLon0, sp.mapLon1, sp.mapLat0, sp.mapLat1 = targetLon0, targetLon1, targetLat0, targetLat1
		sp.mapInit = true
	} else {
		sp.mapLon0 += (targetLon0 - sp.mapLon0) * .18
		sp.mapLon1 += (targetLon1 - sp.mapLon1) * .18
		sp.mapLat0 += (targetLat0 - sp.mapLat0) * .18
		sp.mapLat1 += (targetLat1 - sp.mapLat1) * .18
	}

	imgW, imgH := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	m0, m1 := mercY(b.Lat0), mercY(b.Lat1)
	toImg := func(lon, lat float64) (float64, float64) {
		px := imgW * (lon - b.Lon0) / (b.Lon1 - b.Lon0)
		py := imgH * (m1 - mercY(lat)) / (m1 - m0)
		return px, py
	}
	tx0, ty1 := toImg(sp.mapLon0, sp.mapLat0)
	tx1, ty0 := toImg(sp.mapLon1, sp.mapLat1)
	cw, ch := tx1-tx0, ty1-ty0
	wantAspect := float64(r.Dx()) / float64(r.Dy())
	if cw/ch < wantAspect {
		nw := ch * wantAspect
		cx := (tx0 + tx1) / 2
		tx0, tx1 = cx-nw/2, cx+nw/2
	} else if cw/ch > wantAspect {
		nh := cw / wantAspect
		cy := (ty0 + ty1) / 2
		ty0, ty1 = cy-nh/2, cy+nh/2
	}
	if tx0 < 0 {
		tx1 -= tx0
		tx0 = 0
	}
	if tx1 > imgW {
		tx0 -= tx1 - imgW
		tx1 = imgW
	}
	if ty0 < 0 {
		ty1 -= ty0
		ty0 = 0
	}
	if ty1 > imgH {
		ty0 -= ty1 - imgH
		ty1 = imgH
	}
	tx0, ty0 = max(0, tx0), max(0, ty0)
	tx1, ty1 = min(imgW, tx1), min(imgH, ty1)
	scaleX := float64(r.Dx()) / max(1, tx1-tx0)
	scaleY := float64(r.Dy()) / max(1, ty1-ty0)

	clip := clipTo(dst, r)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Translate(float64(r.Min.X)-tx0*scaleX, float64(r.Min.Y)-ty0*scaleY)
	drawScaled(clip, img, op)

	type pinPos struct {
		p        content.RandomSeedPlace
		sx, sy   float64
		hit      image.Rectangle
		selected bool
		hov      bool
	}
	var pins []pinPos
	for _, p := range places {
		px, py := toImg(p.At[0], p.At[1])
		sx := float64(r.Min.X) + (px-tx0)*scaleX
		sy := float64(r.Min.Y) + (py-ty0)*scaleY
		hit := image.Rect(int(sx)-11, int(sy)-11, int(sx)+11, int(sy)+11).Intersect(r)
		hov := p.Name == hoveredPlace || (!hit.Empty() && hovered(hit))
		if !hit.Empty() {
			name := p.Name
			g.addButton(hit, name, func() {
				g.randPlace = name
				g.closeOverlay()
			})
		}
		pins = append(pins, pinPos{p: p, sx: sx, sy: sy, hit: hit, selected: p.Name == g.randPlace, hov: hov})
	}

	// Reserve pin dot footprints so labels do not cover neighboring pins.
	var occupied []image.Rectangle
	for _, pp := range pins {
		if !pp.hit.Empty() {
			occupied = append(occupied, image.Rect(int(pp.sx)-5, int(pp.sy)-5, int(pp.sx)+5, int(pp.sy)+5))
		}
	}

	tagCandidates := func(sx, sy, tw, th float64) [4]image.Rectangle {
		clamp := func(lx, ly float64) image.Rectangle {
			lx = max(float64(r.Min.X+4), min(float64(r.Max.X)-tw-4, lx))
			ly = max(float64(r.Min.Y+4), min(float64(r.Max.Y)-th-4, ly))
			return image.Rect(int(lx), int(ly), int(lx+tw), int(ly+th))
		}
		return [4]image.Rectangle{
			clamp(sx-tw/2, sy-th-8), // above
			clamp(sx-tw/2, sy+8),    // below
			clamp(sx+8, sy-th/2),    // right
			clamp(sx-tw-8, sy-th/2), // left
		}
	}

	drawTag := func(pp pinPos, highlight bool) (image.Rectangle, bool) {
		if pp.hit.Empty() {
			return image.Rectangle{}, false
		}
		text := pp.p.Name
		tw := g.width(text, 12) + 10
		th := 18.0
		cands := tagCandidates(pp.sx, pp.sy, tw, th)
		chosen := cands[0]
		found := highlight
		if !highlight {
			for _, c := range cands {
				overlaps := false
				for _, o := range occupied {
					if !c.Intersect(o).Empty() {
						overlaps = true
						break
					}
				}
				if !overlaps {
					chosen = c
					found = true
					break
				}
			}
		}
		if !found {
			return image.Rectangle{}, false
		}
		occupied = append(occupied, chosen)
		bg := color.NRGBA{R: 20, G: 15, B: 12, A: 215}
		bd := goldDim
		fg := ink
		if highlight || hovered(chosen) {
			bg = color.NRGBA{R: 38, G: 26, B: 18, A: 245}
			bd, fg = gold, gold
		}
		rect(clip, float32(chosen.Min.X), float32(chosen.Min.Y), float32(chosen.Dx()), float32(chosen.Dy()), bg)
		strokeRect(clip, float32(chosen.Min.X)+.5, float32(chosen.Min.Y)+.5, float32(chosen.Dx())-1, float32(chosen.Dy())-1, 1, bd)
		g.label(clip, text, float64(chosen.Min.X+5), float64(chosen.Min.Y+1), 12, fg)
		return chosen, true
	}

	// Pass 1: base pins
	for _, pp := range pins {
		if pp.selected || pp.hov {
			continue
		}
		dot(clip, pp.sx, pp.sy, 4.5, color.NRGBA{R: 24, G: 18, B: 14, A: 220})
		dot(clip, pp.sx, pp.sy, 3.2, color.NRGBA{R: 214, G: 196, B: 162, A: 235})
	}
	// Pass 2: priority tags (hovered / selected), then all non-overlapping tags using 4-way placement.
	for _, pp := range pins {
		if pp.hov || pp.selected {
			if box, ok := drawTag(pp, true); ok {
				name := pp.p.Name
				g.addButton(box, name, func() {
					g.randPlace = name
					g.closeOverlay()
				})
			}
		}
	}
	for _, pp := range pins {
		if !pp.hov && !pp.selected {
			if box, ok := drawTag(pp, false); ok {
				name := pp.p.Name
				g.addButton(box, name, func() {
					g.randPlace = name
					g.closeOverlay()
				})
			}
		}
	}
	// Pass 3: glowing selected/hovered pins on top
	for _, pp := range pins {
		if !pp.selected && !pp.hov {
			continue
		}
		if pp.selected {
			pulse := 8.0 + 3.0*math.Sin(float64(g.ticks)/14)
			circle(clip, pp.sx, pp.sy, pulse, 1.5, withAlpha(gold, .75))
		}
		dot(clip, pp.sx, pp.sy, 6.5, color.NRGBA{R: 26, G: 18, B: 12, A: 245})
		dot(clip, pp.sx, pp.sy, 4.8, gold)
	}
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, goldDim)
}

func (g *Game) seedAdjWindow(dst *ebiten.Image, x, y, w, h int) {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	if len(cat.AdjectiveCategories) > 0 {
		gap := 6
		bw := (w - 48 - gap*(len(cat.AdjectiveCategories)-1)) / len(cat.AdjectiveCategories)
		for i, c := range cat.AdjectiveCategories {
			id := c.ID
			bx := x + 24 + i*(bw+gap)
			g.choiceBtn(dst, image.Rect(bx, y+56, bx+bw, y+94), c.Name, sp.adjCat == id, func() {
				sp.adjCat = id
			})
		}
	}
	var list []string
	for _, a := range cat.Adjectives {
		if a.Category == sp.adjCat {
			list = append(list, a.Name)
		}
	}
	const cols, gap = 4, 8
	bw := (w - 48 - gap*(cols-1)) / cols
	bh := 54
	for i, name := range list {
		col, row := i%cols, i/cols
		bx := x + 24 + col*(bw+gap)
		by := y + 112 + row*(bh+gap)
		adj := name
		g.choiceBtn(dst, image.Rect(bx, by, bx+bw, by+bh), adj, adj == g.randAdj, func() {
			g.randAdj = adj
			g.closeOverlay()
		})
	}
}

func (g *Game) seedOfficerWindow(dst *ebiten.Image, x, y, w, h int) {
	cat := g.S.Data.RandomSeeds
	sp := &g.seedPick
	allRoleID := ""
	if len(cat.OfficerRoles) > 0 {
		allRoleID = cat.OfficerRoles[0].ID
	}

	// Left: faction tabs; Right: role tabs
	fx := x + 24
	for _, f := range cat.OfficerFactions {
		id := f.ID
		bw := max(72, int(g.width(f.Name, 15))+28)
		g.choiceBtn(dst, image.Rect(fx, y+54, fx+bw, y+92), f.Name, sp.officerFaction == id, func() {
			sp.officerFaction = id
		})
		fx += bw + 6
	}
	rx := x + w - 24
	for i := len(cat.OfficerRoles) - 1; i >= 0; i-- {
		rl := cat.OfficerRoles[i]
		id := rl.ID
		bw := max(70, int(g.width(rl.Name, 15))+24)
		g.choiceBtn(dst, image.Rect(rx-bw, y+54, rx, y+92), rl.Name, sp.officerRole == id, func() {
			sp.officerRole = id
		})
		rx -= bw + 6
	}

	var list []content.RandomSeedOfficer
	for _, o := range cat.Officers {
		if o.Faction != sp.officerFaction {
			continue
		}
		if sp.officerRole != "" && sp.officerRole != allRoleID && o.Role != sp.officerRole {
			continue
		}
		list = append(list, o)
	}
	slices.SortFunc(list, func(a, b content.RandomSeedOfficer) int {
		return seedNameCollator.CompareString(a.Name, b.Name)
	})

	const cols, gapX, gapY = 6, 8, 8
	cw := (w - 48 - gapX*(cols-1)) / cols
	const ch = 46
	for i, o := range list {
		col, row := i%cols, i/cols
		cx := x + 24 + col*(cw+gapX)
		cy := y + 108 + row*(ch+gapY)
		name := o.Name
		g.choiceBtn(dst, image.Rect(cx, cy, cx+cw, cy+ch), name, name == g.randOfficer, func() {
			g.randOfficer = name
			g.closeOverlay()
		})
	}
}
