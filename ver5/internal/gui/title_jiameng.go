package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"srpg/internal/duel"
	"srpg/internal/duelview"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
)

const jiamengFrames = 720

type jiamengShot struct {
	Scene   scenes.Scene
	Duel    string
	view    duelview.View
	clash   *ebiten.Image
	dust    []hoofPrint
	Riders  [2]string
	Torches [][2]int
	Flags   [][3]int
	banners [4]Sprite
	idle    map[string]guanduIdle
}

func (g *Game) openJiameng() (*jiamengShot, error) {
	s := &jiamengShot{}
	if err := s.load(g); err != nil {
		s.dispose()
		return nil, err
	}
	return s, nil
}

func (s *jiamengShot) dispose() {
	if s.clash != nil {
		s.clash.Deallocate()
	}
	for _, banner := range s.banners {
		if banner.Image != nil {
			banner.Image.Deallocate()
		}
	}
}

func (s *jiamengShot) load(g *Game) (err error) {
	dir := filepath.Join(g.assets.dir, "title", "jiameng")
	data, err := readAssetFile(filepath.Join(dir, "map.json"))
	if err != nil {
		return err
	}
	m, ok, err := scenemap.Parse(data)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("invalid pass map")
	}
	data, err = readAssetFile(filepath.Join(dir, "shot.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, s); err != nil {
		return err
	}
	if s.Scene.Map != m.ID {
		return fmt.Errorf("unknown pass map %s", s.Scene.Map)
	}
	script, ok := g.assets.Duels[s.Duel]
	if !ok {
		return fmt.Errorf("missing duel %s", s.Duel)
	}
	s.view.Story = jiamengStory(g.assets.Duels.Story(s.Duel, script.Outcome))
	if len(s.view.Story.Beats) != len(jiamengStance) {
		return fmt.Errorf("unexpected exchange count in duel %s", s.Duel)
	}
	s.view.Decor = g.duelDecor()
	s.dust = jiamengDust(s.view.Story)
	s.clash = ebiten.NewImage(288, 288)
	for i := range s.banners {
		im, err := loadRGBA(filepath.Join(g.assets.dir, "title", "guandu", fmt.Sprintf("flag%d.png", i)))
		if err != nil {
			return err
		}
		s.banners[i] = Sprite{ebiten.NewImageFromImage(im), 59, 62}
	}
	g.assets.Maps[m.ID] = sceneMapArt(m)
	g.openScene(&s.Scene)
	defer func() {
		if err != nil {
			g.field.dispose()
			g.field, g.scene = nil, nil
		}
	}()
	g.scene.fade = 0
	f := g.field
	f.night.torchless = true
	f.night.color = color.NRGBA{8, 16, 48, 158}
	f.night.glowAlpha = .16
	f.night.glowColor = color.NRGBA{255, 105, 34, 255}
	for i := range f.sceneFlat {
		f.sceneFlat[i].color = [4]float32{.81, .65, .59, 1}
	}
	cx, cy := f.Center(24, 24)
	for j := -2; j <= 2; j++ {
		dx := float64(j * 89)
		f.night.props = append(f.night.props, scenemap.Light{X: cx - 107 + dx, Y: cy - 8 - dx/2, Radius: 152})
	}
	f.night.props = append(f.night.props, scenemap.Light{X: cx - 340, Y: cy + 146, Radius: 98, Glow: true})
	for _, p := range s.Torches {
		f.night.props = append(f.night.props, scenemap.Light{
			X: cx + float64(p[0]-640), Y: cy + float64(p[1]-440), Radius: 104, Glow: true,
		})
	}
	for _, name := range s.Riders {
		if g.scene.actors[name] == nil {
			return fmt.Errorf("missing rider %s", name)
		}
	}
	s.idle = make(map[string]guanduIdle)
	periods := [...]int{40, 48, 60, 80, 90, 120}
	for name, a := range s.Scene.Cast {
		if v := g.scene.actors[name]; v == nil || v.art.ID != a.Sprite {
			return fmt.Errorf("missing actor %s", name)
		}
		seed := 0
		for _, c := range name {
			seed = (seed*31 + int(c)) % 9973
		}
		s.idle[name] = guanduIdle{periods[seed%len(periods)], seed * 17 % jiamengFrames}
	}
	return nil
}

// The title loops the exchanges themselves, without the campaign dialogue,
// approach, spacing corrections or withdrawal. Preserve the relative beat lengths.
func jiamengStory(source duel.Story) duel.Story {
	var story duel.Story
	for _, b := range source.Beats {
		switch b.Kind {
		case "block", "rush-block", "critical-block", "rush-critical-block", "yielding-block", "dodge":
			b.Speech = ""
			story.Beats = append(story.Beats, b)
		}
	}
	return story
}

// The duel renderer uses sprites at 3x. Mirror the axis vertically to face the pass.
func jiamengPoint(a duel.Actor) (float64, float64) {
	x, y := a.ScreenPosition()
	return 533 + (x-640)/3, 433 - (y-440)/3
}

// The attack starts at .10s and connects at .56s in the duel engine.
// Play only the active part of each beat. As the next attacker winds up,
// the defender is still recovering from the previous strike, even across frame zero.
func jiamengSample(story duel.Story, t int) (jiamengPose, float64) {
	phase := float64(t%jiamengFrames) / jiamengFrames
	cursor := phase * story.Duration()
	i := 0
	start := 0.0
	for i+1 < len(story.Beats) && cursor >= start+story.Beats[i].Duration {
		start += story.Beats[i].Duration
		i++
	}
	beat := story.Beats[i]
	q := (cursor - start) / beat.Duration
	local := .10 + .85*q
	state := jiamengPose{State: story.Sample(start + local)}
	def := 1 - beat.Side
	if beat.Kind == "dodge" {
		state.Actors[def].Animation = "walk"
		state.Actors[def].MS = q * 480
	} else if local < .38 {
		// The last attack frame is an extended spear. Pull it back through
		// the two preparation poses while the other rider begins the counter.
		prev := story.Beats[(i+len(story.Beats)-1)%len(story.Beats)]
		if prev.Side == def {
			state.Actors[def].Animation = "attack"
			state.Actors[def].MS = 440 - (local-.10)*1500
		} else {
			state.Actors[def].Animation = "block"
			state.Actors[def].MS = 570 + (local-.10)*440
		}
	}
	jiamengFootwork(beat, &state, q)
	return state, cursor
}

type jiamengPose struct {
	duel.State
	lift   [2]float64
	charge float64
}

// Ground held at the start of each exchange in the three passages (9/10/9).
// A shove changes the next stance rather than springing back to the centre.
var jiamengStance = [...]float64{
	26, 46, 28, 8, 15, 15, -22, -18, -18,
	-51, -20, -22, -50, -48, -48, 26, -6, -1, -12,
	-5, 31, 20, 20, -18, -14, -28, -5, -34,
}

func jiamengEase(q float64) float64 {
	q = max(0, min(1, q))
	return q * q * (3 - 2*q)
}

func jiamengFootwork(beat duel.Beat, s *jiamengPose, q float64) {
	att := s.Attacker
	def := 1 - att
	a, d := &s.Actors[att], &s.Actors[def]
	sign := float64(1 - 2*att)
	start := jiamengStance[s.Index]
	shift := jiamengStance[(s.Index+1)%len(jiamengStance)] - start
	// Plant, strike, follow through. The defender moves first after contact.
	const contact = .46 / .85
	push := jiamengEase((q - contact) / .34)
	follow := jiamengEase((q - contact - .055) / .39)
	drive := jiamengEase((q-.26)/.28) * (1 - jiamengEase((q-.61)/.39))
	reach := 14 * drive
	s.Actors[0].Facing, s.Actors[1].Facing = "NE", "SW"
	switch beat.Kind {
	case "dodge":
		// Slip across the attack line, staying nose to nose.
		slip := jiamengEase((q-.2)/.32) * (1 - jiamengEase((q-.58)/.42))
		d.Lane = sign * 28 * slip
		s.lift[def] = 3 * math.Sin(math.Pi*slip)
	case "critical-block":
		if shift == 0 {
			// First heavy exchange locks both spears instead of breaking the guard.
			if q > .32 {
				d.Animation = "attack"
				d.MS = min(640, 200+(q-.32)*1200)
			}
			a.MS = min(a.MS, 640)
			reach = 20 * drive
			break
		}
		// A short riposte after the dodge, then a longer wind-up in the finale.
		wind := jiamengEase(q / .42)
		if s.Index == len(jiamengStance)-1 {
			wind = jiamengEase(q / .29)
		}
		release := jiamengEase((q - .42) / .12)
		s.charge = .86 * wind * wind * (1 - jiamengEase((q-contact)/.095))
		s.lift[att] = 3 * jiamengEase((q-.22)/.2) * (1 - release)
		reach = 21 * release * (1 - follow)
		if q < contact {
			a.MS = 360*wind + 98*release
		}
		if s.Impact > 0 {
			s.Flash = .94 * s.Impact * s.Impact
			s.ShakeSide = def
		}
		if q > contact {
			s.lift[def] = 4 * math.Sin(math.Pi*push)
			if q > .69 {
				d.Animation = "walk"
				d.MS = (q - .69) * 1450
			}
		}
	case "rush-critical-block":
		// Quick probe, or a rising double thrust after a sidestep.
		if q < .44 {
			jab := math.Sin(math.Pi * q / .44)
			a.MS = 140 + 400*jab*jab
			d.Animation = "block"
			d.MS = 160 + 260*jab
			reach += 18 * jab * jab
			if s.Index > len(jiamengStance)/2 {
				a.Lane = 14 * jab
			}
		}
		s.Flash *= .3
	case "rush-block", "yielding-block":
		s.lift[att] = 3 * math.Sin(math.Pi*drive)
		reach = 20 * drive
	default:
		if att == 1 {
			// A fast recovery leaves time for a return jab.
			if q > .68 {
				a.MS = 600 - jiamengEase((q-.68)/.32)*400
			}
			reach = 17 * drive * (1 - jiamengEase((q-.68)/.2))
		}
	}
	a.Position = start - sign*(66-reach) + shift*follow
	d.Position = start + sign*66 + shift*push
}

type hoofPrint struct {
	frame int
	x, y  float64
	heavy bool
}

// Emit at ground contact and keep the dust anchored there as the horse moves on.
func jiamengDust(story duel.Story) []hoofPrint {
	var prints []hoofPrint
	prev, _ := jiamengSample(story, jiamengFrames-1)
	for frame := range jiamengFrames {
		pose, _ := jiamengSample(story, frame)
		kind := story.Beats[pose.Index].Kind
		for i, rider := range pose.Actors[:2] {
			landing := prev.lift[i] > .2 && pose.lift[i] <= .2
			skid := i != pose.Attacker && pose.Local >= .69 && prev.Local < .69 && (kind == "yielding-block" || kind == "rush-critical-block" || kind == "critical-block")
			if !landing && !skid {
				continue
			}
			x, y := jiamengPoint(rider)
			prints = append(prints, hoofPrint{frame, x, y, pose.Critical || kind == "critical-block"})
		}
		prev = pose
	}
	return prints
}

func (s *jiamengShot) draw(g *Game, dst *ebiten.Image, t int) {
	f := g.field
	g.zoom = 2 * max(float64(worldW)/Width, float64(worldH)/Height)
	cx, cy := f.Center(24, 24)
	g.camX, g.camY = cx-52, cy+32
	if portrait {
		g.camX, g.camY = cx-107, cy+75
	}
	t %= jiamengFrames
	clock := g.clockMS
	g.clockMS = 1600 * (1 - math.Cos(10*math.Pi*float64(t)/jiamengFrames))
	defer func() { g.clockMS = clock }()
	for name, v := range g.scene.actors {
		v.animT = s.idle[name].seconds(t, v.art)
	}
	state, at := jiamengSample(s.view.Story, t)
	var mx, my float64
	for i, name := range s.Riders {
		a := state.Actors[i]
		x, y := jiamengPoint(a)
		mx += x / 2
		my += y / 2
		if state.ShakeSide < 0 || state.ShakeSide == i {
			shake := state.Impact * 5 / 3
			if !state.Critical {
				shake *= .35
			}
			x += math.Sin(at*160) * shake
			y += math.Cos(at*137) * shake
		}
		v := g.scene.actors[name]
		v.u, v.v = guanduCell(int(math.Round(x)), int(math.Round(y)))
		v.lift = state.lift[i]
		v.charge = 0
		if i == state.Attacker {
			v.charge = .64 * state.charge
		}
		v.dir = a.Facing
		v.anim, v.animT = a.Animation, a.MS/1000
	}
	f.nativeItems = f.nativeItems[:0]
	for i, p := range s.Flags {
		x, y := cx+float64(p[0]-640), cy+float64(p[1]-425)
		f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: image.Rect(int(x)-68, int(y)-68, int(x)+8, int(y)+8), draw: func() {
			op := &ebiten.DrawImageOptions{}
			if p[2] == 0 {
				op.ColorScale.Scale(.28, 1.6, 4, 1)
			} else {
				op.ColorScale.Scale(.3, 2.3, 1.5, 1)
			}
			f.blit(f.Canvas, s.banners[(t/6+i)%4], x, y, op)
		}})
	}
	g.drawScene(dst, nil)
	inWorld(func() {
		drawPx *= g.zoom
		ox, oy := g.toScreen(cx, cy)
		ox, oy = ox/g.zoom-640, oy/g.zoom-425
		dot := func(x, y float64, w, h int, c color.NRGBA) {
			rect(dst, float32(math.Round(ox+x)), float32(math.Round(oy+y)), float32(w), float32(h), c)
		}
		flames := g.assets.Anims["flame"].Frames
		for i, p := range s.Torches {
			x, y := float64(p[0]), float64(p[1])
			dot(x-2, y-34, 4, 34, color.NRGBA{47, 28, 23, 255})
			dot(x-1, y-33, 1, 28, color.NRGBA{177, 99, 44, 255})
			dot(x-5, y-36, 10, 6, color.NRGBA{67, 36, 22, 255})
			for k := range 9 {
				dot(x-3-float64(k*3), y+float64(k), 5, 2, color.NRGBA{38, 23, 35, uint8(110 - 10*k)})
			}
			a := flames[(t*(16+i%5)*len(flames)/jiamengFrames+i*5)%len(flames)]
			var op ebiten.DrawImageOptions
			op.GeoM.Scale(1, 2)
			op.GeoM.Translate(ox+x-a.PivotX, oy+y-37-2*a.PivotY)
			drawScaled(dst, a.Image, &op)
			b := flames[(t*23*len(flames)/jiamengFrames+i)%len(flames)]
			op.GeoM.Reset()
			op.GeoM.Translate(ox+x+3-b.PivotX, oy+y-38-b.PivotY)
			drawScaled(dst, b.Image, &op)
			for j := range 3 {
				q := math.Mod(float64(t)/60+hash3(i, j, 7), 1)
				dot(x+q*11+math.Sin(q*8+float64(i+j))*4, y-44-q*36, 2, 2, color.NRGBA{255, 184, 61, uint8(200 * (1 - q))})
			}
		}
		beat := s.view.Story.Beats[state.Index]
		dust := s.view.Decor.Dust
		for _, p := range s.dust {
			age := (t + jiamengFrames - p.frame) % jiamengFrames
			if age >= 24 || len(dust) == 0 {
				continue
			}
			count := 2
			if p.heavy {
				count = 3
			}
			for j := range count {
				q := float64(age-2*j) / 18
				if q < 0 || q >= 1 {
					continue
				}
				puff := dust[int(q*float64(len(dust)))]
				dx := float64(1-2*(j%2)) * (3 + q*float64(8+3*j))
				var op ebiten.DrawImageOptions
				op.ColorScale.Scale(.84, .68, .53, 1)
				op.ColorScale.ScaleAlpha(float32(.66 * (1 - q*q)))
				op.GeoM.Translate(ox+math.Round(p.x+dx)-puff.PivotX, oy+math.Round(p.y-dx*.35-6*q)-puff.PivotY)
				drawScaled(dst, puff.Image, &op)
			}
		}
		if state.Impact > 0 {
			s.clash.Clear()
			s.view.Clash(s.clash, 144, 144, state.Impact, state.Critical)
			var op ebiten.DrawImageOptions
			op.GeoM.Scale(1.0/3, 1.0/3)
			op.GeoM.Translate(ox+math.Round(mx)-48, oy+math.Round(my)-48-19)
			drawScaled(dst, s.clash, &op)
		}
		if beat.Kind == "critical-block" && state.Local >= .56 {
			for j := range 10 {
				age := (state.Local - .56) - .018*float64(j)
				if age < 0 || age > .21 {
					continue
				}
				vx := float64(1-2*(j%2)) * (36 + float64(j)*6)
				dot(mx+age*vx, my-20-age*(42+float64(j)*6)+420*age*age, 2, 1, color.NRGBA{255, 201, 90, uint8(255 * (1 - age/.21))})
			}
		}
		if state.Flash > 0 {
			dot(0, 0, Width, Height, color.NRGBA{255, 245, 212, uint8(state.Flash * 95)})
		}
	})
}
