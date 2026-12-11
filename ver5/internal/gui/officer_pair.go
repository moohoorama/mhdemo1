package gui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"srpg/internal/core"
)

// pairRoster puts each deputy right under their leader, leaving the rest in order; a deputy whose leader is not
// listed keeps their own place.
func pairRoster(roster []core.Character) []core.Character {
	listed := map[string]bool{}
	for _, c := range roster {
		listed[c.ID] = true
	}
	deputies := map[string]bool{}
	for _, c := range roster {
		if c.Deputy != "" && listed[c.Deputy] {
			deputies[c.Deputy] = true
		}
	}
	byID := map[string]core.Character{}
	for _, c := range roster {
		byID[c.ID] = c
	}
	out := make([]core.Character, 0, len(roster))
	for _, c := range roster {
		if deputies[c.ID] {
			continue
		}
		out = append(out, c)
		if c.Deputy != "" && listed[c.Deputy] {
			out = append(out, byID[c.Deputy])
		}
	}
	return out
}

// pairRowKind is how an officer's row sits in a leader and deputy pair of the roster.
func pairRowKind(roster []core.Character, c core.Character) pairKind {
	for _, l := range roster {
		if l.Deputy == c.ID && c.ID != "" {
			return pairDeputy
		}
	}
	if c.Deputy != "" {
		for _, d := range roster {
			if d.ID == c.Deputy {
				return pairLead
			}
		}
	}
	return pairNone
}

// officerPairRow is officerRow in a pair: the leader's row gets the pair's strip; the deputy's is set in under it with
// a hook line, the face and the text smaller, the row as tall as the others.
func (g *Game) officerPairRow(dst *ebiten.Image, o core.Observation, rr image.Rectangle, c core.Character, kind pairKind, picked bool, note string, noteC color.Color) {
	if kind != pairDeputy {
		g.officerRow(dst, o, rr, c, picked, note, noteC)
		rect(dst, float32(rr.Min.X), float32(rr.Min.Y), 4, float32(rr.Dy()), depRim)
		return
	}
	g.officerGround(dst, o, rr, c.ID, picked)
	rect(dst, float32(rr.Min.X), float32(rr.Min.Y), 4, float32(rr.Dy()), depRim)
	hook := float32(rr.Min.X + 22)
	rect(dst, hook, float32(rr.Min.Y), 1, float32(rr.Dy()/2), depRim)
	rect(dst, hook, float32(rr.Min.Y+rr.Dy()/2), 10, 1, depRim)
	x, y := float64(rr.Min.X+38), float64(rr.Min.Y)
	right := float64(rr.Max.X - 12)
	g.portrait(dst, c.ID, c.Class, x, y+13, 30)
	g.label(dst, g.name(c.ID), x+38, y+9, 14, ink)
	lv := fmt.Sprintf("Lv%d", c.Level)
	g.label(dst, lv, right-g.width(lv, 11), y+11, 11, muted)
	g.classRank(dst, c.Def, c.Class, c.Level, "", x+38, y+30, 11, muted)
	if note != "" {
		g.label(dst, note, right-g.width(note, 11), y+31, 11, noteC)
	}
}
