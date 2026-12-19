package autoplay

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
	"srpg/internal/core"
)

func TestStrategy(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	start := func(t *testing.T) *core.Engine {
		e, err := core.NewAtWith(d, 1, "c23-battle", "hard", core.Start{Level: 38})
		require.NoError(t, err)
		for len(e.Observe().Learning) > 0 {
			_, err := e.Apply(core.Command{Kind: "learn_close", Actor: e.Observe().Learning[0]})
			require.NoError(t, err)
		}
		s := e.Snapshot()
		for i := range s.Characters {
			if s.Characters[i].ID == "sunqian" {
				s.Characters[i].Learned, s.Characters[i].Points = nil, 3000
			}
		}
		e, err = core.Restore(d, s)
		require.NoError(t, err)
		return e
	}
	t.Run("a scholar's class plan puts its spells before its own traits", func(t *testing.T) {
		g := DefaultGenome()
		e := start(t)
		v, err := e.CharacterView("sunqian")
		require.NoError(t, err)
		assert.Contains(t, v.Traits, "fire", "화계 comes free with the scholar's line")
		assert.Equal(t, "relief", g.bestTrait(d, e, "sunqian"), "구휼 is the plan's next spell")
	})
	t.Run("t-debuff buys a debuff first", func(t *testing.T) {
		g, err := Strategy(DefaultGenome(), "t-debuff")
		require.NoError(t, err)
		got := g.bestTrait(d, start(t), "sunqian")
		assert.Equal(t, "debuff", d.Traits[got].Tone, got)
	})
	t.Run("s-civil sends the scholars", func(t *testing.T) {
		g, err := Strategy(DefaultGenome(), "s-civil")
		require.NoError(t, err)
		e := start(t)
		g.prepareBase(d, e, func(c core.Command) bool { _, err := e.Apply(c); return err == nil })
		dep := e.Observe().Deployment
		assert.Contains(t, dep, "sunqian")
		assert.Contains(t, dep, "mizhu")
	})
	t.Run("s-diverse sends more class families", func(t *testing.T) {
		families := func(s string) int {
			g, err := Strategy(DefaultGenome(), s)
			require.NoError(t, err)
			e := start(t)
			g.prepareBase(d, e, func(c core.Command) bool { _, err := e.Apply(c); return err == nil })
			var fs []string
			for _, id := range e.Observe().Deployment {
				if f := d.ClassFamily(charOf(e, id).Class); !slices.Contains(fs, f) {
					fs = append(fs, f)
				}
			}
			return len(fs)
		}
		assert.GreaterOrEqual(t, families("s-diverse"), families("base"))
	})
	t.Run("d-none names no deputy", func(t *testing.T) {
		g, err := Strategy(DefaultGenome(), "d-none")
		require.NoError(t, err)
		e := start(t)
		for _, c := range e.Observe().Characters {
			if c.Deputy != "" {
				_, err := e.Apply(core.Command{Kind: "undeputy", Actor: c.ID})
				require.NoError(t, err)
			}
		}
		g.prepareBase(d, e, func(c core.Command) bool { _, err := e.Apply(c); return err == nil })
		for _, c := range e.Observe().Characters {
			assert.Empty(t, c.Deputy, c.ID)
		}
	})
	t.Run("unknown and doubled flags fail", func(t *testing.T) {
		_, err := Strategy(DefaultGenome(), "t-magic")
		assert.Error(t, err)
		_, err = Strategy(DefaultGenome(), "d-none+d-trait")
		assert.Error(t, err)
	})
}
