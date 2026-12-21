package gui

import (
	"slices"
	"sort"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

// traitEntry is one trait (or collapsed tiered enhancement group) an officer holds or could learn.
type traitEntry struct {
	id, group, requires string
	nextID              string // next enhancement stage id to buy when stage < maxStage (empty if single-tier or maxed)
	stage, maxStage     int    // current held stage (0..maxStage) and total stages in Group (0 for single-tier)
	cost                int
	have                bool
	learnable           bool // not maxed and next stage prerequisites & class tier met
	affordable          bool // learnable with the points the officer has (after 괄목상대 discount)
	idle                bool // held but doing nothing: the unit lacks what the trait needs
	deputy              bool // not held itself, but held by the officer's living deputy
	deputyStack         bool // deputy-held stat-increase trait that stacks with the leader's own
}

// traitStacksWithDeputy reports whether a trait's effect stacks when both leader and deputy hold it.
func traitStacksWithDeputy(t content.Trait) bool {
	for k := range t.Effects {
		if strings.HasPrefix(k, content.FxStatIncrease) {
			return true
		}
	}
	return false
}

var traitGroups = []string{"고유", "병종", "장비"}

func (g *Game) officerLearn(id string) []string {
	if c := g.officer(g.S.View(), id); c != nil {
		id = c.TraitDef()
	}
	return g.S.Data.Characters[id].Learn
}

// traitCatalog is every trait the officer def in class holds or may learn: their own, their class's and what their
// equipment teaches, the ones in have first. Tiered traits sharing a Group are collapsed into one entry showing the
// highest held stage (or stage 1 when unlearned) and the next upgrade stage.
func (g *Game) traitCatalog(def, class string, equip, have []string) []traitEntry {
	group := map[string]string{}
	add := func(ids []string, name string) {
		for _, id := range ids {
			if _, ok := g.S.Data.Traits[id]; ok {
				key := g.S.Data.TraitGroup(id)
				if group[key] == "" {
					group[key] = name
				}
			}
		}
	}
	add(g.officerLearn(def), "고유")
	add(g.S.Data.Classes[class].AllPool(), "병종")
	for _, eq := range equip {
		add(g.S.Data.Equipment[eq].Learn, "장비")
		add(g.S.Data.Equipment[eq].Traits, "장비")
	}
	add(have, "고유")
	out := make([]traitEntry, 0, len(group))
	for key, name := range group {
		fam := g.S.Data.TraitFamily(key)
		if len(fam) == 0 {
			continue
		}
		if len(fam) == 1 {
			id := fam[0]
			t := g.S.Data.Traits[id]
			req := make([]string, len(t.Requires))
			for i, q := range t.Requires {
				req[i] = g.traitName(q)
			}
			out = append(out, traitEntry{id: id, group: name, requires: strings.Join(req, " · "), cost: t.Cost, have: slices.Contains(have, id)})
			continue
		}
		// Tiered family: find highest held stage and next buyable stage
		bestStage := 0
		bestID := fam[0]
		for _, fid := range fam {
			if slices.Contains(have, fid) {
				if st := g.S.Data.TraitStage(fid); st > bestStage {
					bestStage = st
					bestID = fid
				}
			}
		}
		nextID := ""
		if bestStage < len(fam) {
			nextID = fam[bestStage]
		}
		costTarget := bestID
		if nextID != "" {
			costTarget = nextID
		}
		ct := g.S.Data.Traits[costTarget]
		req := make([]string, len(ct.Requires))
		for i, q := range ct.Requires {
			req[i] = g.traitName(q)
		}
		out = append(out, traitEntry{
			id:       bestID,
			nextID:   nextID,
			stage:    bestStage,
			maxStage: len(fam),
			group:    name,
			requires: strings.Join(req, " · "),
			cost:     ct.Cost,
			have:     bestStage > 0,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.have != b.have {
			return a.have
		}
		if a.group != b.group {
			return slices.Index(traitGroups, a.group) < slices.Index(traitGroups, b.group)
		}
		if a.cost != b.cost {
			return a.cost < b.cost
		}
		return g.traitName(a.id) < g.traitName(b.id)
	})
	return out
}

// canLearnNow tells whether officer id may spend points now: on the walk or in a preparation, or while a level-up
// left them waiting to learn.
func (g *Game) canLearnNow(id string) bool {
	if e := g.S.Engine; e != nil && e.CanLearn(id) {
		return true
	}
	return slices.ContainsFunc(g.learn, func(l core.Learner) bool { return l.ID == id })
}

// updateLearning turns a level-up's learning into the party window: an officer left with points to spend opens the
// window on their trait list, and closing the window ends the learning of everyone waiting.
func (g *Game) updateLearning() {
	if g.party.learning && !slices.Contains(g.overlays, "party") {
		for _, l := range g.learn {
			g.command(core.Command{Kind: "learn_close", Actor: l.ID})
		}
		g.party.learning = false
		g.learn = g.S.View().Learners
	}
	if len(g.learn) == 0 || g.party.learning || g.overlay() != "" || len(g.modals) > 0 || g.busy() {
		return
	}
	g.selected = g.learn[0].ID
	g.party.items, g.party.table, g.party.tab, g.party.trait, g.party.learning = false, false, 1, "", true
	g.overlays = append(g.overlays, "party")
	g.autoplay = false
}
