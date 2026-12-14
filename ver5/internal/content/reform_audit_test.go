package content_test

import (
	"slices"
	"testing"

	"srpg/internal/content"
)

// TestOfficerTraitsDataReformPlanAndNeeds audits the reform dataset so that:
//  1. Every class Plan trait belongs to that class's own lineage Pool/Traits/Learn (by enhancement Group),
//     respects MinClassTier <= class.Tier, satisfies ranged/melee/mounted Needs, and never duplicates
//     the same enhancement Group at the same Level.
//  2. Every named character's Traits and Learn satisfy ranged/melee/mounted Needs of their class.
func TestOfficerTraitsDataReformPlanAndNeeds(t *testing.T) {
	base, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load base data: %v", err)
	}
	d, err := base.ForRuleSet(content.RuleSetReform)
	if err != nil {
		t.Fatalf("load reform data: %v", err)
	}

	parents := map[string][]string{}
	for cid, cl := range d.Classes {
		for _, nxt := range cl.Promotes {
			parents[nxt] = append(parents[nxt], cid)
		}
	}
	var lineageGroups func(cid string, seen map[string]bool) map[string]bool
	lineageGroups = func(cid string, seen map[string]bool) map[string]bool {
		out := map[string]bool{}
		if seen[cid] {
			return out
		}
		seen[cid] = true
		cl := d.Classes[cid]
		for _, tid := range cl.AllPool() {
			out[d.TraitGroup(tid)] = true
		}
		for _, p := range parents[cid] {
			for g := range lineageGroups(p, seen) {
				out[g] = true
			}
		}
		return out
	}

	checkPhysicalNeeds := func(cl content.Class, tid string) string {
		tr := d.Traits[tid]
		ranged := cl.Attack == "ranged" || cl.Range >= 2
		mounted := cl.Terrain == "cavalry"
		for _, need := range tr.Needs {
			switch need {
			case content.NeedRanged:
				if !ranged {
					return "needs ranged"
				}
			case content.NeedMelee:
				if ranged {
					return "needs melee"
				}
			case content.NeedMounted:
				if !mounted {
					return "needs mounted"
				}
			}
		}
		return ""
	}

	for cid, cl := range d.Classes {
		groups := lineageGroups(cid, map[string]bool{})
		type lvlGroup struct {
			level int
			group string
		}
		seenLvlGroup := map[lvlGroup]string{}
		for _, p := range cl.Plan {
			tr, ok := d.Traits[p.Trait]
			if !ok {
				t.Errorf("class %s (%s) Plan Lv%d: unknown trait %q", cid, cl.Name, p.Level, p.Trait)
				continue
			}
			g := d.TraitGroup(p.Trait)
			if !groups[g] {
				t.Errorf("class %s (%s) Plan Lv%d: trait %q (%s) is not in class lineage Pool", cid, cl.Name, p.Level, p.Trait, tr.Name)
			}
			if tr.MinClassTier > cl.Tier {
				t.Errorf("class %s (%s, tier=%d) Plan Lv%d: trait %q (%s) requires MinClassTier=%d", cid, cl.Name, cl.Tier, p.Level, p.Trait, tr.Name, tr.MinClassTier)
			}
			if msg := checkPhysicalNeeds(cl, p.Trait); msg != "" {
				t.Errorf("class %s (%s) Plan Lv%d: trait %q (%s) %s", cid, cl.Name, p.Level, p.Trait, tr.Name, msg)
			}
			lg := lvlGroup{level: p.Level, group: g}
			if prev, dup := seenLvlGroup[lg]; dup {
				t.Errorf("class %s (%s) Plan Lv%d: duplicate group %q (%q and %q)", cid, cl.Name, p.Level, g, prev, p.Trait)
			}
			seenLvlGroup[lg] = p.Trait
		}
	}

	for id, ch := range d.Characters {
		if ch.Template || ch.Class == "" {
			continue
		}
		cl, ok := d.Classes[ch.Class]
		if !ok {
			continue
		}
		for _, tid := range slices.Concat(ch.Traits, ch.Learn) {
			if msg := checkPhysicalNeeds(cl, tid); msg != "" {
				t.Errorf("character %s (%s, class=%s): trait %q (%s) %s", id, ch.Name, ch.Class, tid, d.Traits[tid].Name, msg)
			}
		}
	}
}
