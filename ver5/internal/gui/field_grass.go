package gui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
)

type grassTintKey struct {
	tint content.GrassTint
	snow bool
}

// isTerrainProp reports whether a prop is natural battlefield terrain (hills, mountains, forests, grass banks)
// whose green foliage and earth should follow the map's grass/snow palette.
func isTerrainProp(name string) bool {
	for _, prefix := range []string{"bt_knoll_", "bt_trail_", "mtn_", "mtd_", "forest_", "wall_grass_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// A map's grass can lean toward its climate (content.GrassTint): the field draws from copies of the ground tiles,
// ground decoration, pines, and terrain props in which green pixels turn (and in snow, warm earth/rock gets a
// wintry frost). Water, stone walls, structures and outlines stay crisp.

// grassShaderSrc turns the hue of green pixels by Hue (a turn is 1) and scales their saturation and value; the turn
// fades out toward the edges of the green band, so grass running into soil or water shows no seam. When Snow > 0,
// green foliage cools slightly toward snow-white and bright warm rock/earth (hills, mountains, wasteland) picks up
// a frosted winter tint while dark outlines and shadows stay intact.
const grassShaderSrc = `//kage:unit pixels
package main

var Hue float
var Sat float
var Val float
var Snow float

func rgb2hsv(c vec3) vec3 {
	k := vec4(0.0, -1.0/3.0, 2.0/3.0, -1.0)
	p := mix(vec4(c.bg, k.wz), vec4(c.gb, k.xy), step(c.b, c.g))
	q := mix(vec4(p.xyw, c.r), vec4(c.r, p.yzx), step(p.x, c.r))
	d := q.x - min(q.w, q.y)
	e := 1.0e-10
	return vec3(abs(q.z+(q.w-q.y)/(6.0*d+e)), d/(q.x+e), q.x)
}

func hsv2rgb(c vec3) vec3 {
	k := vec4(1.0, 2.0/3.0, 1.0/3.0, 3.0)
	p := abs(fract(c.xxx+k.xyz)*6.0 - k.www)
	return c.z * mix(k.xxx, clamp(p-k.xxx, 0.0, 1.0), c.y)
}

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	if c.a == 0.0 {
		return c
	}
	rgb := c.rgb / c.a
	hsv := rgb2hsv(rgb)
	// green: hue 50° to 170°, with a soft 20° edge; grey and near-black pixels are left alone
	w := smoothstep(50.0/360.0, 70.0/360.0, hsv.x) * (1.0 - smoothstep(150.0/360.0, 170.0/360.0, hsv.x))
	w *= smoothstep(0.08, 0.2, hsv.y)
	turned := vec3(fract(hsv.x+Hue), clamp(hsv.y*Sat, 0.0, 1.0), clamp(hsv.z*Val, 0.0, 1.0))
	greenOut := hsv2rgb(turned)
	if Snow > 0.5 {
		// Cool snowy highlight on grass, knolls, pine needles, and mountain foothills
		greenOut = clamp(mix(greenOut, greenOut*vec3(0.95, 0.98, 1.05), 0.55), 0.0, 1.0)
	}
	out := mix(rgb, greenOut, w)
	if Snow > 0.5 {
		// Warm earth/rock (wasteland, mountain ridges, knoll rocks): hue 12° to 58°, keep outlines/shadows crisp
		ew := smoothstep(12.0/360.0, 22.0/360.0, hsv.x) * (1.0 - smoothstep(48.0/360.0, 58.0/360.0, hsv.x))
		ew *= smoothstep(0.10, 0.22, hsv.y) * smoothstep(0.24, 0.42, hsv.z)
		ew *= (1.0 - w)
		if ew > 0.001 {
			coolRock := hsv2rgb(vec3(hsv.x, hsv.y*0.42, clamp(hsv.z*1.08, 0.0, 1.0)))
			frostAmt := 0.45 * smoothstep(0.45, 0.78, hsv.z)
			frosted := mix(coolRock, vec3(0.90, 0.94, 0.98), frostAmt)
			out = mix(out, frosted, ew)
		}
	}
	return vec4(out*c.a, c.a)
}
`

var grassShader *ebiten.Shader

// grassAssets is a with the map's grass: the same assets when the map keeps the tileset's, else a copy whose
// ground tiles, ground decoration, pines, and terrain props are turned, made once per tint. Whole sheets are
// turned and the pictures cut again from them, so the turned pictures of one sheet still draw in one call (batch).
func (a *Assets) grassAssets(t *content.GrassTint, snow bool) *Assets {
	if (t == nil || *t == (content.GrassTint{})) && !snow {
		return a
	}
	var tint content.GrassTint
	if t != nil {
		tint = *t
	}
	key := grassTintKey{tint: tint, snow: snow}
	if c, ok := a.grassTints[key]; ok {
		return c
	}
	if grassShader == nil {
		s, err := ebiten.NewShader([]byte(grassShaderSrc))
		if err != nil {
			panic(err)
		}
		grassShader = s
	}
	sat, val := tint.Sat, tint.Val
	if sat == 0 {
		sat = 1
	}
	if val == 0 {
		val = 1
	}
	snowFlag := float32(0)
	if snow {
		snowFlag = 1
	}
	uniforms := map[string]any{
		"Hue":  float32(tint.Hue / 360),
		"Sat":  float32(sat),
		"Val":  float32(val),
		"Snow": snowFlag,
	}
	turn := func(img *ebiten.Image) *ebiten.Image {
		if img == nil {
			return nil
		}
		b := img.Bounds()
		out := ebiten.NewImage(b.Dx(), b.Dy())
		op := &ebiten.DrawRectShaderOptions{Uniforms: uniforms, Images: [4]*ebiten.Image{img}}
		out.DrawRectShader(b.Dx(), b.Dy(), grassShader, op)
		return out
	}
	turned := map[*ebiten.Image]*ebiten.Image{}
	recut := func(img *ebiten.Image) *ebiten.Image {
		if img == nil {
			return nil
		}
		sheet := sheetFor(img)
		t, ok := turned[sheet]
		if !ok {
			t = turn(sheet)
			turned[sheet] = t
		}
		if sheet == img {
			return t
		}
		return cut(t, img.Bounds())
	}
	c := *a
	c.groundPattern, c.grassTints, c.snowCopy = nil, nil, nil
	c.Tiles = make(map[int]Sprite, len(a.Tiles))
	for id, s := range a.Tiles {
		s.Image = recut(s.Image)
		c.Tiles[id] = s
	}
	c.Props = make(map[string]Prop, len(a.Props))
	for name, p := range a.Props {
		if isTerrainProp(name) {
			p.Sprite.Image = recut(p.Sprite.Image)
		}
		c.Props[name] = p
	}
	if a.Scenery != nil {
		sc := *a.Scenery
		sc.sprites = make(map[string]Sprite, len(a.Scenery.sprites))
		for name, s := range a.Scenery.sprites {
			s.Image = recut(s.Image)
			sc.sprites[name] = s
		}
		sc.anim = make(map[string]FrameStrip, len(a.Scenery.anim))
		for name, strip := range a.Scenery.anim {
			frames := make([]Sprite, len(strip.Frames))
			for i, fr := range strip.Frames {
				fr.Image = recut(fr.Image)
				frames[i] = fr
			}
			strip.Frames = frames
			sc.anim[name] = strip
		}
		sc.pines = make([]pineArt, len(a.Scenery.pines))
		for i, p := range a.Scenery.pines {
			frames := make([]Sprite, len(p.sway.Frames))
			for j, fr := range p.sway.Frames {
				fr.Image = recut(fr.Image)
				frames[j] = fr
			}
			p.sway.Frames = frames
			sc.pines[i] = p
		}
		c.Scenery = &sc
	}
	if a.grassTints == nil {
		a.grassTints = map[grassTintKey]*Assets{}
	}
	a.grassTints[key] = &c
	return &c
}
