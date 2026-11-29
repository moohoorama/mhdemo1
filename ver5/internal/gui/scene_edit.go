package gui

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/scenes"
	"srpg/internal/session"

	"github.com/hajimehoshi/ebiten/v2"
)

// The scene editor (debug builds) plays a story scene on the game's own story screen, set in the middle of the
// window, and edits it from the margins around it: the scenes on the left, what the picked person does on the right,
// the play button and the scene's lines along the bottom. Nothing of the scene's playing is done here: the story
// screen draws it and updateScene moves it, so what the editor shows is what the game shows.

// The margins round the story screen, in panel px (the window's design px, UI size 100%).
const editL, editR, editT, editB = 250, 340, 48, 104

type sceneEditor struct {
	id         string  // the scene shown
	ni         int     // its node shown
	playing    bool    // the lines go on by themselves, as auto paging would
	wait       float64 // seconds the line has stood still, toward the next
	freeCam    bool    // the camera is the editor's, moved by the edge arrows, not the scene's
	camX, camY float64
	sel        string // the cast member picked
	names      bool   // name plates under everyone
	listTop    float64
	panelTop   float64
	hits       []editHit // what the panels drawn last can be clicked on
	fromTitle  bool      // opened from the title menu: closing goes back there
	instant    bool      // the player's own InstantText, put back on closing
	stamps     map[string]time.Time
	tick       int
	message    string
	msgBad     bool
	msgAt      float64
	panelPx    float64 // device px a panel px
	winW, winH int     // the window, in panel px
	lineStart  map[string][2]float64
	window     [2]int // the window's size before the editor widened it
	grow       bool   // widen the window on the first tick (window calls belong in the game loop)

	dirty      bool            // changed since read or saved
	undo, redo []*scenes.Scene // the scene as it was before each change, and the changes undone
	pick       *editPickCell   // a cell to click on the story screen
	choose     *editChoice     // a list to choose from in the side panel
	entry      *textEntry      // words being typed in the side panel
	entryLabel string
	entrySet   func(string)
	together   bool    // new steps go into the line's last group, to start with it
	closeAt    float64 // when 닫기 was pressed with changes unsaved: a second press soon closes anyway
}

// editGrowWindow widens the window as the editor opens; demos and tests, which size their own screen, turn it off.
var editGrowWindow = true

// growWindow widens the window by the editor's margins, so the story screen keeps the size it had in the game, as
// far as the monitor allows.
func (e *sceneEditor) growWindow() {
	if ebiten.IsFullscreen() {
		return
	}
	w, h := ebiten.WindowSize()
	if w <= 0 || h <= 0 {
		return
	}
	k := min(float64(w)/Width, float64(h)/Height)
	mw, mh := ebiten.Monitor().Size()
	nw := min(w+int(float64(editL+editR)*k), mw)
	nh := min(h+int(float64(editT+editB)*k), mh-60) // the menu bar and the title bar
	if nw > w || nh > h {
		e.window = [2]int{w, h}
		ebiten.SetWindowSize(nw, nh)
	}
}

type editHit struct {
	r  image.Rectangle
	fn func()
}

// editCursor is the mouse in panel px; screenshot drivers replace it.
var editCursor = func(e *sceneEditor) (int, int) {
	x, y := ebiten.CursorPosition()
	if pointer.used {
		x, y = pointer.x, pointer.y
	}
	return int(float64(x) / e.panelPx), int(float64(y) / e.panelPx)
}

// openSceneEdit opens the editor on the scene node is staged in, at that node's line.
func (g *Game) openSceneEdit(node string, line int) {
	def, at := g.scenes.For(node)
	if def == nil || g.S.Engine == nil {
		return
	}
	e := &sceneEditor{id: def.ID, ni: at, names: true, instant: g.S.Settings.InstantText, panelPx: 1, winW: Width, winH: Height}
	g.sceneEdit = e
	g.S.Settings.InstantText = true
	e.grow = editGrowWindow
	e.stamps = g.editStamps()
	g.editSeek(at, line)
}

// openSceneEditFromTitle starts a story at the first scene and opens the editor on it.
func (g *Game) openSceneEditFromTitle() {
	first := ""
	for _, p := range g.scenes.Files() {
		if list := g.scenes.File(p); len(list) > 0 && len(list[0].Nodes) > 0 {
			first = list[0].Nodes[0]
			break
		}
	}
	if first == "" || !g.request(session.Request{Op: "new", Seed: g.seed, Discard: true}).OK {
		return
	}
	g.openSceneEdit(first, 0)
	if g.sceneEdit != nil {
		g.sceneEdit.fromTitle = true
	}
}

func (g *Game) closeSceneEdit() {
	e := g.sceneEdit
	if e.dirty && g.uiSeconds-e.closeAt > 3 {
		e.closeAt = g.uiSeconds
		g.editSay(true, "저장하지 않은 변경이 있음: 한 번 더 누르면 버리고 닫음")
		return
	}
	if e.dirty {
		g.editRevert()
	}
	g.S.Settings.InstantText = e.instant
	g.sceneEdit, g.edgeOn = nil, false
	if e.window != [2]int{} {
		ebiten.SetWindowSize(e.window[0], e.window[1])
	}
	g.RestartScene()
	if e.fromTitle {
		g.request(session.Request{Op: "title", Discard: true})
	}
}

func (e *sceneEditor) def(g *Game) *scenes.Scene { return g.scenes.Scenes[e.id] }

// node is the story node shown.
func (e *sceneEditor) node(g *Game) string {
	def := e.def(g)
	if def == nil || len(def.Nodes) == 0 {
		return ""
	}
	return def.Nodes[min(e.ni, len(def.Nodes)-1)]
}

// obs is the story as the editor shows it: at its node, whatever node the game itself is at.
func (g *Game) editObs() core.Observation {
	o := g.S.View()
	node := g.sceneEdit.node(g)
	o.Phase, o.Node, o.Dialogue = "scenario", node, g.S.Data.Node(node)
	return o
}

// editLines is how many lines node shows, and whether beats follow its last line.
func (g *Game) editLines(def *scenes.Scene, node string) (int, bool) {
	n := len(g.nodeLines(g.S.Data.Node(node)))
	return n, len(def.Line(node, n)) > 0
}

// editSeek puts the scene where node ni's line li begins: the scene opened afresh, the nodes before settled at
// once, the lines before played out at once, and line li's beats waiting to play.
func (g *Game) editSeek(ni, li int) {
	e := g.sceneEdit
	def := e.def(g)
	if def == nil || len(def.Nodes) == 0 {
		return
	}
	e.ni, e.wait = max(0, min(ni, len(def.Nodes)-1)), 0
	g.RestartScene()
	o := g.editObs()
	g.shownNode, g.lineIndex, g.lineTyping = o.Node, 0, startTyping(g.textSeconds)
	g.dialogueAnim = dialogueAnim{}
	if g.mapArt(def.Map) == nil {
		g.editSay(true, "장면 맵을 그릴 수 없음: %s", def.Map)
		return
	}
	// opened on its own, as the file stages it: not taken over by the walk the game may be on (adoptScene), so an
	// event's scene starts where its cast says, the hero included
	g.openScene(def)
	for _, n := range def.Nodes[:e.ni] {
		g.settleNode(n)
	}
	g.scene.node, g.scene.held, g.scene.focus = o.Node, map[string]bool{}, ""
	g.startLine(0)
	n, closing := g.editLines(def, o.Node)
	last := n - 1
	if closing {
		last = n
	}
	for k := 0; k < min(li, last); k++ {
		g.skipBeats()
		g.intro = nil
		g.lineIndex = k + 1
		g.startLine(k + 1)
	}
	g.scene.fade = 0 // the scene opens out of black as it plays; stopped, it is shown at once
	g.editMarkLineStart()
	if !e.freeCam {
		g.camX, g.camY = g.sceneCam()
	}
}

// editMarkLineStart keeps where everyone stands as the line's beats begin, for the marks of the picked person.
func (g *Game) editMarkLineStart() {
	e := g.sceneEdit
	e.lineStart = map[string][2]float64{}
	if g.scene == nil {
		return
	}
	for k, v := range g.scene.actors {
		if !v.gone {
			e.lineStart[k] = [2]float64{v.u, v.v}
		}
	}
}

// editNext goes on a line (or to the beats after a node's last line, or the next node); at the scene's end it stops.
func (g *Game) editNext() {
	e := g.sceneEdit
	def := e.def(g)
	if def == nil || g.scene == nil {
		return
	}
	n, closing := g.editLines(def, e.node(g))
	switch {
	case g.lineIndex+1 < n:
		g.lineIndex++
		g.lineTyping = startTyping(g.textSeconds)
		g.startLine(g.lineIndex)
	case g.lineIndex < n && closing:
		g.lineIndex = n
		g.startLine(n)
	case e.ni+1 < len(def.Nodes):
		e.ni++ // the story screen opens the node's first line as it draws it
	default:
		e.playing = false
		return
	}
	g.editMarkLineStart()
}

// editPos is the place shown as one index along the scene's lines (the progress bar's).
func (g *Game) editPos() int {
	e := g.sceneEdit
	i := 0
	for k, seg := range g.editSegments() {
		if seg.ni == e.ni && seg.li <= g.lineIndex {
			i = k
		}
	}
	return i
}

// editSeg is one stop of the progress bar: a line of a node, or the beats after a node's last line.
type editSeg struct {
	ni, li   int
	speaker  string // who says the line; "해설" for narration, "" for the beats after a node
	text     string
	enter    []string // who walks on before it
	exit     []string // who leaves
	striking bool
}

func (g *Game) editSegments() []editSeg {
	e := g.sceneEdit
	def := e.def(g)
	if def == nil {
		return nil
	}
	var out []editSeg
	for ni, node := range def.Nodes {
		d := g.S.Data.Node(node)
		lines := g.nodeLines(d)
		n, closing := g.editLines(def, node)
		if closing {
			n++
		}
		for li := range n {
			seg := editSeg{ni: ni, li: li}
			if li < len(lines) {
				seg.text = lines[li].text
				switch {
				case len(lines[li].speakers) > 0:
					seg.speaker = strings.Join(lines[li].speakers, "·")
				case d.Kind == "narrate":
					seg.speaker = "해설"
				case d.Kind == "scene":
					seg.speaker = d.Place
				}
			}
			for _, group := range def.Line(node, li) {
				for _, st := range group {
					switch {
					case len(st.Enter) > 0 && !slices.Contains(seg.enter, st.Actor):
						seg.enter = append(seg.enter, st.Actor)
					case st.Exit && !slices.Contains(seg.exit, st.Actor):
						seg.exit = append(seg.exit, st.Actor)
					}
					seg.striking = seg.striking || st.Strike != "" || st.Fall || st.Kill
				}
			}
			out = append(out, seg)
		}
	}
	return out
}

func (g *Game) editSay(bad bool, format string, args ...any) {
	e := g.sceneEdit
	e.message, e.msgBad, e.msgAt = fmt.Sprintf(format, args...), bad, g.uiSeconds
}

func (g *Game) updateSceneEdit() error {
	e := g.sceneEdit
	e.tick++
	if e.grow {
		e.grow = false
		e.growWindow()
	}
	if e.tick%60 == 0 {
		g.editReload()
	}
	typing := e.entry != nil
	if typing {
		switch done, cancel := e.entry.update(); {
		case done:
			g.editEntryDone()
		case cancel:
			e.entry = nil
		}
	} else {
		g.editKeys()
	}
	g.edgeOn = false
	px, py := editCursor(e)
	inner := image.Rect(editL, editT, e.winW-editR, e.winH-editB)
	over := image.Pt(px, py)
	if _, wy := ebiten.Wheel(); wy != 0 {
		switch {
		case over.X < editL && over.Y > editT:
			e.listTop = max(0, e.listTop-wy*48)
		case over.X >= e.winW-editR && over.Y > editT:
			e.panelTop = max(0, e.panelTop-wy*48)
		}
	}
	if over.In(inner) && g.field != nil {
		g.edgeDir, g.edgeOn = g.editEdge()
	}
	if mouseJustPressed(ebiten.MouseButtonLeft) {
		hit := false
		for i := len(e.hits) - 1; i >= 0; i-- {
			if over.In(e.hits[i].r) {
				e.hits[i].fn()
				hit = true
				break
			}
		}
		if !hit && over.In(inner) && !g.edgeOn {
			if pk := e.pick; pk != nil {
				e.pick = nil
				pk.set(g.editCell(cursorWorld()))
			} else {
				g.editPick()
			}
		}
	}
	if g.edgeOn && mousePressed(ebiten.MouseButtonLeft) {
		if !e.freeCam {
			e.freeCam, e.camX, e.camY = true, g.camX, g.camY
		}
		w := edgeWays[g.edgeDir]
		e.camX += float64(w[0]) * 12 / g.zoom
		e.camY += float64(w[1]) * 12 / g.zoom
	}
	if e.playing {
		g.advance(1.0 / 60)
		g.editAuto()
	}
	if e.freeCam {
		g.camX, g.camY = e.camX, e.camY
	}
	return nil
}

// editKeys: Space plays or pauses, Esc drops a cell or list asked for, Ctrl/Cmd+Z undoes (with Shift redoes),
// Ctrl/Cmd+S saves.
func (g *Game) editKeys() {
	e := g.sceneEdit
	mod := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	switch {
	case keyJustPressed(ebiten.KeyEscape):
		e.pick, e.choose = nil, nil
	case keyJustPressed(ebiten.KeySpace):
		g.editPlay(!e.playing)
	case mod && keyJustPressed(ebiten.KeyZ) && ebiten.IsKeyPressed(ebiten.KeyShift):
		g.editRedo()
	case mod && keyJustPressed(ebiten.KeyZ):
		g.editUndo()
	case mod && keyJustPressed(ebiten.KeyS):
		g.editSave()
	}
}

// editPlay plays or pauses; playing gives the camera back to the scene.
func (g *Game) editPlay(on bool) {
	e := g.sceneEdit
	e.playing = on
	if on {
		e.freeCam = false
		def := e.def(g)
		n, closing := g.editLines(def, e.node(g))
		if g.scene != nil && !g.sceneBusy() && g.lineIndex >= n-1 && !closing && e.ni == len(def.Nodes)-1 {
			g.editSeek(0, 0) // at the very end: from the top again
			e.playing = true
		}
	}
}

// editAuto turns to the next line a second after the line's beats have played out, as auto paging would.
func (g *Game) editAuto() {
	e := g.sceneEdit
	if g.scene == nil || g.sceneBusy() || g.intro != nil || g.scene.leaving {
		e.wait = 0
		return
	}
	if e.wait += 1.0 / 60; e.wait < 1.2 {
		return
	}
	e.wait = 0
	g.editNext()
}

// editEdge is the edge arrow under the cursor over the story screen: the band along its edge, any way the map
// goes on.
func (g *Game) editEdge() (int, bool) {
	wx, wy := cursorWorld()
	edge := float64(worldW) * .05
	dx, dy := 0, 0
	switch {
	case wx < edge:
		dx = -1
	case wx >= float64(worldW)-edge:
		dx = 1
	}
	switch {
	case wy < edge:
		dy = -1
	case wy >= float64(worldH)-edge:
		dy = 1
	}
	for i, w := range edgeWays {
		if w == [2]int{dx, dy} && (dx != 0 || dy != 0) {
			return i, true
		}
	}
	return 0, false
}

// editActorAt is the cast member whose figure is under world point (wx, wy), the front one when they overlap.
func (g *Game) editActorAt(wx, wy float64) string {
	s := g.scene
	if s == nil {
		return ""
	}
	best, bestY := "", math.Inf(-1)
	for _, key := range slices.Sorted(func(yield func(string) bool) {
		for k := range s.actors {
			if !yield(k) {
				return
			}
		}
	}) {
		v := s.actors[key]
		if v.gone {
			continue
		}
		x, y := g.field.Center(v.u, v.v)
		sx, sy := g.toScreen(x, y-v.lift-g.field.groundLift(v.u, v.v))
		half, top := 10*g.zoom, math.Max(24, v.top)*g.zoom
		if wx >= sx-half && wx <= sx+half && wy >= sy-top && wy <= sy+4*g.zoom && sy > bestY {
			best, bestY = key, sy
		}
	}
	return best
}

// editCell is the whole game cell under world point (wx, wy).
func (g *Game) editCell(wx, wy float64) (int, int) {
	u, v := g.cellAt(g.toCanvas(wx, wy))
	return int(math.Round(u)), int(math.Round(v))
}

// editPick picks the person clicked on the story screen, or tells the cell clicked.
func (g *Game) editPick() {
	e := g.sceneEdit
	wx, wy := cursorWorld()
	if key := g.editActorAt(wx, wy); key != "" {
		e.sel, e.panelTop = key, 0
		return
	}
	u, v := g.editCell(wx, wy)
	e.sel = ""
	g.editSay(false, "칸 (%d, %d)", u, v)
}

// editStamps is when each file the editor shows was last changed: the scene files and the scenario's.
func (g *Game) editStamps() map[string]time.Time {
	out := map[string]time.Time{}
	for _, pat := range []string{"assets/scenes/*.json", "assets/scenario/*/*.json", "assets/data/*.json"} {
		paths, _ := filepath.Glob(filepath.Join(g.root, pat))
		for _, p := range paths {
			if fi, err := os.Stat(p); err == nil {
				out[p] = fi.ModTime()
			}
		}
	}
	return out
}

// editReload reads the scenes and the story again when a file of them changed on disk (an agent's edit, a
// staging script) and plays the line shown again.
func (g *Game) editReload() {
	e := g.sceneEdit
	now := g.editStamps()
	var scenesChanged, dataChanged bool
	var changed []string
	for p, t := range now {
		if old, ok := e.stamps[p]; !ok || !old.Equal(t) {
			changed = append(changed, filepath.Base(p))
			if strings.Contains(p, string(filepath.Separator)+"scenes"+string(filepath.Separator)) {
				scenesChanged = true
			} else {
				dataChanged = true
			}
		}
	}
	if len(changed) == 0 {
		return
	}
	e.stamps = now
	if dataChanged {
		d, err := content.Load(filepath.Join(g.root, "assets", "data"))
		if err != nil {
			g.editSay(true, "다시 읽기 실패: %v", err)
			return
		}
		g.S.Data = d
	}
	if scenesChanged && e.dirty {
		g.editSay(true, "장면 파일이 밖에서 바뀜: 저장하면 덮어쓰고, '파일대로'는 밖의 것을 읽음")
		scenesChanged = false
	}
	if scenesChanged {
		b, err := scenes.Load(filepath.Join(g.root, "assets", "scenes"))
		if err != nil {
			g.editSay(true, "다시 읽기 실패: %v", err)
			return
		}
		g.scenes = b
	}
	slices.Sort(changed)
	li, playing := g.lineIndex, e.playing
	g.editSeek(e.ni, li)
	e.playing = playing
	g.editSay(false, "다시 읽음: %s", strings.Join(changed, ", "))
}
