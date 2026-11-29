package gui

import (
	"image"
	"image/color"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// textEntry is a text box typed through the platform's input method, so 한글 shows while it is being composed
// (ebiten.AppendInputChars gives only finished syllables). Enter finishes, Shift+Enter breaks the line of a
// multi-line box, Esc cancels.
type textEntry struct {
	text      string // committed text
	caret     int    // byte offset in text
	comp      string // the syllable the input method is composing at the caret
	compCaret int    // byte offset of the input method's own caret in comp
	multi     bool
	caretRect image.Rectangle // where the caret was last drawn, in device px, for the candidate window
	composer  textinput.Composer
	before    int // text's byte offsets of the stretch handed to the input method
	after     int
}

func newTextEntry(s string, multi bool) *textEntry {
	t := &textEntry{text: s, caret: len(s), multi: multi}
	t.composer.OnNewSession = func() *textinput.SessionOptions {
		before, after := t.text[:t.caret], t.text[t.caret:]
		t.before, t.after = 0, len(t.text)
		return &textinput.SessionOptions{CaretBounds: t.caretRect, TextBeforeCaret: before, TextAfterCaret: after}
	}
	t.composer.OnComposition = func(c *textinput.Composition) {
		t.comp = c.Text()
		t.compCaret, _ = c.SelectionRangeInBytes()
	}
	t.composer.OnCommit = func(c *textinput.Commit) {
		if before, after := c.IsSurroundingTextReplaced(); before || after {
			nb, na := c.SurroundingText()
			t.text = t.text[:t.before] + nb + c.Text() + na + t.text[t.after:]
			t.caret = t.before + len(nb) + len(c.Text())
			return
		}
		t.insert(c.Text())
	}
	return t
}

func (t *textEntry) insert(s string) {
	if !t.multi {
		s = strings.ReplaceAll(s, "\n", " ")
	}
	t.text = t.text[:t.caret] + s + t.text[t.caret:]
	t.caret += len(s)
}

// repeated reports a key just pressed, or held long enough to repeat.
func repeated(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	return d == 1 || d >= 30 && d%3 == 0
}

// update types this tick's input; it reports Enter (done) and Esc (cancel).
func (t *textEntry) update() (done, cancel bool) {
	handled, err := t.composer.Update()
	if err != nil || handled {
		return false, false
	}
	shift := ebiten.IsKeyPressed(ebiten.KeyShift)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) && t.multi && shift:
		t.composer.Confirm()
		t.insert("\n")
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
		t.composer.Confirm()
		return true, false
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		t.composer.Cancel()
		return false, true
	case repeated(ebiten.KeyBackspace):
		t.composer.Confirm()
		if t.caret > 0 {
			_, n := utf8.DecodeLastRuneInString(t.text[:t.caret])
			t.text = t.text[:t.caret-n] + t.text[t.caret:]
			t.caret -= n
		}
	case repeated(ebiten.KeyDelete):
		t.composer.Confirm()
		if t.caret < len(t.text) {
			_, n := utf8.DecodeRuneInString(t.text[t.caret:])
			t.text = t.text[:t.caret] + t.text[t.caret+n:]
		}
	case repeated(ebiten.KeyLeft):
		t.composer.Confirm()
		if t.caret > 0 {
			_, n := utf8.DecodeLastRuneInString(t.text[:t.caret])
			t.caret -= n
		}
	case repeated(ebiten.KeyRight):
		t.composer.Confirm()
		if t.caret < len(t.text) {
			_, n := utf8.DecodeRuneInString(t.text[t.caret:])
			t.caret += n
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		t.composer.Confirm()
		t.caret = strings.LastIndex(t.text[:t.caret], "\n") + 1
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		t.composer.Confirm()
		if i := strings.Index(t.text[t.caret:], "\n"); i >= 0 {
			t.caret += i
		} else {
			t.caret = len(t.text)
		}
	}
	return false, false
}

// finish ends typing: a syllable still being composed is kept.
func (t *textEntry) finish() string {
	t.composer.Confirm()
	return t.text
}

// shown is the text as it stands on screen, with the syllable being composed in place, and the byte offsets of
// that syllable and of the caret in it.
func (t *textEntry) shown() (s string, compFrom, compTo, caret int) {
	s = t.text[:t.caret] + t.comp + t.text[t.caret:]
	return s, t.caret, t.caret + len(t.comp), t.caret + t.compCaret
}

// drawEntry draws the entry's text in box at size, wrapped to its width for a multi-line entry, with the syllable
// being composed underlined and a blinking caret.
func (g *Game) drawEntry(dst *ebiten.Image, t *textEntry, box image.Rectangle, size float64) {
	s, from, to, caret := t.shown()
	lineH := size * 1.45
	x0, y := float64(box.Min.X+8), float64(box.Min.Y)+(lineH-size)/2+2
	if !t.multi {
		y = float64(box.Min.Y) + (float64(box.Dy())-lineH)/2 + 1
	}
	at := 0
	for _, para := range strings.SplitAfter(s, "\n") {
		lines := []string{strings.TrimSuffix(para, "\n")}
		if t.multi {
			lines = g.breakRunes(lines[0], size, float64(box.Dx()-16))
		}
		for _, l := range lines {
			if y+lineH > float64(box.Max.Y)+2 {
				return
			}
			g.label(dst, l, x0, y, size, ink)
			end := at + len(l)
			if from < to && from < end && to > at { // underline the part of the syllable on this line
				a, b := max(from, at)-at, min(to, end)-at
				ux := x0 + g.width(l[:a], size)
				strokeLine(dst, float32(ux), float32(y+lineH-2), float32(x0+g.width(l[:b], size)), float32(y+lineH-2), 1.5, gold)
			}
			if caret >= at && caret <= end {
				cx := x0 + g.width(l[:caret-at], size)
				t.caretRect = image.Rect(int(cx*uiPx)+fixedAt.X, int(y*uiPx)+fixedAt.Y, int(cx*uiPx)+fixedAt.X+1, int((y+lineH)*uiPx)+fixedAt.Y)
				if int(g.uiSeconds*2)%2 == 0 {
					rect(dst, float32(cx), float32(y+1), 1.5, float32(lineH-2), color.NRGBA{R: 236, G: 228, B: 206, A: 230})
				}
				caret = -1
			}
			at = end
			y += lineH
		}
		at += len(para) - len(strings.TrimSuffix(para, "\n"))
	}
}

// breakRunes cuts s into lines no wider than w at any letter, keeping every byte (a caret's offset still finds
// its place), and one empty line for empty s.
func (g *Game) breakRunes(s string, size, w float64) []string {
	var out []string
	start := 0
	for i, r := range s {
		if i > start && g.width(s[start:i+utf8.RuneLen(r)], size) > w {
			out = append(out, s[start:i])
			start = i
		}
	}
	return append(out, s[start:])
}
