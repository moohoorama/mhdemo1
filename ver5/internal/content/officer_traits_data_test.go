package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Settings the user decided on, so that a later data edit does not quietly undo them.
func TestOfficerTraitDecisions(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)

	t.Run("spells: 응급처치 10, 지형정비 3x3 for 20, no 도발", func(t *testing.T) {
		assert.Equal(t, 10, d.Skills["first_aid"].Cost)
		assert.Equal(t, ModeSelf, d.Skills["first_aid"].Mode)
		m := d.Skills["terrain_mend"]
		assert.Equal(t, "clear_marks", m.Effect)
		assert.Equal(t, ShapeSquare, m.Shape)
		assert.Equal(t, 20, m.Cost)
		assert.Contains(t, d.Characters["wuyi"].Learn, "terrain_mend", "오의 learns 지형정비 (ver6: 상서 풀에서 빠지고 고유 후보로)")
		assert.NotContains(t, d.Skills, "provoke")
		assert.NotContains(t, d.Traits, "provoke_prep")
	})

	t.Run("five difficulties share hard enemy shift and growth rate with combat and hidden biases", func(t *testing.T) {
		require.Len(t, d.Rules.Difficulties, 5)
		assert.Equal(t, 0.15, d.Rules.JoinShiftFixed)
		want := []struct {
			id, name         string
			shift            float64
			xp, dealt, taken int
			hitBias          float64
			luckBias         string
			smartAI          bool
		}{
			{"casual", "쉬움", 0.15, 80, 0, 40, 2.0 / 3.0, "both", false},
			{"easy", "일반", 0.15, 80, 0, 60, 1.0 / 3.0, "both", false},
			{"normal", "어려움", 0.15, 80, 0, 80, 0, "defense", false},
			{"hard", "매우 어려움", 0.15, 80, 0, 0, 0, "", false},
			{"extreme", "극한", 0.15, 80, 0, 0, 0, "", true},
		}
		for i, w := range want {
			v := d.Rules.Difficulties[i]
			assert.Equal(t, w.id, v.ID)
			assert.Equal(t, w.name, v.Name)
			assert.Equal(t, w.shift, v.EnemyShift, w.id)
			assert.Equal(t, w.xp, v.XPPct, w.id)
			assert.Equal(t, w.dealt, v.DealtPct, w.id)
			assert.Equal(t, w.taken, v.TakenPct, w.id)
			assert.InDelta(t, w.hitBias, v.HitBias, 1e-9, w.id)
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

// ver6: 산악지형보조는 난전으로 통합되었고(docs/ver6/rules-traits.md 2절), 흉적 계열은 응급치료를 가르친다(rules-systems.md 4.1절).
func TestRuffianLineTeachesFirstAid(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.NotContains(t, d.Traits, "mountain_footing")
	assert.Contains(t, d.Classes["ruffian"].Pool, "first_aid")
	assert.Contains(t, d.Classes["outlaw"].AllPool(), "first_aid", "유벽 learns it through his class")
	assert.Contains(t, d.Characters["yanyan"].Learn, "ambush_crit", "엄안: 산악지형보조 → 난전")
}

// ver6: 법정의 지형 특성은 지리활용(rules-systems.md 6.2절).
func TestFazhengLearnsTerrainUse(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.Contains(t, d.Characters["fazheng"].Traits, "terrain_use")
	assert.Contains(t, d.Characters["fazheng"].Learn, "terrain_use")
}

// ver6: 심공은 권사 풀, 의적 허저의 고유 후보(rules-systems.md 4.1·6.3절).
func TestLifeStealIsAvailableToPugilistAndOutlaw(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	assert.InDelta(t, .1, d.Traits["drain"].Effects[FxLifeSteal], 1e-9)
	assert.Contains(t, d.Classes["pugilist"].Pool, "drain")
	assert.Equal(t, "outlaw", d.Characters["xuchu"].Class)
	assert.Contains(t, d.Characters["xuchu"].Learn, "drain", "의적 허저")
}
