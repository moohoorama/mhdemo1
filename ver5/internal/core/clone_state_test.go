package core

import (
	"encoding/json"
	"testing"

	"srpg/internal/content"
)

func TestCloneStateMatchesJSONCopy(t *testing.T) {
	tr := []string{"physical_ward"}
	goal := content.Point{X: 3, Y: 4}
	moved := content.Point{X: 1, Y: 2}
	cp := State{
		Format: 1,
		Stage:  2,
		Flags:  map[string]int{"cp-flag": 1},
	}
	orig := State{
		Format:       1,
		Difficulty:   "hard",
		Random:       content.RandomOptions{Seed: "서주 용맹 관우", Enemies: true},
		Stage:        5,
		Round:        3,
		Characters:   []Character{{ID: "liubei", Learned: []string{"exhort"}, TraitsOverride: &tr, Equipment: map[string]string{"weapon": "copper_sword"}, Gifts: []string{"barley"}}},
		Away:         []Character{{ID: "guanyu", Learned: []string{"opening"}}},
		Units:        []Unit{{ID: "u1", Goal: &goal, MovedFrom: &moved, Status: map[string]Status{"speed": {Turns: 2, Value: 1}}, Items: map[string]int{"bean": 2}}},
		Inventory:    map[string]int{"bean": 3},
		Warehouse:    map[string]int{"barley": 4},
		Deployment:   []string{"liubei"},
		Executed:     map[string]bool{"ev1": true},
		Flags:        map[string]int{"f1": 1},
		PendingFlags: map[string]int{"pf1": 1},
		Fired:        map[string][]int{"ev2": {1, 3}},
		TileStates:   []TileState{{X: 2, Y: 3, State: "fire", Turns: 2}},
		Goals: &content.Goals{
			Victory: []content.Goal{{If: []string{"alldefeated:enemy"}, Text: "win"}},
			Defeat:  []content.Goal{{If: []string{"defeated:liubei"}, Text: "lose"}},
			Sub:     []content.Objective{{ID: "sub1", If: []string{"defeated:lubu"}, Reward: map[string]int{"barley": 1}}},
		},
		Choices:    map[string]string{"c1": "a"},
		Learning:   []string{"liubei"},
		Merit:      &Merit{XP: map[string]int{"liubei": 100}, From: map[string]int{"liubei": 5}, Spoils: map[string]int{"barley": 1}},
		Checkpoint: &cp,
		Guided:     map[string]bool{"gear": true},
	}

	got := cloneState(orig)
	want := copyOf(orig)
	gb, _ := json.Marshal(got)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Fatalf("cloneState != copyOf:\ngot:  %s\nwant: %s", gb, wb)
	}

	// Mutate clone and verify original is unaffected.
	got.Characters[0].Learned[0] = "mut"
	(*got.Characters[0].TraitsOverride)[0] = "mut"
	got.Characters[0].Equipment["weapon"] = "mut"
	got.Units[0].Goal.X = 99
	got.Units[0].Status["speed"] = Status{Turns: 9}
	got.Fired["ev2"][0] = 99
	got.Goals.Sub[0].Reward["barley"] = 99
	got.Merit.XP["liubei"] = 999
	got.Checkpoint.Flags["cp-flag"] = 99

	if orig.Characters[0].Learned[0] != "exhort" || (*orig.Characters[0].TraitsOverride)[0] != "physical_ward" ||
		orig.Characters[0].Equipment["weapon"] != "copper_sword" || orig.Units[0].Goal.X != 3 ||
		orig.Units[0].Status["speed"].Turns != 2 || orig.Fired["ev2"][0] != 1 ||
		orig.Goals.Sub[0].Reward["barley"] != 1 || orig.Merit.XP["liubei"] != 100 ||
		orig.Checkpoint.Flags["cp-flag"] != 1 {
		t.Fatal("mutating cloneState mutated original state")
	}
}
