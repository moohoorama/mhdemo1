package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strings"

	"srpg/internal/core"
	"srpg/internal/scenes"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	editBg     = color.NRGBA{R: 22, G: 18, B: 16, A: 255}
	editPane   = color.NRGBA{R: 34, G: 27, B: 23, A: 255}
	editLine   = color.NRGBA{R: 74, G: 58, B: 44, A: 255}
	editPick   = color.NRGBA{R: 255, G: 214, B: 96, A: 255}
	editGhost  = color.NRGBA{R: 140, G: 200, B: 255, A: 220}
	editTarget = color.NRGBA{R: 255, G: 150, B: 80, A: 240}
)

// fitSceneEdit lays the story screen out in the window less the editor's margins, the panels at the window's
// design scale.
func (g *Game) fitSceneEdit(w, h float64) {
	e := g.sceneEdit
	p := min(w/Width, h/Height)
	e.panelPx, e.winW, e.winH = p, int(w/p), int(h/p)
	iw, ih := w-float64(editL+editR)*p, h-float64(editT+editB)*p
	fixedAt = image.Pt(int(editL*p), int(editT*p))
	setUnits(iw, ih, min(iw/Width, ih/Height), g.uiScale())
}

// drawSceneEditFrame draws the story screen on its own canvas in the middle and the editor's panels round it.
func (g *Game) drawSceneEditFrame(dst *ebiten.Image) {
	e := g.sceneEdit
	iw := int(math.Ceil(float64(e.winW-editL-editR) * e.panelPx))
	ih := int(math.Ceil(float64(e.winH-editT-editB) * e.panelPx))
	if g.fixedCanvas == nil || g.fixedCanvas.Bounds().Dx() != iw || g.fixedCanvas.Bounds().Dy() != ih {
		if g.fixedCanvas != nil {
			g.fixedCanvas.Deallocate()
		}
		g.fixedCanvas = newLayer(iw, ih)
	}
	g.fixedCanvas.Clear()
	g.drawFrame(g.fixedCanvas)
	dst.Fill(editBg)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(fixedAt.X), float64(fixedAt.Y))
	dst.DrawImage(g.fixedCanvas, op)
	oldPx, oldDraw, oldW, oldH := uiPx, drawPx, uiW, uiH
	uiPx, drawPx, uiW, uiH = e.panelPx, e.panelPx, e.winW, e.winH
	e.hits = e.hits[:0]
	g.drawEditPanels(dst)
	uiPx, drawPx, uiW, uiH = oldPx, oldDraw, oldW, oldH
}

// drawSceneEditInner is the story screen as the game draws it, with the editor's marks over the people.
func (g *Game) drawSceneEditInner(dst *ebiten.Image) {
	o := g.editObs()
	g.scenario(dst, o)
	g.drawIntro(dst)
	if g.scene != nil && g.field != nil {
		g.drawEditMarks(dst)
	}
	g.drawEdgeArrow(dst)
}

// editDiamond outlines game cell (u, v) on the story screen (world px).
func (g *Game) editDiamond(dst *ebiten.Image, u, v float64, c color.Color, width float32) {
	cx, cy := g.field.Center(u, v)
	cy -= g.field.groundLift(u, v)
	pts := [][2]float64{{cx, cy - 8*K}, {cx + 16*K, cy}, {cx, cy + 8*K}, {cx - 16*K, cy}}
	for i := range pts {
		ax, ay := g.toScreen(pts[i][0], pts[i][1])
		bx, by := g.toScreen(pts[(i+1)%4][0], pts[(i+1)%4][1])
		strokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), width, c)
	}
}

// editFoot is where cell (u, v) is on the story screen, in world px.
func (g *Game) editFoot(u, v float64) (float64, float64) {
	x, y := g.field.Center(u, v)
	return g.toScreen(x, y-g.field.groundLift(u, v))
}

// drawEditMarks: the cell under the cursor, everyone's name under their feet, and for the person picked the cell
// they started the scene on, where they stood as this line's beats began and where those beats send them.
func (g *Game) drawEditMarks(dst *ebiten.Image) {
	e := g.sceneEdit
	s := g.scene
	def := e.def(g)
	inWorld(func() {
		if x, y := cursorPos(); image.Pt(x, y).In(image.Rect(0, 0, uiW, uiH)) && !g.edgeOn {
			wx, wy := cursorWorld()
			u, v := g.editCell(wx, wy)
			g.editDiamond(dst, float64(u), float64(v), color.NRGBA{R: 255, G: 240, B: 190, A: 160}, 1.5)
		}
		if e.sel == "" || def == nil {
			return
		}
		if a, ok := def.Cast[e.sel]; ok && len(a.At) == 2 {
			g.editDiamond(dst, a.At[0], a.At[1], editGhost, 2)
		}
		from, ok := e.lineStart[e.sel]
		if v := s.actors[e.sel]; !ok && v != nil {
			from = [2]float64{v.u, v.v}
		}
		for _, group := range def.Line(e.node(g), g.lineIndex) {
			for _, st := range group {
				if st.Actor != e.sel {
					continue
				}
				if len(st.Enter) == 2 {
					from = [2]float64{st.Enter[0], st.Enter[1]}
					g.editDiamond(dst, from[0], from[1], editGhost, 2)
				}
				if len(st.Place) == 2 {
					from = [2]float64{st.Place[0], st.Place[1]}
				}
				if len(st.Move) != 2 {
					continue
				}
				way := append(append([][]float64{}, st.Via...), st.Move)
				for _, p := range way {
					ax, ay := g.editFoot(from[0], from[1])
					bx, by := g.editFoot(p[0], p[1])
					strokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), 2, editTarget)
					from = [2]float64{p[0], p[1]}
				}
				g.editDiamond(dst, st.Move[0], st.Move[1], editTarget, 2.5)
			}
		}
		if v := s.actors[e.sel]; v != nil && !v.gone {
			g.editDiamond(dst, v.u, v.v, editPick, 2.5)
		}
	})
	if !e.names {
		return
	}
	for key, v := range s.actors {
		if v.gone {
			continue
		}
		x, y := worldToUI(g.editFoot(v.u, v.v))
		size := 13.0
		name := key
		if scenes.Extra(key) {
			size = 11
		}
		w := g.width(name, size)
		c := color.NRGBA{A: 150}
		if key == e.sel {
			c = color.NRGBA{R: 120, G: 84, B: 20, A: 220}
		}
		rect(dst, float32(x-w/2-3), float32(y+2), float32(w+6), float32(size+6), c)
		g.label(dst, name, x-w/2, y+3, size, ink)
	}
}

// editHit registers a clickable area of the panels drawn this frame.
func (e *sceneEditor) hit(r image.Rectangle, fn func()) { e.hits = append(e.hits, editHit{r, fn}) }

// editBtn is a panel button: lit when on, brighter under the cursor.
func (g *Game) editBtn(dst *ebiten.Image, r image.Rectangle, label string, on bool, fn func()) {
	e := g.sceneEdit
	px, py := editCursor(e)
	bg := editPane
	switch {
	case on:
		bg = color.NRGBA{R: 104, G: 74, B: 34, A: 255}
	case image.Pt(px, py).In(r) && fn != nil:
		bg = hoverC
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, editLine)
	fg := ink
	if fn == nil {
		fg = muted
	}
	g.label(dst, label, float64(r.Min.X)+(float64(r.Dx())-g.width(label, 13))/2, float64(r.Min.Y)+(float64(r.Dy())-19)/2, 13, fg)
	if fn != nil {
		e.hit(r, fn)
	}
}

func (g *Game) drawEditPanels(dst *ebiten.Image) {
	e := g.sceneEdit
	W, H := e.winW, e.winH
	g.drawEditList(dst, image.Rect(0, editT, editL, H-editB))
	g.drawEditSide(dst, image.Rect(W-editR, editT, W, H-editB))
	g.drawEditBar(dst, image.Rect(0, H-editB, W, H))
	g.drawEditTop(dst, image.Rect(0, 0, W, editT))
	strokeRect(dst, editL-.5, editT-.5, float32(W-editL-editR)+1, float32(H-editT-editB)+1, 1, editLine)
}

func (g *Game) drawEditTop(dst *ebiten.Image, r image.Rectangle) {
	e := g.sceneEdit
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), editPane)
	title := "장면 편집"
	if def := e.def(g); def != nil {
		title = fmt.Sprintf("장면 편집 · %s · %s · %s", def.ID, g.S.Data.Node(def.Nodes[0]).Place, filepath.Base(def.File))
	}
	g.label(dst, title, 14, 12, 16, gold)
	x := r.Max.X - 10
	btn := func(w int, label string, on bool, fn func()) {
		x -= w
		g.editBtn(dst, image.Rect(x, 8, x+w, 40), label, on, fn)
		x -= 6
	}
	btn(70, "닫기", false, g.closeSceneEdit)
	btn(90, "이름 표시", e.names, func() { e.names = !e.names })
	camLabel := "이벤트 카메라"
	if e.freeCam {
		camLabel = "이벤트 카메라로"
	}
	btn(120, camLabel, !e.freeCam, func() { e.freeCam = false; g.camX, g.camY = g.sceneCam() })
	if e.message != "" && g.uiSeconds-e.msgAt < 8 {
		c := muted
		if e.msgBad {
			c = bad
		}
		g.label(dst, e.message, float64(x)-g.width(e.message, 13)-12, 15, 13, c)
	}
}

// drawEditList is every scene, by chapter file, the one shown lit; a click opens one at its first line.
func (g *Game) drawEditList(dst *ebiten.Image, r image.Rectangle) {
	e := g.sceneEdit
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), editPane)
	const rowH = 24
	type row struct {
		label  string
		id     string
		header bool
	}
	var rows []row
	for _, p := range g.scenes.Files() {
		rows = append(rows, row{label: strings.TrimSuffix(filepath.Base(p), ".json"), header: true})
		for _, s := range g.scenes.File(p) {
			place := ""
			if len(s.Nodes) > 0 {
				place = g.S.Data.Node(s.Nodes[0]).Place
			}
			rows = append(rows, row{label: place, id: s.ID})
		}
	}
	maxTop := float64(max(0, len(rows)*rowH-r.Dy()+8))
	e.listTop = min(e.listTop, maxTop)
	px, py := editCursor(e)
	y := r.Min.Y + 4 - int(e.listTop)
	for _, rw := range rows {
		rr := image.Rect(r.Min.X+4, y, r.Max.X-4, y+rowH-2)
		y += rowH
		if rr.Max.Y < r.Min.Y || rr.Min.Y > r.Max.Y {
			continue
		}
		if rw.header {
			g.label(dst, rw.label, float64(rr.Min.X+4), float64(rr.Min.Y+3), 13, goldDim)
			continue
		}
		switch {
		case rw.id == e.id:
			rect(dst, float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy()), color.NRGBA{R: 104, G: 74, B: 34, A: 255})
		case image.Pt(px, py).In(rr) && image.Pt(px, py).In(r):
			rect(dst, float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy()), hoverC)
		}
		label := rw.label
		for g.width(label, 12) > float64(rr.Dx()-14) && len([]rune(label)) > 1 {
			label = string([]rune(label)[:len([]rune(label))-1])
		}
		g.label(dst, label, float64(rr.Min.X+12), float64(rr.Min.Y+3), 12, ink)
		id := rw.id
		if visible := rr.Intersect(r); !visible.Empty() {
			e.hit(visible, func() {
				e.id, e.sel, e.freeCam = id, "", false
				g.editSeek(0, 0)
			})
		}
	}
	// the top bar and the bottom bar are drawn after and cover the rows scrolled past
}

// drawEditSide is what the person picked is and does: where the scene starts them, and this line's steps.
func (g *Game) drawEditSide(dst *ebiten.Image, r image.Rectangle) {
	e := g.sceneEdit
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), editPane)
	def := e.def(g)
	if def == nil {
		return
	}
	var out []string
	if e.sel == "" {
		out = append(out, "화면에서 사람을 누르면", "그 사람의 자리와 동작이 여기 나온다.")
	} else {
		a := def.Cast[e.sel]
		out = append(out, "■ "+e.sel, "", "장면 시작")
		if len(a.At) == 2 {
			out = append(out, fmt.Sprintf("  자리 (%g, %g) · %s", a.At[0], a.At[1], faceName(a.Face)))
		}
		if a.Stay {
			out = append(out, "  탐험에서 서 있던 자리 그대로")
		}
		if a.Off {
			out = append(out, "  무대 밖에서 시작")
		}
		if a.Pose != "" {
			out = append(out, "  자세 "+a.Pose)
		}
		if a.Sprite != "" {
			out = append(out, "  모습 "+a.Sprite)
		}
		out = append(out, "", fmt.Sprintf("이 줄 앞 (%s · %d번째 줄)", e.node(g), g.lineIndex+1))
		any := false
		for gi, group := range def.Line(e.node(g), g.lineIndex) {
			for _, st := range group {
				if st.Actor == e.sel {
					out = append(out, fmt.Sprintf("  %d. %s", gi+1, stepSummary(st)))
					any = true
				}
			}
		}
		if !any {
			out = append(out, "  (없음)")
		}
	}
	if errs := g.checkScene(def); len(errs) > 0 {
		out = append(out, "", "검사")
		for _, err := range errs {
			out = append(out, "  ! "+err)
		}
	}
	y := float64(r.Min.Y+10) - e.panelTop
	for _, l := range out {
		for _, w := range g.breakRunes(l, 13, float64(r.Dx()-24)) {
			if y > float64(r.Min.Y) && y < float64(r.Max.Y-18) {
				c := ink
				if strings.HasPrefix(strings.TrimSpace(w), "!") {
					c = bad
				}
				g.label(dst, w, float64(r.Min.X+12), y, 13, c)
			}
			y += 20
		}
	}
}

func faceName(f string) string {
	switch f {
	case "NW":
		return "↖ 북서"
	case "NE":
		return "↗ 북동"
	case "SW":
		return "↙ 남서"
	case "SE":
		return "↘ 남동"
	}
	return f
}

// stepSummary says a step in a few words.
func stepSummary(st scenes.Step) string {
	var parts []string
	if len(st.Enter) == 2 {
		parts = append(parts, fmt.Sprintf("등장 (%g, %g)", st.Enter[0], st.Enter[1]))
	}
	if len(st.Place) == 2 {
		parts = append(parts, fmt.Sprintf("순간이동 (%g, %g)", st.Place[0], st.Place[1]))
	}
	if len(st.Move) == 2 {
		parts = append(parts, fmt.Sprintf("이동 (%g, %g)", st.Move[0], st.Move[1]))
	}
	if st.Exit {
		parts = append(parts, "퇴장")
	}
	if st.Face != "" {
		parts = append(parts, "방향 "+faceName(st.Face))
	}
	if st.Look != "" {
		parts = append(parts, "잠깐 보기 "+faceName(st.Look))
	}
	if st.Play != "" {
		parts = append(parts, "동작 "+st.Play)
	}
	if st.Pose != "" {
		parts = append(parts, "자세 "+st.Pose)
	}
	if st.Emote != "" {
		parts = append(parts, "감정 "+st.Emote)
	}
	if st.Say != "" {
		parts = append(parts, "말풍선 \""+st.Say+"\"")
	}
	if st.Strike != "" {
		parts = append(parts, "친다 → "+st.Strike)
	}
	if st.After > 0 {
		parts = append(parts, fmt.Sprintf("%g초 뒤", st.After))
	}
	if len(parts) == 0 {
		return "(기타)"
	}
	return strings.Join(parts, " · ")
}

// drawEditBar is the play button and the scene's lines along a bar: a dot for each line with who says it under it,
// marks where people walk on or off, the place shown lit; a click on the bar goes to that line.
func (g *Game) drawEditBar(dst *ebiten.Image, r image.Rectangle) {
	e := g.sceneEdit
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), editPane)
	play := "▶ 재생"
	if e.playing {
		play = "■ 멈춤"
	}
	g.editBtn(dst, image.Rect(r.Min.X+12, r.Min.Y+14, r.Min.X+102, r.Min.Y+48), play, e.playing, func() { g.editPlay(!e.playing) })
	g.editBtn(dst, image.Rect(r.Min.X+108, r.Min.Y+14, r.Min.X+168, r.Min.Y+48), "처음", false, func() { g.editSeek(0, 0) })
	segs := g.editSegments()
	if len(segs) == 0 {
		return
	}
	x0, x1 := float64(r.Min.X+190), float64(r.Max.X-24)
	y := float64(r.Min.Y + 30)
	strokeLine(dst, float32(x0), float32(y), float32(x1), float32(y), 3, editLine)
	at := g.editPos()
	step := (x1 - x0) / float64(max(1, len(segs)-1))
	if len(segs) == 1 {
		step = 0
	}
	px, py := editCursor(e)
	lastLabel := math.Inf(-1)
	for i, seg := range segs {
		x := x0 + float64(i)*step
		if i <= at {
			strokeLine(dst, float32(x), float32(y), float32(math.Min(x+step, x0+float64(at)*step)), float32(y), 3, gold)
		}
		c := muted
		rad := float32(4)
		switch {
		case i == at:
			c, rad = editPick, 7
		case seg.speaker == "":
			rad = 3
		}
		fillCircle(dst, float32(x), float32(y), rad, c)
		if len(seg.enter) > 0 {
			fillCircle(dst, float32(x), float32(y-12), 3, editGhost)
		}
		if len(seg.exit) > 0 {
			fillCircle(dst, float32(x), float32(y+12), 3, editTarget)
		}
		hr := image.Rect(int(x-math.Max(4, step/2)), r.Min.Y+6, int(x+math.Max(4, step/2)), r.Max.Y-4)
		ni, li := seg.ni, seg.li
		e.hit(hr, func() { g.editSeek(ni, li) })
		label := seg.speaker
		if label == "" {
			continue
		}
		if w := g.width(label, 11); x-w/2 > lastLabel+4 || i == at {
			g.label(dst, label, x-w/2, y+16, 11, c)
			lastLabel = x + w/2
		}
		if image.Pt(px, py).In(hr) {
			tip := seg.speaker + ": " + seg.text
			if len(seg.enter) > 0 {
				tip += "  [등장 " + strings.Join(seg.enter, ", ") + "]"
			}
			if len(seg.exit) > 0 {
				tip += "  [퇴장 " + strings.Join(seg.exit, ", ") + "]"
			}
			for g.width(tip, 12) > x1-x0 && len([]rune(tip)) > 2 {
				tip = string([]rune(tip)[:len([]rune(tip))-2]) + "…"
			}
			g.label(dst, tip, x0, float64(r.Max.Y-26), 12, ink)
		}
	}
	if seg := segs[at]; !image.Pt(px, py).In(r) {
		tip := fmt.Sprintf("%d/%d · %s", at+1, len(segs), seg.text)
		for g.width(tip, 12) > x1-x0 && len([]rune(tip)) > 2 {
			tip = string([]rune(tip)[:len([]rune(tip))-2]) + "…"
		}
		g.label(dst, tip, x0, float64(r.Max.Y-26), 12, muted)
	}
}

// sceneEditButton opens the scene editor on the line shown (debug builds), top middle of a staged story screen.
func (g *Game) sceneEditButton(dst *ebiten.Image, o core.Observation) {
	if !g.Debug || g.scene == nil || g.scene.node != o.Node || len(g.scene.def.Nodes) == 0 || g.busy() {
		return
	}
	node, line := o.Node, g.lineIndex
	g.btn(dst, image.Rect(uiW/2-60, 10, uiW/2+60, 42), "장면 편집", func() { g.openSceneEdit(node, line) })
}
