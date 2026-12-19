package core

import (
	"slices"

	"srpg/internal/content"
)

// rulesV5 is the rules version of the saves made before the ver6 growth reform; RestoreChanged carries them over
// once (migrateV6) and they come back as RulesVersion.
const rulesV5 = "rules-15"

// migrateV6 carries a ver5 save (rulesV5) over to the ver6 growth rules, once, for its party and the officers
// away (rules-systems.md 12.2절): a class the reform moved is taken down to what the level reaches, learned traits
// the data dropped turn into what they merged into (content.Migration) or are paid back, as are those only
// equipment gives now and the line's free trait learned before, and each player officer gets the trait points one
// level started with (P × level instead of P × (level − 1)). A trait lost is paid back at the larger of its old
// cost and Rules.LearnCost.
func migrateV6(d *content.Data, s *State) {
	removed := d.Migration.Removed
	for _, o := range append(pointers(s.Characters), pointers(s.Away)...) {
		def, ok := d.Characters[o.Def]
		if !ok {
			continue
		}
		migrateV6Class(d, o, def)
		free := d.FreeTrait(o.Class)
		kept := []string{}
		stays := func(x string) bool {
			_, gone := removed[x]
			return !gone && d.Traits[x].Cost > 0
		}
		held := func(id string) bool {
			return id == free || d.HasTraitOrHigher(kept, id) || slices.ContainsFunc(o.Learned, func(x string) bool {
				return stays(x) && d.HasTraitOrHigher([]string{x}, id)
			})
		}
		for _, x := range o.Learned {
			to, gone := removed[x]
			t, ok := d.Traits[x]
			switch {
			case gone && to != "" && d.Traits[to].Cost > 0 && !held(to):
				kept = append(kept, to)
			case gone || ok && t.Cost <= 0 || x == free:
				o.Points += max(d.Migration.OldCost[x], d.Rules.LearnCost)
			case ok && !slices.Contains(kept, x):
				kept = append(kept, x)
			}
		}
		o.Learned = kept
		if o.TraitsOverride != nil {
			var own []string
			for _, x := range *o.TraitsOverride {
				if to, gone := removed[x]; gone {
					x = to
				}
				if x != "" && !slices.Contains(own, x) {
					own = append(own, x)
				}
			}
			*o.TraitsOverride = own
		}
		if !o.Temp && def.Playable {
			o.Points += d.Rules.PointsPerLevel
		}
	}
}

// migrateV6Class puts an officer of the dropped 전차대 on his own line again and takes one whose class is now of a
// higher tier than his level reaches (장창병 under 40) down to the class that level reaches.
func migrateV6Class(d *content.Data, o *Character, def content.Character) {
	cl, ok := d.Classes[o.Class]
	if !ok {
		if _, ok := d.Classes[def.Class]; ok {
			o.Class = d.PromotedAt(o.Def, def.Class, o.Level)
		}
		return
	}
	if lv := d.Rules.PromoteLevels; cl.Tier > 0 && cl.Tier <= len(lv) && o.Level < lv[cl.Tier-1] {
		o.Class = d.PromotedAt(o.Def, o.Class, o.Level)
	}
}
