package content_test

import (
	"slices"
	"testing"

	"srpg/internal/content"
)

func TestTraitStagesAndRules(t *testing.T) {
	ref, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load data: %v", err)
	}
	if !ref.Rules.MagicHitByMorale || !ref.Rules.PoisonNonLethal || !ref.Rules.PlunderOnVictory || ref.Rules.MaxRangeExtend != 2 {
		t.Fatalf("rules flags not set: %+v", ref.Rules)
	}
	// Verify enhancement group helpers
	fam := ref.TraitFamily("brace_prep")
	if len(fam) != 3 || fam[0] != "brace_prep" || fam[1] != "brace_prep_2" || fam[2] != "brace_prep_3" {
		t.Fatalf("brace_prep family = %v", fam)
	}
	hi := ref.TraitHighest([]string{"brace_prep", "brace_prep_3", "brace_prep_2", "diagonal"})
	if !slices.Equal(hi, []string{"brace_prep_3", "diagonal"}) {
		t.Fatalf("TraitHighest = %v", hi)
	}
	// Verify no officer unique Learn duplicates its own class pool
	for cid, ch := range ref.Characters {
		if ch.Template || ch.Class == "" {
			continue
		}
		pool := ref.Classes[ch.Class].AllPool()
		for _, tid := range ch.Learn {
			if slices.Contains(pool, tid) {
				t.Errorf("officer %s (%s) duplicates class trait %s", cid, ch.Class, tid)
			}
		}
	}
	// Verify random mode works and includes high-cost band (2000/3000) without stage>=2 traits
	rnd := ref.ForRandom(content.RandomOptions{Seed: "테스트 시드", Enemies: true})
	for cid, ch := range rnd.Characters {
		if ch.Template {
			continue
		}
		for _, tid := range ch.Learn {
			tr, ok := rnd.Traits[tid]
			if !ok {
				t.Fatalf("random officer %s has unknown trait %s", cid, tid)
			}
			if tr.Stage >= 2 {
				t.Fatalf("random officer %s got upgraded stage trait %s (stage %d)", cid, tid, tr.Stage)
			}
		}
	}
}
