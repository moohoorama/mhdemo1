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

// officerPairRow is officerRow in a pair: the deputy's row is set in under the leader's, joined to the leader's face
// by a hook, the face and the text smaller, the row as tall as the others.
func (g *Game) officerPairRow(dst *ebiten.Image, o core.Observation, rr image.Rectangle, c core.Character, kind pairKind, picked bool, note string, noteC color.Color) {
	if kind != pairDeputy {
		g.officerRow(dst, o, rr, c, picked, note, noteC)
		return
	}
	g.officerGround(dst, o, rr, c.ID, picked)
	g.pairHook(dst, rr, 1, rr.Min.X+32)
	x, y := float64(rr.Min.X+50), float64(rr.Min.Y)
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

// pairHook draws the hook that joins a deputy's row rr to the leader's face above it: frame 0 for a row 48 high, 1 for
// one 56 high, its line at x and starting 8 above the row, where the leader's face ends.
func (g *Game) pairHook(dst *ebiten.Image, rr image.Rectangle, frame, x int) {
	g.drawUI(dst, "pair_hook", frame, float64(x), float64(rr.Min.Y-8), 1, depRim)
}
