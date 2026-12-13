package gui

import (
	"image"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/scenemap"
)

func TestGroundLiftSmoothStairInterpolation(t *testing.T) {
	// 8x12 small-tile map with:
	//   V=8..11: ground (0, lift 0)
	//   V=4..7:  Tier 1 (1, lift 8)
	//   V=0..3:  Tier 2 (9, lift 16)
	// Plus a cliff block at U=0..1, V=8..9 (2, lift 120) to verify steep cliffs do not pull nearby walkers up.
	heights := []string{
		"99999999",
		"99999999",
		"99999999",
		"99999999",
		"11111111",
		"11111111",
		"11111111",
		"11111111",
		"22000000",
		"22000000",
		"00000000",
		"00000000",
	}
	ground := make([]string, len(heights))
	for i := range ground {
		ground[i] = "........"
	}
	f := &Field{
		Map: &MapArt{
			SceneMap: &scenemap.Map{
				Size:   [2]int{4, 6},
				Ground: ground,
				Height: heights,
			},
		},
		A: &Assets{
			SceneRules: &scenemap.Catalog{
				Rules: scenemap.Rules{
					Heights: map[string]scenemap.HeightRule{
						"1": {Lift: 8},
						"2": {Lift: 120},
						"9": {Lift: 16},
					},
				},
			},
		},
	}

	// Exact integer game cells sit flat on their tier's exact height.
	assert.InDelta(t, 0.0, f.groundLift(2, 4), 1e-6, "ground cell (2,4) -> V=9")
	assert.InDelta(t, 8.0, f.groundLift(2, 2), 1e-6, "Tier 1 cell (2,2) -> V=5")
	assert.InDelta(t, 16.0, f.groundLift(2, 0), 1e-6, "Tier 2 cell (2,0) -> V=1")

	// Walking north from v=4.0 (ground) up to v=0.0 (Tier 2) rises monotonically and smoothly,
	// with no abrupt jump larger than 1.0px per 0.05 game-cell step.
	prev := f.groundLift(2, 4.0)
	for i := 1; i <= 80; i++ {
		v := 4.0 - float64(i)*0.05
		cur := f.groundLift(2, v)
		require.GreaterOrEqual(t, cur+1e-9, prev, "must rise monotonically at v=%.2f", v)
		assert.LessOrEqual(t, cur-prev, 1.0+1e-9, "no sudden z-snap at v=%.2f (%.2f -> %.2f)", v, prev, cur)
		prev = cur
	}
	assert.InDelta(t, 16.0, prev, 1e-6)

	// Halfway across the ground->Tier 1 seam (cv = 8.0 -> v = 3.5) is exactly half lift (4.0).
	assert.InDelta(t, 4.0, f.groundLift(2, 3.5), 1e-6)
	// Halfway across the Tier 1->Tier 2 seam (cv = 4.0 -> v = 1.5) is exactly 12.0.
	assert.InDelta(t, 12.0, f.groundLift(2, 1.5), 1e-6)

	// Adjacent to the 120px cliff at U=1 (cu=2.1, V=9): steep cliff difference > stepLift must clamp to 0.
	assert.InDelta(t, 0.0, f.groundLift(0.55, 4.0), 1e-6, "cliff must not lift adjacent ground")
	assert.False(t, math.IsNaN(f.groundLift(0.55, 4.0)))
}

func TestUnitSceneLevelPromotesFrontOfStairNotBehindCliff(t *testing.T) {
	f := &Field{
		levels: []sceneLevel{
			{
				lift:  8,
				tops:  []image.Rectangle{image.Rect(100, 100, 132, 116)},
				topAt: [][2]int{{10, 10}},
			},
			{
				lift:  120,
				tops:  []image.Rectangle{image.Rect(200, 50, 232, 66)},
				topAt: [][2]int{{20, 20}},
			},
		},
	}

	// Climbing mid-stair (ground=3.5): levelAt puts the unit on level 1 above the stair top.
	assert.Equal(t, 1, f.unitSceneLevel(4.5, 5.0, 3.5, image.Rect(0, 0, 10, 10)))

	// Approaching the 8px stair from the south (cv=11.4 > tv+1=11, cu=10.5 >= tu=10) with head
	// overlapping the stair top rect: promoted to level 1 so the stair top behind doesn't ghost it.
	assert.Equal(t, 1, f.unitSceneLevel(4.75, 5.2, 0, image.Rect(105, 96, 125, 130)))

	// Standing behind (north of) the 120px cliff (cu=20.0, cv=19.2 < tv=20) with rect overlapping
	// the cliff top: stays on level 0 so the cliff properly hides/ghosts the unit behind it.
	assert.Equal(t, 0, f.unitSceneLevel(9.5, 9.1, 0, image.Rect(205, 52, 225, 86)))
}
