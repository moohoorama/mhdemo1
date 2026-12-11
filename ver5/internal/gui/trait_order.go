package gui

import (
	"slices"
	"sort"
)

// The trait shelves list what the officer has first, then what they may learn, then the rest; inside each of the three
// by kind (특기, 전법, 책략: the icon's shape) and in it by tone (the icon's colour).

var (
	kindOrder = []string{"talent", "tactic", "strategy"}
	toneOrder = []string{"attack", "guard", "move", "buff", "debuff", "craft", "heal"}
)

// traitRank is 0 for a held trait, 1 for one that can be learned now (prerequisites met and points enough: the green
// dashed chips), 2 for the rest.
func traitRank(e traitEntry) int {
	switch {
	case e.have:
		return 0
	case e.affordable:
		return 1
	}
	return 2
}

// sortTraits orders entries by rank, kind, tone, then cost and name.
func (g *Game) sortTraits(es []traitEntry) {
	sort.SliceStable(es, func(i, j int) bool {
		a, b := es[i], es[j]
		if ra, rb := traitRank(a), traitRank(b); ra != rb {
			return ra < rb
		}
		ka, ta := g.traitLook(a.id)
		kb, tb := g.traitLook(b.id)
		if ia, ib := slices.Index(kindOrder, ka), slices.Index(kindOrder, kb); ia != ib {
			return ia < ib
		}
		if ia, ib := slices.Index(toneOrder, ta), slices.Index(toneOrder, tb); ia != ib {
			return ia < ib
		}
		if a.cost != b.cost {
			return a.cost < b.cost
		}
		return g.traitName(a.id) < g.traitName(b.id)
	})
}

// chipGap is the space left of a chip and what divides it from the one before: none, a tone change, a kind change
// (a line) or a change of rank (a dashed line).
type chipGap struct {
	w    int
	line int // 0 none, 1 solid, 2 dashed
}

func (g *Game) chipGapBetween(a, b traitEntry) chipGap {
	if traitRank(a) != traitRank(b) {
		return chipGap{16, 2}
	}
	ka, ta := g.traitLook(a.id)
	kb, tb := g.traitLook(b.id)
	switch {
	case ka != kb:
		return chipGap{14, 1}
	case ta != tb:
		return chipGap{10, 0}
	}
	return chipGap{6, 0}
}

// chipSpot is where a chip of a flow goes: its line and x, and the divider before it when it starts no line.
type chipSpot struct {
	x, line int
	gap     chipGap
}

// chipFlow lays entries in lines between x0 and x1, a line broken where the next chip does not fit; the divider
// before a chip that starts a line is dropped. It gives the spots and the number of lines (at least one).
func (g *Game) chipFlow(es []traitEntry, x0, x1 int) ([]chipSpot, int) {
	spots := make([]chipSpot, len(es))
	x, line := x0, 0
	for i, e := range es {
		w := g.traitChipW(e)
		gap := chipGap{}
		if i > 0 {
			gap = g.chipGapBetween(es[i-1], e)
		}
		if x > x0 && x+gap.w+w > x1 {
			x, line, gap = x0, line+1, chipGap{}
		} else if x == x0 {
			gap = chipGap{}
		}
		x += gap.w
		spots[i] = chipSpot{x, line, gap}
		x += w
	}
	return spots, line + 1
}
