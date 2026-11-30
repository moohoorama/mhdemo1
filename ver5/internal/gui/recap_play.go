package gui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/scenes"
)

// recapPlay plays a recap between acts (a scene whose lines are bare narrations over an ink-map show) by itself, out
// of the game, as the chronicle's 다시 보기 does: the game under it stands still and nothing of it changes. Each line
// comes out letter by letter with its scene's ink cues, stays bareHold once out and fades; a click shows the line
// whole, then goes on; Esc ends it.
type recapPlay struct {
	def   *scenes.Scene
	lines []string // the narrations' nodes, in order
	i     int
	t     float64 // seconds since the line began
	done  float64 // when it was all out, -1 until then
	leave float64 // when it began to fade, -1 until then
	ink   *inkShow
}

// playRecap starts the recap staged at node (its scene's node or any of its lines).
func (g *Game) playRecap(node string) {
	def, _ := g.scenes.For(node)
	if def == nil {
		return
	}
	r := &recapPlay{def: def}
	for _, id := range def.Nodes {
		if n := g.S.Data.Node(id); n.Kind == "narrate" && n.Bare {
			r.lines = append(r.lines, id)
		}
	}
	if len(r.lines) == 0 {
		return
	}
	g.recap = r
	g.startRecapLine()
}

func (g *Game) startRecapLine() {
	r := g.recap
	r.t, r.done, r.leave = 0, -1, -1
	for _, group := range r.def.Line(r.lines[r.i], 0) {
		for _, st := range group {
			if st.Ink != "" {
				g.inkCueOn(&r.ink, st.Ink)
			}
		}
	}
}

// recapText is the current line and how many of its letters are out.
func (g *Game) recapText() (string, int) {
	r := g.recap
	text := []rune(g.S.Data.Node(r.lines[r.i]).Text)
	if g.S.Settings.InstantText || r.t < 0 {
		return string(text), len(text)
	}
	return string(text), min(len(text), int(r.t*1000/letterMS))
}

func (g *Game) updateRecap() {
	r := g.recap
	if keyJustPressed(ebiten.KeyEscape) {
		g.recap = nil
		return
	}
	r.t += 1.0 / 60
	text, n := g.recapText()
	out := n == len([]rune(text))
	if out && r.done < 0 {
		r.done = r.t
	}
	if mouseJustPressed(ebiten.MouseButtonLeft) || keyJustPressed(ebiten.KeyEnter) || keyJustPressed(ebiten.KeySpace) {
		switch {
		case !out:
			r.t = math.Max(r.t, float64(len([]rune(text))*letterMS)/1000)
		case r.leave < 0:
			r.leave = r.t
		}
	}
	if out && r.leave < 0 && r.t-r.done >= bareHold {
		r.leave = r.t
	}
	if r.leave >= 0 && r.t-r.leave >= bareFade {
		if r.i++; r.i >= len(r.lines) {
			g.recap = nil
			return
		}
		g.startRecapLine()
	}
}

func (g *Game) drawRecap(dst *ebiten.Image) {
	r := g.recap
	dst.Fill(color.Black)
	if r.ink != nil {
		g.drawInkShow(dst, r.ink)
	}
	text, n := g.recapText()
	alpha := phase(r.t, 0, .3)
	if r.leave >= 0 {
		alpha = 1 - phase(r.t-r.leave, 0, bareFade)
	}
	g.drawBareText(dst, text, n, alpha)
	g.label(dst, "클릭: 넘기기 · Esc: 닫기", float64(uiW-200), float64(uiH-30), 12, muted)
}
