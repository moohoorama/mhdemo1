package core

import (
	"testing"

	"srpg/internal/content"
)

func TestNextTurnRecoveryMatchesTurnStart(t *testing.T) {
	for _, tc := range []struct {
		name    string
		turn    string
		terrain bool
		missing int
		traits  []string
		poison  int
		aura    bool
	}{
		{name: "open ground", turn: "ally", missing: 500},
		{name: "healing terrain", turn: "ally", terrain: true, missing: 500},
		{name: "traits and aura", turn: "ally", terrain: true, missing: 500, traits: []string{"focus", "regen_t", "heal_t"}, aura: true},
		{name: "recovery at cap", turn: "ally", terrain: true, missing: 1},
		{name: "full", turn: "ally", terrain: true, missing: 0},
		{name: "opposing turn", turn: "enemy", terrain: true, missing: 500},
		{name: "poison expires", turn: "ally", terrain: true, missing: 1, poison: 1},
		{name: "poison remains", turn: "enemy", terrain: true, missing: 1, poison: 1},
		{name: "cleanse", turn: "enemy", terrain: true, missing: 1, poison: 1, traits: []string{"calm"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, hero, _ := arena(t)
			e.state.Turn = tc.turn
			with(e, hero.ID, tc.traits...)
			if tc.terrain {
				setCell(e, hero.X, hero.Y, "gv-")
			}
			if tc.aura {
				ally := e.unit("archer1")
				ally.X, ally.Y = 5, 5
				with(e, ally.ID, "aura_t")
			}
			st := e.stats(hero)
			hero.HP, hero.MP = st.MaxHP-tc.missing, st.MaxMP-min(tc.missing, 50)
			if tc.poison > 0 {
				hero.Status["poison"] = Status{Turns: tc.poison}
			}
			before := encoded(e.Snapshot())
			predicted := e.NextTurnRecovery(hero.ID)
			if before != encoded(e.Snapshot()) {
				t.Fatal("recovery prediction changed the engine")
			}
			if predicted.TerrainHP != tc.terrain {
				t.Fatalf("terrain prediction %+v", predicted)
			}
			if tc.turn == hero.Faction {
				apply(t, e, Command{Kind: "end"})
			}
			r := apply(t, e, Command{Kind: "end"})
			hp, mp := 0, 0
			for _, event := range r.Events {
				if event.Actor != hero.ID {
					continue
				}
				switch event.Kind {
				case "recover-hp":
					hp += event.Amount
				case "recover-mp":
					mp += event.Amount
				}
			}
			if predicted.HP != hp || predicted.MP != mp {
				t.Fatalf("prediction %+v, actual HP +%d MP +%d", predicted, hp, mp)
			}
			if tc.missing == 0 && (predicted.HP != 0 || predicted.MP != 0) {
				t.Fatal("full unit predicts recovery")
			}
			if tc.name == "open ground" && (predicted.HP != 0 || predicted.MP != st.Recovery) {
				t.Fatalf("open ground prediction %+v, base MP recovery %d", predicted, st.Recovery)
			}
		})
	}
}

func TestNextTurnRecoveryForMissingOrDeadUnit(t *testing.T) {
	e, hero, _ := arena(t)
	hero.HP = 0
	for _, id := range []string{"unknown", hero.ID} {
		t.Run(id, func(t *testing.T) {
			if got := e.NextTurnRecovery(id); got != (RecoveryPreview{}) {
				t.Fatalf("unexpected recovery %+v", got)
			}
		})
	}
}

func TestCastleInteriorHasNoTerrainRecovery(t *testing.T) {
	e := battle(t)
	setCell(e, 8, 1, "i--")
	u := e.unit("hero")
	u.X, u.Y = 8, 1
	u.HP -= 20
	st := e.stats(u)
	predicted := e.NextTurnRecovery(u.ID)
	if predicted.TerrainHP || predicted.HP != 0 || predicted.MP != min(st.MaxMP, st.Recovery) {
		t.Fatalf("castle interior %+v", predicted)
	}
	apply(t, e, Command{Kind: "end"})
	hp, mp := e.unit("hero").HP, e.unit("hero").MP
	apply(t, e, Command{Kind: "end"})
	if e.unit("hero").HP != hp || e.unit("hero").MP != mp+predicted.MP {
		t.Fatal("castle interior HP or MP recovery differs")
	}
}

func TestNextTurnRecoveryFourArmies(t *testing.T) {
	e, hero, boss := arena(t)
	st := &e.data.Stages[e.state.Stage]
	st.Armies = []content.Army{
		{Faction: "shu", Name: "유비군", Ally: true},
		{Faction: "han", Name: "도겸군", Ally: true},
		{Faction: "gongsun", Name: "공손찬군", Ally: true},
		{Faction: "barbarian", Name: "장순군", Ally: false},
	}
	hero.Color = "shu"
	boss.Color = "barbarian"
	e.state.Army = "shu"
	hero.MP = 0
	predicted := e.NextTurnRecovery(hero.ID)
	if predicted.MP <= 0 {
		t.Fatalf("expected positive MP recovery on 4-army stage, got %+v", predicted)
	}
}

func TestBlockedOrMissedAttackStillGrantsHalfXP(t *testing.T) {
	e, hero, boss := arena(t)
	boss.Status["ward_physical"] = Status{Turns: 2}
	beforeXP := e.char(hero.Character).XP
	apply(t, e, Command{Kind: "attack", Actor: hero.ID, Target: boss.ID})
	got := e.char(hero.Character).XP - beforeXP
	want := e.missXPAmount(hero, boss, false)
	if got != want || got <= 0 {
		t.Fatalf("blocked attack XP = %d, want %d (>0)", got, want)
	}
}
