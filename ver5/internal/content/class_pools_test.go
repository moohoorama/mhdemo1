package content

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestClassPoolTraitsAreLearnable(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	for class, c := range d.Classes {
		if c.Deprecated {
			continue
		}
		for _, trait := range c.Pool {
			if tr, ok := d.Traits[trait]; !ok || tr.Cost < 1 {
				t.Errorf("%s teaches %s, which is not learnable", class, trait)
			}
		}
	}
	for _, class := range []string{"staff_officer", "orator", "clerk"} {
		if !slices.Contains(d.Classes[class].Pool, "deputy_appoint") {
			t.Errorf("%s cannot learn deputy_appoint", class)
		}
	}
}

func TestEveryLearnableSkillTraitOpensASkill(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	opens := map[string]bool{}
	for _, s := range d.Skills {
		for _, trait := range s.Requires {
			opens[trait] = true
		}
	}
	for _, trait := range []string{"guard_prep", "brace_prep", "first_aid", "focus", "spirit_prep", "inspire_prep", "extend_prep", "stance_prep",
		"ambition", "snipe_prep", "aim_prep", "fire_arrow_art"} {
		if !opens[trait] {
			t.Errorf("trait %s opens no skill", trait)
		}
	}
}

// A deprecated class stays in the data only so the classes above it keep its pool: no officer, spawn or
// promotion may lead into it.
func TestDeprecatedClassesAreOutOfUse(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	for id, c := range d.Classes {
		if !c.Deprecated {
			continue
		}
		for cid, ch := range d.Characters {
			if ch.Class == id {
				t.Errorf("%s serves as deprecated %s", cid, id)
			}
		}
		for from, f := range d.Classes {
			if slices.Contains(f.Promotes, id) {
				t.Errorf("%s promotes into deprecated %s", from, id)
			}
		}
		for _, s := range d.Stages {
			b, _ := json.Marshal(s)
			if strings.Contains(string(b), `"Class":"`+id+`"`) {
				t.Errorf("stage %s spawns a deprecated %s", s.ID, id)
			}
		}
	}
}
