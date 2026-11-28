package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"srpg/internal/core"
	"srpg/internal/session"
)

// The debug record and F12 feedback (docs/plan-debug-feedback.md): the game keeps, in memory, the last few stretches
// of play, each with the whole state it began in and what was clicked, pressed and asked of the game since; F12 takes
// the screen as it was, asks for a comment and writes it all to <save folder>/feedback/<time>/.

const fbSegments = 3 // stretches of play kept

type fbEvent struct {
	Tick    int              `json:"tick"`
	Sec     float64          `json:"sec"`
	Kind    string           `json:"kind"` // click, keys, request
	UI      *[2]int          `json:"ui,omitempty"`
	Button  string           `json:"button,omitempty"` // the button under a click
	Window  string           `json:"window,omitempty"` // the window open over the screen
	Cell    *[2]int          `json:"cell,omitempty"`   // the map cell under a click
	Tile    *[2]int          `json:"tile,omitempty"`   // and its small tile
	Keys    []string         `json:"keys,omitempty"`
	Request *session.Request `json:"request,omitempty"`
	OK      *bool            `json:"ok,omitempty"`
	Error   string           `json:"error,omitempty"`
}

// fbPlace is where the game stands: a new one starts a new stretch.
type fbPlace struct {
	Screen string  `json:"screen"`
	Phase  string  `json:"phase,omitempty"`
	Node   string  `json:"node,omitempty"`
	Area   string  `json:"area,omitempty"`
	Spot   *[2]int `json:"spot,omitempty"`
	Stage  int     `json:"stage"`
	Round  int     `json:"round,omitempty"`
}

// key is what starts a new stretch: the screen, the phase, the chapter (not each line's node), the area, the stage.
func (p fbPlace) key() string {
	chapter, _, _ := strings.Cut(p.Node, "-")
	return fmt.Sprint(p.Screen, "|", p.Phase, "|", chapter, "|", p.Area, "|", p.Stage)
}

type fbSegment struct {
	Place   fbPlace     `json:"place"`
	Started string      `json:"started"`
	Tick    int         `json:"tick"`
	State   *core.State `json:"state,omitempty"` // the whole game as the stretch began
	Events  []fbEvent   `json:"events"`
}

type feedback struct {
	segs     []*fbSegment
	open     bool
	wantShot bool
	shot     *image.RGBA
	text     []rune
	dir      string // where bundles go; the save folder's feedback/ when empty
}

// fbInput is what the player did this tick, read from the devices (or given by a test).
type fbInput struct {
	click *image.Point
	keys  []ebiten.Key
}

func (g *Game) fbPlace() fbPlace {
	p := fbPlace{Screen: g.S.Screen}
	if g.S.Engine == nil {
		return p
	}
	o := g.S.View()
	p.Phase, p.Node, p.Stage, p.Round = o.Phase, o.Node, o.Stage, o.Round
	if o.Spot.Area != "" {
		at := o.Spot.At
		p.Area, p.Spot = o.Spot.Area, &at
	}
	return p
}

// fbSegment is the stretch of play now, a new one (with the state it begins in) when the place changed.
func (g *Game) fbSegment() *fbSegment {
	f := &g.fb
	p := g.fbPlace()
	if n := len(f.segs); n > 0 && f.segs[n-1].Place.key() == p.key() {
		return f.segs[n-1]
	}
	s := &fbSegment{Place: p, Started: time.Now().Format(time.RFC3339), Tick: g.ticks, Events: []fbEvent{}}
	if g.S.Engine != nil {
		st := g.S.Engine.Snapshot()
		s.State = &st
	}
	f.segs = append(f.segs, s)
	if len(f.segs) > fbSegments {
		f.segs = f.segs[len(f.segs)-fbSegments:]
	}
	return s
}

func (g *Game) fbEvent(e fbEvent) {
	e.Tick, e.Sec = g.ticks, g.uiSeconds
	s := g.fbSegment()
	s.Events = append(s.Events, e)
}

// fbDevices reads this tick's click and keys.
func fbDevices() fbInput {
	var in fbInput
	if mouseJustPressed(ebiten.MouseButtonLeft) {
		x, y := cursorPos()
		in.click = &image.Point{x, y}
	}
	in.keys = inpututil.AppendJustPressedKeys(nil)
	return in
}

// fbRecord notes a tick's input: a click with the button and the map cell under it, the keys pressed.
func (g *Game) fbRecord(in fbInput) {
	g.fbSegment()
	if c := in.click; c != nil {
		e := fbEvent{Kind: "click", UI: &[2]int{c.X, c.Y}, Window: g.overlay()}
		for i := len(g.buttons) - 1; i >= 0; i-- { // the last drawn lies on top
			if c.In(g.buttons[i].rect) {
				e.Button = g.buttons[i].label
				if e.Button == "" {
					e.Button = fmt.Sprintf("(%d,%d %dx%d)", g.buttons[i].rect.Min.X, g.buttons[i].rect.Min.Y, g.buttons[i].rect.Dx(), g.buttons[i].rect.Dy())
				}
				break
			}
		}
		if e.Button == "" && e.Window == "" && g.field != nil && g.S.Screen == "playing" {
			k := uiPx / worldPx
			cx, cy := g.toCanvas(float64(c.X)*k, float64(c.Y)*k)
			mx, my := g.field.Cell(cx, cy)
			u, v := g.cellAt(cx, cy)
			t := smallTileAt(u, v)
			e.Cell, e.Tile = &[2]int{mx, my}, &[2]int{t[0], t[1]}
		}
		g.fbEvent(e)
	}
	if len(in.keys) > 0 {
		names := make([]string, len(in.keys))
		for i, k := range in.keys {
			names[i] = k.String()
		}
		g.fbEvent(fbEvent{Kind: "keys", Keys: names})
	}
}

// fbRequest notes what was asked of the game and how it went.
func (g *Game) fbRequest(q session.Request, r session.Response) {
	ok := r.OK
	g.fbEvent(fbEvent{Kind: "request", Request: &q, OK: &ok, Error: r.Error})
}

// openFeedback takes the screen as it is and opens the comment window over it.
func (g *Game) openFeedback() {
	g.fb.open, g.fb.wantShot, g.fb.shot, g.fb.text = true, true, nil, nil
}

// fbShoot keeps the frame drawn under the comment window, before the window is drawn on it.
func (g *Game) fbShoot(dst *ebiten.Image) {
	if !g.fb.wantShot {
		return
	}
	g.fb.wantShot = false
	img := image.NewRGBA(dst.Bounds())
	dst.ReadPixels(img.Pix)
	g.fb.shot = img
}

// updateFeedback types the comment: Enter keeps it, Shift+Enter breaks the line, Esc drops it.
func (g *Game) updateFeedback() {
	f := &g.fb
	f.text = ebiten.AppendInputChars(f.text)
	if keyJustPressed(ebiten.KeyBackspace) && len(f.text) > 0 {
		f.text = f.text[:len(f.text)-1]
	}
	shift := ebiten.IsKeyPressed(ebiten.KeyShift)
	switch {
	case keyJustPressed(ebiten.KeyEnter) && shift:
		f.text = append(f.text, '\n')
	case keyJustPressed(ebiten.KeyEnter):
		g.saveFeedback()
	case keyJustPressed(ebiten.KeyEscape):
		f.open = false
	}
	if mouseJustPressed(ebiten.MouseButtonLeft) {
		x, y := cursorPos()
		for _, b := range g.buttons {
			if image.Pt(x, y).In(b.rect) && b.click != nil {
				b.click()
				return
			}
		}
	}
}

// saveFeedback writes the comment, the screen, the stretches of play and the state now, and closes the window.
func (g *Game) saveFeedback() {
	f := &g.fb
	f.open = false
	dir, err := g.writeFeedback(time.Now())
	if err != nil {
		g.toast("의견 저장 실패: "+err.Error(), bad)
		return
	}
	g.toast("의견 저장: "+dir, good)
}

func (g *Game) writeFeedback(at time.Time) (string, error) {
	f := &g.fb
	base := f.dir
	if base == "" {
		base = "reports/feedback"
		if g.S.Store.Dir != "" {
			base = filepath.Join(g.S.Store.Dir, "feedback")
		}
	}
	dir := filepath.Join(base, at.Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	put := func(name string, v any) error {
		b, err := json.MarshalIndent(v, "", " ")
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), b, 0o644)
	}
	if err := os.WriteFile(filepath.Join(dir, "comment.txt"), []byte(string(f.text)+"\n"), 0o644); err != nil {
		return "", err
	}
	if f.shot != nil {
		file, err := os.Create(filepath.Join(dir, "screen.png"))
		if err != nil {
			return "", err
		}
		err = png.Encode(file, f.shot)
		file.Close()
		if err != nil {
			return "", err
		}
	}
	if err := put("record.json", f.segs); err != nil {
		return "", err
	}
	if g.S.Engine != nil {
		if err := put("now.json", g.S.Engine.Snapshot()); err != nil {
			return "", err
		}
	}
	meta := map[string]any{"at": at.Format(time.RFC3339), "place": g.fbPlace(), "ui": [2]int{uiW, uiH}, "ui_px": uiPx,
		"ui_scale": g.uiScale(), "tick": g.ticks}
	if err := put("meta.json", meta); err != nil {
		return "", err
	}
	return dir, nil
}

// drawFeedback is the comment window in the middle of the screen.
func (g *Game) drawFeedback(dst *ebiten.Image) {
	if !g.fb.open {
		return
	}
	rect(dst, 0, 0, float32(uiW), float32(uiH), color.NRGBA{A: 150})
	w, h := 640, 300
	r := image.Rect((uiW-w)/2, (uiH-h)/2, (uiW+w)/2, (uiH+h)/2)
	g.titled(dst, r, "의견 남기기")
	box := image.Rect(r.Min.X+20, r.Min.Y+30, r.Max.X-20, r.Max.Y-64)
	rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), color.NRGBA{R: 20, G: 16, B: 14, A: 235})
	strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx()-1), float32(box.Dy()-1), 1, goldDim)
	text := string(g.fb.text)
	if int(g.uiSeconds*2)%2 == 0 {
		text += "▏"
	}
	y := float64(box.Min.Y + 8)
	for _, para := range strings.Split(text, "\n") {
		lines := g.wrapLines(para, 15, float64(box.Dx()-16))
		if len(lines) == 0 {
			lines = []string{""}
		}
		for _, l := range lines {
			if y+22 > float64(box.Max.Y) {
				break
			}
			g.label(dst, l, float64(box.Min.X+8), y, 15, ink)
			y += 22
		}
	}
	g.label(dst, "Enter 저장 · Shift+Enter 줄바꿈 · Esc 취소", float64(r.Min.X+20), float64(r.Max.Y-50), 13, muted)
	g.centeredBtn(dst, image.Rect(r.Max.X-220, r.Max.Y-52, r.Max.X-124, r.Max.Y-18), "저장", g.saveFeedback)
	g.centeredBtn(dst, image.Rect(r.Max.X-116, r.Max.Y-52, r.Max.X-20, r.Max.Y-18), "취소", func() { g.fb.open = false })
}
