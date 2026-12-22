package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestRecruitLearning(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	for _, tc := range []struct {
		id    string
		order int
		plan  string
	}{
		{"guanping", 20, "side_strike"},
		{"zhoucang", 20, "swim"},
		{"chenzhen", 20, "guard_prep"},
		{"yiji", 22, "brace_prep_2 spread"},
		{"xushu", 24, "break_formation spread"},
		{"zhugeliang", 24, "eight_formation firecraft"},
		{"huojun", 27, "iron_lock castle_mind"},
		{"maliang", 29, "relief exhort ally_support"},
		{"masu", 29, "half_cost weaken weak_point"},
		{"weiyan", 29, "lone_warrior weak_point footwork"},
		{"huangzhong", 30, "volley pursuit swiftness"},
		{"jiangwan", 30, "guard_commission guard_commission_2 relief"},
		{"pangtong", 30, "spread chain crush"},
		{"fazheng", 30, "earth earthcraft spread"},
		{"yanyan", 32, "ambush_crit range_power physical_power"},
		{"wuyi", 33, "stone_mark emplaced_reach range_shot"},
		{"madai", 34, "vital_strike pursuit crush fire_arrow_art"},
		{"liyan", 34, "spell_lower_defense weak_point diagonal vital_strike"},
		{"wangping", 36, "iron_lock hold_ground physical_power physical_power_2"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			e := New(d, 1)
			o := e.welcome(tc.id, tc.order)
			assert.Equal(t, strings.Fields(tc.plan), o.Learned)
			assert.Equal(t, o.Level*100-len(strings.Fields(tc.plan))*1000, o.Points)
			assert.GreaterOrEqual(t, o.Points, 2000)
			t.Logf("Lv%d %v (%d)", o.Level, o.Learned, o.Points)
		})
	}
	t.Run("battle reinforcements and return at Mangtang", func(t *testing.T) {
		e, err := NewAt(d, 1, "c20-battle", "normal")
		require.NoError(t, err)
		for _, id := range e.Observe().Learning {
			applyOK(t, e, Command{Kind: "learn_close", Actor: id})
		}
		applyOK(t, e, Command{Kind: "start"})
		finishDeployment(t, e)
		for i := 0; i < 10 && e.char("guanping") == nil; i++ {
			endTurn(t, e)
		}
		for id, trait := range map[string]string{"guanping": "side_strike", "zhoucang": "swim", "chenzhen": "guard_prep"} {
			o := e.char(id)
			require.NotNil(t, o)
			assert.Equal(t, []string{trait}, o.Learned)
			assert.Equal(t, 2600, o.Points)
		}
		require.NotNil(t, e.char("guanyu"))
		assert.Empty(t, e.char("guanyu").Learned)
	})
	t.Run("first at 29 or earlier then returns after saving", func(t *testing.T) {
		e := New(d, 1)
		o := e.welcome("jiangwan", 10)
		require.Less(t, o.Level, 30)
		require.Empty(t, o.Learned)
		e.dismiss(o.ID, 10)
		e, err := Restore(d, e.Snapshot())
		require.NoError(t, err)
		o = e.welcome("jiangwan", 36)
		assert.GreaterOrEqual(t, o.Level, 30)
		assert.Empty(t, o.Learned)
		assert.Equal(t, o.Level*d.Rules.PointsPerLevel, o.Points)
	})
	t.Run("one purchase per ten levels after two choices", func(t *testing.T) {
		for _, lv := range []int{29, 30, 39, 40, 49, 50, 59, 60} {
			e := New(d, 1)
			o := e.addCharacterAt("wangping", "wangping", lv)
			e.learnOnRecruit(o)
			assert.Len(t, o.Learned, lv/10-2, "level %d", lv)
			assert.Equal(t, 2000+lv%10*100, o.Points)
		}
	})
	t.Run("existing and returning officers keep their own choices", func(t *testing.T) {
		e := New(d, 1)
		o := e.welcome("weiyan", 27)
		require.Equal(t, []string{"lone_warrior", "weak_point"}, o.Learned)
		first := slices.Clone(o.Learned)
		assert.Equal(t, first, e.welcome("weiyan", 30).Learned)
		e.dismiss("weiyan", 31)
		assert.Equal(t, first, e.welcome("weiyan", 36).Learned)
	})
	t.Run("virtual route", func(t *testing.T) {
		e := New(d, 1)
		e.state.Flags["flag-mode-virtual"] = 1
		for _, id := range []string{"machao", "madai", "zhangren", "wangping"} {
			assert.Empty(t, e.welcome(id, 42).Learned)
		}
		assert.Equal(t, []string{"spell_lower_defense", "weak_point", "diagonal"}, e.welcome("liyan", 31).Learned)
	})
	t.Run("randomized and unplanned officers", func(t *testing.T) {
		e := New(d, 1)
		for _, id := range []string{"guanxing", "zhangbao_shu", "machao", "mengda"} {
			assert.Empty(t, e.welcome(id, 39).Learned)
		}
		e.state.Random.Seed = "random"
		assert.Empty(t, e.welcome("jiangwan", 30).Learned)
	})
}
