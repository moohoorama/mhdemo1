package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

func TestDifficultyWindowRuleSetToggle(t *testing.T) {
	// Non-debug mode: ruleset toggle must not appear and always resolves to reform (default).
	gNormal, _ := difficultyScreen(t, image.Point{1280, 850}, false)
	for _, b := range gNormal.buttons {
		assert.NotEqual(t, "특성 체계: 현행", b.label)
		assert.NotEqual(t, "특성 체계: 강화안", b.label)
	}
	assert.Equal(t, content.RuleSetReform, gNormal.currentRuleSet(), "non-debug mode must default to reform ruleset")
	gNormal.legacyMode = true
	assert.Equal(t, content.RuleSetReform, gNormal.currentRuleSet(), "non-debug mode must never activate legacy ruleset")

	// Debug mode: ruleset toggle appears in the new-game difficulty screen with reform as default and fixed layout.
	g, draw := difficultyScreen(t, image.Point{1280, 850}, true)
	require.False(t, g.legacyMode)
	require.Equal(t, content.RuleSetReform, g.currentRuleSet())

	reformRect := buttonRect(t, g, "특성 체계: 강화안")
	legacyRect := buttonRect(t, g, "특성 체계: 현행")
	closeRect := buttonRect(t, g, "닫기")

	pressButtonAt(g, legacyRect)
	draw()
	assert.True(t, g.legacyMode)
	assert.Equal(t, "", g.currentRuleSet())
	assert.Equal(t, closeRect, buttonRect(t, g, "닫기"), "toggling ruleset must keep fixed layout")

	pressButtonAt(g, reformRect)
	draw()
	assert.False(t, g.legacyMode)
	assert.Equal(t, content.RuleSetReform, g.currentRuleSet())
}

func TestReformUIDemoRendersAndOpensTraitModal(t *testing.T) {
	setPointer(t)
	d, err := NewDemo("../..", DemoOptions{Name: "reform", Frames: 300})
	require.NoError(t, err)
	g := d.g
	g.fit(1280, 720)
	dst := ebiten.NewImage(1280, 720)
	t.Cleanup(dst.Deallocate)

	// Run up to frame 200 where detailTraits is visible on screen
	for f := 0; f <= 200; f++ {
		d.frame = f
		if d.step != nil {
			d.step(f)
		}
		g.advance(1.0 / 60)
		if f == 45 || f == 105 || f == 165 || f == 200 {
			g.Draw(dst)
		}
	}
	require.Equal(t, 1, g.detailTab)
	require.NotEmpty(t, g.selected)

	// Verify no button/label exposes raw "Prep:" text, and clicking a trait cell in detailTraits opens the trait modal.
	dr := g.detailRect()
	var firstTraitBtn *button
	for i := range g.buttons {
		b := &g.buttons[i]
		assert.NotContains(t, b.label, "Prep:")
		if b.rect.In(dr) && b.rect.Min.Y > dr.Min.Y+200 && b.rect.Dy() >= 22 && b.rect.Dy() <= 30 && b.rect.Dx() < dr.Dx()-20 && firstTraitBtn == nil {
			firstTraitBtn = b
		}
	}
	require.NotNil(t, firstTraitBtn, "expected clickable trait chip in battle detail panel")
	pressButtonAt(g, firstTraitBtn.rect)
	require.NotEmpty(t, g.modals, "clicking a trait chip in battle detail should open trait modal")
	assert.Equal(t, "trait", g.modals[0].kind)
}

func TestTraitCardStageTabsAndEquipmentStagePips(t *testing.T) {
	setPointer(t)
	d, err := NewDemo("../..", DemoOptions{Name: "reform", Frames: 100})
	require.NoError(t, err)
	g := d.g
	g.fit(1280, 850)
	dst := ebiten.NewImage(1280, 850)
	t.Cleanup(dst.Deallocate)

	// Find a multi-stage trait from reform data.
	var fam []string
	for _, id := range sorted(g.S.Data.Traits) {
		if f := g.S.Data.TraitFamily(id); len(f) >= 2 {
			fam = f
			break
		}
	}
	require.GreaterOrEqual(t, len(fam), 2)
	topID := fam[len(fam)-1]

	// 1) traitCardStyled registers large clickable stage buttons ("1단", "2단", ...)
	g.buttons = nil
	g.traitCardStyled(dst, image.Rect(100, 500, 700, 620), topID, "병종", "", "참고", muted)
	tab1 := buttonRect(t, g, "1단")
	tab2 := buttonRect(t, g, "2단")
	assert.GreaterOrEqual(t, tab1.Dx(), 54)
	assert.GreaterOrEqual(t, tab1.Dy(), 32)
	assert.GreaterOrEqual(t, tab2.Dx(), 54)
	assert.GreaterOrEqual(t, tab2.Dy(), 32)

	pressButtonAt(g, tab1)
	assert.Equal(t, fam[0], g.traitCardPreview[topID], "tapping 1단 pins preview to stage 1")
	pressButtonAt(g, tab1)
	assert.Empty(t, g.traitCardPreview[topID], "tapping pinned 1단 again clears preview")

	// 2) heldTraitEntry & smallChipWFor preserve stage pips for equipment traits
	e := g.heldTraitEntry(topID)
	assert.True(t, e.have)
	assert.Equal(t, len(fam), e.stage)
	assert.Equal(t, len(fam), e.maxStage)
	assert.Greater(t, g.smallChipWFor(topID, g.traitName(topID)), g.smallChipW(g.traitName(topID)))
}
