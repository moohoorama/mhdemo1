package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"srpg/internal/core"
)

// traitColumns are the columns of the trait board and, in order, the clusters inside each (Trait.Group, Trait.Sub).
var traitColumns = []struct {
	name string
	subs []string
}{
	{"공격", []string{"위력", "자리에 따른 공방", "명중", "치명타", "연속·추가 타격"}},
	{"방어", []string{"피해 줄이기", "피하기·막기", "반격", "책략·상태이상 막기", "버티기"}},
	{"공간", []string{"이동", "지형", "근접 사거리·모양", "원거리 사거리", "여러 명 치기"}},
	{"책략", []string{"책략 열기", "책략 키우기", "병법치"}},
	{"견제", []string{"물리로 맞히면", "퇴각시키면", "책략으로", "오래 걸기"}},
	{"지원", []string{"아군 강화", "회복·정화", "편성·살림"}},
}

const (
	boardHeadH = 44
	boardBandH = 26
	tagGap     = 4
)

// traitSlot is where a trait sits on the board: its column and the cluster's place inside it.
func (g *Game) traitSlot(id string) (col, sub int) {
	t := g.S.Data.Traits[id]
	for c, cc := range traitColumns {
		if cc.name == t.Group {
			return c, slices.Index(cc.subs, t.Sub)
		}
	}
	return 0, 0
}

// traitTagW is the width of a trait's tag on the board: the name, with room for the deputy mark.
func (g *Game) traitTagW(e traitEntry, maxW int) int {
	w := 20 + g.width(g.traitName(e.id), 14)
	if e.deputy {
		w += 16
	}
	return min(int(math.Ceil(w)), maxW)
}

// traitTag draws a trait as a name-only tag at x, y in a band touchH high, held ones solid gold rimmed, learnable
// ones dashed green (deputy-blue when the deputy already holds a non-stacking one), the rest dark. It gives the width.
func (g *Game) traitTag(dst *ebiten.Image, x, y int, e traitEntry, maxW int, picked bool, click func()) int {
	w := g.traitTagW(e, maxW)
	r := image.Rect(x, y+(touchH-chipH)/2, x+w, y+(touchH+chipH)/2)
	fg := faintInk
	switch {
	case e.have && e.idle:
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), chipH, idleChip)
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(w-1), chipH-1, 1, muted)
	case e.have:
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), chipH, color.NRGBA{R: 46, G: 32, B: 25, A: 255})
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(w-1), chipH-1, 1, gold)
		fg = ink
	case e.affordable && e.deputy && !e.deputyStack:
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), chipH, color.NRGBA{R: 35, G: 56, B: 74, A: 215})
		dashedRect(dst, r, depRim)
		fg = depInk
	case e.affordable:
		dashedRect(dst, r, good)
		fg = good
	}
	if picked {
		strokeRect(dst, float32(r.Min.X)-3, float32(r.Min.Y)-3, float32(w+6), chipH+6, 2, color.NRGBA{R: 255, G: 248, B: 225, A: 230})
	}
	name := ellipsis(g, g.traitName(e.id), 14, w-20-map[bool]int{true: 16}[e.deputy])
	g.label(dst, name, float64(x+10), float64(r.Min.Y)+(chipH-14*1.45)/2, 14, fg)
	if e.deputy {
		g.label(dst, "부", float64(x+10)+g.width(name, 14)+3, float64(r.Min.Y)+(chipH-11*1.45)/2, 11, depInk)
	}
	if click != nil {
		g.addButton(image.Rect(x, y, x+w, y+touchH), g.traitName(e.id), click)
	}
	return w
}

// boardCells files a shelf's traits into the board's columns, each column's by cluster.
func (g *Game) boardCells(s shelf) [][]traitEntry {
	cells := make([][]traitEntry, len(traitColumns))
	for _, e := range s.traits {
		c, _ := g.traitSlot(e.id)
		cells[c] = append(cells[c], e)
	}
	for _, cell := range cells {
		slices.SortStableFunc(cell, func(a, b traitEntry) int {
			_, sa := g.traitSlot(a.id)
			_, sb := g.traitSlot(b.id)
			return sa - sb
		})
	}
	return cells
}

// cellLines is how many lines of tags a cell of width w needs.
func (g *Game) cellLines(cell []traitEntry, w int) int {
	n, x, last := 1, 0, -1
	for _, e := range cell {
		_, sub := g.traitSlot(e.id)
		gap := tagGap
		if last >= 0 && sub != last {
			gap += 8
		}
		last = sub
		tw := g.traitTagW(e, w)
		if x > 0 && x+gap+tw > w {
			n, x = n+1, 0
			gap = 0
		} else if x == 0 {
			gap = 0
		}
		x += gap + tw
	}
	return n
}

// traitBoard draws the shelves as a board in r: the columns 공격·방어·공간·책략·견제·지원 on top, one band per
// source (the leader's 고유, 병종 and 장비, then the deputy's) with the traits in the column they belong to. The bands
// scroll under the column heads (l.top in shelfStep), clipped to r.
func (g *Game) traitBoard(dst *ebiten.Image, r image.Rectangle, shelves []shelf, pick string, l *tableList, choose func(id string)) {
	nc := len(traitColumns)
	cells := make([][][]traitEntry, len(shelves))
	for i, s := range shelves {
		cells[i] = g.boardCells(s)
	}
	body := image.Rect(r.Min.X, r.Min.Y+boardHeadH+6, r.Max.X, r.Max.Y)
	colW := func(right int) int { return (right - r.Min.X) / nc }
	heightsAt := func(right int) ([]int, int) {
		cw := colW(right) - 16
		hs := make([]int, len(shelves))
		total := 0
		for i := range shelves {
			lines := 1
			for _, cell := range cells[i] {
				lines = max(lines, g.cellLines(cell, cw))
			}
			hs[i] = boardBandH + lines*touchH + 6
			if len(shelves[i].traits) == 0 {
				hs[i] = boardBandH + 36
			}
			total += hs[i] + 8
		}
		return hs, total - 8
	}
	right := r.Max.X - tableBarW - 4
	hs, total := heightsAt(right)
	steps := max(0, int(math.Ceil(float64(total-body.Dy())/shelfStep)))
	if steps == 0 {
		right = r.Max.X
		hs, total = heightsAt(right)
	}
	l.top = max(0, min(l.top, steps))
	l.end = steps
	cw := colW(right)

	heldIn := make([]int, nc)
	listedIn := make([]int, nc)
	for i, s := range shelves {
		if s.deputy {
			continue
		}
		for c := range cells[i] {
			for _, e := range cells[i][c] {
				listedIn[c]++
				if e.have {
					heldIn[c]++
				}
			}
		}
	}
	for c, cc := range traitColumns {
		x := r.Min.X + c*cw
		h := image.Rect(x+2, r.Min.Y, x+cw-2, r.Min.Y+boardHeadH)
		g.card(dst, h)
		g.label(dst, cc.name, float64(h.Min.X)+float64(h.Dx()-int(g.width(cc.name, 14)))/2, float64(h.Min.Y)+5, 14, ink)
		cnt := fmt.Sprintf("%d / %d 배움", heldIn[c], listedIn[c])
		g.label(dst, cnt, float64(h.Min.X)+float64(h.Dx()-int(g.width(cnt, 11)))/2, float64(h.Min.Y)+24, 11, faintInk)
	}

	area := -1
	if steps > 0 {
		area = g.beginScroll(body, l, shelfStep)
	}
	clip := clipped(dst, body)
	g.buttonClip = body
	y := body.Min.Y - l.top*shelfStep
	for i, s := range shelves {
		band := image.Rect(r.Min.X, y, right, y+hs[i])
		if band.Max.Y > body.Min.Y && band.Min.Y < body.Max.Y {
			g.card(clip, band)
			headC, subC := color.Color(ink), color.Color(muted)
			if s.deputy {
				rect(clip, float32(band.Min.X)+3, float32(band.Min.Y)+3, float32(band.Dx())-6, float32(band.Dy())-6, color.NRGBA{R: 30, G: 54, B: 76, A: 110})
				headC, subC = depInk, depInk
			}
			held := 0
			for _, e := range s.traits {
				if e.have {
					held++
				}
			}
			title := s.head
			if s.sub != "" {
				title += " · " + s.sub
			}
			g.label(clip, ellipsis(g, title, 13, band.Dx()-120), float64(band.Min.X+12), float64(band.Min.Y+5), 13, headC)
			tail := fmt.Sprintf("%d / %d 배움", held, len(s.traits))
			if s.deputy {
				tail = fmt.Sprintf("%d개", len(s.traits))
			}
			g.label(clip, tail, float64(band.Max.X-12)-g.width(tail, 11), float64(band.Min.Y+7), 11, subC)
			for c := 1; c < nc; c++ {
				x := float32(band.Min.X + c*cw)
				rect(clip, x, float32(band.Min.Y+boardBandH), 1, float32(band.Dy()-boardBandH-4), color.NRGBA{R: 226, G: 182, B: 93, A: 34})
			}
			for c := range nc {
				x0, ty, last := band.Min.X+c*cw+8, band.Min.Y+boardBandH, -1
				x := x0
				for _, e := range cells[i][c] {
					_, sub := g.traitSlot(e.id)
					gap := tagGap
					if last >= 0 && sub != last {
						gap += 8
					}
					last = sub
					tw := g.traitTagW(e, cw-16)
					if x > x0 && x+gap+tw > x0+cw-8 {
						x, ty = x0, ty+touchH
					} else if x > x0 {
						x += gap
					}
					id := e.id
					x += g.traitTag(clip, x, ty, e, cw-16, e.id == pick, func() { choose(id) })
				}
			}
			if len(s.traits) == 0 && s.empty != "" {
				g.label(clip, s.empty, float64(band.Min.X+12), float64(band.Min.Y+boardBandH+12), 12, faintInk)
			}
		}
		y += hs[i] + 8
	}
	g.buttonClip = image.Rectangle{}
	if steps > 0 {
		fit := max(1, body.Dy()/shelfStep)
		g.tableBar(dst, l, image.Rect(r.Max.X-tableBarW, body.Min.Y, r.Max.X, body.Max.Y), fit, fit+steps)
		g.endScroll(area)
	}
}

// deputyShelves are the traits the leader's living deputy holds, filed as the shelves 부관 고유 and 부관 병종.
func (g *Game) deputyShelves(of *core.Character) []shelf {
	if of.Deputy == "" {
		return nil
	}
	dep := g.officer(g.S.View(), of.Deputy)
	if dep == nil || dep.Dead {
		return nil
	}
	have := slices.Clone(dep.Learned)
	if dep.TraitsOverride != nil {
		have = append(have, *dep.TraitsOverride...)
	}
	out := []shelf{{head: "부관 고유", sub: g.name(dep.ID), deputy: true, empty: "고유 특성이 없습니다"}, {head: "부관 병종", sub: g.className(dep.Class), deputy: true, empty: "병종 특성이 없습니다"}}
	for _, e := range g.traitCatalog(dep.Def, dep.Class, nil, have) {
		if !e.have {
			continue
		}
		switch e.group {
		case "고유":
			out[0].traits = append(out[0].traits, e)
		case "병종":
			out[1].traits = append(out[1].traits, e)
		}
	}
	return out
}
