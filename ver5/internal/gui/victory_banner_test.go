package gui

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVictoryBannerHoldsResultUntilDone(t *testing.T) {
	g := &Game{speed: 1}
	g.showVictory("B01")
	assert.True(t, g.busy(), "the result window waits while the victory banner plays")
	assert.True(t, g.victorySounded, "victory sound triggers with the banner")
	for i := 0; i < int(math.Ceil(vicLength*60))+2; i++ {
		g.advanceVictoryBanner(1.0 / 60)
	}
	assert.False(t, g.busy(), "and opens once the banner is done")
}

func TestVictoryBannerSkipAndFastTest(t *testing.T) {
	g := &Game{speed: 1}
	g.showVictory("B01")
	assert.True(t, g.skipVictory())
	assert.InDelta(t, vicHoldUntil, g.victoryBanner.t, 1e-6)
	assert.True(t, g.skipVictory())
	assert.Nil(t, g.victoryBanner)
	assert.False(t, g.skipVictory())

	fast := &Game{speed: 1, fastTest: true}
	fast.showVictory("B01")
	assert.Nil(t, fast.victoryBanner)
}

func TestVictoryBannerRunsFasterOnHighSpeed(t *testing.T) {
	g := &Game{speed: 2}
	g.showVictory("B01")
	for i := 0; i < int(math.Ceil(vicLength*30))+2; i++ {
		g.advanceVictoryBanner(1.0 / 60)
	}
	assert.Nil(t, g.victoryBanner)
}
