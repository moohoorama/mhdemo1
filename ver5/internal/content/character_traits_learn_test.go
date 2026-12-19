package content_test

import (
	"slices"
	"strings"
	"testing"

	"srpg/internal/content"
)

// TestOfficerLearnContainsTraitsAndTraitAt verifies that every named officer's Learn list
// (with the class pool) covers Traits ∪ TraitAt: each of them, or a lower stage of its group (the later stages are
// bought on top).
//
// Intent: whether an officer appears as an NPC or joins as a playable ally is decided by the
// scenario, not by the character definition itself. Managing all officers by the same rule—so
// every trait an officer can hold as an NPC (Traits, TraitAt) is also learnable in Learn—keeps
// character data consistent across scenarios and prevents playable allies from missing their
// own signature traits.
func TestOfficerLearnContainsTraitsAndTraitAt(t *testing.T) {
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load data: %v", err)
	}
	for id, c := range d.Characters {
		if strings.HasPrefix(id, "troop_") {
			continue
		}
		pool := append(slices.Clone(c.Learn), d.Classes[c.Class].AllPool()...)
		learns := func(tr string) bool {
			return slices.ContainsFunc(pool, func(l string) bool { return d.TraitGroup(l) == d.TraitGroup(tr) })
		}
		for _, tr := range c.Traits {
			if d.Traits[tr].Cost == 0 { // equipment-only traits may sit in an NPC plan but are never learned (ver6 D-212)
				continue
			}
			if !learns(tr) {
				t.Errorf("officer %s (%s): Traits contains %q, which is missing from Learn", id, c.Name, tr)
			}
		}
		for tr := range c.TraitAt {
			if !learns(tr) {
				t.Errorf("officer %s (%s): TraitAt contains %q, which is missing from Learn", id, c.Name, tr)
			}
		}
	}
}
