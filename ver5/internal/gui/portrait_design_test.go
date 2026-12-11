package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/stretchr/testify/assert"
)

// designLayout runs f on a screen of the given UI size, putting the layout globals back after.
func designLayout(t *testing.T, w, h int, f func()) {
	t.Helper()
	oldPx, oldDrawPx, oldW, oldH, oldPortrait, oldSafe := uiPx, drawPx, uiW, uiH, portrait, safe
	defer func() { uiPx, drawPx, uiW, uiH, portrait, safe = oldPx, oldDrawPx, oldW, oldH, oldPortrait, oldSafe }()
	uiW, uiH, portrait = w, h, h > w
	safe = image.Rect(0, 0, w, h)
	f()
}

func TestDesignBoxLandscapeKeepsTheDesign(t *testing.T) {
	designLayout(t, 1454, 654, func() {
		assert.Equal(t, image.Rect(Width/2-330, 130, Width/2+330, 760), designBox(660, 630, 130))
		assert.Equal(t, image.Rect(Width/2-320, 250, Width/2+320, 600), levelUpBox())
		assert.Equal(t, image.Rect(Width/2-300, 220, Width/2+300, 560), traitBox())
		assert.Equal(t, image.Rect(Width/2-320, 180, Width/2+320, 620), completeBox())
	})
}

func TestDesignBoxPortraitFitsTheScreen(t *testing.T) {
	for _, w := range []int{531, 654} {
		designLayout(t, w, 1454, func() {
			screen := image.Rect(0, 0, uiW, uiH)
			boxes := map[string]image.Rectangle{
				"victory": resultBox("victory"), "defeat": resultBox("defeat"), "levelup": levelUpBox(),
				"trait": traitBox(), "complete": completeBox(),
			}
			for name, b := range boxes {
				assert.True(t, b.Inset(-24).In(screen) || b.Inset(-24).Dx() <= uiW, "%s %v at width %d", name, b, w)
				assert.LessOrEqual(t, b.Inset(-24).Dx(), uiW, name)
				assert.LessOrEqual(t, b.Inset(-24).Dy(), uiH, name)
				assert.Equal(t, uiW/2, (b.Min.X+b.Max.X)/2, name)
			}
		})
	}
}

// TestNoDesignScreenShrinksInPortrait draws the windows laid out on the design on a phone held upright, at both of
// its UI sizes, and fails if any is drawn through a frame that had to shrink.
func TestNoDesignScreenShrinksInPortrait(t *testing.T) {
	setPointer(t)
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	oldHook := shrunkFrame
	t.Cleanup(func() {
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
		shrunkFrame = oldHook
	})
	for _, scale := range []int{130, 160} {
		for _, name := range []string{"portrait-modals", "portrait-result", "title"} {
			d, err := NewDemo("../..", DemoOptions{Name: name, UIScale: scale, Stage: "B10"})
			if err != nil {
				t.Fatal(err)
			}
			var shrunk []string
			shrunkFrame = func(w, h int, box image.Rectangle, s float64) {
				shrunk = append(shrunk, box.String())
			}
			d.g.fit(1080, 2400)
			dst := ebiten.NewImage(1080, 2400)
			for f := range 200 {
				if d.step != nil {
					d.step(f)
				}
				d.g.advance(1.0 / 60)
				if f%10 == 5 {
					d.g.Draw(dst)
				}
			}
			dst.Deallocate()
			assert.Empty(t, shrunk, "%s at %d%%", name, scale)
		}
	}
}
