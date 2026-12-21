package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

func TestDifficultyWindowHasNoRuleSetToggle(t *testing.T) {
	for _, debug := range []bool{false, true} {
		g, _ := difficultyScreen(t, image.Point{1280, 850}, debug)
		for _, b := range g.buttons {
			assert.NotContains(t, b.label, "특성 체계", "debug=%v", debug)
		}
	}
}

func TestTraitStageDemoRendersAndOpensTraitModal(t *testing.T) {
	setPointer(t)
	d, err := NewDemo("../..", DemoOptions{Name: "traitstage", Frames: 300})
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
	d, err := NewDemo("../..", DemoOptions{Name: "traitstage", Frames: 100})
	require.NoError(t, err)
	g := d.g
	g.fit(1280, 850)
	dst := ebiten.NewImage(1280, 850)
	t.Cleanup(dst.Deallocate)

	// Find a multi-stage trait.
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

func TestShelvesOfIncludesClassFreeTraitAndDeputyFreeTrait(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	s.Engine = core.New(d, 1)
	g := &Game{S: s}

	// Add representative officers at Lv1 (Tier 0 of their line) to the party alongside liubei.
	snap := s.Engine.Snapshot()
	for _, id := range []string{"guanyu", "zhangfei", "jianyong", "sunqian"} {
		def := d.Characters[id]
		snap.Characters = append(snap.Characters, core.Character{
			ID: id, Def: id, Class: d.PromotedAt(id, def.Class, 1), Level: 1,
			Equipment: map[string]string{},
		})
	}
	s.Engine, err = core.Restore(d, snap)
	require.NoError(t, err)

	findEntry := func(of *core.Character, id string) (traitEntry, bool) {
		for _, sh := range g.shelvesOf(of) {
			for _, te := range sh.traits {
				if te.id == id {
					return te, true
				}
			}
		}
		return traitEntry{}, false
	}

	// Officers at Tier 0 hold their class line's free trait even with empty Learned.
	o := s.View()
	for _, tc := range []struct {
		id, trait string
		stage     int
		nextID    string
	}{
		{"liubei", "brace_prep", 1, "brace_prep_2"},
		{"guanyu", "accuracy_up", 1, "accuracy_up_2"},
		{"zhangfei", "accuracy_up", 1, "accuracy_up_2"},
		{"jianyong", "aim_prep", 1, "aim_prep_2"},
		{"sunqian", "fire", 0, ""},
	} {
		of := g.officer(o, tc.id)
		require.NotNil(t, of, tc.id)
		te, ok := findEntry(of, tc.trait)
		require.True(t, ok, "%s should list class free trait %s", tc.id, tc.trait)
		assert.True(t, te.have, "%s free trait %s should be marked held", tc.id, tc.trait)
		assert.Equal(t, tc.stage, te.stage, tc.id)
		assert.Equal(t, tc.nextID, te.nextID, tc.id)
		assert.Equal(t, "병종", te.group, tc.id)
		assert.False(t, te.learnable, "%s at tier 0 cannot learn/upgrade %s yet", tc.id, tc.trait)
		if tc.nextID != "" {
			assert.Contains(t, g.traitLockReason(of, te), "중급 병종", tc.id)
		}
	}

	// Tier-1 promotion unlocks stage 2 of the free trait; after stage 2, stage 3 (Cost 0) reports equipment-only.
	// Also verify deputy's class free trait appears on the deputy's 병종 shelf.
	snap = s.Engine.Snapshot()
	for i := range snap.Characters {
		c := &snap.Characters[i]
		if c.ID == "liubei" {
			c.Level = 20
			c.Class = "heavy_infantry"
			c.Points = 1000
			c.Learned = []string{"deputy_appoint"}
			c.Deputy = "guanyu"
		}
	}
	s.Engine, err = core.Restore(d, snap)
	require.NoError(t, err)
	o = s.View()
	lb := g.officer(o, "liubei")
	require.NotNil(t, lb)
	shelves := g.shelvesOf(lb)

	var brace traitEntry
	for _, te := range shelves[1].traits {
		if te.id == "brace_prep" {
			brace = te
		}
	}
	assert.True(t, brace.have && brace.stage == 1 && brace.nextID == "brace_prep_2")
	assert.True(t, brace.learnable && brace.affordable, "tier-1 heavy_infantry with 1000 pts can upgrade brace_prep to stage 2")

	// Deputy (guanyu, light_cavalry) brings free accuracy_up on the deputy's 병종 shelf.
	foundDepFree := false
	for _, te := range shelves[1].dep {
		if te.id == "accuracy_up" && te.have && te.stage == 1 {
			foundDepFree = true
		}
	}
	assert.True(t, foundDepFree, "deputy's class free trait (accuracy_up) should appear in deputy 병종 shelf")

	// Equipment-only stage 3 (brace_prep_3, Cost 0) gives a clear equipment-only lock reason.
	snap = s.Engine.Snapshot()
	for i := range snap.Characters {
		if snap.Characters[i].ID == "liubei" {
			snap.Characters[i].Learned = append(snap.Characters[i].Learned, "brace_prep_2")
		}
	}
	s.Engine, err = core.Restore(d, snap)
	require.NoError(t, err)
	lb = g.officer(s.View(), "liubei")
	te, ok := findEntry(lb, "brace_prep_2")
	require.True(t, ok)
	assert.True(t, te.have && te.stage == 2 && te.nextID == "brace_prep_3")
	assert.False(t, te.learnable)
	assert.Equal(t, "3단계는 장비로만 얻을 수 있습니다", g.traitLockReason(lb, te))
}
