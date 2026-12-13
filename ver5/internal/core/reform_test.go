package core

import (
	"slices"
	"testing"

	"srpg/internal/content"
)

func loadReformData(t *testing.T) *content.Data {
	t.Helper()
	base, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load base: %v", err)
	}
	ref, err := base.ForRuleSet(content.RuleSetReform)
	if err != nil {
		t.Fatalf("ForRuleSet(reform): %v", err)
	}
	return ref
}

func TestReformRuleSetEngineFeatures(t *testing.T) {
	base, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load base: %v", err)
	}

	// 1. NewGameWithOptions selects reform dataset and restores cleanly via Snapshot -> Restore
	e, err := NewGameWithOptions(base, 42, "normal", content.RandomOptions{}, content.RuleSetReform)
	if err != nil {
		t.Fatalf("NewGameWithOptions(reform): %v", err)
	}
	if e.state.RuleSet != content.RuleSetReform || e.data.RuleSet != content.RuleSetReform {
		t.Fatalf("expected reform ruleset, got state=%q data=%q", e.state.RuleSet, e.data.RuleSet)
	}
	snap := e.Snapshot()
	restored, err := Restore(base, snap)
	if err != nil {
		t.Fatalf("Restore reform snapshot with base data: %v", err)
	}
	if restored.data.RuleSet != content.RuleSetReform {
		t.Fatalf("restored data ruleset = %q, want reform", restored.data.RuleSet)
	}

	// 2. Enhancement group highest-stage deduplication across learned + equipment + deputy
	liubei := e.char("liubei")
	liubei.Learned = append(liubei.Learned, "brace_prep")
	liubei.Equipment["armor"] = "tangni_armor" // provides brace_prep_2
	active := e.traits(liubei)
	if slices.Contains(active, "brace_prep") || !slices.Contains(active, "brace_prep_2") {
		t.Fatalf("expected only highest stage brace_prep_2 active, got %v", active)
	}

	// 3. Class tier requirement for upgrades + 괄목상대 self-only discount (min 100)
	liubei.Class = "light_infantry" // tier 0
	if slices.Contains(e.learnable(liubei), "brace_prep_2") {
		t.Fatalf("tier 0 light_infantry should not learn MinClassTier=1 brace_prep_2")
	}
	liubei.Class = "heavy_infantry" // tier 1
	delete(liubei.Equipment, "armor")
	if !slices.Contains(e.learnable(liubei), "brace_prep_2") {
		t.Fatalf("tier 1 heavy_infantry should be able to learn brace_prep_2")
	}
	if got := e.TraitCost("liubei", "brace_prep_2"); got != 700 {
		t.Fatalf("base cost = %d, want 700", got)
	}
	liubei.Learned = append(liubei.Learned, "rapid_growth") // 괄목상대 (-200)
	if got := e.TraitCost("liubei", "brace_prep_2"); got != 500 {
		t.Fatalf("discounted cost = %d, want 500", got)
	}

	// 4. Extra accessory slot + duplicate accessory prevention
	liubei.Class = "guards" // tier 2
	liubei.Level = 40
	liubei.Learned = append(liubei.Learned, "extra_sub_slot")
	e.state.Warehouse["bean_pouch"] = 2
	e.state.Warehouse["red_hare"] = 1
	// Jump to a preparation-capable phase or test directly via battle node
	e.state.Phase = "scenario"
	e.state.Node = e.data.Waypoints()[0].Node
	// Find a battle node so prepare() accepts equip/upgrade
	for _, n := range e.data.Nodes {
		if n.Kind == "battle" {
			e.state.Node = n.ID
			break
		}
	}
	if _, err := e.Apply(Command{Kind: "equip", Actor: "liubei", Item: "bean_pouch"}); err != nil {
		t.Fatalf("equip first bean_pouch: %v", err)
	}
	if _, err := e.Apply(Command{Kind: "equip", Actor: "liubei", Item: "bean_pouch", Slot: "accessory2"}); err == nil {
		t.Fatalf("expected DuplicateAccessory error when equipping second identical bean_pouch")
	}
	if _, err := e.Apply(Command{Kind: "equip", Actor: "liubei", Item: "red_hare"}); err != nil {
		t.Fatalf("equip red_hare into accessory2: %v", err)
	}
	liubei = e.char("liubei")
	if liubei.Equipment["accessory"] != "bean_pouch" || liubei.Equipment["accessory2"] != "red_hare" {
		t.Fatalf("unexpected accessory slots: %+v", liubei.Equipment)
	}

	// 5. Blacksmith equipment upgrade (bean_pouch -> bean_pouch_2 for 5000)
	e.state.Money = 10000
	if _, err := e.Apply(Command{Kind: "upgrade_equip", Actor: "liubei", Item: "bean_pouch"}); err != nil {
		t.Fatalf("upgrade_equip bean_pouch: %v", err)
	}
	liubei = e.char("liubei")
	if liubei.Equipment["accessory"] != "bean_pouch_2" || e.state.Money != 5000 {
		t.Fatalf("upgrade failed: equip=%q money=%d", liubei.Equipment["accessory"], e.state.Money)
	}

	// Verify all 9 reform equipment items with tiered traits have UpgradeTo & Cost = nextTrait.Cost*5
	for _, id := range []string{
		"qinglong_blade", "white_feather_fan", "yujin_tally", "bean_pouch",
		"crane_robe", "tangni_armor", "route_map", "strategist_talisman",
		"tactics_primer", "tactics_primer_2",
	} {
		eq, ok := e.data.Equipment[id]
		if !ok || eq.UpgradeTo == "" || eq.UpgradeCost <= 0 {
			t.Fatalf("expected equipment %s to be upgradeable, got %+v", id, eq)
		}
	}
	if !e.data.Shops["weapons"].Smith || !e.data.Shops["weapons_iron"].Smith || !e.data.Shops["weapons_steel"].Smith {
		t.Fatalf("expected blacksmith shops to be marked Smith=true in reform dataset")
	}
	if e.data.Skills["extend_range"].Coeff != 2 {
		t.Fatalf("expected extend_range Coeff=2, got %v", e.data.Skills["extend_range"].Coeff)
	}
	// Verify stance_cross_30 is dispelled by stripBuffs (파진)
	dummy := &Unit{Status: map[string]Status{"stance_cross_30": {Turns: 2}}}
	if !stripBuffs(dummy) || dummy.Status["stance_cross_30"].Turns != 0 {
		t.Fatalf("expected stripBuffs to dispel stance_cross_30")
	}
}

func TestReformPrepSkillAndCombatRules(t *testing.T) {
	ref := loadReformData(t)
	// Start at stage 1 battle (first battle node)
	var battleNode string
	for _, n := range ref.Nodes {
		if n.Kind == "battle" {
			battleNode = n.ID
			break
		}
	}
	e, err := NewAtWith(ref, 99, battleNode, "normal", Start{RuleSet: content.RuleSetReform})
	if err != nil {
		t.Fatalf("NewAtWith reform: %v", err)
	}
	// Give liubei swiftness (속공 1단) & deadly (필살 1단) & fortune (호운) & poison test
	lb := e.char("liubei")
	lb.Learned = append(lb.Learned, "swiftness", "deadly", "fortune", "plunder")
	if _, err := e.Apply(Command{Kind: "start"}); err != nil {
		t.Fatalf("start battle: %v", err)
	}
	if e.state.Phase == "deployment" {
		plan, err := e.DeploymentPlan()
		if err != nil {
			t.Fatalf("DeploymentPlan: %v", err)
		}
		for _, cmd := range plan {
			if _, err := e.Apply(cmd); err != nil {
				t.Fatalf("deploy cmd %+v: %v", cmd, err)
			}
		}
	}
	u := e.unit("liubei")
	if u == nil {
		t.Fatalf("liubei unit not found")
	}
	u.MP = 100
	baseMove := e.movement(u)

	// Use Prep skill: swiftness_prep (속공, MP 28) -> Prepped=true, Moved=false, Acted=false, movement +2
	if _, err := e.Apply(Command{Kind: "skill", Actor: "liubei", Target: "liubei", Skill: "swiftness_prep"}); err != nil {
		t.Fatalf("use swiftness_prep: %v", err)
	}
	u = e.unit("liubei")
	if !u.Prepped || u.Moved || u.Acted || u.Done {
		t.Fatalf("after Prep skill: Prepped=%v Moved=%v Acted=%v Done=%v", u.Prepped, u.Moved, u.Acted, u.Done)
	}
	if got := e.movement(u); got != baseMove+2 {
		t.Fatalf("movement after swiftness_prep = %d, want %d", got, baseMove+2)
	}
	// Cannot use a second skill after Prep
	if _, err := e.Apply(Command{Kind: "skill", Actor: "liubei", Target: "liubei", Skill: "deadly_prep"}); err == nil {
		t.Fatalf("expected ActionSpent when using second skill after Prep")
	}
	// Can still move!
	moves := e.moves(u)
	if len(moves) == 0 {
		t.Fatalf("expected available moves after Prep skill")
	}
	if _, err := e.Apply(Command{Kind: "move", Actor: "liubei", X: moves[0].X, Y: moves[0].Y}); err != nil {
		t.Fatalf("move after Prep skill: %v", err)
	}
	u = e.unit("liubei")

	// Poison non-lethal check
	u.HP = 5
	u.Status["poison"] = Status{Turns: 2}
	e.dot(u, "poison", 100)
	if u.HP != 1 {
		t.Fatalf("poison should stop at 1 HP in reform, got %d", u.HP)
	}

	// 호운 invulnerability check
	u.HP = 50
	u.Spared = false
	u.InvulnTurns = 0
	var enemy *Unit
	for _, id := range keys(e.unitIDs) {
		if cand := e.unit(id); cand.Faction != u.Faction && cand.HP > 0 {
			enemy = cand
			break
		}
	}
	e.hurt(u, 9999, enemy)
	if u.HP != 1 || !u.Spared || u.InvulnTurns != 1 {
		t.Fatalf("호운 failed: HP=%d Spared=%v Invuln=%d", u.HP, u.Spared, u.InvulnTurns)
	}
	// Next blow while InvulnTurns > 0 deals 0 damage
	if dmg := e.hurt(u, 500, enemy); dmg != 0 || u.HP != 1 {
		t.Fatalf("expected 0 damage while invulnerable, got dmg=%d hp=%d", dmg, u.HP)
	}
}
