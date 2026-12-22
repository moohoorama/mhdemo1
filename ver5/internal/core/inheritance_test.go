package core

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestStoryInheritance(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	for _, tc := range []struct {
		parent, child, join string
		level               int
		learned             []string
	}{
		{"guanyu", "guanxing", "c39r-join-guanxing", 39, []string{"charge_aim", "crush"}},
		{"zhangfei", "zhangbao_shu", "c39r-join-zhangbao", 65, []string{"hundred_foes"}},
	} {
		t.Run(tc.child, func(t *testing.T) {
			e := New(d, 1)
			join := d.Node(tc.join)
			leave := d.Node("c38r-leave-" + tc.parent)
			require.Equal(t, leave.ID, join.InheritOn)
			p := e.addCharacterAt(tc.parent, tc.parent, tc.level)
			e.joinAt(p, tc.level)
			p.XP, p.Points, p.Learned = 4567, 7, slices.Clone(tc.learned)
			p.Equipment["weapon"] = "qinglong_blade"
			class := p.Class
			original := slices.Clone(d.Characters[tc.child].Learn)
			e.once(leave)
			require.Nil(t, e.char(tc.parent))
			e, err := Restore(d, e.Snapshot())
			require.NoError(t, err)
			e.once(join)
			o := e.char(tc.child)
			require.NotNil(t, o)
			assert.Equal(t, tc.child, o.Def)
			assert.Equal(t, d.Characters[tc.child].Stats, e.def(o).Stats)
			assert.Equal(t, tc.parent, o.TraitDef())
			assert.Equal(t, tc.level, o.Level)
			assert.Equal(t, 4567, o.XP)
			assert.Equal(t, 7, o.Points)
			assert.Equal(t, class, o.Class)
			assert.Equal(t, tc.learned, o.Learned)
			assert.NotEqual(t, "qinglong_blade", o.Equipment["weapon"])
			assert.Equal(t, original, d.Characters[tc.child].Learn)
			want := *o
			want.Def, want.TraitSource = tc.parent, ""
			assert.Equal(t, e.learnable(&want), e.learnable(o))
			e, err = Restore(d, e.Snapshot())
			require.NoError(t, err)
			o = e.char(tc.child)
			assert.Equal(t, tc.parent, o.TraitDef())
			o.Learned = nil
			e.dismiss(tc.child, 39)
			join.Event += "-return"
			e.once(join)
			assert.Empty(t, e.char(tc.child).Learned)
		})
	}
	t.Run("temporary absence is not death", func(t *testing.T) {
		e := New(d, 1)
		e.addCharacter("guanyu", "guanyu")
		e.dismiss("guanyu", 30)
		e.once(d.Node("c39r-join-guanxing"))
		assert.Equal(t, "guanxing", e.char("guanxing").TraitDef())
	})
	t.Run("only one death and no spent points", func(t *testing.T) {
		e := New(d, 1)
		e.addCharacter("guanyu", "guanyu")
		e.once(d.Node("c38r-leave-guanyu"))
		e.once(d.Node("c39r-join-guanxing"))
		e.once(d.Node("c39r-join-zhangbao"))
		assert.Equal(t, "guanyu", e.char("guanxing").TraitDef())
		assert.Empty(t, e.char("guanxing").Learned)
		assert.Equal(t, "zhangbao_shu", e.char("zhangbao_shu").TraitDef())
	})
	t.Run("chapter opening through both joins", func(t *testing.T) {
		e, err := NewAt(d, 1, "c39r-leave-fazheng", "normal")
		require.NoError(t, err)
		require.NotContains(t, e.state.Learning, "fazheng")
		for _, id := range e.Observe().Learning {
			applyOK(t, e, Command{Kind: "learn_close", Actor: id})
		}
		for range 12 {
			if e.char("zhangbao_shu") != nil {
				break
			}
			applyOK(t, e, Command{Kind: "next"})
		}
		for child, parent := range map[string]string{"guanxing": "guanyu", "zhangbao_shu": "zhangfei"} {
			o := e.char(child)
			require.NotNil(t, o)
			assert.Equal(t, parent, o.TraitDef())
			i := slices.IndexFunc(e.state.Away, func(x Character) bool { return x.ID == parent })
			require.GreaterOrEqual(t, i, 0)
			assert.Equal(t, e.state.Away[i].Level, o.Level)
		}
	})
}
