package gui

import (
	"os"
	"path/filepath"
	"testing"

	"srpg/internal/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTitleDangyang(t *testing.T) {
	for _, tc := range []struct {
		node   string
		charge bool
	}{
		{"c26-battle", false}, {"c25v-battle", false}, {"c27-start", true}, {"c26v-start", true}, {"c28v-walk", true},
	} {
		t.Run(tc.node, func(t *testing.T) {
			d, err := NewDemo("../..", DemoOptions{Name: "titledangyang", Node: tc.node})
			require.NoError(t, err)
			g := d.g
			if !tc.charge {
				// A damaged later point cannot unlock the chase.
				path := filepath.Join(g.S.Store.Dir, "chronicle", "c27-start.json")
				require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
			}
			g.speed = 8
			g.advance(1.0 / 60)
			require.Equal(t, tc.charge, g.reel.mode == titleChase)
			require.True(t, g.reel.looping())
			for _, speed := range []int{1, 2, 4, 8} {
				g.speed = speed
				assert.Equal(t, 1.0, g.speedRate())
				before := g.clockMS
				g.advance(1.0 / 60)
				assert.InDelta(t, 1000.0/60, g.clockMS-before, 1e-6)
				assert.Equal(t, speed, g.speed)
			}
			if tc.charge {
				require.Len(t, g.scene.actors, 1+3*len(chargeWaves))
				before := g.reel.t
				for range chargeFrames {
					g.advance(1.0 / 60)
				}
				require.NotNil(t, g.reel.bridge)
				assert.InDelta(t, before+float64(chargeFrames)/60, g.reel.t, 1e-6)
				for range changbanSpec.frames {
					g.advance(1.0 / 60)
				}
				assert.InDelta(t, before, g.reel.t, 1e-6)
				for _, id := range []string{"qingRide", "weiRide", "bay", "weiL0", "weiR0", "qingL0", "qingL1", "qingL2", "qingR0", "qingR1", "qingR2"} {
					require.NotNil(t, g.assets.Lib.Art("title_"+id, nil), id)
				}
			}
			if tc.node == "c27-start" {
				g.request(session.Request{Op: "new", Seed: 1})
				g.advance(1.0 / 60)
				assert.Equal(t, 8.0, g.speedRate())
				require.False(t, g.reelPlaying())
				require.Nil(t, g.reel.bridge)
				g.request(session.Request{Op: "title", Discard: true})
				g.advance(1.0 / 60)
				require.True(t, g.reel.mode == titleChase)
				assert.Equal(t, 1.0, g.speedRate())
			}
		})
	}
}
