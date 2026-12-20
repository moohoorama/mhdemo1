package gui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/mapedit"
	"srpg/internal/session"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Demo runs one piece of UI inside a real Game for cmd/_uidemo: a setup puts the game in
// the state the feature needs, then every frame steps the game by 1/60 s, draws it and
// saves the frame. The game code paths are the real ones, so a matching demo is a
// matching game.
type Demo struct {
	g             *Game
	frames, every int
	out           string
	frame         int
	safe          [4]int
	saved         bool
	step          func(frame int) // optional per-frame hook, run before the game advances
	stepped       int
	overlay       func(dst *ebiten.Image)
	replace       bool // the overlay draws the whole screen; the game's own screen is skipped
	err           error
	playGame      bool // drive the ordinary input/controller loop as well as animations
	// stage, duel and node are the data ids the demos play; the engine never names content, so
	// cmd/_uidemo passes them in
	stage, duel, node string
	trace             string
}

// DemoOptions say which demo to play and how. Frames go to Out every Every frames; Every <= 0
// saves nothing, for a host that captures the frames itself (cmd/_uidemo-vm). UIScale is the
// UI size setting in percent; 0 keeps the default.
type DemoOptions struct {
	Name, Out   string
	Stage, Duel string
	Node        string // story node the scene demos jump to
	Trace       string // autoplay JSONL recording to replay
	Frames      int
	Every       int
	UIScale     int
	Debug       bool   // srpg-gui -debug: the checking tools in the menus
	Safe        [4]int // left, top, right, bottom safe-area insets in device px; a black cutout circle is drawn in each nonzero one
}

// demos are the UI pieces cmd/_uidemo can show, by name.
var demos = map[string]func(d *Demo) error{
	"fonts": demoFonts,
}

// DemoNames lists the demos in name order.
func DemoNames() []string {
	out := []string{}
	for k := range demos {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// NewDemo builds the game from the ver5 directory root and prepares the demo, which plays in
// battle o.Stage (and o.Duel, for the duel demo).
func NewDemo(root string, o DemoOptions) (*Demo, error) {
	name, out, stage, duel, frames, every := o.Name, o.Out, o.Stage, o.Duel, o.Frames, o.Every
	setup, ok := demos[name]
	if !ok {
		return nil, fmt.Errorf("unknown demo %q (have %v)", name, DemoNames())
	}
	d, err := content.Load(filepath.Join(root, "assets", "data"))
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "uidemo")
	if err != nil {
		return nil, err
	}
	s, err := session.New(d, dir)
	if err != nil {
		return nil, err
	}
	g, err := New(s, filepath.Join(root, "assets", "fonts", "NotoSansKR.ttf"), 1, "")
	if err != nil {
		return nil, err
	}
	if every > 0 {
		if err = os.MkdirAll(out, 0755); err != nil {
			return nil, err
		}
	}
	cursorPos = func() (int, int) { return -100, -100 }
	if stage == "" && len(d.Stages) > 0 {
		stage = d.Stages[0].ID
	}
	for _, st := range d.Stages {
		if duel == "" && len(st.Duels) > 0 {
			duel = st.Duels[0].ID
		}
	}
	g.Debug = o.Debug
	shrunkFrame = func(w, h int, box image.Rectangle, s float64) {
		fmt.Fprintf(os.Stderr, "SHRUNK frame %d: design %dx%d box %v scale %.2f\n", g.ticks, w, h, box, s)
	}
	demo := &Demo{g: g, frames: frames, every: every, out: out, stepped: -1, stage: stage, duel: duel, node: o.Node, trace: o.Trace, safe: o.Safe}
	if err = setup(demo); err != nil {
		return nil, err
	}
	if o.UIScale > 0 {
		g.S.Settings.UIScale = o.UIScale
	}
	return demo, nil
}

// battle opens stage id straight into its first battle turn, allies deployed by plan.
func (d *Demo) battle(id string) error { return d.battleWith(id, nil) }

// battleWith is battle on a copy of the stage's map that tweak has changed first.
func (d *Demo) battleWith(id string, tweak func(*mapedit.Document)) error {
	g := d.g
	g.editor = &mapEditor{level: 1, facing: "NW", selected: -1, zoom: 1, brushSize: 4}
	g.editorOpen(g.S.Data.StageIndex(id))
	if tweak != nil {
		tweak(g.editor.doc)
	}
	g.editorTrial()
	e := g.S.Engine
	if e == nil {
		return fmt.Errorf("the changed map does not start a battle: %s", g.editor.message)
	}
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		return err
	}
	plan, err := e.DeploymentPlan()
	if err != nil {
		return err
	}
	for _, c := range plan {
		if _, err = e.Apply(c); err != nil {
			return err
		}
	}
	g.editorReturn = nil // the trial's "back to editor" button is not part of the battle screen
	g.ensureField(e.Observe())
	g.sync(e.Observe())
	g.modals = nil
	return nil
}

// firstAlly is the first allied unit on the field.
func (d *Demo) firstAlly() string {
	for _, u := range d.g.S.View().UnitViews {
		if u.Faction == "ally" {
			return u.ID
		}
	}
	return ""
}

// look centres the camera on a unit.
func (d *Demo) look(id string) {
	if v := d.g.vis[id]; v != nil {
		d.g.camX, d.g.camY = d.g.field.Center(v.u, v.v)
	}
}

// Layout takes the screen as given, so a host can play the demo at a phone's size.
func (d *Demo) Layout(w, h int) (int, int) {
	if d.safe != [4]int{} {
		SetSafeArea(d.safe[0], d.safe[1], d.safe[2], d.safe[3])
	}
	d.g.fit(float64(w), float64(h))
	return w, h
}

func (d *Demo) Update() error {
	if d.err != nil {
		return d.err
	}
	if d.frame >= d.frames {
		return ebiten.Termination
	}
	if !d.saved && d.frame > 0 {
		return nil // wait for the previous frame to be drawn
	}
	if d.frame > 0 {
		d.saved = false
	}
	d.g.ticks = d.frame // the frame number is the clock a capture's sound trace keeps
	if d.step != nil && d.stepped != d.frame {
		d.stepped = d.frame
		d.step(d.frame)
	}
	if d.playGame {
		return d.g.Update()
	}
	d.g.updateMusic(1.0 / 60)
	d.g.advance(1.0 / 60)
	return nil
}

func (d *Demo) Draw(dst *ebiten.Image) {
	if d.saved {
		return
	}
	if !d.replace {
		d.g.Draw(dst)
	}
	if d.overlay != nil {
		d.overlay(dst)
	}
	d.drawCutouts(dst)
	if d.every > 0 && d.frame%d.every == 0 {
		img := image.NewRGBA(dst.Bounds())
		dst.ReadPixels(img.Pix)
		f, err := os.Create(filepath.Join(d.out, fmt.Sprintf("frame-%04d.png", d.frame)))
		if err == nil {
			err = png.Encode(f, img)
			f.Close()
		}
		if err != nil {
			d.err = err
		}
	}
	d.saved = true
	d.frame++
}

// demoFonts shows the bundled faces over the battle screen.
func demoFonts(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	d.look(d.firstAlly())
	g := d.g
	d.overlay = func(dst *ebiten.Image) {
		rect(dst, 300, 250, 680, 330, color.NRGBA{R: 16, G: 12, B: 10, A: 230})
		write(dst, "제7턴 일기토 402 +220", g.brush(84), 330, 262, color.White)
		write(dst, "황건적의 난 · 유비군 차례", g.serif(30, 900), 330, 400, gold)
		write(dst, "형님, 화웅의 목은 술이 식기 전에 베어 오겠습니다.", g.serif(22, 700), 330, 460, ink)
		g.label(dst, "본문 글꼴(Noto Sans KR)은 그대로", 330, 520, 18, muted)
	}
	return nil
}

// pair moves the first enemy next to the first ally and frames them, like the
// mockup's 장비 and 황건 도적 pair.
func (d *Demo) pair() (ally, enemy string, err error) {
	return d.pairWith(func(core.Unit) bool { return true })
}

// pairOwn is pair for the first ally the player commands.
func (d *Demo) pairOwn() (ally, enemy string, err error) {
	return d.pairWith(func(u core.Unit) bool { return !u.AI })
}

// pairWith moves the first enemy beside the first ally that pick takes and that has room, east of them
// first, and frames the two. A cell another unit stands on or the enemy cannot enter is passed over, so
// the stage's own units keep their cells (B01's merchant 장세평 east of 관우, B10's 관우 east of 진도).
func (d *Demo) pairWith(pick func(core.Unit) bool) (ally, enemy string, err error) {
	g := d.g
	e := g.S.Engine
	snap := e.Snapshot()
	ei := -1
	for i, u := range snap.Units {
		if u.Faction == "enemy" && u.HP > 0 && ei < 0 {
			enemy, ei = u.ID, i
		}
	}
	if ei < 0 {
		return "", "", fmt.Errorf("no enemy on the field")
	}
	held := map[content.Point]bool{}
	for i, u := range snap.Units {
		if u.HP > 0 && i != ei {
			held[content.Point{X: u.X, Y: u.Y}] = true
		}
	}
	for _, u := range snap.Units {
		if u.Faction != "ally" || u.HP <= 0 || !pick(u) {
			continue
		}
		for _, s := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			x, y := u.X+s[0], u.Y+s[1]
			if held[content.Point{X: x, Y: y}] || e.StepCost(enemy, x, y) <= 0 {
				continue
			}
			snap.Units[ei].X, snap.Units[ei].Y = x, y
			if g.S.Engine, err = core.Restore(g.S.Data, snap); err != nil {
				return "", "", err
			}
			g.sync(g.S.View())
			g.camX, g.camY = g.field.Center(float64(u.X)+.5, float64(u.Y)+.5)
			return u.ID, enemy, nil
		}
	}
	return "", "", fmt.Errorf("no ally with a free cell beside them for %s", enemy)
}

// setHP changes a unit's HP in the engine, so the screen sync keeps it, and returns its max.
func (d *Demo) setHP(id string, k float64) (hp, maxHP int) {
	g := d.g
	snap := g.S.Engine.Snapshot()
	for i, u := range snap.Units {
		if u.ID == id {
			if v := g.unitView(g.S.View(), id); v != nil {
				maxHP = v.Stats.MaxHP
			}
			hp = int(float64(maxHP) * k)
			snap.Units[i].HP = hp
		}
	}
	if e, err := core.Restore(g.S.Data, snap); err == nil {
		g.S.Engine = e
	} else {
		d.err = err
	}
	return hp, maxHP
}

// hit applies an HP change to unit id from fraction from to fraction to and shows it.
func (d *Demo) hit(actor, id string, from, to float64, crit bool) {
	before, _ := d.setHP(id, from)
	d.g.sync(d.g.S.View())
	after, _ := d.setHP(id, to)
	events := []core.Event{}
	if crit {
		events = append(events, core.Event{Kind: "critical", Actor: actor, Target: id})
	}
	if after < before {
		events = append(events, core.Event{Kind: "damage", Actor: actor, Target: id, Amount: before - after})
	} else {
		events = append(events, core.Event{Kind: "heal", Actor: actor, Target: id, Amount: after - before})
	}
	d.g.strike(nil, events)
}

// edit changes the engine state through a snapshot and resyncs the screen.
func (d *Demo) edit(f func(s *core.State)) {
	g := d.g
	snap := g.S.Engine.Snapshot()
	f(&snap)
	e, err := core.Restore(g.S.Data, snap)
	if err != nil {
		d.err = err
		return
	}
	g.S.Engine = e
	g.sync(e.Observe())
}

// drawCutouts paints a black display cutout in the middle of each inset of -safe, so a capture shows what
// the safe area keeps text away from.
func (d *Demo) drawCutouts(dst *ebiten.Image) {
	w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	black := color.NRGBA{A: 255}
	l, t, r, b := float32(d.safe[0]), float32(d.safe[1]), float32(d.safe[2]), float32(d.safe[3])
	if l > 0 {
		vector.FillCircle(dst, l/2, h/2, l*.35, black, true)
	}
	if t > 0 {
		vector.FillCircle(dst, w/2, t/2, t*.35, black, true)
	}
	if r > 0 {
		vector.FillCircle(dst, w-r/2, h/2, r*.35, black, true)
	}
	if b > 0 {
		vector.FillCircle(dst, w/2, h-b/2, b*.35, black, true)
	}
}
