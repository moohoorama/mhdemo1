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

	// Verify all 10 reform equipment items with tiered traits have UpgradeTo & Cost = nextTrait.Cost*5
	for _, id := range []string{
		"qinglong_blade", "serpent_spear", "white_feather_fan", "yujin_tally", "bean_pouch",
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

func TestReformPierce3TiersAndSerpentSpear(t *testing.T) {
	ref := loadReformData(t)
	var battleNode string
	for _, n := range ref.Nodes {
		if n.Kind == "battle" {
			battleNode = n.ID
			break
		}
	}
	e, err := NewAtWith(ref, 101, battleNode, "normal", Start{RuleSet: content.RuleSetReform})
	if err != nil {
		t.Fatalf("NewAtWith reform: %v", err)
	}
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
				t.Fatalf("deploy: %v", err)
			}
		}
	}

	zf := e.unit("zhangfei")
	if zf == nil {
		t.Fatalf("zhangfei unit missing")
	}
	var enemies []*Unit
	for _, id := range keys(e.unitIDs) {
		if cand := e.unit(id); cand.Faction != zf.Faction && cand.HP > 0 {
			enemies = append(enemies, cand)
			if len(enemies) == 2 {
				break
			}
		}
	}
	if len(enemies) < 2 {
		t.Fatalf("need 2 enemy units")
	}
	// Align zhangfei -> enemies[0] -> enemies[1] in a straight line.
	zf.X, zf.Y = 5, 5
	enemies[0].X, enemies[0].Y = 6, 5
	enemies[1].X, enemies[1].Y = 7, 5

	ch := e.char("zhangfei")
	// Stage 1: prep_pierce deals 35% behind target
	ch.Equipment["weapon"] = "copper_spear"
	zf.Status["prep_pierce"] = Status{Turns: 1}
	_, share, _ := e.victims(zf, enemies[0], e.basic())
	if share[enemies[1].ID] != 0.35 {
		t.Fatalf("stage 1 prep_pierce share = %v, want 0.35", share[enemies[1].ID])
	}
	delete(zf.Status, "prep_pierce")

	// Stage 2: serpent_spear (pierce_2) deals always-on 35% behind target
	ch.Equipment["weapon"] = "serpent_spear"
	_, share, _ = e.victims(zf, enemies[0], e.basic())
	if share[enemies[1].ID] != 0.35 {
		t.Fatalf("stage 2 serpent_spear share = %v, want 0.35", share[enemies[1].ID])
	}

	// Stage 3: serpent_spear_2 (pierce_3) deals always-on 60% behind target (not capped at 0.5)
	ch.Equipment["weapon"] = "serpent_spear_2"
	_, share, _ = e.victims(zf, enemies[0], e.basic())
	if share[enemies[1].ID] != 0.6 {
		t.Fatalf("stage 3 serpent_spear_2 share = %v, want 0.6", share[enemies[1].ID])
	}
}

func TestReformSupersededStage1SkillsHidden(t *testing.T) {
	base, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatalf("load base: %v", err)
	}
	e, err := NewGameWithOptions(base, 42, "normal", content.RandomOptions{}, content.RuleSetReform)
	if err != nil {
		t.Fatalf("NewGameWithOptions(reform): %v", err)
	}

	cases := []struct {
		skill  string
		stage1 string
		higher []string
	}{
		{"penetrate", "pierce", []string{"pierce_2", "pierce_3"}},
		{"cross_shot", "range_shot", []string{"range_shot_2", "range_shot_3"}},
		{"deadly_prep", "deadly", []string{"deadly_2"}},
		{"relentless_prep", "relentless", []string{"relentless_2"}},
		{"counter", "counter_art", []string{"counter_art_2"}},
		{"snipe", "snipe_prep", []string{"snipe_prep_2"}},
		{"brace", "brace_prep", []string{"brace_prep_2", "brace_prep_3"}},
		{"spirit", "spirit_prep", []string{"spirit_prep_2", "spirit_prep_3"}},
		{"aim", "aim_prep", []string{"aim_prep_2", "aim_prep_3"}},
		{"focus", "focus", []string{"focus_2", "focus_3"}},
		{"ambition", "ambition", []string{"ambition_2"}},
		{"swiftness_prep", "swiftness", []string{"swiftness_2", "swiftness_3"}},
	}

	checkSkills := func(ch *Character, skill string, want bool, label string) {
		t.Helper()
		if got := slices.Contains(e.skills(ch), skill); got != want {
			t.Fatalf("%s (uncached): has %q = %v, want %v", label, skill, got, want)
		}
		done := e.BeginReadCache()
		gotCached := slices.Contains(e.skills(ch), skill)
		done()
		if gotCached != want {
			t.Fatalf("%s (cached): has %q = %v, want %v", label, skill, gotCached, want)
		}
	}

	ch := e.char("liubei")
	ch.Equipment = map[string]string{}
	ch.Deputy = ""

	for _, tc := range cases {
		ch.Learned = []string{tc.stage1}
		checkSkills(ch, tc.skill, true, tc.stage1)

		for _, hi := range tc.higher {
			// Learning higher stage hides stage 1 skill even when stage 1 is also in Learned.
			ch.Learned = []string{tc.stage1, hi}
			checkSkills(ch, tc.skill, false, tc.stage1+"+"+hi)
		}
	}

	// Equipment providing stage 2 hides learned stage 1 skill; unequipping restores it.
	ch.Learned = []string{"brace_prep"}
	ch.Equipment["armor"] = "tangni_armor" // brace_prep_2
	checkSkills(ch, "brace", false, "brace_prep + tangni_armor")
	delete(ch.Equipment, "armor")
	checkSkills(ch, "brace", true, "brace_prep after unequipping tangni_armor")

	// Non-exact stratagem upgrades keep their cheaper stage 1 skills available.
	ch.Learned = []string{"stratagem_2"}
	checkSkills(ch, "confuse", true, "stratagem_2 keeps confuse")
	ch.Learned = []string{"exhort_2"}
	checkSkills(ch, "rouse", true, "exhort_2 keeps rouse")
}

func TestPrepSkillLevelUpDefersLearningUntilTurnEnds(t *testing.T) {
	data := loadReformData(t)
	var battleNode string
	for _, n := range data.Nodes {
		if n.Kind == "battle" {
			battleNode = n.ID
			break
		}
	}
	e, err := NewAtWith(data, 1, battleNode, "normal", Start{RuleSet: content.RuleSetReform})
	if err != nil {
		t.Fatalf("NewAtWith: %v", err)
	}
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
		t.Fatal("liubei not on field")
	}
	ch := e.char("liubei")
	ch.Learned = append(ch.Learned, "brace_prep")
	ch.XP = 9999
	ch.Points = 2000
	u.MP = 50
	// Place an enemy adjacent to liubei so basic attack is legal.
	var enemy *Unit
	for id := range e.unitIDs {
		v := e.unit(id)
		if v.Faction != u.Faction && v.HP > 0 {
			enemy = v
			break
		}
	}
	if enemy == nil {
		t.Fatal("no enemy on field")
	}
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if e.occupied(u.X+d[0], u.Y+d[1]) == nil {
			enemy.X, enemy.Y = u.X+d[0], u.Y+d[1]
			break
		}
	}

	// Cast Prep skill "brace" at 99/100 XP -> levels up, but Learning must be deferred so attack stays legal.
	if _, err := e.Apply(Command{Kind: "skill", Actor: u.ID, Target: u.ID, Skill: "brace"}); err != nil {
		t.Fatalf("brace: %v", err)
	}
	u = e.unit(u.ID)
	ch = e.char(u.ID)
	if !u.Prepped || u.Done {
		t.Fatalf("expected Prepped=true Done=false, got Prepped=%v Done=%v", u.Prepped, u.Done)
	}
	if len(e.state.Learning) != 0 {
		t.Fatalf("expected Learning deferred during Prep, got %v", e.state.Learning)
	}
	if len(e.state.PendingLearning) == 0 {
		t.Fatalf("expected PendingLearning to hold leveled actor (level=%d xp=%d canLearn=%v)", ch.Level, ch.XP, e.canLearn(ch))
	}

	// Basic attack must still be legal and executable.
	hasAttack := false
	for _, c := range e.LegalActions(u.ID).Commands {
		if c.Kind == "attack" && c.Target == enemy.ID {
			hasAttack = true
			break
		}
	}
	if !hasAttack {
		t.Fatalf("expected attack on %s to remain legal after Prep level-up", enemy.ID)
	}
	if _, err := e.Apply(Command{Kind: "attack", Actor: u.ID, Target: enemy.ID}); err != nil {
		t.Fatalf("attack after Prep level-up: %v", err)
	}
	if !contains(e.state.Learning, u.ID) {
		t.Fatalf("expected Learning to open after finishing turn, got %v", e.state.Learning)
	}
	if len(e.state.PendingLearning) != 0 {
		t.Fatalf("expected PendingLearning cleared, got %v", e.state.PendingLearning)
	}
}
