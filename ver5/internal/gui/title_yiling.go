package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

const yilingFrames = 204 * 60

type yilingPoint = [2]float64

type yilingLeg struct {
	Start, End       float64
	From, To         yilingPoint
	Path, Slot, Dest int
	track            []yilingPoint
}

type yilingTroop struct {
	Name                string
	Home, Slot          int
	Red                 bool
	Legs                []yilingLeg
	seed, stride, death int
	losses              *yilingLosses
	reach               float64
	moves               []yilingMove
	advances            []yilingAdvance
	art, body           *sprite.Art
}

type yilingShot struct {
	Scene       scenes.Scene
	Pike, Heavy string
	Troops      []yilingTroop
	Paths       [][]yilingPoint
	Wind        string
	Fences      [][3]int
	Tents       [][2]int
	Canopy      [][2]int
	Fires       []struct {
		U, V  int
		State string
	}
}

func (s *yilingShot) load(g *Game) error {
	dir := filepath.Join(g.assets.dir, "title", "yiling")
	raw, err := readAssetFile(filepath.Join(dir, "map.json"))
	if err != nil {
		return err
	}
	m, ok, err := scenemap.Parse(raw)
	if err != nil {
		return err
	}
	raw, err = readAssetFile(filepath.Join(dir, "shot.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(raw, s); err != nil {
		return err
	}
	if !ok || m.ID != s.Scene.Map {
		return fmt.Errorf("invalid Yiling map")
	}
	g.assets.Maps[m.ID] = sceneMapArt(m)
	for _, p := range s.Troops {
		if len(p.Legs) == 0 {
			return fmt.Errorf("empty Yiling route %s", p.Name)
		}
	}
	s.companies()
	if err := s.loadTracks(dir); err != nil {
		return err
	}
	g.openScene(&s.Scene)
	g.scene.fade = 0
	for name, c := range s.Scene.Cast {
		a := g.scene.actors[name]
		// Use rank-and-file colours even when the scene defaults to officer shades.
		art := g.art(c.Sprite, c.Faction, content.Look{})
		if a == nil || art == nil {
			return fmt.Errorf("missing %s for %s", c.Sprite, name)
		}
		a.art = art
	}
	for i := range s.Troops {
		p := &s.Troops[i]
		if g.scene.actors[p.Name] == nil || len(p.Legs) == 0 {
			return fmt.Errorf("invalid Yiling troop %s", p.Name)
		}
		for _, leg := range p.Legs {
			if leg.Path < 0 || leg.Path >= len(s.Paths) || len(s.Paths[leg.Path]) < 2 || leg.End <= leg.Start {
				return fmt.Errorf("invalid path for %s", p.Name)
			}
		}
		g.scene.actors[p.Name].still = false
		p.art = g.scene.actors[p.Name].art
		if p.losses != nil {
			p.body = g.art([]string{"prone_1", "prone_4"}[i%2], s.Scene.Cast[p.Name].Faction, content.Look{})
			if p.body == nil {
				return fmt.Errorf("missing prone art")
			}
		}
	}
	s.fight()
	if err := s.loadContacts(dir); err != nil {
		return err
	}
	f := g.field
	f.setBattleTime(false, s.Scene.Time, nil)

	f.SetWeather("wind")
	f.SetWindDir(s.Wind)
	looks := make(map[image.Point]string, len(s.Fires))
	for _, fire := range s.Fires {
		looks[image.Pt(fire.U, fire.V)] = g.S.Data.States[fire.State].Look
	}
	f.SetLooks(looks)
	for _, pt := range s.Fences {
		x, y := f.Center(guanduCell(pt[0], pt[1]))
		fence := g.assets.Props[fmt.Sprintf("fence_%02d", pt[2])]
		f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: image.Rect(int(x)-40, int(y)-56, int(x)+40, int(y)+24), shadow: func() { f.castNativeShadow(fence.Shadow, x, y) }, draw: func() {
			f.blit(f.Canvas, fence.Sprite, x, y, nil)
		}})
	}
	for _, pt := range s.Tents {
		x, y := f.Center(guanduCell(pt[0], pt[1]))
		f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: image.Rect(int(x)-70, int(y)-90, int(x)+70, int(y)+40), draw: func() {
			tent := g.assets.Props["tent"].Sprite
			op := &ebiten.DrawImageOptions{}
			op.ColorScale.Scale(.89, .55, .32, 1)
			op.GeoM.Scale(2, 2)
			op.GeoM.Translate(-tent.PivotX, -tent.PivotY)
			f.blit(f.Canvas, tent, x, y, op)
		}})
	}
	x, y := f.Center(guanduCell(606, 424))
	cart := f.A.Props["grain_cart"].Sprite
	f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: image.Rect(int(x)-70, int(y)-70, int(x)+70, int(y)+55), draw: func() {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-cart.PivotX, -cart.PivotY)
		op.GeoM.Scale(2, 2)
		op.GeoM.Rotate(-.92)
		op.GeoM.Translate(x, y)
		f.renderOp(f.Canvas, op)
		f.Canvas.DrawImage(cart.Image, op)
	}})

	return nil
}

func (s *yilingShot) draw(g *Game, dst *ebiten.Image, t int) {
	f := g.field
	g.zoom = max(float64(worldW)/Width, float64(worldH)/Height)
	g.camX, g.camY = f.Center(24, 24)
	if portrait {
		// Keep the two central encounters above the menu on narrow screens.
		g.camX -= 166
	}
	clock, ui := g.clockMS, g.uiSeconds
	g.uiSeconds = float64(t) / 60
	defer func() { g.clockMS, g.uiSeconds = clock, ui }()
	g.clockMS = float64(t) * 1000 / 60
	fixed := len(f.nativeItems)
	defer func() { f.nativeItems = f.nativeItems[:fixed] }()
	for i := range s.Troops {
		p := &s.Troops[i]
		a := g.scene.actors[p.Name]
		s.animate(a, p, t)
		// A fallen body becomes ground debris. Do not keep the opaque unit
		// shadow after the corresponding pixels have been buried.
		if !a.gone && a.art == p.body {
			a.gone = true
			x, y := f.Center(a.u, a.v)
			body := Sprite{a.art.Frame(a.dir, "idle", 0), a.art.Pivot[0], a.art.Pivot[1]}
			f.nativeItems = append(f.nativeItems, drawItem{y: y - 10, rect: image.Rect(int(x)-32, int(y)-24, int(x)+32, int(y)+24), draw: func() {
				f.blit(f.Canvas, body, x, y, nil)
			}})
		}
	}
	g.drawScene(dst, nil)
	inWorld(func() {
		s.clashes(g, dst, t)
		drawPx *= g.zoom
		// Ground flames are occluded by foliage. Let a few tongues of
		// the same wind-blown fire break through the canopy under the smoke.
		flame := g.assets.Anims["flame_t"]
		for _, uv := range s.Canopy {
			x, y := g.toScreen(f.Center(float64(uv[0]), float64(uv[1])))
			for k := range 4 {
				seed := hash3(uv[0], uv[1], k)
				frame := flame.Frames[(int(g.clockMS/float64(flame.MS))+int(90*seed))%len(flame.Frames)]
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(-frame.PivotX, -frame.PivotY)
				op.GeoM.Skew(.28+.09*math.Sin(g.clockMS/180+6*seed), 0)
				scale := 1.12 + seed*.86
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(math.Round(x/g.zoom+float64(k*7-11)), math.Round(y/g.zoom-8-22*seed))
				drawScaled(dst, frame.Image, op)
			}
		}
		phase := float64(t%720) / 720
		for i, fire := range s.Fires {
			if fire.State != "F" {
				continue
			}
			x, y := g.toScreen(f.Center(float64(fire.U), float64(fire.V)))
			redCliffSmoke(g, dst, x/g.zoom, y/g.zoom, phase, i)
			if i%2 == 0 {
				yilingSmoke(g, dst, x/g.zoom, y/g.zoom, phase, i)
			}
		}
	})
}

// Tracks contain only foot positions. A* and the route guides live in the offline exporter.
func (s *yilingShot) pose(p *yilingTroop, t int) (x, y float64, zone, slot int, face string) {
	zone, slot = p.Home, p.Slot
	for _, l := range p.Legs {
		begin, end := l.steps()
		if t < begin*6 {
			for _, step := range p.advances {
				if t >= step.Start && t <= step.End {
					pt, dir := step.position(t)
					if dir != "" {
						zone = 0
					}
					return pt[0], pt[1], zone, slot, dir
				}
			}
			return l.track[0][0], l.track[0][1], zone, slot, ""
		}
		if t < end*6 {
			i := t/6 - begin
			a, b := l.track[i], l.track[i+1]
			f := float64(t%6) / 6
			// Look along a short span to avoid flipping at individual grid corners.
			prev, next := l.track[max(0, i-1)], l.track[min(len(l.track)-1, i+2)]
			face = directionYiling(next[0]-prev[0], next[1]-prev[1])
			return a[0] + f*(b[0]-a[0]), a[1] + f*(b[1]-a[1]), 0, l.Slot, face
		}
		zone, slot = l.Dest, l.Slot
		last := l.track[len(l.track)-1]
		x, y = last[0], last[1]
	}
	return x, y, zone, slot, ""
}

func (l yilingLeg) steps() (int, int) {
	return int(math.Round(l.Start * 10)), int(math.Round(l.End * 10))
}

func (s *yilingShot) loadTracks(dir string) error {
	data, err := readAssetFile(filepath.Join(dir, "tracks.json"))
	if err != nil {
		return err
	}
	var tracks map[string][][]yilingPoint
	if err = json.Unmarshal(data, &tracks); err != nil {
		return err
	}
	for i := range s.Troops {
		p := &s.Troops[i]
		paths := tracks[p.Name]
		if len(paths) != len(p.Legs) {
			return fmt.Errorf("missing tracks for %s", p.Name)
		}
		for j, path := range paths {
			l := &p.Legs[j]
			start, end := l.steps()
			if end <= start || len(path) != end-start+1 || j > 0 && path[0] != paths[j-1][len(paths[j-1])-1] {
				return fmt.Errorf("invalid track for %s leg %d", p.Name, j)
			}
			l.Start, l.End = float64(start)/10, float64(end)/10
			l.track = path
		}
	}
	return nil
}

// Low smoke blows over the road beyond the rising columns at the fires.
func yilingSmoke(g *Game, dst *ebiten.Image, x, y, phase float64, seed int) {
	smoke := g.assets.Anims["smoke"].Frames
	for k := range 6 {
		p := math.Mod(phase+float64(k)/6+hash3(seed, 3, 4), 1)
		drift := p * (180 + hash3(seed, 2, 1)*130)
		angle := 2*math.Pi*p + float64(seed+k)
		px := x - drift + math.Sin(angle)*23
		py := y - 22 - .48*drift + math.Cos(angle)*21
		puff := smoke[int(p*float64(len(smoke)))]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-puff.PivotX, -puff.PivotY)
		op.GeoM.Scale(3+p*6, 2+p*4)
		op.GeoM.Translate(math.Round(px), math.Round(py))
		op.ColorScale.Scale(.37, .32, .30, 1)
		op.ColorScale.ScaleAlpha(float32(.52 * math.Sin(math.Pi*p)))
		drawScaled(dst, puff.Image, op)
	}
}

// Short paths join the gap between two reserved legs. Keep both endpoints
// fixed so the retreat can start at its original time and position.
type yilingAdvance struct {
	Start, End, Travel int
	From, To           yilingPoint
}

func (a yilingAdvance) position(t int) (yilingPoint, string) {
	age := min(t-a.Start, a.End-t)
	if age >= a.Travel {
		return a.To, ""
	}
	dx, dy := a.To[0]-a.From[0], a.To[1]-a.From[1]
	k := float64(age) / float64(a.Travel)
	sign := 1.
	if t > a.End-a.Travel {
		sign = -1
	}
	return yilingPoint{a.From[0] + dx*k, a.From[1] + dy*k}, directionYiling(sign*dx, sign*dy)
}

type yilingStrike struct {
	Attacker, Target string
	Tick             int
}
type yilingContacts struct {
	Steps   map[string][]yilingAdvance
	Strikes []yilingStrike
}

func (s *yilingShot) loadContacts(dir string) error {
	data, err := readAssetFile(filepath.Join(dir, "contacts.json"))
	if err != nil {
		return err
	}
	var c yilingContacts
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	byName := map[string]*yilingTroop{}
	for i := range s.Troops {
		p := &s.Troops[i]
		p.advances = c.Steps[p.Name]
		byName[p.Name] = p
	}
	for _, hit := range c.Strikes {
		p, q := byName[hit.Attacker], byName[hit.Target]
		if p == nil || q == nil || p.Red == q.Red {
			return fmt.Errorf("invalid Yiling strike %v", hit)
		}
		at := q.local(hit.Tick % yilingFrames)
		x, y, z, _, _ := s.pose(p, hit.Tick)
		u, v, w, _, _ := s.pose(q, at)
		if z <= 0 || z != w || math.Hypot(x-u, 1.35*(y-v)) > p.reach ||
			p.death > 0 && p.death <= hit.Tick || q.death > 0 && q.death <= at {
			return fmt.Errorf("invalid Yiling contact %v", hit)
		}
		p.moves = append(p.moves, yilingMove{tick: hit.Tick, anim: "attack", duration: 28 + p.seed%9, dir: directionYiling(u-x, v-y)})
		if !slices.ContainsFunc(q.moves, func(m yilingMove) bool { return m.tick == at }) {
			q.moves = append(q.moves, yilingMove{tick: at, anim: "block", duration: 20, dir: directionYiling(x-u, y-v)})
		}
	}
	for i := range s.Troops {
		slices.SortFunc(s.Troops[i].moves, func(a, b yilingMove) int { return a.tick - b.tick })
	}
	return nil
}
