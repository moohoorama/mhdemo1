package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenes"
)

type titleMode int

const (
	titleDefault titleMode = iota
	titleCoalition
	titleXuzhou
	titleBaimen
	titleGuandu
	titleLongzhong
	titleXiangyang
	titleHanzhong
	titleRedCliff
	titleJiameng
	titleChase
	titleFlood
	titleYiling
)

// The furthest eligible loop wins across chronicle entries, regardless of file order.
func (g *Game) titleProgress() titleMode {
	r := g.reel.reel
	if r.Loop != "oath" {
		return titleDefault
	}
	reached := map[string]bool{}
	for _, e := range g.S.Chronicle() {
		if !e.Bad {
			reached[e.Node] = true
		}
	}
	if len(reached) == 0 {
		return titleDefault
	}
	var mode titleMode
	for _, w := range g.S.Data.Waypoints() {
		if !reached[w.Node] {
			continue
		}
		romance := strings.HasSuffix(w.Act, "-연의")
		if romance && (w.Chapter > 40 || w.Chapter == 40 && w.Stage != "") {
			return titleYiling
		}
		if romance && w.Chapter >= 38 && r.Flood != nil && g.mapArt(r.Flood.Map) != nil {
			mode = titleFlood
			continue
		}
		virtual := strings.HasSuffix(w.Act, "-가상")
		if virtual && w.Chapter >= 35 { // the first record after the enthronement that closes chapter 34
			mode = max(mode, titleHanzhong)
		} else if virtual && (w.Chapter > 27 || w.Chapter == 27 && (w.Stage != "" || w.Recap)) {
			mode = max(mode, titleXiangyang)
		} else if romance && (w.Chapter > 33 || w.Chapter == 33 && (w.Stage != "" || w.Recap)) {
			mode = max(mode, titleJiameng)
		} else if romance && (w.Chapter > 27 || w.Chapter == 27 && w.Recap) {
			mode = max(mode, titleRedCliff)
		} else if w.Chapter >= 24 {
			mode = max(mode, titleLongzhong)
		} else if w.Chapter >= 19 {
			mode = max(mode, titleGuandu)
		} else if w.Chapter >= 16 {
			mode = max(mode, titleBaimen)
		} else if w.Chapter >= 12 {
			mode = max(mode, titleXuzhou)
		} else if w.Chapter > 5 || w.Chapter == 5 && w.Stage != "" {
			mode = max(mode, titleCoalition)
		}
		if g.reel.previewDangyang && (w.Chapter >= 27 || w.Chapter == 26 && strings.HasSuffix(w.Act, "-가상")) {
			mode = max(mode, titleChase)
		}
	}
	if mode == titleChase && (r.Chase == nil || g.mapArt(r.Chase.Map) == nil) {
		return titleDefault
	}
	return mode
}

// titleReel repeats a single full-screen shot or cycles through the unlocked shots in the original film style.
type titleReel struct {
	previewDangyang bool
	mode            titleMode
	coalition       *titleCoalitionState
	xuzhou          *titleXuzhouState
	baimen          *titleBaimenState
	guandu          *guanduShot
	jiameng         *jiamengShot
	yiling          *yilingShot
	xiangyang       *xiangyangShot
	hanzhong        *hanzhongShot
	redCliff        *redCliffShot
	changban        *titleChangban
	hullShadow      Sprite
	overlap         *ebiten.Image
	reel            *scenes.Reel
	unlock          map[string]string // shot ID → the waypoint the story must have reached for it to be shown (unlock.json)
	skip            bool              // a click on the reel: the shot darkens now and the next opens
	i               int
	scene           *scene  // the shot on the stage; nil until the title opens one
	hold            float64 // seconds the finished shot has lingered
	t               float64 // seconds since the shot's last group began
	out             float64 // 0 → 1: the finished shot darkening before the next
	round           int     // shots opened so far: picks each circle's place
	// the remembered circle, in world px of the battle viewport
	cx, cy, r float64
	mask      *ebiten.Image
	film      *ebiten.Image // the shot drawn before it is faded like old film (title_film.go)
	grain     *ebiten.Image
}

const (
	reelFade     = .6
	reelRadius   = .42 // the circle's radius as a share of the screen height, unless the shot gives one
	reelMargin   = .04 // the least gap between the circle and the screen's edge, as a share of the screen height
	reelMaskSize = 256
	reelInner    = .62 // share of the radius that stays fully bright
	reelFlash    = .3  // share of a scene's white flash the shots show
	reelMenuEdge = .68 // the circle's right edge stays left of this share of the screen width, clear of the menu
)

func (g *Game) loadTitleReel(path string) {
	if r, err := scenes.LoadReel(path); err == nil {
		g.reel = &titleReel{reel: r}
		if b, err := readAssetFile(filepath.Join(filepath.Dir(path), "unlock.json")); err == nil {
			_ = json.Unmarshal(b, &g.reel.unlock) // its "_" note names no shot
		}
	}
}

// reelShown reports which of the reel's shots the title shows: those whose waypoint (unlock.json) the story has
// reached, as the chronicle keeps it — a point of that waypoint or of a later one, on the same telling when the
// waypoint is one telling's (연의 or 가상). The reel grows with the game; a new player sees the Yellow Turbans only.
func (g *Game) reelShown() []bool {
	r := g.reel
	ways := g.S.Data.Waypoints()
	index := func(node string) int {
		return slices.IndexFunc(ways, func(w content.Waypoint) bool { return w.Node == node })
	}
	var reached []content.Waypoint
	for _, e := range g.S.Chronicle() {
		if i := index(e.Node); i >= 0 && !e.Bad {
			reached = append(reached, ways[i])
		}
	}
	shown := make([]bool, len(r.reel.Shots))
	for i, shot := range r.reel.Shots {
		need, ok := r.unlock[shot.ID]
		at := index(need)
		shown[i] = !ok || at >= 0 && slices.ContainsFunc(reached, func(w content.Waypoint) bool {
			telling := strings.Contains(ways[at].Act, "-") // 2막-연의, 2막-가상
			return index(w.Node) >= at && (!telling || w.Act == ways[at].Act)
		})
	}
	return shown
}

// nextShot is the shot after i the title shows, round to the first.
func (g *Game) nextShot(i int) int {
	shown, n := g.reelShown(), len(g.reel.reel.Shots)
	for k := 1; k <= n; k++ {
		if j := (i + k) % n; shown[j] {
			return j
		}
	}
	return 0
}

// onTitle reports whether the plain title screen is up: no game, and nothing opened over it from its menu.
func (g *Game) onTitle() bool {
	return (g.S.Screen == "title" || g.S.Engine == nil) && g.editor == nil && g.tour == nil && g.world == nil &&
		g.gallery == nil && g.player.Duel == nil
}

// reelPlaying reports whether the stage shows the title reel's shot.
func (g *Game) reelPlaying() bool {
	r := g.reel
	if r == nil {
		return false
	}
	return r.coalition != nil || r.xuzhou != nil || r.baimen != nil ||
		(r.scene != nil && g.scene == r.scene)
}

func (r *titleReel) looping() bool {
	return r.reel.Loop != "" && r.reel.Shots[r.i].ID == r.reel.Loop
}

func (r *titleReel) disposeLive() {
	r.yiling = nil
	if r.xiangyang != nil {
		r.xiangyang.dispose()
		r.xiangyang = nil
	}
	if r.hanzhong != nil {
		r.hanzhong.dispose()
		r.hanzhong = nil
	}
	if r.coalition != nil {
		r.coalition.dispose()
		r.coalition = nil
	}
	if r.xuzhou != nil {
		r.xuzhou.dispose()
		r.xuzhou = nil
	}
	if r.baimen != nil {
		r.baimen.dispose()
		r.baimen = nil
	}
	if r.guandu != nil {
		r.guandu.dispose()
		r.guandu = nil
	}
	if r.jiameng != nil {
		r.jiameng.dispose()
		r.jiameng = nil
	}
	if r.redCliff != nil {
		r.redCliff.hull.Image.Deallocate()
		r.redCliff = nil
	}
	if r.changban != nil {
		r.changban.dispose()
		r.changban = nil
	}
}

func (r *titleReel) resetLive(g *Game) {
	hadScene := r.scene != nil && g.scene == r.scene
	r.disposeLive()
	if hadScene { // the game starts or the title switches scenes: open on a fresh stage
		g.scene = nil
		if g.field != nil {
			g.field.dispose()
			g.field = nil
		}
	}
	r.scene = nil
	r.mode = titleDefault
	if r.overlap != nil {
		r.overlap.Deallocate()
		r.overlap = nil
	}
}

func (g *Game) openTitleMode(mode titleMode) {
	r := g.reel
	if i := slices.IndexFunc(r.reel.Shots, func(s *scenes.Shot) bool { return s.ID == r.reel.Loop }); i >= 0 {
		r.i = i
	} else if !g.reelShown()[r.i] {
		r.i = g.nextShot(r.i)
	}
	r.mode = mode
	r.t, r.out, r.hold = 0, 0, 0
	switch r.mode {
	case titleCoalition:
		r.coalition = g.newTitleCoalition()
		return
	case titleXuzhou:
		r.xuzhou = g.newTitleXuzhou()
		return
	case titleBaimen:
		r.baimen = g.newTitleBaimen()
		return
	case titleGuandu:
		shot, err := g.openGuandu()
		if err != nil {
			log.Printf("title: Guandu: %v", err)
			r.mode = titleBaimen
			r.baimen = g.newTitleBaimen()
		} else {
			r.guandu = shot
			r.scene = g.scene
		}
		return
	case titleYiling:
		shot := &yilingShot{}
		if err := shot.load(g); err == nil {
			r.yiling, r.scene = shot, g.scene
			return
		} else {
			log.Printf("title: Yiling: %v", err)
		}
		r.mode = titleDefault
		if r.reel.Flood != nil && g.mapArt(r.reel.Flood.Map) != nil {
			r.mode = titleFlood
		}
	case titleJiameng:
		shot, err := g.openJiameng()
		if err == nil {
			r.jiameng = shot
			r.scene = g.scene
			return
		}
		log.Printf("title: Jiameng: %v", err)
		r.mode = titleRedCliff
		fallthrough
	case titleRedCliff:
		shot, err := g.openRedCliff()
		if err != nil {
			log.Printf("title: red cliff: %v", err)
			r.mode = titleLongzhong
			g.openLongzhong()
		} else {
			r.redCliff = shot
		}
		r.scene = g.scene
		return
	case titleHanzhong:
		if shot, err := g.openHanzhong(r.reel.Hanzhong); err == nil {
			r.hanzhong, r.scene = shot, g.scene
			return
		} else {
			log.Printf("title: Hanzhong: %v", err)
		}
		r.mode = titleXiangyang
		fallthrough
	case titleXiangyang:
		shot := &xiangyangShot{}
		if err := shot.load(g); err == nil {
			r.xiangyang, r.scene = shot, g.scene
			return
		} else {
			log.Printf("title: Xiangyang: %v", err)
		}
		shot.dispose()
		r.mode = titleLongzhong
		fallthrough
	case titleLongzhong:
		g.openLongzhong()
		r.scene = g.scene
		return
	}
	g.openShot(r.i)
	if r.mode == titleChase {
		r.changban = g.newTitleChangban()
	}
}

// updateTitleReel opens, advances and closes the title reel's shots; the scene player itself moves the beats.
func (g *Game) updateTitleReel(dt float64) {
	r := g.reel
	if r == nil {
		return
	}
	if !g.onTitle() {
		g.titlePreviewOnly = false
		r.resetLive(g)
		return
	}
	if g.titlePreviewOnly && g.titlePreviewHintT > 0 {
		g.titlePreviewHintT = max(0, g.titlePreviewHintT-dt)
	}
	want := g.desiredTitleMode()
	if !g.reelPlaying() {
		g.openTitleMode(want)
		return
	}
	if r.reel.Loop == "oath" && want != r.mode {
		r.resetLive(g)
		g.openTitleMode(want)
		return
	}
	if r.mode != titleDefault {
		var frames int
		switch r.mode {
		case titleCoalition:
			frames = titleCoalitionFrames
		case titleXuzhou:
			frames = titleXuzhouFrames
		case titleBaimen:
			frames = titleBaimenFrames
		case titleGuandu:
			frames = guanduFrames
		case titleLongzhong:
			frames = titleLongzhongFrames
		case titleJiameng:
			frames = jiamengFrames
		case titleRedCliff:
			frames = redCliffFrames
		case titleXiangyang:
			frames = xiangyangFrames
		case titleHanzhong:
			frames = hanzhongFrames
		case titleYiling:
			frames = yilingFrames
		case titleFlood:
			frames = titleFloodFrames
		case titleChase:
			frames = chargeFrames
			if r.changban != nil {
				frames += changbanFrames
			}
		}
		if frames > 0 {
			period := float64(frames) / 60
			r.t = math.Mod(r.t+dt, period)
			if period-r.t < 1e-9 {
				r.t = 0
			}
		}
		return
	}
	if !r.looping() && mouseJustPressed(ebiten.MouseButtonLeft) && g.overlay() == "" { // a touch on the reel, clear of the menu
		if x, _ := cursorPos(); float64(x) < reelMenuEdge*float64(uiW) {
			r.skip = true
		}
	}
	if s := g.scene; s.gi >= len(s.groups)-1 {
		r.t += dt
	}
	shot := r.reel.Shots[r.i]
	ending := r.skip || shot.End > 0 && r.t >= shot.End // the people play on while it darkens
	if !ending && g.sceneBusy() {
		return
	}
	if !ending && r.hold < shot.Hold {
		r.hold += dt
		return
	}
	if r.looping() {
		// Replay only the cast's beats. The camera, petals and other ambient effects keep running.
		r.t, r.hold = 0, 0
		g.startLine(0)
		return
	}
	if r.out += dt / reelFade; r.out >= 1 {
		g.openShot(g.nextShot(r.i))
	}
}

// openShot stages shot i, places its circle and starts its beats.
func (g *Game) openShot(i int) {
	r := g.reel
	shot := r.reel.Shots[i]
	if r.mode == titleFlood {
		shot = r.reel.Flood
	} else if r.mode == titleChase {
		shot = dangyangShot(r.reel.Chase)
	}
	def := shot.Def()
	if g.mapArt(def.Map) == nil {
		if shot.ID == r.reel.Loop {
			r.reel.Loop = ""
		}
		r.i = (i + 1) % len(r.reel.Shots)
		return
	}
	zoom := max(1, shot.Zoom)
	if shot.ID == r.reel.Loop {
		zoom = 2.65
	} else if r.mode == titleDefault {
		r.round++
		r.place(shot, g.battleViewport().Dx(), g.battleViewport().Dy())
	}
	g.openScene(def)
	g.setZoomImmediate(zoom)
	g.scene.node, g.scene.held = def.Nodes[0], map[string]bool{}
	g.startLine(0)
	r.i, r.scene, r.hold, r.out, r.t, r.skip = i, g.scene, 0, 0, 0, false
	const step = 1.0 / 30
	for t := 0.0; t < shot.Lead; t += step { // played in the dark: it opens with them already on the move
		g.updateScene(step)
		g.scene.fade = 1
		if s := g.scene; s.gi >= len(s.groups)-1 {
			r.t += step
		}
	}
	g.camX, g.camY = g.sceneCam()
}

// place picks where the shot's circle stands: anywhere it fits whole on a w×h screen.
func (r *titleReel) place(shot *scenes.Shot, w, h int) {
	k := shot.Radius
	if k <= 0 {
		k = reelRadius
	}
	r.r = k * float64(h)
	m := reelMargin * float64(h)
	rnd := rand.New(rand.NewPCG(uint64(r.round), 7))
	if h > w { // a phone held upright: the circle spans the width, above the menu that fills the lower half
		r.r = min(r.r, (.5-reelMargin)*float64(w))
		m = reelMargin * float64(w)
		pick := func(lo, hi float64) float64 {
			if hi <= lo {
				return lo
			}
			return lo + rnd.Float64()*(hi-lo)
		}
		r.cx = pick(r.r+m, float64(w)-r.r-m)
		r.cy = pick(r.r+m, max(r.r+m, titleMenuShare*float64(h)-r.r*.4))
		return
	}
	pick := func(size, most float64) float64 {
		lo, hi := r.r+m, min(most-r.r, size-r.r-m)
		if hi <= lo {
			return lo
		}
		return lo + rnd.Float64()*(hi-lo)
	}
	r.cx, r.cy = pick(float64(w), reelMenuEdge*float64(w)), pick(float64(h), float64(h))
}

// reelOffset keeps the shot's focus clear of the menu, including after a screen rotation.
func (g *Game) reelOffset() (float64, float64) {
	r, vp := g.reel, g.battleViewport()
	w, h := float64(vp.Dx()), float64(vp.Dy())
	cx, cy := r.cx, r.cy
	if r.looping() {
		cx, cy = .36*w, .54*h
		if r.mode == titleChase {
			cx, cy = .40*w, .575*h
		}
		if portrait {
			// The logo rises towards the cast on shorter portrait screens.
			cx, cy = .5*w, max(.14*h, min(.26*h, .4*h-.3*w))
		}
	}
	return (w/2 - cx) / g.zoom, (h/2 - cy) / g.zoom
}

// drawTitleReel shades the scene, then deepens the veil toward the menu.
func (g *Game) drawTitleReel(dst *ebiten.Image) {
	r := g.reel
	if b := dst.Bounds(); r.film == nil || r.film.Bounds() != b {
		if r.film != nil {
			r.film.Deallocate()
		}
		r.film = ebiten.NewImage(b.Dx(), b.Dy())
	}
	r.film.Clear()
	brightness := .82
	switch {
	case r.coalition != nil:
		r.coalition.draw(r.film, g, r.t)
	case r.xuzhou != nil:
		r.xuzhou.draw(r.film, g, r.t)
	case r.baimen != nil:
		r.baimen.draw(r.film, g, r.t)
	case r.guandu != nil:
		r.guandu.draw(g, r.film, int(math.Round(r.t*60)))
	case r.mode == titleLongzhong:
		g.drawLongzhong(r.film)
	case r.jiameng != nil:
		r.jiameng.draw(g, r.film, int(math.Round(r.t*60)))
	case r.redCliff != nil:
		r.redCliff.draw(g, r.film, int(math.Round(r.t*60)))
	case r.xiangyang != nil:
		r.xiangyang.draw(g, r.film, int(math.Round(r.t*60))%xiangyangFrames)
	case r.hanzhong != nil:
		r.hanzhong.draw(g, r.film, int(math.Round(r.t*60))%hanzhongFrames)
	case r.yiling != nil:
		r.yiling.draw(g, r.film, int(math.Round(r.t*60))%yilingFrames)
	case r.mode == titleFlood:
		g.drawFancheng(r.film)
	case r.mode == titleChase:
		tick := int(math.Round(r.t * 60))
		if r.changban != nil {
			tick %= chargeFrames + changbanFrames
			// Fade the background alone for a fifth of a second on either side.
			distance := min(tick, max(tick-chargeFrames, chargeFrames-tick), chargeFrames+changbanFrames-tick)
			brightness *= min(1, float64(distance)/12)
		}
		if r.changban != nil && tick >= chargeFrames {
			r.changban.draw(r.film, g, float64(tick-chargeFrames)/60)
		} else {
			g.drawDangyang(r.film)
		}
	default:
		g.drawScene(r.film, nil)
	}
	start, span, opacity := float32(.45), float32(.55), float32(.55)
	if r.looping() {
		start, span, opacity = .48, .36, .67
		if g.titlePreviewOnly {
			brightness = 1
		}
		op := &ebiten.DrawImageOptions{}
		v := float32(brightness)
		op.ColorScale.Scale(v, v, v, 1)
		dst.DrawImage(r.film, op)
	} else {
		g.drawReelCircle(dst)
	}
	if r.scene != nil && max(r.scene.fade, r.out) > 0 {
		k := max(r.scene.fade, r.out)
		inWorld(func() { rect(dst, 0, 0, float32(worldW), float32(worldH), color.NRGBA{A: uint8(255 * min(1, k))}) })
	}
	if g.titlePreviewOnly {
		return
	}
	const strips = 64
	for i := range strips {
		x0, x1 := uiW*i/strips, uiW*(i+1)/strips
		y0, y1 := uiH*i/strips, uiH*(i+1)/strips
		k := float32(i) / (strips - 1)
		a := opacity * min(1, max(0, (k-start)/span))
		if portrait { // the menu is below, not to the right
			rect(dst, 0, float32(y0), float32(uiW), float32(y1-y0), color.NRGBA{A: uint8(255 * a)})
			continue
		}
		rect(dst, float32(x0), 0, float32(x1-x0), float32(uiH), color.NRGBA{A: uint8(255 * a)})
	}
}

func (g *Game) drawReelCircle(dst *ebiten.Image) {
	r := g.reel
	g.drawFilm(dst, r.film)
	if r.mask == nil {
		r.mask = reelMask()
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(2*r.r*worldPx/reelMaskSize, 2*r.r*worldPx/reelMaskSize)
	op.GeoM.Translate((r.cx-r.r)*worldPx+drawOX, (r.cy-r.r)*worldPx+drawOY)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(r.mask, op)
	inWorld(func() { // past the circle's square: black
		w, h := float32(worldW), float32(worldH)
		x0, y0, x1, y1 := float32(r.cx-r.r), float32(r.cy-r.r), float32(r.cx+r.r), float32(r.cy+r.r)
		rect(dst, 0, 0, w, y0+3, color.Black) // overlapping the mask's rim, which the filtering softens
		rect(dst, 0, y1-3, w, h-y1+3, color.Black)
		rect(dst, 0, y0, x0+3, y1-y0, color.Black)
		rect(dst, x1-3, y0, w-x1+3, y1-y0, color.Black)
	})
}

// reelMask is the remembered circle's darkness: clear in the middle, deepening past reelInner of the radius to
// black at the rim and beyond.
func reelMask() *ebiten.Image {
	const n = reelMaskSize
	pix := make([]byte, n*n*4)
	for y := range n {
		for x := range n {
			d := math.Hypot(float64(x)+.5-n/2, float64(y)+.5-n/2) / (n / 2)
			k := math.Max(0, math.Min(1, (d-reelInner)/(1-reelInner)))
			pix[(y*n+x)*4+3] = byte(255 * k * k * (3 - 2*k))
		}
	}
	img := ebiten.NewImage(n, n)
	img.WritePixels(pix)
	return img
}

// reelPicker is the debug build's row on the title to step through the reel's shots: the shot playing, and the
// shots before and after it a click away.
func (g *Game) reelPicker(dst *ebiten.Image) {
	r := g.reel
	if !g.Debug || r == nil || r.looping() || !g.reelPlaying() {
		return
	}
	n := len(r.reel.Shots)
	jump := func(d int) func() { return func() { g.openShot((r.i + d + n) % n) } }
	x, y, h := 96, Height-70, 40
	if portrait {
		x, y = safe.Min.X+16, safe.Min.Y+16
	}
	g.btn(dst, image.Rect(x, y, x+48, y+h), "◀", jump(-1))
	g.label(dst, fmt.Sprintf("%d/%d %s", r.i+1, n, r.reel.Shots[r.i].ID), float64(x+62), float64(y+8), 18, gold)
	g.btn(dst, image.Rect(x+250, y, x+298, y+h), "▶", jump(1))
}
