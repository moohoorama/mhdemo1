package gui

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/scenes"
)

const (
	hanzhongFrames = 1280
	// hanzhongClockMS is how far the scene clock runs in one loop, 16.5 ms a frame: every looping strip on the
	// altar (flames 660 ms, the ding's incense 880 ms, banners 1760 ms, pines 1320 ms) turns a whole number of times.
	hanzhongClockMS = 21120
)

// hanzhongShot is the virtual chapter 34 enthronement at Mianyang once 유비 stands on the altar: the court rises
// from its bow row by row, hails the new king as he lifts his hand, and bows again, under waving banners.
type hanzhongShot struct {
	names  []string
	bowers []hanzhongBower
	cheers map[string]scenes.HanzhongCheer
	king   string
	flags  []Sprite // the flapping frames made for this field
}

// hanzhongBower is one of the court bowing to the altar; delay is when the wave reaches him after it sets off.
type hanzhongBower struct {
	name  string
	delay int
}

// The court's wave from the altar outward: the rise, the hail and the second bow set off at these frames.
const (
	hanzhongRise   = 240
	hanzhongHail   = 520
	hanzhongHailed = 96 // frames each of the court keeps his hands up
	hanzhongKing   = 470
	hanzhongKingT  = 200
	hanzhongBow    = 800
)

// hanzhongSceneDef is the story's own scene of node, the altar, with its opening beats already played:
// 유비 has walked up to the altar and the court has turned and bowed.
func hanzhongSceneDef(book *scenes.Book, node string) (*scenes.Scene, error) {
	src, _ := book.For(node)
	if src == nil {
		return nil, fmt.Errorf("missing scene %q", node)
	}
	def := *src
	def.Cast = maps.Clone(src.Cast)
	for _, line := range src.Beats[node] {
		for _, group := range line {
			for _, st := range group {
				a, ok := def.Cast[st.Actor]
				if !ok {
					continue
				}
				if len(st.Move) == 2 {
					a.At = slices.Clone(st.Move)
				}
				if st.Face != "" {
					a.Face = st.Face
				}
				if st.Pose != "" {
					a.Pose = st.Pose
				}
				def.Cast[st.Actor] = a
			}
		}
	}
	def.Nodes = []string{"title-hanzhong"}
	def.Beats, def.Ambient, def.FadeIn = nil, nil, 0
	return &def, nil
}

func (g *Game) openHanzhong(cast scenes.HanzhongCast) (*hanzhongShot, error) {
	def, err := hanzhongSceneDef(g.scenes, cast.Node)
	if err != nil {
		return nil, err
	}
	g.openScene(def)
	g.scene.node, g.scene.fade = def.Nodes[0], 0
	flags, err := g.waveHanzhongBanners()
	if err != nil {
		return nil, err
	}
	s := &hanzhongShot{names: slices.Sorted(maps.Keys(g.scene.actors)), king: cast.King, flags: flags, cheers: cast.Cheers}
	if g.scene.actors[s.king] == nil {
		s.dispose()
		return nil, fmt.Errorf("missing %s on the altar", s.king)
	}
	for i, name := range s.names {
		g.scene.actors[name].still = false
		a := def.Cast[name]
		if a.Pose != "bow" {
			continue
		}
		// The wave runs from the altar steps (v 8) down the court (v 25), a little ragged within a row.
		s.bowers = append(s.bowers, hanzhongBower{name, int(14*(a.At[1]-8)) + int(hash3(i, 5, 34)*6)})
	}
	if len(s.bowers) == 0 {
		s.dispose()
		return nil, fmt.Errorf("nobody bows to the altar")
	}
	return s, nil
}

// dispose frees the flapping frames; the field that plays them goes with the title's stage.
func (s *hanzhongShot) dispose() { disposeSprites(s.flags) }

func disposeSprites(sprites []Sprite) {
	for _, sp := range sprites {
		sp.Image.Deallocate()
	}
}

// hanzhongBanners are the flags of the altar map that wave, and the sheets their pictures come from.
var hanzhongBanners = map[string]string{"shu_great_banner": "map/extra.png", "banner": "map/props.png", "command_flag": "map/props.png"}

// waveHanzhongBanners gives this field its own strips: the altar's flags flap (drawAnim plays a prop's strip in place
// of its still picture), and every strip is retimed to turn whole times in a loop. The shared assets are untouched.
func (g *Game) waveHanzhongBanners() (flags []Sprite, err error) {
	defer func() {
		if err != nil {
			disposeSprites(flags)
		}
	}()
	f := g.field
	a := *f.A
	a.Anims = maps.Clone(f.A.Anims)
	sheets := map[string]*image.RGBA{}
	for name, sheet := range hanzhongBanners {
		pr, ok := a.Props[name]
		if !ok {
			return flags, fmt.Errorf("missing banner %s", name)
		}
		if sheets[sheet] == nil {
			im, err := loadRGBA(filepath.Join(a.dir, sheet))
			if err != nil {
				return flags, err
			}
			sheets[sheet] = im
		}
		src := sheets[sheet].SubImage(pr.Image.Bounds()).(*image.RGBA)
		strip := FrameStrip{MS: 110}
		for k := range 16 {
			strip.Frames = append(strip.Frames, Sprite{ebiten.NewImageFromImage(hanzhongWave(src, pr.PivotX, pr.PivotY, k, 16)), pr.PivotX, pr.PivotY + 2})
		}
		flags = append(flags, strip.Frames...)
		a.Anims[name] = strip
	}
	for name, strip := range a.Anims {
		if strip.MS > 0 {
			strip.MS = loopMS(strip.MS, len(strip.Frames), hanzhongClockMS)
			a.Anims[name] = strip
		}
	}
	f.A = &a
	return flags, nil
}

// loopMS is the frame time nearest ms at which a strip of n frames turns a whole number of times in loop ms.
func loopMS(ms, n, loop int) int {
	if loop%(ms*n) == 0 {
		return ms
	}
	best := 0
	for turns := 1; turns*n <= loop; turns++ {
		if m := loop / (turns * n); loop%(turns*n) == 0 && (best == 0 || abs(m-ms) < abs(best-ms)) {
			best = m
		}
	}
	if best == 0 {
		return ms
	}
	return best
}

// hanzhongWave is frame k of n of a flag in the wind: the cloth beyond the pole rides a wave that runs out from the
// pole and grows toward the fly, the slopes turned to the light a shade brighter; the pole and its foot keep still.
// The picture gains two rows above and below for the cloth to rise and fall into.
func hanzhongWave(src *image.RGBA, pivotX, pivotY float64, k, n int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h+4))
	pole := int(pivotX) + 1
	foot := int(pivotY) - 8
	fly := float64(w - pole)
	phase := 2 * math.Pi * float64(k) / float64(n)
	for x := range w {
		d := float64(x - pole)
		reach := max(0, min(1, d/fly))
		lift := 0
		shade := 1.0
		if d > 0 {
			lift = int(math.Round(1.7 * reach * math.Sin(phase-.42*d)))
			shade = 1 + .12*reach*math.Cos(phase-.42*d)
		}
		for y := range h {
			c := src.RGBAAt(b.Min.X+x, b.Min.Y+y)
			if c.A == 0 {
				continue
			}
			dy := lift
			if y >= foot {
				dy = 0
			}
			if dy != 0 || shade != 1 && y < foot {
				c = color.RGBA{shadeByte(c.R, shade), shadeByte(c.G, shade), shadeByte(c.B, shade), c.A}
			}
			out.SetRGBA(x, y+2+dy, c)
		}
	}
	return out
}

func shadeByte(v uint8, k float64) uint8 { return uint8(min(255, math.Round(float64(v)*k))) }

// hanzhongHop is how high a cheering general is at frame t: hops jumps of 20 frames from frame at.
func hanzhongHop(t, at, hops int) float64 {
	p := t - at
	if p < 0 || p >= 20*hops {
		return 0
	}
	return hopHeight * math.Sin(math.Pi*float64(p%20)/20)
}

func (s *hanzhongShot) draw(g *Game, dst *ebiten.Image, frame int) {
	f := g.field
	t := frame % hanzhongFrames
	g.zoom = max(float64(worldW)/Width, float64(worldH)/Height)
	// The altar stands right of centre, clear of the title menu; further left the map's east corner shows.
	x, y := f.Center(16, 5)
	g.camX, g.camY = x, y+125
	if portrait {
		g.camX, g.camY = x, y+150
	}
	clock := g.clockMS
	g.clockMS = float64(t) * hanzhongClockMS / hanzhongFrames
	defer func() { g.clockMS = clock }()
	for i, name := range s.names {
		v := g.scene.actors[name]
		v.anim = v.rest()
		v.animT = guanduIdle{[]int{40, 64, 80}[i%3], int(hash3(i, 3, 34) * 80)}.seconds(t, v.art)
	}
	for _, b := range s.bowers {
		v := g.scene.actors[b.name]
		bowed := t < hanzhongRise+b.delay || t >= hanzhongBow+b.delay
		v.pose = ""
		if bowed {
			v.pose = "bow"
		}
		v.anim, v.animT = v.rest(), 0
		if at := hanzhongHail + b.delay/2; t >= at && t < at+hanzhongHailed {
			v.gesture("action")
		}
	}
	for name, c := range s.cheers {
		v := g.scene.actors[name]
		if v == nil {
			continue
		}
		v.lift = hanzhongHop(t, hanzhongHail+c.At, c.Hops)
		if at := hanzhongHail + c.At; t >= at && t < at+hanzhongHailed+40 {
			v.gesture("action")
		}
	}
	if king := g.scene.actors[s.king]; t >= hanzhongKing && t < hanzhongKing+hanzhongKingT {
		king.gesture("action")
	}
	g.drawScene(dst, nil)
}

// gesture holds u in the first frame of anim when its sheet has one (a scholar in battle dress has no raised hand).
func (u *unitVis) gesture(anim string) {
	if _, ok := u.art.Animations[anim]; ok {
		u.anim, u.animT = anim, 0
	}
}
