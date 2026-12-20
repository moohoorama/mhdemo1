package gui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

// TestDemoBattleKeepsUnitsApart opens each stage as the UI demos do (the editor's trial battle, the sortie
// placed by plan) and pairs the first enemy with an ally as damage, words and menu do. The trial restores,
// and pair moves only the enemy, onto a cell beside the ally: it once set the enemy east of the first ally
// whoever stood there (B01's merchant 장세평 east of 관우, B10's 관우 east of 진도) and the restore failed
// with CorruptSave. -short checks those two and B02, the rest every stage.
func TestDemoBattleKeepsUnitsApart(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir()) // the trial's save folders
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	g, err := New(s, "../../assets/fonts/NotoSansKR.ttf", 17, "")
	require.NoError(t, err)
	defer g.Close()
	ids := []string{"B01", "B02", "B10"}
	if !testing.Short() {
		ids = nil
		for _, st := range d.Stages {
			ids = append(ids, st.ID)
		}
	}
	cells := func() map[string]string {
		out := map[string]string{}
		for _, u := range g.S.Engine.Snapshot().Units {
			out[u.ID] = fmt.Sprintf("(%d,%d)", u.X, u.Y)
		}
		return out
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			g.S = s
			demo := &Demo{g: g}
			require.NoError(t, demo.battle(id))
			_, err := core.Restore(g.S.Data, g.S.Engine.Snapshot())
			require.NoError(t, err, "the trial battle restores")
			before := cells()
			ally, enemy, err := demo.pair()
			require.NoError(t, err)
			after := cells()
			delete(before, enemy)
			delete(after, enemy)
			assert.Equal(t, before, after, "pair moves only %s", enemy)
			o := g.S.View()
			a, e := g.unitView(o, ally), g.unitView(o, enemy)
			require.NotNil(t, a)
			require.NotNil(t, e)
			assert.Equal(t, 1, abs(a.X-e.X)+abs(a.Y-e.Y), "%s at (%d,%d) beside %s at (%d,%d)", enemy, e.X, e.Y, ally, a.X, a.Y)
		})
	}
}

// TestEverySiteHasAPicture: every one-cell site tile a battle map may hold draws a picture, or the field
// of a map with it does not build (B28V's granaries, named "granary" with no such picture, crashed it).
func TestEverySiteHasAPicture(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	g, err := New(s, "../../assets/fonts/NotoSansKR.ttf", 17, "")
	require.NoError(t, err)
	defer g.Close()
	for site, name := range siteSprite {
		names := []string{name}
		if n := siteVariants[site]; n > 0 {
			names = nil
			for k := range n {
				names = append(names, fmt.Sprintf("%s_%d", name, k))
			}
		}
		for _, v := range names {
			_, sheet := g.assets.Sites[name]
			_, prop := g.assets.Props[v]
			assert.True(t, sheet || prop, "site %c: no picture %q", site, v)
		}
	}
}
