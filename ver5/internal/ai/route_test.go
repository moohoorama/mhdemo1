package ai

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
)

// riverTiles is the mini map with a river down column x, open only at the rows in fords.
func riverTiles(x int, fords ...int) []string {
	rows := make([]string, 8)
	for y := range rows {
		cells := make([]string, 12)
		for i := range cells {
			cells[i] = "g--"
		}
		open := false
		for _, f := range fords {
			open = open || f == y
		}
		if !open {
			cells[x] = "w--"
		}
		rows[y] = strings.Join(cells, "")
	}
	return rows
}

// moveUnit puts a unit at (x, y) and returns the restored engine.
func moveUnit(t *testing.T, e *core.Engine, id string, x, y int) *core.Engine {
	snap := e.Snapshot()
	for i := range snap.Units {
		if snap.Units[i].ID == id {
			snap.Units[i].X, snap.Units[i].Y = x, y
		}
	}
	e, err := core.Restore(e.Data(), snap)
	require.NoError(t, err)
	return e
}

func TestPlanFollowsTheWholeWalk(t *testing.T) {
	t.Run("farthest is the last cell of the way a move reaches", func(t *testing.T) {
		way := []content.Point{{X: 1}, {X: 2}, {X: 3}, {X: 4}}
		options := []core.Command{{Kind: "move", X: 1}, {Kind: "move", X: 3}, {Kind: "move", X: 3, Y: 1}, {Kind: "wait"}}
		p, ok := farthest(way, options)
		assert.True(t, ok)
		assert.Equal(t, content.Point{X: 3}, p)
		_, ok = farthest(way, []core.Command{{Kind: "wait"}})
		assert.False(t, ok, "no move reaches the way")
	})

	t.Run("a march goes around a held pass when an open ford is cheaper", func(t *testing.T) {
		goal := content.Point{X: 1, Y: 0}
		e := battle(t, func(s *content.Stage) {
			s.Tiles = riverTiles(6, 0, 7)
			s.Enemies[0].X, s.Enemies[0].Y = 9, 1
			s.Enemies[0].Policy, s.Enemies[0].Goal = "march", &goal
		})
		e = moveUnit(t, e, "hero", 6, 0)    // defenders hold the near ford together
		e = moveUnit(t, e, "archer1", 5, 0) // stacked +6/+4 cost exceeds detouring by the far ford
		for i := 0; i < 2; i++ {
			enemyTurn(t, e)
		}
		b := unit(e, "boss")
		assert.Greater(t, b.Y, 3, "it walks the long way by the far ford instead of forcing a defended pass")
		for i := 0; i < 4; i++ {
			enemyTurn(t, e)
		}
		b = unit(e, "boss")
		assert.Less(t, b.X, 6, "and gets across")
	})

	t.Run("planCost charges +6 on an enemy cell and +4 per enemy in 8 surrounding cells", func(t *testing.T) {
		e := battle(t, func(s *content.Stage) {
			s.Tiles = riverTiles(11) // open grassland across x=0..10
			s.Enemies[0].X, s.Enemies[0].Y = 10, 4
		})
		e = moveUnit(t, e, "hero", 5, 4)
		e = moveUnit(t, e, "archer1", 5, 5)
		o := e.Observe()
		boss := unit(e, "boss")
		cost := planCost(e, o, boss)
		assert.Equal(t, 0, cost(content.Point{X: 8, Y: 4}), "far from opponents")
		assert.Equal(t, 4, cost(content.Point{X: 4, Y: 3}), "diagonal to 1 opponent (8-way)")
		assert.Equal(t, 8, cost(content.Point{X: 4, Y: 4}), "adjacent/diagonal to 2 opponents")
		assert.Equal(t, 10, cost(content.Point{X: 5, Y: 4}), "occupied (+6) + 1 neighbor (+4)")
	})

	t.Run("a lone guard on a pass does not force a huge detour, but a dense cluster does", func(t *testing.T) {
		// 12x12 map: river at x=6, near ford at y=1, far ford at y=11 (20-step detour)
		makeLongRiver := func() []string {
			rows := make([]string, 12)
			for y := range rows {
				cells := make([]string, 12)
				for i := range cells {
					cells[i] = "g--"
				}
				if y != 1 && y != 11 {
					cells[6] = "w--"
				}
				rows[y] = strings.Join(cells, "")
			}
			return rows
		}
		goal := content.Point{X: 1, Y: 1}
		// Case 1: lone guard on near ford (6,1) -> +14 < 20 detour -> push straight through near ford!
		e1 := battle(t, func(s *content.Stage) {
			s.Width, s.Height = 12, 12
			s.Tiles = makeLongRiver()
			s.Enemies[0].X, s.Enemies[0].Y = 9, 1
			s.Enemies[0].Policy, s.Enemies[0].Goal = "march", &goal
		})
		e1 = moveUnit(t, e1, "hero", 6, 1)
		e1 = moveUnit(t, e1, "archer1", 0, 11)
		_, way1 := plan(e1, e1.Observe(), unit(e1, "boss"), []content.Point{goal})
		assert.Contains(t, way1, content.Point{X: 6, Y: 1}, "lone guard on bridge: push through instead of 20-cell detour")

		// Case 2: 2 guards clustered at (6,1) and (7,1) -> stacked cost > 20 detour -> detour via far ford (6,11)!
		e2 := battle(t, func(s *content.Stage) {
			s.Width, s.Height = 12, 12
			s.Tiles = makeLongRiver()
			s.Enemies[0].X, s.Enemies[0].Y = 9, 1
			s.Enemies[0].Policy, s.Enemies[0].Goal = "march", &goal
		})
		e2 = moveUnit(t, e2, "hero", 6, 1)
		e2 = moveUnit(t, e2, "archer1", 7, 1)
		_, way2 := plan(e2, e2.Observe(), unit(e2, "boss"), []content.Point{goal})
		assert.Contains(t, way2, content.Point{X: 6, Y: 11}, "clustered guards: route around via open far ford")
	})
}

// A lord whose victory goal is to reach an area walks there, even with a buff to cast and opponents
// a few cells off across a river that neither side can cross.
func TestAWalkerDoesNotStallBuffing(t *testing.T) {
	e := battleIn(t, func(d *content.Data) {
		s := &d.Stages[0]
		s.Tiles = riverTiles(2)
		s.Enemies[0].X, s.Enemies[0].Y = 5, 2
		s.Areas = append(s.Areas, content.Area{ID: 9, Rect: content.MapRect{X: 0, Y: 7, W: 2, H: 1}, Name: "south"})
		s.Victory = []content.Goal{{If: []string{"at:hero:9"}, Text: "reach"}}
		s.TurnLimit = 30 // time enough: the goal pulls only lightly
	})
	snap := e.Snapshot()
	for i := range snap.Characters {
		if snap.Characters[i].ID == "hero" {
			snap.Characters[i].Learned = append(snap.Characters[i].Learned, "mercy") // 보강·팔진: buffs
		}
	}
	for i := range snap.Units {
		if snap.Units[i].ID == "hero" {
			snap.Units[i].MP = 40
		}
	}
	e, err := core.Restore(e.Data(), snap)
	require.NoError(t, err)
	require.Contains(t, unit(e, "hero").Skills, "bolster")
	cast := false
	for i := 0; i < 200 && e.Observe().Phase == "battle"; i++ {
		c, err := Next(e)
		require.NoError(t, err)
		cast = cast || c.Kind == "skill" && c.Actor == "hero"
		if u := unit(e, c.Actor); u != nil && u.Faction == "ally" {
			t.Logf("r%d %s (%d,%d) %+v", e.Observe().Round, c.Actor, u.X, u.Y, c)
		}
		_, err = e.Apply(c)
		require.NoError(t, err)
	}
	assert.False(t, cast, "nobody can be struck across the river, so a buff is wasted")
	assert.Equal(t, "victory", e.Observe().Result)
	assert.LessOrEqual(t, e.Observe().Round, 3)
}

// A caster whose class prefers schemes (세객·종횡가, 곽도) puts its status spells before its fire while it can pay for one.
func TestASchemerCastsStatusSpellsFirst(t *testing.T) {
	cast := func(prefer string) []string {
		e := battleIn(t, func(d *content.Data) {
			boss := d.Characters["boss"]
			boss.Class = "mage"
			boss.Stats[2] = 95
			d.Characters["boss"] = boss
			mage := d.Classes["mage"]
			mage.Prefer = prefer
			d.Classes["mage"] = mage
			s := &d.Stages[0]
			s.Enemies[0].X, s.Enemies[0].Y, s.Enemies[0].Policy = 4, 2, "assault"
			s.Enemies[0].Traits, s.Enemies[0].Equipment = &[]string{"fire"}, &[]string{}
		})
		var kinds []string
		for round := 0; round < 2; round++ {
			_, err := e.Apply(core.Command{Kind: "end"})
			require.NoError(t, err)
			for i := 0; e.Observe().Turn == "enemy" && i < 100; i++ {
				c, err := Next(e)
				require.NoError(t, err)
				if c.Kind == "skill" && c.Actor == "boss" {
					kinds = append(kinds, e.Data().Skills[c.Skill].Kind)
				}
				_, err = e.Apply(c)
				require.NoError(t, err)
			}
		}
		return kinds
	}
	kinds := cast(content.KindStatus)
	require.NotEmpty(t, kinds)
	assert.NotContains(t, kinds, content.KindMagic)
}

// An ally standing on the cell the lord has to reach acts first this turn and steps off it.
func TestTheGoalCellIsCleared(t *testing.T) {
	e := battle(t, func(s *content.Stage) {
		s.Enemies[0].X, s.Enemies[0].Y = 11, 0
		s.Areas = append(s.Areas, content.Area{ID: 9, Rect: content.MapRect{X: 3, Y: 3, W: 1, H: 1}, Name: "gate"})
		s.Victory = []content.Goal{{If: []string{"at:hero:9"}, Text: "reach"}}
	})
	e = moveUnit(t, e, "archer1", 3, 3)
	o := e.Observe()
	require.Equal(t, "archer1", MovesFirst(e, o), "the ally on the goal cell goes before the lord")
	r := Rank(e, "archer1", Player, true)
	require.NotEmpty(t, r)
	assert.Equal(t, "move", r[0].Command.Kind)
	assert.NotEqual(t, content.Point{X: 3, Y: 3}, content.Point{X: r[0].Command.X, Y: r[0].Command.Y})
	_, err := e.Apply(r[0].Command)
	require.NoError(t, err)
	assert.Empty(t, MovesFirst(e, e.Observe()), "nobody stands on it any more")
}

func TestWakes(t *testing.T) {
	m := &content.Stage{Events: []content.BattleEvent{{Do: []content.Action{
		{Kind: "ai", Targets: []string{"pikes"}, Policy: "assault"},
		{Kind: "ai", Targets: []string{"guards"}, Policy: "hold"},
	}}}}
	assert.True(t, wakes(m, core.UnitView{Unit: core.Unit{ID: "f1", Group: "pikes", Faction: "enemy"}}), "an event sets its group going")
	assert.False(t, wakes(m, core.UnitView{Unit: core.Unit{ID: "f2", Group: "guards", Faction: "enemy"}}), "told to hold again only")
	assert.False(t, wakes(m, core.UnitView{Unit: core.Unit{ID: "f3", Faction: "enemy"}}), "named by no event")
}
