package content

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOfficerOwnedTraitPrerequisites(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, officer := range d.Characters {
		t.Run(id, func(t *testing.T) {
			for i, trait := range officer.Traits {
				level := i*d.Rules.TraitPlanStep + 1
				for _, pre := range d.Traits[trait].Requires {
					if lowerStageOf(d, pre, trait) {
						continue
					}
					found := d.HasTraitOrHigher(officer.Traits[:i], pre)
					for _, plan := range d.Classes[officer.Class].Plan {
						found = found || d.HasTraitOrHigher([]string{plan.Trait}, pre) && plan.Level <= level
					}
					assert.True(t, found, "%s (level %d) requires %s learned first", trait, level, pre)
				}
			}
		})
	}
}

func TestOfficerPlannedTraitPrerequisites(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, officer := range d.Characters {
		t.Run(id, func(t *testing.T) {
			if officer.Class == "" {
				return
			}
			reported := map[string]bool{}
			for level := 1; level <= 99; level++ {
				class := d.PromotedAt(id, officer.Class, level)
				traits := d.PlannedTraits(id, class, level, nil)
				for _, trait := range traits {
					for _, pre := range d.Traits[trait].Requires {
						key := trait + ">" + pre
						if !reported[key] && !lowerStageOf(d, pre, trait) && !d.HasTraitOrHigher(traits, pre) {
							reported[key] = true
							t.Errorf("level %d class %s trait %s requires %s", level, class, trait, pre)
						}
					}
				}
			}
		})
	}
}

func TestClassPlannedTraitPrerequisites(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, class := range d.Classes {
		if class.Deprecated {
			continue
		}
		t.Run(id, func(t *testing.T) {
			for _, item := range class.Plan {
				for _, pre := range d.Traits[item.Trait].Requires {
					found := false
					for _, earlier := range class.Plan {
						found = found || earlier.Trait == pre && earlier.Level <= item.Level
					}
					assert.True(t, found, "level %d trait %s requires %s at the same or earlier level", item.Level, item.Trait, pre)
				}
			}
		})
	}
}

func TestXiaopeiCaoMainArrival(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	st := d.Stages[d.StageIndex("B15")]
	var arrival *BattleEvent
	for i := range st.Events {
		if st.Events[i].ID == "cao-main" {
			arrival = &st.Events[i]
			break
		}
	}
	require.NotNil(t, arrival)
	assert.Contains(t, arrival.If, "round>=4")
	assert.Contains(t, arrival.If, "defeated:xiahoudun")
	assert.Contains(t, arrival.If, "turnstart:ally")
	for _, action := range arrival.Do {
		for _, sp := range action.Spawns {
			assert.NotEqual(t, "troop_archer", sp.Character)
			assert.NotEqual(t, "xiahouyuan", sp.Character)
			assert.LessOrEqual(t, sp.Y, 11, "%s must arrive farther north", sp.Character)
		}
	}
}

// lowerStageOf reports whether pre is a lower stage of trait's own group: a plan may name a later stage alone.
func lowerStageOf(d *Data, pre, trait string) bool {
	return d.Traits[pre].Group != "" && d.TraitGroup(pre) == d.TraitGroup(trait)
}

// TestOfficerTraitsDoNotDuplicateOwnClass catches officers whose own Traits/Learn repeat a trait
// their own class already provides (AllPool or Plan), unless it is needed earlier as a prerequisite
// for another officer trait before the class Plan reaches it.
func TestOfficerTraitsDoNotDuplicateOwnClass(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, officer := range d.Characters {
		if officer.Template || officer.Class == "" {
			continue
		}
		cls, ok := d.Classes[officer.Class]
		if !ok {
			continue
		}
		ownPool := cls.AllPool()
		planLevel := map[string]int{}
		for _, p := range cls.Plan {
			if prev, exists := planLevel[p.Trait]; !exists || p.Level < prev {
				planLevel[p.Trait] = p.Level
			}
		}
		neededEarly := func(trait string) bool {
			traitIdx := slices.Index(officer.Traits, trait)
			for i, other := range officer.Traits {
				if slices.Contains(d.Traits[other].Requires, trait) {
					idx := i
					if traitIdx >= 0 && traitIdx < i {
						idx--
					}
					slotLv := idx*d.Rules.TraitPlanStep + 1
					pl, inPlan := planLevel[trait]
					if !inPlan || pl > slotLv {
						return true
					}
				}
			}
			return false
		}
		t.Run(id, func(t *testing.T) {
			for _, list := range []struct {
				name   string
				traits []string
			}{{"Traits", officer.Traits}, {"Learn", officer.Learn}} {
				for _, tr := range list.traits {
					_, inPlan := planLevel[tr]
					if !slices.Contains(ownPool, tr) && !inPlan {
						continue
					}
					if neededEarly(tr) {
						continue
					}
					t.Errorf("%s (%s) %s duplicates own-class trait %s", id, officer.Class, list.name, tr)
				}
			}
		})
	}
}

// TestClassPoolDoesNotDuplicateAncestors catches promoted classes whose own Pool repeats a trait
// already taught by a lower-tier class they promote from (Data.link inherits ancestor Pools automatically).
func TestClassPoolDoesNotDuplicateAncestors(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, cls := range d.Classes {
		if cls.Deprecated {
			continue
		}
		ancestors := map[string]bool{}
		var up func(string)
		up = func(target string) {
			for from, f := range d.Classes {
				if slices.Contains(f.Promotes, target) && !ancestors[from] {
					ancestors[from] = true
					up(from)
				}
			}
		}
		up(id)
		if len(ancestors) == 0 {
			continue
		}
		t.Run(id, func(t *testing.T) {
			for _, tr := range cls.Pool {
				for anc := range ancestors {
					if slices.Contains(d.Classes[anc].Pool, tr) {
						t.Errorf("%s (%s) Pool duplicates ancestor %s (%s) trait %s", id, cls.Name, anc, d.Classes[anc].Name, tr)
					}
				}
			}
		})
	}
}
