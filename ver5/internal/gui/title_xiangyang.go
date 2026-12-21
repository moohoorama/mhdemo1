package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/content"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

const xiangyangFrames = 720

type xiangyangMiss struct{ age, x, y, tx, ty int }

type xiangyangShot struct {
	layer  *ebiten.Image
	mud    Sprite
	Scene  scenes.Scene
	Troops []struct {
		Name, Role  string
		X, Y, Delay int
	}
	Flags                  [][3]int
	Ladders                [][3]int
	ladder                 Sprite
	Marine, Archer, Fallen string
	LandSides              [2]string
	Pairs                  int
	archers                [2]*sprite.Art
	Sides                  [2]string
	Fleets                 [2][][2]int
	crew                   [2]*sprite.Art
	hull                   Sprite
	banners                [4][16]Sprite
	bannerShadows          [16]Sprite
	misses                 []xiangyangMiss
}

func (s *xiangyangShot) load(g *Game) error {
	dir := filepath.Join(g.assets.dir, "title")
	read := func(name string) ([]byte, error) { return readAssetFile(filepath.Join(dir, "xiangyang", name+".json")) }
	data, err := read("map")
	if err != nil {
		return err
	}
	m, ok, err := scenemap.Parse(data)
	if err != nil {
		return err
	}
	data, err = read("shot")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, s); err != nil {
		return err
	}
	if !ok || m.ID != s.Scene.Map {
		return fmt.Errorf("invalid Xiangyang map")
	}
	hull, err := loadRGBA(filepath.Join(dir, "redcliff", "galley.png"))
	if err != nil {
		return err
	}
	s.hull = Sprite{ebiten.NewImageFromImage(hull), 111, 104}
	hues := [4]string{"#246dc2", "#71a442"}
	for i, side := range s.Sides {
		colors := g.S.Data.Factions[side].Colors
		if len(colors) < 2 {
			return fmt.Errorf("missing fleet colors for %s", side)
		}
		hues[i+2] = colors[1]
	}
	for side, hue := range hues {
		const height = 44
		for k := range s.banners[side] {
			img := buildCoalitionBannerFrame(hexColor(hue), height, k)
			pivot := [2]float64{40, math.Round(height*coalitionScale) + 8}
			s.banners[side][k] = Sprite{ebiten.NewImageFromImage(img), pivot[0], pivot[1]}
			if side == 0 { // All factions share the same silhouette.
				s.bannerShadows[k] = castShadow(img, pivot, color.RGBA{18, 26, 14, 255})
			}
		}
	}
	if s.Pairs < 0 || s.Pairs >= min(len(s.Fleets[0]), len(s.Fleets[1])) {
		return fmt.Errorf("invalid boarding pair count %d", s.Pairs)
	}
	for i, side := range s.Sides {
		s.archers[i] = g.art(s.Archer, side, content.Look{})
		s.crew[i] = g.art(s.Marine, side, content.Look{})
		if s.crew[i] == nil || s.archers[i] == nil {
			return fmt.Errorf("missing crew %s", side)
		}
	}
	s.mud = s.siegeMud(g)
	s.ladder = xiangyangLadder()

	g.assets.Maps[m.ID] = sceneMapArt(m)
	g.openScene(&s.Scene)
	g.scene.fade = 0
	for _, p := range s.Troops {
		a := g.scene.actors[p.Name]
		if a == nil || a.art.ID != s.Scene.Cast[p.Name].Sprite {
			return fmt.Errorf("missing soldier %s", p.Name)
		}
		a.still = false
	}
	for i := range g.field.sceneFlat {
		tile := &g.field.sceneFlat[i]
		if tile.water {
			tile.color = [4]float32{.43, .65, .89, 1}
		} else {
			tile.color = [4]float32{.66, .60, .68, 1}
		}
	}
	return nil
}

// Stable phases allow random access without replaying prior frames.
func xiangyangBowClock(t, id int, art *sprite.Art) (tick, age int) {
	periods := [...]int{144, 180, 240}
	period := periods[int(hash3(id, 17, 31)*float64(len(periods)))%len(periods)]
	phase := int(hash3(id, 51, 9) * float64(period))
	tick = (t + phase) % period
	ms := art.Animations["attack"].MS
	release := ((ms[0]+ms[1])*60 + 999) / 1000
	return tick, (tick + period - release) % period
}

func xiangyangVolley(g *Game, age, x, y, tx, ty int, target string) {
	if age >= 132 {
		return
	}
	u, v := guanduCell(x, y)
	a, b := guanduCell(tx, ty)
	arrow := &sceneArrow{fu: u, fv: v, fh: 16, tu: a, tv: b, loosed: true, t: float64(age) / 60, dur: .75, at: target}
	if age < 45 {
		g.scene.arrows = append(g.scene.arrows, arrow)
	} else if target == "" || age < 57 {
		arrow.down = float64(age-45) / 60
		g.scene.stuck = append(g.scene.stuck, stuckArrow{arrow})
	}
}

func (s *xiangyangShot) draw(g *Game, dst *ebiten.Image, t int) {
	f := g.field
	g.zoom = 1.4 * max(float64(worldW)/Width, float64(worldH)/Height)
	g.camX, g.camY = f.Center(24, 24)
	ox, oy := g.camX-640, g.camY-425
	g.camX, g.camY = ox+408, oy+296
	if portrait {
		// Keep the burning breach and both armies above the title menu.
		g.camX -= 88
	}
	clock := g.clockMS
	g.clockMS = float64(t) * 1000 / 60
	defer func() { g.clockMS = clock }()
	f.nativeItems = f.nativeItems[:0]
	g.scene.arrows = g.scene.arrows[:0]
	g.scene.stuck = g.scene.stuck[:0]
	f.nativeItems = append(f.nativeItems, drawItem{y: oy - 1, rect: image.Rect(int(ox), int(oy), int(ox)+880, int(oy)+630), shadow: func() {
		for i, p := range s.Flags {
			f.castNativeShadow(s.bannerShadows[(t+7*i)/3%16], ox+float64(p[0]), oy+float64(p[1]))
		}
	}, draw: func() { f.blit(f.Canvas, s.mud, ox, oy, nil) }})
	for _, p := range s.Ladders {
		x, y := ox+float64(p[0]), oy+float64(p[1])-15
		f.nativeItems = append(f.nativeItems, drawItem{y: y + 83, rect: image.Rect(int(x)-46, int(y)-7, int(x)+12, int(y)+147), draw: func() { f.blit(f.Canvas, s.ladder, x, y, nil) }})
	}
	for i, p := range s.Troops {
		a := g.scene.actors[p.Name]
		a.anim = "idle"
		a.animT = guanduIdle{[]int{48, 60, 72, 90}[i%4], p.Delay}.seconds(t, a.art)

		switch p.Role {
		case "reserve":
			// A short shift of weight between slower breaths.
			phase := float64((t + 7*p.Delay) % 240)
			a.lift = 0.65*math.Sin(phase*math.Pi/40) + 1.8*math.Pow(max(0., math.Sin(phase*math.Pi/120)), 18)
		case "breach", "hold":
			tick := (t + p.Delay) % 240
			shift := xiangyangPush(tick)
			a.u, a.v = guanduCell(p.X+shift, p.Y+shift/2)
			if tick < 40 || tick >= 80 && tick < 120 {
				a.anim, a.animT = xiangyangExchange(tick/80*40+tick%40, p.Role == "hold", a.art)
			}
		case "climb":
			k := (t + p.Delay) % 240
			dx, lift, pose := xiangyangClimb(k)
			if k >= 184 {
				q := min(1., float64(k-184)/32)
				dx -= int(31 * q)
				lift += 13 * math.Sin(q*math.Pi)
			}
			a.gone = true // No translucent unit silhouettes through the stone wall.
			x, y := ox+float64(p.X+dx), oy+float64(p.Y+dx/2)-lift
			if k < 144 {
				a.anim = "walk"
			} else if k < 184 {
				a.anim = "attack"
				a.animT = float64(k-144) / 60
			} else if k < 220 {
				a.anim = "hit"
				a.animT = float64(k-184) / 60
			}
			if k >= 144 {
				pose = a.art.FrameIndex(a.anim, a.animT*1000)
			}
			body := Sprite{a.art.Frame(a.dir, a.anim, pose), a.art.Pivot[0], a.art.Pivot[1]}
			f.nativeItems = append(f.nativeItems, drawItem{y: oy + float64(p.Y), rect: image.Rect(int(x)-36, int(y)-54, int(x)+36, int(y)+10), draw: func() { f.blit(f.Canvas, body, x, y, nil) }})
		case "repel":
			k := (t + p.Delay) % 240
			lean := max(0., min(1., float64(k-135)/16, float64(220-k)/20))
			a.lift = 8 * lean
			if k >= 144 && k < 174 {
				a.anim = "block"
				a.animT = float64(k-144) / 60
			}
			if k >= 174 && k < 214 {
				a.anim = "attack"
				a.animT = float64(k-174) / 60
			}
		case "bow", "wall", "siege":
			tick, age := xiangyangBowClock(t, i, a.art)
			if float64(tick) < 60*a.art.Length("attack") {
				a.anim = "attack"
				a.animT = float64(tick) / 60
			}
			line, from, to := 455, 0, 0
			if p.Role == "bow" && p.Y+p.X/2 > 414 {
				line = 339
			}
			if p.Role == "wall" {
				line, from = 661, 120
			}
			if p.Role == "siege" {
				line, to = 928, 120
			}
			dx := line - p.X/2 - p.Y + i%21 - 10
			tx, ty := p.X+dx, p.Y+dx/2-to
			target := ""
			if i%4 == 0 && p.Role != "siege" {
				best := 48 * 48
				aimX, aimY := tx, ty
				for _, q := range s.Troops {
					if q.Role != "" && q.Role != "shield" || s.Scene.Cast[q.Name].Faction == s.Scene.Cast[p.Name].Faction {
						continue
					}
					d := (q.X-aimX)*(q.X-aimX) + (q.Y-aimY)*(q.Y-aimY)
					if d < best {
						best = d
						target = q.Name
						tx, ty = q.X, q.Y-11
					}
				}

			}
			xiangyangVolley(g, age, p.X, p.Y-from, tx, ty, target)
		}
	}
	s.misses = s.misses[:0]
	s.drawFleet(g, t, ox, oy)
	for _, a := range g.scene.stuck {
		if a.at != "" {
			v := g.scene.actors[a.at]
			v.anim = "block"
			v.animT = a.down
		}
	}
	bx, by := s.shipPoint(t, 2, 1)
	fires := [3][2]int{{274, 270}, {594, 416}, {bx + 15, by + 7}}
	for j, p := range fires {
		items := f.scorchFireItems(image.Pt(22+j, 24), "flame", ox+float64(p[0]), oy+float64(p[1]), float64(t)*12500/720, false, 0)
		for k := range items {
			items[k].y += 180
		}
		f.nativeItems = append(f.nativeItems, items...)
	}
	if s.layer == nil || s.layer.Bounds() != dst.Bounds() {
		if s.layer != nil {
			s.layer.Deallocate()
		}
		s.layer = ebiten.NewImage(dst.Bounds().Dx(), dst.Bounds().Dy())
	}
	s.layer.Clear()
	g.drawScene(s.layer, nil)
	inWorld(func() {
		drawPx *= g.zoom
		x0, y0 := g.toScreen(ox, oy)
		// Draw standards after the field's occluded-unit silhouettes.
		flag := func(x, y, side, phase int) {
			banner := s.banners[side][(t+phase)/3%16]
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(x0/g.zoom+float64(x)-banner.PivotX, y0/g.zoom+float64(y)-banner.PivotY)
			drawScaled(s.layer, banner.Image, op)
		}
		for i, p := range s.Flags {
			flag(p[0], p[1], p[2], 7*i)
		}
		for side, ships := range s.Fleets {
			for i := range ships {
				x, y := s.shipPoint(t, i, side)
				offset := s.flagOffset(i, side)
				flag(x+offset, y+offset/2-10, side+2, i*5)
			}
		}
	})
	var storm colorm.ColorM
	storm.ChangeHSV(0, .61, 1)
	storm.Scale(.72, .79, .90, 1)
	storm.Translate(-.045, -.031, .012, 0)
	colorm.DrawImage(dst, s.layer, storm, nil)
	inWorld(func() {
		drawPx *= g.zoom
		x0, y0 := g.toScreen(ox, oy)
		dot := func(x, y float64, w int, c color.NRGBA) {
			rect(dst, float32(math.Round(x+x0/g.zoom)), float32(math.Round(y+y0/g.zoom)), float32(w), 1, c)
		}
		for k := range 750 {
			p := math.Mod(float64(t)/144+hash3(k, 2, 7), 1)
			x := float64(k*79%880) + 32*p
			y := x/2 - 116 - hash3(k, 3, 1)*640
			if y < 0 {
				continue
			}
			// Keep highlights off the decks and their flags.
			clear := true
			for _, ships := range s.Fleets {
				for _, boat := range ships {
					dx, dy := x-float64(boat[0]), y-float64(boat[1])
					if math.Abs(dx) < 92 && dy-dx/2 < 36 && dy-dx/2 > -91 {
						clear = false
					}
				}
			}
			if clear {
				dot(x, y, 3+k%13, color.NRGBA{184, 240, 231, uint8(148 * math.Sin(math.Pi*p))})
			}
		}
		for side, ships := range s.Fleets {
			for i, pos := range ships {
				if i < s.Pairs && side == 1 {
					continue
				}
				dx, dy := s.drift(t, i, side)
				for k := range 46 {
					p := math.Mod(float64(t)/72+hash3(k, i, 3), 1)
					x := float64(k*37%122-61) + p*13
					y := x/2 + 26 + hash3(k, i, 9)*11 + 3*p
					dot(float64(pos[0]+dx)+x, float64(pos[1]+dy)+y, 2+k%7, color.NRGBA{175, 238, 234, uint8(150 * math.Sin(math.Pi*p))})
				}
			}
		}
		s.stormFX(g, fires, dst, t, x0/g.zoom, y0/g.zoom)

	})
}

func (s *xiangyangShot) drift(t, i, side int) (int, int) {
	if i < s.Pairs {
		side = 0
	}
	phase := 2 * math.Pi * (float64(t)/xiangyangFrames + hash3(i, side, 7))
	dx := int(math.Round(7 * math.Sin(phase)))
	return dx, int(math.Round(float64(dx)/2 + 2*math.Sin(phase*4)))
}

// Each exchange lasts 80 ticks. The second fighter counters halfway through.
func xiangyangExchange(tick int, second bool, art *sprite.Art) (string, float64) {
	anim := "attack"
	if (tick < 40) == second {
		anim = "block"
	}
	return anim, float64(tick%40) * art.Length(anim) / 40
}

func (s *xiangyangShot) shipPoint(t, i, side int) (int, int) {
	p := s.Fleets[side][i]
	dx, dy := s.drift(t, i, side)
	return p[0] + dx, p[1] + dy
}

func (s *xiangyangShot) flagOffset(i, side int) int {
	if i < s.Pairs && side == 0 {
		return -50
	}
	return 44
}

func (s *xiangyangShot) drawFleet(g *Game, t int, ox, oy float64) {
	f := g.field
	for side, ships := range s.Fleets {
		for i := range ships {
			px, py := s.shipPoint(t, i, side)
			x, y := ox+float64(px), oy+float64(py)
			bounds := image.Rect(int(x)-132, int(y)-115, int(x)+130, int(y)+90)
			f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: bounds, draw: func() {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(-1, 1)
				op.GeoM.Translate(2*s.hull.PivotX, 0)
				f.blit(f.Canvas, s.hull, x, y, op)
				offset := float64(s.flagOffset(i, side))
				f.blit(f.Canvas, s.bannerShadows[(t+i*5)/3%16], x+offset, y+offset/2-10, nil)
			}})
			for j := range 3 {
				off := (j - 1) * 29
				cx, cy := x+float64(off), y+float64(off)/2
				face := [2]string{"SE", "NW"}[side]
				art := s.archers[side]
				anim := "idle"
				sec := guanduIdle{60, 17*j + 7*i}.seconds(t, art)
				if i < s.Pairs {
					// Both crews stand at the shared rail, above both hulls.
					sign := float64(1 - 2*side)
					cx += 12 * sign
					cy -= 5 * sign
					face = [2]string{"NE", "SW"}[side]
					art = s.crew[side]
					tick := (t + i*59 + j*33 + 18) % 90
					lunge := math.Sin(math.Pi*float64(tick)/40) * sign
					cx += 5 * lunge
					cy -= 3 * lunge
					if tick < 80 {
						anim, sec = xiangyangExchange(tick, side == 1, art)
					}
				} else {
					tick, age := xiangyangBowClock(t, len(s.Troops)+6*i+3*side+j, art)
					if float64(tick) < 60*art.Length("attack") {
						anim = "attack"
						sec = float64(tick) / 60
					}
					if age < 132 {
						// Freeze the launch point and aim at the deck's position on impact.
						sx, sy := s.shipPoint(t-age, i, side)
						if side == 0 && j == 1 {
							if age < 62 {
								tx := 481 + 37*(i-s.Pairs) + int(hash3(i, (t-age+xiangyangFrames)%xiangyangFrames, 2)*21)
								s.misses = append(s.misses, xiangyangMiss{age, sx, sy - 17, tx, tx/2 - 174})
							}
						} else {
							target := s.Pairs + (i+j)%(len(s.Fleets[1-side])-s.Pairs)
							tx, ty := s.shipPoint(t-age+min(age, 45), target, 1-side)
							xiangyangVolley(g, age, sx+off, sy+off/2, tx-off, ty-off/2+6, "")
						}
					}
				}
				body := Sprite{art.Frame(face, anim, art.FrameIndex(anim, sec*1000)), art.Pivot[0], art.Pivot[1]}
				f.nativeItems = append(f.nativeItems, drawItem{y: cy + 55, rect: bounds, draw: func() { f.blit(f.Canvas, body, cx, cy, nil) }})
			}
		}
	}
}

// Jiangling's ladder seen from behind the west parapet.
func xiangyangLadder() Sprite {
	im := ebiten.NewImage(56, 153)
	dark := color.NRGBA{31, 21, 18, 255}
	wood := color.NRGBA{146, 91, 51, 255}
	gold := color.NRGBA{213, 155, 84, 255}
	for _, side := range []float32{-1, 1} {
		x, y := 45+7*side, 6-3*side
		vector.StrokeLine(im, x, y, x-34, y+140, 4, dark, false)
		vector.StrokeLine(im, x, y, x-34, y+140, 2, wood, false)
	}
	for j := range 15 {
		q := float32(j) / 15
		x, y := 45-34*q, 6+140*q
		vector.StrokeLine(im, x-7, y+3, x+7, y-3, 3, dark, false)
		vector.StrokeLine(im, x-7, y+2, x+7, y-4, 1.4, gold, false)
	}
	return Sprite{im, 45, 6}
}

// The climber grips each rung for five frames before changing feet.
// The foot and the fall are hidden behind the raised wall.
func xiangyangClimb(t int) (dx int, lift float64, pose int) {
	rung := min(13, t/11)
	step := t % 11
	advance := [...]float64{0, 0, 0, 0, 0, .16, .48, .82, 1, 1, 1}[step]
	height := math.Min(13, float64(rung)+advance) / 15
	if t >= 184 {
		q := math.Min(1, float64(t-184)/32)
		height *= 1 - q*q
	}
	pose = (2*rung + 1) % 4
	if step >= 5 {
		pose = (pose + 1) % 4
	}
	if step >= 8 {
		pose = (pose + 1) % 4
	}
	// Lean over the parapet to strike, then recoil behind it.
	reach := max(0., min(1., float64(t-140)/17, float64(198-t)/14))
	return int(math.Round(34*height + 10*reach)), math.Round(157*height - 14*reach), pose
}

func (s *xiangyangShot) siegeMud(g *Game) Sprite {
	im := ebiten.NewImage(880, 630)
	for i := range 4900 {
		x := float32(hash3(i, 11, 2) * 880)
		y := float32(hash3(i, 5, 8) * 630)
		if y < x/2-26 || y+x/2 > 725 {
			continue
		}
		d := math.Abs(float64(y-x/2) - 155)
		if d > 34 && math.Abs(float64(y+x/2)-414) > 46 && i%4 != 0 {
			continue
		}
		c := color.NRGBA{42, 32, 30, 94}
		if i%9 == 0 {
			c = color.NRGBA{147, 148, 155, 113}
		}
		w := float32(2 + i%10)
		if d < 32 {
			w *= 2
		}
		vector.FillRect(im, x, y, w, float32(1+i%3), c, false)
	}
	for i, p := range [][2]int{{44, 400}, {187, 318}, {287, 225}, {409, 353}, {347, 386}, {171, 506}, {510, 506}, {70, 482}, {474, 255}, {305, 293}} {
		x, y := float32(p[0]), float32(p[1])
		vector.FillRect(im, x-13, y-2, 28, 5, color.NRGBA{31, 17, 16, 169}, false)
		art := g.art(s.Fallen, s.LandSides[i%2], content.Look{})
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-float64(art.Pivot[0]), -float64(art.Pivot[1])+13)
		op.GeoM.Scale(.66, 1)
		op.GeoM.Rotate(1.45 * float64(1-2*(i%2)))
		op.GeoM.Translate(float64(x), float64(y))
		op.ColorScale.Scale(.74, .73, .77, 1)
		im.DrawImage(art.Frame("SE", "hit", 0), op)
		vector.FillCircle(im, x+19, y+5, 6, color.NRGBA{31, 24, 19, 255}, false)
		vector.StrokeCircle(im, x+19, y+5, 5, 1.5, color.NRGBA{163, 125, 77, 255}, false)
		vector.FillCircle(im, x+19, y+5, 2, color.NRGBA{117, 128, 138, 255}, false)
		vector.StrokeLine(im, x-24, y+13, x-8, y+5, 2, color.NRGBA{105, 68, 42, 255}, false)
		vector.StrokeLine(im, x-7, y+7, x, y+4, 2, color.NRGBA{171, 173, 172, 255}, false)
	}
	return Sprite{im, 0, 0}
}

func (s *xiangyangShot) stormFX(g *Game, fires [3][2]int, dst *ebiten.Image, t int, ox, oy float64) {
	box := func(x, y, w, h int, c color.NRGBA) {
		rect(dst, float32(ox)+float32(x), float32(oy)+float32(y), float32(w), float32(h), c)
	}
	disc := func(x, y, r int, c color.NRGBA) {
		vector.FillCircle(dst, (float32(ox)+float32(x))*float32(drawPx)+float32(drawOX), (float32(oy)+float32(y))*float32(drawPx)+float32(drawOY), float32(r)*float32(drawPx), c, false)
	}
	// Stray shots from the outer decks fall short of the boarding party.
	for _, miss := range s.misses {
		age, tx, ty := miss.age, miss.tx, miss.ty
		if age < 40 {
			q := float64(age) / 40
			x := int(float64(miss.x)*(1-q) + float64(tx)*q)
			y := int(float64(miss.y)*(1-q) + float64(ty)*q - 75*q*(1-q))
			for k := range 5 {
				box(x-k*3, y-k*2, 4, 1, color.NRGBA{255, 225, 185, uint8(250 - 40*k)})
			}
		} else {
			q := float64(age-40) / 22
			c := color.NRGBA{184, 225, 255, uint8(235 * (1 - q))}
			for k := -3; k <= 3; k++ {
				box(tx+int(float64(k)*q*4), ty-int((54-3*float64(k*k))*q*(1-q)), 1, 3, c)
			}
			box(tx-int(11*q), ty, int(22*q), 1, c)
		}
	}
	for _, arrow := range g.scene.stuck {
		if arrow.at == "" {
			continue
		}
		x, y := g.arrowAt(arrow.sceneArrow, 1)
		cx, cy := g.field.Center(24, 24)
		for i := range 7 {
			angle := float64(i) * 2 * math.Pi / 7
			r := arrow.down * 73
			box(int(x-cx+640+r*math.Cos(angle)), int(y-cy+425+r*math.Sin(angle)), 3, 2, color.NRGBA{255, 216, 117, uint8(255 * (1 - arrow.down*5))})
		}
	}
	for j, p := range fires {
		x, y := p[0], p[1]
		if j == 2 {
			for i := range 32 {
				q := (t/2 + i*7) % 32
				box(x-8+int(hash3(i, 1, 2)*18), y+27+q, 3+i%10, 1, color.NRGBA{255, 133, 38, uint8(210 - 6*q)})
			}
		}
		for i := range 76 {
			q := math.Mod(float64(t)/180+hash3(i, j, 3), 1)
			u := x - int(101*q) + int((hash3(i, j, 6)-.5)*(22+34*q))
			v := y - 9 - int(83*q+6*math.Sin(q*12))
			disc(u, v, 4+int(q*12), color.NRGBA{16, 18, 26, uint8(145 * (1 - q))})
		}
		for i := 1; i <= 14; i++ {
			disc(x, y-5, i*3+int(3*math.Sin(float64(t+j*7)*math.Pi/18)), color.NRGBA{255, 88, 6, 12})
		}
		flame := g.assets.Anims["flame_t"]
		for i := range 5 {
			frame := flame.Frames[(t*12*len(flame.Frames)/xiangyangFrames+i*7+j*11)%len(flame.Frames)]
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(-frame.PivotX, -frame.PivotY)
			op.GeoM.Skew(.28, 0)
			scale := 1.19 + .29*hash3(i, j, 4)
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(ox+float64(x+7*(i-2)), oy+float64(y+3*(i-2)))
			drawScaled(dst, frame.Image, op)
		}
		for i := range 48 {
			q := math.Mod(float64(t)/72+hash3(i, j, 4), 1)
			box(x+i%31-15-int(61*q), y-int(62*q*hash3(i, j, 8)), 2, 1, color.NRGBA{255, 116, 26, uint8(255 * (1 - q))})
		}
	}
	for i := range 135 {
		q := math.Mod(float64(t)/360+hash3(i, 2, 9), 1)
		box(i*97%960-int(156*q), i*43%630+int(51*q), 2, 1, color.NRGBA{219, 208, 190, uint8(158 * math.Sin(q*math.Pi))})
	}
	for _, p := range s.Ladders {
		age := (t + p[2] + 240 - 162) % 240
		if age < 28 {
			q := float64(age) / 28
			x, y := p[0]+15-int(32*q), p[1]-25+int(24*q-68*q*(1-q))
			disc(x, y, 5, color.NRGBA{32, 29, 28, 255})
			disc(x-1, y-2, 3, color.NRGBA{133, 133, 130, 255})
		}
	}
}

// Keep feet planted during each strike. Both fighters give one short step
// together, preserving their separation even at the extremes.
func xiangyangPush(tick int) int {
	switch {
	case tick < 40:
		return 0
	case tick < 80:
		return min(4, (tick-40)/6)
	case tick < 120:
		return 4
	default:
		return max(0, 4-(tick-120)/6)
	}
}

func (s *xiangyangShot) dispose() {
	if s.layer != nil {
		s.layer.Deallocate()
	}
	for _, sp := range []Sprite{s.hull, s.mud, s.ladder} {
		if sp.Image != nil {
			sp.Image.Deallocate()
		}
	}
	for _, frames := range s.banners {
		for _, f := range frames {
			if f.Image != nil {
				f.Image.Deallocate()
			}
		}
	}
	for _, f := range s.bannerShadows {
		if f.Image != nil {
			f.Image.Deallocate()
		}
	}
}
