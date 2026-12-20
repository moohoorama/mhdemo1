package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
)

const redCliffFrames = 12 * 60

type redCliffShot struct {
	hull       Sprite
	fixedItems int
	Scene      scenes.Scene
	Fires      []struct {
		U, V  int
		State string
	}
	Ships []struct {
		At     [2]float64
		Fires  []float64
		Fallen *struct {
			Offset                float64
			Sprite, Face, Faction string
			body                  Sprite
		}
	}
}

func (g *Game) openRedCliff() (*redCliffShot, error) {
	dir := filepath.Join(g.assets.dir, "title", "redcliff")
	raw, err := readAssetFile(filepath.Join(dir, "map.json"))
	if err != nil {
		return nil, err
	}
	m, ok, err := scenemap.Parse(raw)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("expected a format 2 scene map")
	}
	raw, err = readAssetFile(filepath.Join(dir, "shot.json"))
	if err != nil {
		return nil, err
	}
	var shot redCliffShot
	if err = json.Unmarshal(raw, &shot); err != nil {
		return nil, err
	}
	if m.ID != shot.Scene.Map {
		return nil, fmt.Errorf("unknown map %s", shot.Scene.Map)
	}
	im, err := loadRGBA(filepath.Join(dir, "galley.png"))
	if err != nil {
		return nil, err
	}
	for _, ship := range shot.Ships {
		if fallen := ship.Fallen; fallen != nil {
			art := g.art(fallen.Sprite, fallen.Faction, content.Look{})
			if art == nil {
				return nil, fmt.Errorf("missing deck sprite %s", fallen.Sprite)
			}
			fallen.body = Sprite{art.Frame(fallen.Face, "idle", 0), art.Pivot[0], art.Pivot[1]}
		}
	}
	g.assets.Maps[m.ID] = sceneMapArt(m)
	g.openScene(&shot.Scene)
	g.scene.fade = 0
	for name, actor := range shot.Scene.Cast {
		if v := g.scene.actors[name]; v == nil || v.art.ID != actor.Sprite {
			return nil, fmt.Errorf("missing %s for %s", actor.Sprite, name)
		}
	}
	f := g.field
	f.night.torchless = true
	f.night.color = color.NRGBA{23, 28, 57, 115}
	for i := range f.sceneFlat {
		tile := &f.sceneFlat[i]
		if tile.water {
			tile.color = [4]float32{.42, .77, .98, 1}
		}
	}
	looks := map[image.Point]string{}
	for _, fire := range shot.Fires {
		looks[image.Pt(fire.U, fire.V)] = g.S.Data.States[fire.State].Look
	}
	f.SetLooks(looks)
	shot.placeReeds(f)
	shot.hull = Sprite{ebiten.NewImageFromImage(im), 111, 104}
	return &shot, nil
}

func (s *redCliffShot) placeReeds(f *Field) {
	// Reeds cluster on the dry side of the irregular waterline, away from the piers.
	for u := 7; u < 90; u++ {
		if hash3(u, 3, 1) < .4 {
			continue
		}
		for v := 40; v <= 47; v++ {
			if f.Map.SceneMap.Glyph(u, v) != '~' {
				continue
			}
			if f.Map.SceneMap.Glyph(u, v-1) == '.' {
				x, y := f.Center(float64(u)/2-.25, float64(v)/2-.55)
				f.nativeItems = append(f.nativeItems, drawItem{y: y, rect: image.Rect(int(x)-17, int(y)-18, int(x)+17, int(y)+4), draw: func() {
					for k := -1; k <= 1; k++ {
						f.blitK(f.Canvas, f.A.Scenery.sprites[fmt.Sprintf("reed_%d", (u+k)%5)], x+float64(k*8), y+float64(k*4), 2)
					}
				}})
			}
			break
		}
	}
	s.fixedItems = len(f.nativeItems)
}

// The hull, light and fire all follow the same floating deck.
func (s *redCliffShot) draw(g *Game, dst *ebiten.Image, frame int) {
	f := g.field
	g.zoom = max(float64(worldW)/Width, float64(worldH)/Height)
	g.camX, g.camY = f.Center(24, 24)
	if portrait {
		// Keep the landing and burning decks above the portrait menu.
		g.zoom *= 1.28
		g.camX -= 292
		g.camY += 85
	}
	tick := float64(frame % redCliffFrames)
	phase := tick / redCliffFrames
	clock := g.clockMS
	g.clockMS = tick * 1000 / 60
	defer func() { g.clockMS = clock }()

	f.nativeItems = f.nativeItems[:s.fixedItems]
	g.scene.effects = g.scene.effects[:0]
	f.night.fires = f.night.fires[:0]
	for i, ship := range s.Ships {
		a := 2 * math.Pi * (phase + hash3(i, 2, 11))
		dx, dy := math.Round(2*math.Sin(a)), math.Round(1.6*math.Sin(2*a)+.7*math.Sin(3*a))
		x, y := f.Center(ship.At[0], ship.At[1])
		x += dx
		y += dy
		f.nativeItems = append(f.nativeItems, drawItem{y: y + 20, rect: image.Rect(int(x)-84, int(y)-52, int(x)+84, int(y)+64), draw: func() {
			f.blit(f.Canvas, s.hull, x, y, nil)
			if fallen := ship.Fallen; fallen != nil {
				f.blit(f.Canvas, fallen.body, x+fallen.Offset, y+3-fallen.Offset/2, nil)
			}
		}})
		for j, offset := range ship.Fires {
			u, v := ship.At[0]+dx/64+(dy+5)/32, ship.At[1]-dx/64+(dy+5-offset)/32
			// The three scorch layers complete four turns in the shot.
			fx, fy := f.Center(u, v)
			for _, item := range f.scorchFireItems(image.Pt(i, j), "flame", fx, fy, phase*12500, false, 0) {
				item.y = y + 30
				f.nativeItems = append(f.nativeItems, item)
			}
			// Eighteen cycles of the 6 × 110 ms tongue animation.
			t := phase*11.88 + hash3(i, j, 8)*6
			g.scene.effects = append(g.scene.effects, sceneEffect{kind: "bigfire", u: u, v: v, t: t})
			f.night.fires = append(f.night.fires, nightFire{u, v, false})
		}
	}
	g.drawScene(dst, nil)
	inWorld(func() {
		// Smoke and reflections use the deck's native pixel scale.
		drawPx *= g.zoom
		screen := func(x, y float64) (float64, float64) {
			x, y = g.toScreen(x, y)
			return x / g.zoom, y / g.zoom
		}
		for i, e := range g.scene.effects {
			x, y := f.Center(e.u, e.v)
			x, y = screen(x, y)
			for k := range 32 {
				a := 2 * math.Pi * (phase*float64(3+k%4) + hash3(i, k, 8))
				width := math.Round((1+math.Cos(a))*float64(14-k/3) + 2)
				px := x + 9*math.Sin(a) + 39*(hash3(i, k, 3)-.5) - width/2
				py := y + 40 + float64(k)*1.65 + 1.6*math.Sin(a)
				rect(dst, float32(math.Round(px)), float32(math.Round(py)), float32(width), float32(1+k%2), color.NRGBA{255, uint8(90 + 90*hash3(i, k, 29)), 33, uint8(194 - 5*k)})
			}
			redCliffSmoke(g, dst, x, y, phase, i)
		}
		for i, fire := range s.Fires {
			if fire.State == "F" {
				x, y := f.Center(float64(fire.U), float64(fire.V))
				x, y = screen(x, y)
				redCliffSmoke(g, dst, x, y, phase, i+100)
			}
		}
	})
}

func redCliffSmoke(g *Game, dst *ebiten.Image, x, y, t float64, seed int) {
	smoke := g.assets.Anims["smoke"].Frames
	for k := range 11 {
		p := math.Mod(3*t+float64(k)/11+hash3(seed, 1, 3), 1)
		a := float64(k)*2.4 + 6*math.Pi*t + float64(seed)
		px, py := x-p*(38+34*hash3(seed, 3, 7))+math.Sin(a)*(6+12*p), y-17-p*(70+30*hash3(seed, 2, 7))
		puff := smoke[int(p*float64(len(smoke)))]
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-puff.PivotX, -puff.PivotY)
		scale := 1 + 2*p
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(math.Round(px), math.Round(py))
		op.ColorScale.Scale(.20, .18, .21, 1)
		op.ColorScale.ScaleAlpha(float32(.73 * math.Sin(math.Pi*p)))
		drawScaled(dst, puff.Image, op)
		q := math.Mod(6*t+hash3(seed, k, 32), 1)
		rect(dst, float32(math.Round(x-36*q+16*math.Sin(a))), float32(math.Round(y-13-q*68)), 1, 2, color.NRGBA{255, 162, 42, uint8(255 * (1 - q))})
	}
}
