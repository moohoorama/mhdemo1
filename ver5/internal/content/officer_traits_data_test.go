package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The traits, costs and stage settings the user decided on 2026-11-17, so that a later data edit does not quietly
// undo them.
func TestOfficerTraitDecisions(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)

	t.Run("each officer can learn their own traits", func(t *testing.T) {
		for id, traits := range map[string][]string{
			"liubei":   {"ambition", "benevolence"},
			"guanyu":   {"awe"},
			"zhangfei": {"arrogance"},
			"zhaoyun":  {"daring"},
			"mizhu":    {"fire_star"},
			"jianyong": {"cheer"},
			"sunqian":  {"swiftness", "even_hand", "lecture"},
			"mifang":   {"physical_ward", "first_aid"},
			"zhoucang": {"swim", "swiftness"},
			"liupi":    {"earth_boost"},
		} {
			for _, tr := range traits {
				assert.Contains(t, d.Characters[id].Learn, tr, "%s learns %s", id, tr)
			}
		}
	})

	t.Run("names, costs, prerequisites and effects", func(t *testing.T) {
		for _, c := range []struct {
			id, name string
			cost     int
			requires []string
			fx       map[string]float64
		}{
			{"ambition", "패기", 1000, nil, nil},
			{"hegemony", "패도", 1500, []string{"ambition"}, map[string]float64{"turn_buff:attack": 20, "turn_buff:mind": 20, "turn_buff:defense": 20, "turn_buff:agility": 20, "turn_buff:morale": 20}},
			{"awe", "위진화하", 1500, []string{"intimidate"}, map[string]float64{"crush": 1}},
			{"arrogance", "안하무인", 1500, []string{"roar"}, map[string]float64{"scorn": .5}},
			{"daring", "일신시담", 1500, []string{"lone_warrior"}, map[string]float64{"lone": .1}},
			{"fire_star", "화덕성군", 1500, nil, map[string]float64{"immune:fire": 1}},
			{"cheer", "호인", 1200, nil, map[string]float64{"aura_buff:morale": 20}},
			{"benevolence", "용인술", 700, []string{"deputy_appoint"}, map[string]float64{"deputy_plus": 10}},
			{"even_hand", "지균", 1200, nil, map[string]float64{"aura_buff:agility": 20}},
			{"lecture", "강론", 1000, nil, map[string]float64{"aura_mana": .1}},
			{"physical_ward", "물리피해감소", 1500, nil, map[string]float64{"physical_ward": .2}},
			{"hold_ground", "진지고수", 1000, nil, map[string]float64{"hold_ground": .3}},
			{"shield_art", "방패술", 1000, nil, map[string]float64{"ranged_defense": .3}},
			{"ranged_ward", "원거리피해감소", 1500, nil, map[string]float64{"ranged_ward": .5}},
			{"formation_guard", "밀집대형", 700, nil, map[string]float64{"formation_defense": .04}},
			{"castle_footing", "성내지형보조", 500, nil, map[string]float64{"castle_factor": .05}},
			{"water_footing", "물지형보조", 500, nil, map[string]float64{"wet_factor": .05}},
			{"swiftness", "신속", 1000, nil, map[string]float64{"haste": 2}},
			{"swim", "수영", 1500, nil, map[string]float64{"swim_factor": .1, "ward:water": .5}},
			{"mountain_footing", "산악지형보조", 500, nil, map[string]float64{"ambush_factor": .05}},
			{"terrain_mend", "지형정비", 1000, nil, nil},
		} {
			tr, ok := d.Traits[c.id]
			require.True(t, ok, c.id)
			assert.Equal(t, c.name, tr.Name, c.id)
			assert.Equal(t, c.cost, tr.Cost, c.id)
			assert.ElementsMatch(t, c.requires, tr.Requires, c.id)
			if c.fx != nil {
				assert.Equal(t, c.fx, tr.Effects, c.id)
			}
		}
	})

	t.Run("조조 holds planned traits at their assigned levels", func(t *testing.T) {
		cao := d.Characters["caocao"]
		assert.NotContains(t, cao.Traits, "ambition")
		assert.Equal(t, map[string]int{"civil_martial": 10, "ambition": 15, "feint": 20, "hegemony": 30}, cao.TraitAt)
	})

	t.Run("spells: 응급처치 10, 지형정비 3x3 for 20, no 도발", func(t *testing.T) {
		assert.Equal(t, 10, d.Skills["first_aid"].Cost)
		assert.Equal(t, ModeSelf, d.Skills["first_aid"].Mode)
		m := d.Skills["terrain_mend"]
		assert.Equal(t, "clear_marks", m.Effect)
		assert.Equal(t, ShapeSquare, m.Shape)
		assert.Equal(t, 20, m.Cost)
		assert.Contains(t, d.Classes["minister"].Pool, "terrain_mend", "상서 learns 지형정비")
		assert.NotContains(t, d.Skills, "provoke")
		assert.NotContains(t, d.Traits, "provoke_prep")
	})

	t.Run("six difficulties share hard growth rate with combat and hidden biases", func(t *testing.T) {
		require.Len(t, d.Rules.Difficulties, 6)
		assert.Equal(t, 0.15, d.Rules.JoinShiftFixed)
		want := []struct {
			id, name                  string
			shift                     float64
			xp, dealt, taken, hitBias int
			luckBias, smartAI         bool
		}{
			{"casual", "쉬움", -0.3, 80, 120, 80, 15, true, false},
			{"easy", "일반", -0.15, 80, 110, 90, 10, true, false},
			{"normal", "어려움", 0, 80, 0, 0, 0, true, false},
			{"hard", "매우 어려움", 0.15, 80, 0, 0, 0, false, false},
			{"extreme1", "극한 1", 0, 80, 0, 0, 0, true, true},
			{"extreme2", "극한 2", 0.15, 80, 0, 0, 0, false, true},
		}
		for i, w := range want {
			v := d.Rules.Difficulties[i]
			assert.Equal(t, w.id, v.ID)
			assert.Equal(t, w.name, v.Name)
			assert.Equal(t, w.shift, v.EnemyShift, w.id)
			assert.Equal(t, w.xp, v.XPPct, w.id)
			assert.Equal(t, w.dealt, v.DealtPct, w.id)
			assert.Equal(t, w.taken, v.TakenPct, w.id)
			assert.Equal(t, w.hitBias, v.HitBias, w.id)
			assert.Equal(t, w.luckBias, v.LuckBias, w.id)
			assert.Equal(t, w.smartAI, v.SmartAI, w.id)
		}
	})

	t.Run("water, fords and wet patches are wet", func(t *testing.T) {
		wet := 0
		for _, g := range d.Grounds {
			if g.Wet {
				wet++
			}
		}
		assert.Equal(t, 2, wet, "water and the ford")
		assert.True(t, d.States[d.Rules.CritMarks["water"]].Wet, "the wet patch a water spell leaves")
	})

	t.Run("연주 (B19): every enemy attacks from the start", func(t *testing.T) {
		st := d.Stages[d.StageIndex("B19")]
		for _, sp := range st.Enemies {
			assert.Equal(t, "assault", sp.Policy, sp.Character)
		}
		for _, ev := range st.Events {
			for _, a := range ev.Do {
				assert.NotEqual(t, "ai", a.Kind, "no event turns them to the attack later (%s)", ev.ID)
			}
		}
	})
}

func TestRuffianLineTeachesMountainFooting(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.Contains(t, d.Classes["ruffian"].Pool, "mountain_footing")
	assert.Contains(t, d.Classes["outlaw"].AllPool(), "mountain_footing", "유벽 learns it through his class")
}

func TestFazhengLearnsMountainFooting(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.Contains(t, d.Characters["fazheng"].Traits, "mountain_footing")
	assert.Contains(t, d.Characters["fazheng"].Learn, "mountain_footing")
}

func TestLifeStealIsAvailableToPugilistAndOutlaw(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.InDelta(t, .1, d.Traits["drain"].Effects[FxLifeSteal], 1e-9)
	assert.Contains(t, d.Classes["pugilist"].Pool, "drain")
	assert.Contains(t, d.Classes["outlaw"].Pool, "drain")
}
