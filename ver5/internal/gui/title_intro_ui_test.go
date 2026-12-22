package gui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTitleIntroIndependentBranchUnlocks(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	require.NoError(t, err)
	g := d.g

	// Fresh player: only 도원결의 unlocked.
	u := g.titleUnlockedModes()
	assert.True(t, u[titleDefault])
	have, total := g.titleUnlockedCount(u)
	assert.Equal(t, 1, have)
	assert.Equal(t, len(titleIntroCatalog), total)

	// Reach both Romance 40 (Yiling) and Virtual 35 (Hanzhong).
	// Romance still wins for auto titleProgress(), but BOTH branches unlock independently for selection!
	d.node = "c40r-battle"
	require.NoError(t, seedTitleProgress(d))
	d.node = "c35v-wei"
	require.NoError(t, seedTitleProgress(d))

	u = g.titleUnlockedModes()
	for _, spec := range titleIntroCatalog {
		assert.True(t, u[spec.mode], "expected %s (%s) to be unlocked", spec.id, spec.name)
	}
	assert.Equal(t, titleYiling, g.titleProgress(), "auto mode keeps romance priority")

	// Pinning virtual Hanzhong overrides auto progress and stays selected.
	g.S.Settings.TitleIntro = "hanzhong"
	assert.Equal(t, titleHanzhong, g.desiredTitleMode())

	// Pinning an earlier common scene (관도대전) works too.
	g.S.Settings.TitleIntro = "guandu"
	assert.Equal(t, titleGuandu, g.desiredTitleMode())

	// Clearing returns to auto progress.
	g.S.Settings.TitleIntro = ""
	assert.Equal(t, titleYiling, g.desiredTitleMode())
}

func TestTitleIntroLockedSelectionFallsBack(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	require.NoError(t, err)
	g := d.g

	// Fresh player tries to pin a locked scene -> falls back to oath.
	g.S.Settings.TitleIntro = "yiling"
	assert.Equal(t, titleDefault, g.desiredTitleMode())

	// Enabling perf/unlock-all unlocks it immediately.
	g.perf.enabled = true
	assert.Equal(t, titleYiling, g.desiredTitleMode())
}

func TestTitleIntroSwitchAllScenesAndLoop(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	require.NoError(t, err)
	g := d.g
	g.perf.enabled = true

	dst := ebiten.NewImage(320, 200)
	defer dst.Deallocate()
	const dt = 1.0 / 60

	for _, spec := range titleIntroCatalog {
		t.Run(spec.id, func(t *testing.T) {
			g.S.Settings.TitleIntro = spec.id
			g.updateTitleReel(dt)
			require.True(t, g.reelPlaying())
			assert.Equal(t, spec.mode, g.reel.mode)
			// Advance a few frames and draw to verify zero panics and steady looping.
			for range 5 {
				g.updateTitleReel(dt)
				g.updateScene(dt)
			}
			g.drawTitleReel(dst)
		})
	}
}

func TestBuildStampLongPressTogglesPerfAndUnlockAll(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	require.NoError(t, err)
	g := d.g
	g.fit(1280, 850)

	origCursor := cursorPos
	defer func() {
		cursorPos = origCursor
		pointer.held = false
	}()

	hit := g.buildStampRect()
	require.False(t, hit.Empty(), "build stamp rect should be non-empty")
	cx, cy := (hit.Min.X+hit.Max.X)/2, (hit.Min.Y+hit.Max.Y)/2
	cursorPos = func() (int, int) { return cx, cy }

	// Holding for 0.4s is not enough yet.
	pointer.held = true
	for range 24 {
		g.updateBuildStampLongPress(1.0 / 60)
	}
	assert.False(t, g.perf.enabled)
	assert.Greater(t, g.perf.holdT, 0.35)

	// Releasing resets the hold timer.
	pointer.held = false
	g.updateBuildStampLongPress(1.0 / 60)
	assert.Zero(t, g.perf.holdT)

	// Holding for 1.0s enables perf overlay + all unlocks once (does not double-toggle while held).
	pointer.held = true
	for range 60 {
		g.updateBuildStampLongPress(1.0 / 60)
	}
	assert.True(t, g.perf.enabled)
	assert.True(t, g.perf.fired)
	assert.Greater(t, g.perf.allocMB, 0.0)
	assert.Greater(t, g.perf.goroutines, 0)

	// Continuing to hold stays enabled until released.
	for range 60 {
		g.updateBuildStampLongPress(1.0 / 60)
	}
	assert.True(t, g.perf.enabled)

	// Release then hold again -> toggles back off.
	pointer.held = false
	g.updateBuildStampLongPress(1.0 / 60)
	pointer.held = true
	for range 55 {
		g.updateBuildStampLongPress(1.0 / 60)
	}
	assert.False(t, g.perf.enabled)
}
