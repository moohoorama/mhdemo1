package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

const guanduFrames = 720

type guanduShot struct {
	Scene                   scenes.Scene
	Engine, Bowman          struct{ Sprite, Faction string }
	Hills                   [][2]int
	Guns                    [][4]int // x, y, launch tick, target hill
	Tents, Reeds, Standards [][2]int
	earth, tower, stakes    Sprite
	stone                   Shot
	shards                  []Sprite
	idles                   map[string]guanduIdle
	bows                    []guanduBow
	poses                   []Sprite
	drawTicks, attackTicks  int
	flags                   [4]Sprite
	engine, archer          *sprite.Art
}

func (s *guanduShot) dispose() {
	for _, p := range append(s.flags[:], s.earth, s.tower, s.stakes) {
		if p.Image != nil {
			p.Image.Deallocate()
		}
	}
}

func (g *Game) openGuandu() (*guanduShot, error) {
	var s guanduShot
	if err := s.load(g); err != nil {
		s.dispose()
		return nil, err
	}
	return &s, nil
}

func (s *guanduShot) load(g *Game) error {
	dir := filepath.Join(g.assets.dir, "title", "guandu")
	raw, err := readAssetFile(filepath.Join(dir, "map.json"))
	if err != nil {
		return err
	}
	m, ok, err := scenemap.Parse(raw)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("expected format 2 Guandu map")
	}
	raw, err = readAssetFile(filepath.Join(dir, "shot.json"))
	if err != nil {
		return err
	}

	if err = json.Unmarshal(raw, s); err != nil {
		return err
	}
	if m.ID != s.Scene.Map {
		return fmt.Errorf("unknown Guandu map %q", s.Scene.Map)
	}
	for _, gun := range s.Guns {
		if gun[3] < 0 || gun[3] >= len(s.Hills) || gun[2] < 0 || gun[2] >= guanduFrames {
			return fmt.Errorf("invalid Guandu placement %v", gun)
		}
	}
	for _, item := range []struct {
		name   string
		target *Sprite
		x, y   float64
	}{
		{"earth", &s.earth, 64, 58}, {"tower", &s.tower, 27, 58}, {"stakes", &s.stakes, 2, 45},
		{"flag0", &s.flags[0], 59, 62}, {"flag1", &s.flags[1], 59, 62}, {"flag2", &s.flags[2], 59, 62}, {"flag3", &s.flags[3], 59, 62},
	} {
		im, err := loadRGBA(filepath.Join(dir, item.name+".png"))
		if err != nil {
			return err
		}
		*item.target = Sprite{ebiten.NewImageFromImage(im), item.x, item.y}
	}
	s.stone = g.assets.ensureProjectiles()["stone"]
	if len(s.stone.Frames) == 0 {
		return fmt.Errorf("missing Guandu stone projectile")
	}
	// Keep the chipped outlines and highlights from the four sides of the stone.
	for i, r := range []image.Rectangle{image.Rect(0, 0, 5, 5), image.Rect(4, 0, 9, 5), image.Rect(0, 4, 5, 9), image.Rect(4, 4, 9, 9)} {
		frame := s.stone.Frames[i%len(s.stone.Frames)]
		chip := frame.SubImage(r.Add(frame.Bounds().Min)).(*ebiten.Image)
		s.shards = append(s.shards, Sprite{chip, 2, 2})
	}
	s.engine = g.art(s.Engine.Sprite, s.Engine.Faction, content.Look{})
	s.archer = g.art(s.Bowman.Sprite, s.Bowman.Faction, content.Look{})
	if s.engine == nil || s.archer == nil {
		return fmt.Errorf("missing Guandu siege units")
	}
	g.assets.Maps[m.ID] = sceneMapArt(m)
	g.openScene(&s.Scene)
	g.scene.fade = 0
	for name, a := range s.Scene.Cast {
		if v := g.scene.actors[name]; v == nil || v.art.ID != a.Sprite {
			g.field.dispose()
			g.field = nil
			g.scene = nil
			return fmt.Errorf("missing Guandu actor %s", name)
		}
	}
	f := g.field
	f.night.torchless = true
	f.night.glowAlpha = .105
	f.night.color = color.NRGBA{7, 17, 46, 150}
	for i := range f.sceneFlat {
		tile := &f.sceneFlat[i]
		if tile.water {
			tile.color = [4]float32{.55, .85, 1, 1}
		}
	}
	s.prepareMotion(g)
	s.poses = make([]Sprite, len(s.bows))
	return nil
}

type guanduIdle struct{ period, offset int }

func (idle guanduIdle) seconds(t int, art *sprite.Art) float64 {
	return float64((t+idle.offset)%idle.period) * art.Length("idle") / float64(idle.period)
}

type guanduRelease struct {
	tick  int
	arrow sceneArrow
}

type guanduBow struct {
	idle     guanduIdle
	releases []guanduRelease
}

// Use the same two drawing frames as looseArrow. Each archer has an independent
// schedule. Jitter is bounded so even the last shot can recover before the first.
func (s *guanduShot) prepareMotion(g *Game) {
	rng := rand.New(rand.NewPCG(200, 720))
	reserve := rand.New(rand.NewPCG(201, 720))
	idle := func(rng *rand.Rand) guanduIdle {
		periods := [...]int{36, 40, 45, 48, 60, 72, 80, 90}
		period := periods[rng.IntN(len(periods))]
		return guanduIdle{period, rng.IntN(period)}
	}
	s.idles = map[string]guanduIdle{}
	for _, name := range slices.Sorted(maps.Keys(g.scene.actors)) {
		g.scene.actors[name].still = false
		if strings.HasPrefix(name, "reserve#") {
			s.idles[name] = idle(reserve)
		} else {
			s.idles[name] = idle(rng)
		}
	}
	ms := s.archer.Animations["attack"].MS
	s.drawTicks = ((ms[0]+ms[1])*60 + 999) / 1000
	s.attackTicks = int(math.Ceil(s.archer.Length("attack") * 60))
	var taken [guanduFrames]bool
	for _, hill := range s.Hills {
		for k := -1; k <= 1; k++ {
			bow := guanduBow{idle: idle(rng)}
			x, y := hill[0]+21*k, hill[1]-85
			sourceU, sourceV := guanduCell(x, y)
			count := 5 + rng.IntN(3)
			interval := guanduFrames / count
			offset := rng.IntN(interval)
			left := max(16, hill[0]-410)
			right := max(left+1, hill[0]-130)
			for i := range count {
				tick := (guanduFrames + offset + i*interval + rng.IntN(39) - 19) % guanduFrames
				for taken[tick] {
					tick = (tick + 1) % guanduFrames
				}
				taken[tick] = true
				aim := left + rng.IntN(right-left)
				u, v := guanduCell(aim, 316+aim/2+rng.IntN(16))
				flight := math.Max(arrowMinFlight, math.Hypot(u-sourceU, v-sourceV)*arrowFlightCell)
				bow.releases = append(bow.releases, guanduRelease{tick, sceneArrow{
					fu: sourceU, fv: sourceV, fh: s.archer.TopOffset() * .55, tu: u, tv: v,
					dur: flight, fire: true, loosed: true,
				}})
			}
			s.bows = append(s.bows, bow)
		}
	}
}

func guanduCell(x, y int) (float64, float64) {
	u, v := float64(x-640)/64, float64(y-425)/32
	return 24 + v + u, 24 + v - u
}

// Reconstruct both the bow pose and the live arrows from one clock, including
// shots that were loosed near the end of the preceding cycle.
func (s *guanduShot) archery(g *Game, t int) {
	g.scene.arrows = g.scene.arrows[:0]
	g.scene.stuck = g.scene.stuck[:0]
	for i, bow := range s.bows {
		anim := "idle"
		seconds := bow.idle.seconds(t, s.archer)
		for _, shot := range bow.releases {
			age := (t - shot.tick + guanduFrames) % guanduFrames
			if windup := (age + s.drawTicks) % guanduFrames; windup < s.attackTicks {
				anim = "attack"
				seconds = float64(windup) / 60
			}
			a := shot.arrow
			a.t = float64(age) / 60
			if a.t < a.dur {
				g.scene.arrows = append(g.scene.arrows, &a)
			} else if elapsed := a.t - a.dur; elapsed < .65 {
				// Only the last flicker stays on the stakes; the wall already has fires.
				a.down = a.burnTime() - 1.5*(1-elapsed/.65)
				g.scene.stuck = append(g.scene.stuck, stuckArrow{&a})
			}
		}
		s.poses[i] = Sprite{s.archer.Frame("SW", anim, s.archer.FrameIndex(anim, seconds*1000)), s.archer.Pivot[0], s.archer.Pivot[1]}
	}
}

type guanduChip func(x, y float64, shape, scale int, alpha float32)

func guanduFragments(draw guanduChip, gun [4]int, tx, ty float64, age int) {
	// Retain some horizontal momentum while gravity pulls each shard down.
	rng := rand.New(rand.NewPCG(614, uint64(gun[2])))
	dt := float64(age)
	for range 13 {
		life := 44 + 24*rng.Float64()
		vx := (tx - float64(gun[0])) / 90 * (.18 + .49*rng.Float64())
		vy := -vx*.5 - 3*rng.Float64()
		shape := rng.IntN(4)
		if dt >= life {
			continue
		}
		x := tx + vx*dt
		y := ty + vy*dt + .085*dt*dt
		scale := 1
		if shape == 0 {
			scale = 2
		}
		draw(x, y, shape, scale, float32(min(1, (life-dt)/25)))
	}
}

// Draw on the field before its night pass, above the siege engines and towers.
func (s *guanduShot) stones(g *Game, t int) {
	f := g.field
	cx, cy := f.Center(24, 24)
	for _, gun := range s.Guns {
		age := (t + guanduFrames - gun[2]) % guanduFrames
		target := s.Hills[gun[3]]
		tx, ty := float64(target[0]), float64(target[1]-75)
		f.nativeItems = append(f.nativeItems, drawItem{y: cy + 425, draw: func() {
			if age < 90 {
				q := float64(age) / 90
				x, y := float64(gun[0]), float64(gun[1]-52)
				x += (tx - x) * q
				y += (ty-y)*q - 530*q*(1-q)
				i := int(float64(age)/60/lobFrameTime) % len(s.stone.Frames)
				a := s.stone.anchor(i)
				f.blitK(f.Canvas, Sprite{s.stone.Frames[i], a[0], a[1]}, cx+x-640, cy+y-425, 2)
			} else if age < 158 {
				guanduFragments(func(x, y float64, shape, scale int, alpha float32) {
					op := &ebiten.DrawImageOptions{}
					op.ColorScale.ScaleAlpha(alpha)
					k := float64(scale)
					op.GeoM.Scale(k, k)
					chip := s.shards[shape]
					chip.PivotX *= k
					chip.PivotY *= k
					f.blit(f.Canvas, chip, cx+x-640, cy+y-425, op)
				}, gun, tx, ty, age-90)
			}
		}})
	}
}

func guanduUnit(a *sprite.Art, dir string, age int) Sprite {
	anim := "idle"
	ms := float64(age) * 1000 / 60
	if ms < 460 {
		anim = "attack"
	}
	return Sprite{a.Frame(dir, anim, a.FrameIndex(anim, ms)), a.Pivot[0], a.Pivot[1]}
}

func (s *guanduShot) draw(g *Game, dst *ebiten.Image, t int) {
	f := g.field
	g.zoom = max(float64(worldW)/Width, float64(worldH)/Height)
	cx, cy := f.Center(24, 24)
	g.camX, g.camY = cx, cy
	if portrait {
		g.camX -= 236
	}
	t %= guanduFrames
	phase := float64(t) / guanduFrames
	clock := g.clockMS
	g.clockMS = phase * 12000
	defer func() { g.clockMS = clock }()
	for name, v := range g.scene.actors {
		v.animT = s.idles[name].seconds(t, v.art)
	}
	s.archery(g, t)
	f.nativeItems = f.nativeItems[:0]
	f.night.fires = f.night.fires[:0]
	// The placement file uses the same 1280x850 coordinates as the vector layout.
	place := func(x, y, order int, paint func(float64, float64)) {
		px, py := cx+float64(x-640), cy+float64(y-425)
		f.nativeItems = append(f.nativeItems, drawItem{y: py + float64(order), rect: image.Rect(int(px)-140, int(py)-240, int(px)+140, int(py)+60), draw: func() { paint(px, py) }})
	}
	flames := g.assets.Anims["flame"].Frames
	fire := func(x, y int) {
		u, v := guanduCell(x, y)
		f.night.fires = append(f.night.fires, nightFire{u, v, false})
	}
	for i, h := range s.Hills {
		x, y := h[0], h[1]
		place(x, y, 75, func(px, py float64) {
			f.blitK(f.Canvas, s.earth, px, py+82, 2)
			f.blit(f.Canvas, s.flags[(t*8/60+i)%4], px+22, py-89, nil)
			f.blitK(f.Canvas, s.tower, px, py, 2)
			for k := -1; k <= 1; k++ {
				f.blit(f.Canvas, s.poses[i*3+k+1], px+float64(k*21), py-85, nil)
			}
		})
		for _, side := range []int{-1, 1} {
			fire(x+side*43, y-92)
			fire(x+side*54, y+24)
		}
	}
	for _, reed := range s.Reeds {
		u, v := reed[0], reed[1]
		place(640+16*(u-v), 425+8*(u+v-96), 0, func(x, y float64) { f.blitK(f.Canvas, f.A.Scenery.sprites[fmt.Sprintf("reed_%d", u%5)], x, y, 2) })
	}
	for _, tent := range s.Tents {
		place(tent[0], tent[1], 0, func(x, y float64) { f.blitK(f.Canvas, g.assets.Props["tent"].Sprite, x, y, 2) })
	}
	for i, x := range []int{73, 312, 556, 808} {
		place(x, 353+x/2, 1, func(px, py float64) {
			op := &ebiten.DrawImageOptions{}
			op.ColorScale.Scale(.26, 1.4, 3.8, 1)
			f.blit(f.Canvas, s.flags[(t*8/60+i)%4], px, py, op)
		})
	}
	for x := -32; x < 1080; x += 32 {
		place(x, 345+x/2, 8, func(px, py float64) {
			f.blit(f.Canvas, s.stakes, px, py, nil)
		})
	}
	for _, gun := range s.Guns {
		age := (t + guanduFrames - gun[2] + 12) % guanduFrames
		place(gun[0], gun[1], 0, func(x, y float64) {
			f.blitK(f.Canvas, guanduUnit(s.engine, "NE", age), x, y, 2)
		})
		fire(gun[0]-46, gun[1]-17)
	}
	for _, x := range []int{32, 202, 219, 425, 634, 652, 743} {
		fire(x, 310+x/2)
	}
	for i, p := range s.Standards {
		place(p[0], p[1], 0, func(px, py float64) {
			f.blit(f.Canvas, s.flags[(t*8/60+i)%4], px, py, nil)
		})
		fire(p[0]+9, p[1]-18)
	}
	s.stones(g, t)
	g.drawScene(dst, nil)
	inWorld(func() {
		drawPx *= g.zoom
		ox, oy := g.toScreen(cx, cy)
		ox, oy = ox/g.zoom-640, oy/g.zoom-425
		dot := func(x, y float64, w, h int, c color.NRGBA) {
			rect(dst, float32(math.Round(ox+x)), float32(math.Round(oy+y)), float32(w), float32(h), c)
		}
		// Highlights follow the same water tiles as the map, moving downstream.
		for j := range 210 {
			x := float64(j*79%1170) + 12*math.Mod(phase*6+hash3(j, 3, 4), 1)
			y := x/2 + 207 + 72*(hash3(j, 1, 7)-.5)
			pulse := math.Sin(2 * math.Pi * (phase*6 + hash3(j, 3, 4)))
			dot(x, y, 2+j%8, 1, color.NRGBA{128, 193, 228, uint8(92 * pulse * pulse)})
		}
		for i, fl := range f.night.fires {
			px, py := f.Center(fl.u, fl.v)
			x, y := px-cx+640, py-cy+425
			a := flames[(t*18*len(flames)/guanduFrames+i*3)%len(flames)]
			var op ebiten.DrawImageOptions
			if y > 300+x/2 && y < 325+x/2 {
				op.GeoM.Scale(2, 2)
				op.GeoM.Translate(ox+x-a.PivotX*2, oy+y-a.PivotY*2)
			} else {
				dot(x-2, y, 4, 19, color.NRGBA{61, 35, 26, 255})
				op.GeoM.Translate(ox+x-a.PivotX, oy+y-a.PivotY)
			}
			drawScaled(dst, a.Image, &op)
			if y > 300+x/2 && y < 325+x/2 {
				redCliffSmoke(g, dst, ox+x, oy+y, phase, i)
				for j := range 18 {
					q := math.Sin(2 * math.Pi * (phase*4 + hash3(i, j, 9)))
					dot(x+7*q+12*math.Cos(float64(j)*8), 210+x/2+float64(j*3-27), int(4+4*q), 1, color.NRGBA{255, 159, 52, 108})
				}
			}
		}
	})
}
