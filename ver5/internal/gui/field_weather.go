package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// weatherLayers holds the active battlefield weather and its lazily-baked textures.
// Supported kinds: "" (clear), "rain", "wind", "fog", "snow".
type weatherLayers struct {
	kind      string
	windDir   string // "E"(우하→좌상), "S"(좌하→우상), "W"(좌상→우하), "N"(우상→좌하)
	fogVision int    // cells visible around each ally in fog (default 3)

	drop   *ebiten.Image // slanted rain streak
	splash *ebiten.Image // isometric ground raindrop ring
	streak *ebiten.Image // tapered sweeping wind ribbon
	leaf   *ebiten.Image // tiny tumbling leaf / straw speck
	mist   *ebiten.Image // soft drifting fog cloud puff
	flake  *ebiten.Image // soft crisp snowflake
	veil   *ebiten.Image // canvas-size fog-of-war shroud scratch
	disc   *ebiten.Image // soft disc for fog vision cutout
	wash   *ebiten.Image // 1x1 white pixel for subtle atmosphere tint
}

func (f *Field) SetWeather(kind string) {
	f.weather.kind = kind
	if f.weather.fogVision <= 0 {
		f.weather.fogVision = 3
	}
}

func (f *Field) SetWindDir(dir string) {
	f.weather.windDir = dir
}

// windScreenVec returns the normalized screen-space blow vector (dirX, dirY) for the 4 isometric wind directions:
//   - "E" (동풍, 우하→좌상): (-0.894, -0.447)
//   - "S" (남풍, 좌하→우상): (+0.894, -0.447)
//   - "W" (서풍, 좌상→우하): (+0.894, +0.447)
//   - "N" (북풍, 우상→좌하): (-0.894, +0.447)
func windScreenVec(dir string) (float64, float64) {
	const ux, uy = 0.89442719, 0.44721360 // 2:1 isometric axis unit vector
	switch dir {
	case "S", "NE":
		return ux, -uy
	case "W", "SE":
		return ux, uy
	case "N", "SW":
		return -ux, uy
	default: // "E", "NW", ""
		return -ux, -uy
	}
}

func (w *weatherLayers) dispose() {
	for _, im := range []*ebiten.Image{w.drop, w.splash, w.streak, w.leaf, w.mist, w.flake, w.veil, w.disc, w.wash} {
		if im != nil {
			im.Deallocate()
		}
	}
	w.drop, w.splash, w.streak, w.leaf, w.mist, w.flake, w.veil, w.disc, w.wash = nil, nil, nil, nil, nil, nil, nil, nil, nil
}

// drawWeather renders the active weather overlay on f.Canvas after drawNight and before status badges.
func (f *Field) drawWeather(clockMS float64, units []*unitVis) {
	w := &f.weather
	if w.kind == "" {
		return
	}
	c := f.Canvas
	b := c.Bounds()
	bw, bh := float64(b.Dx()), float64(b.Dy())
	if bw <= 0 || bh <= 0 {
		return
	}
	z := f.renderZoom
	if z <= 0 {
		z = 1
	}
	t := clockMS / 1000.0

	switch w.kind {
	case "rain":
		f.drawRain(c, bw, bh, z, t)
	case "wind":
		f.drawWind(c, bw, bh, z, t)
	case "fog":
		f.drawFog(c, b, bw, bh, z, t, units)
	case "snow":
		f.drawSnow(c, bw, bh, z, t)
	}
}

func (f *Field) tintCanvas(c *ebiten.Image, bw, bh float64, col color.NRGBA) {
	if f.weather.wash == nil {
		im := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		im.SetNRGBA(0, 0, color.NRGBA{255, 255, 255, 255})
		f.weather.wash = ebiten.NewImageFromImage(im)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(bw, bh)
	op.ColorScale.ScaleWithColor(col)
	c.DrawImage(f.weather.wash, op)
}

// --- 1. RAIN (비) ---

func (f *Field) drawRain(c *ebiten.Image, bw, bh, z, t float64) {
	w := &f.weather
	if w.drop == nil {
		w.drop = makeRainDrop()
		w.splash = makeRainSplash()
	}
	// Cool overcast atmospheric wash
	f.tintCanvas(c, bw, bh, color.NRGBA{R: 16, G: 28, B: 50, A: 48})

	// 1. Ground splash rings (subtle expanding isometric ripples across the battlefield)
	const nSplash = 36
	for i := 0; i < nSplash; i++ {
		period := 0.55 + hash3(i, 3, 11)*0.45
		phase := math.Mod(t/period+hash3(i, 7, 13), 1.0)
		// Pick a deterministic screen spot per cycle
		cycle := int(math.Floor(t/period + hash3(i, 7, 13)))
		sx := hash3(i, cycle, 21) * bw
		sy := (0.14 + hash3(i, cycle, 29)*0.80) * bh
		scale := (0.45 + phase*0.95) * math.Max(0.75, z*0.55)
		alpha := float32(math.Sin(phase*math.Pi) * 0.52)
		if alpha <= 0.02 {
			continue
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-8, -4)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.ScaleAlpha(alpha)
		c.DrawImage(w.splash, op)
	}

	// 2. Two parallax layers of slanted falling raindrops (upper-right -> lower-left)
	type layer struct {
		count int
		vx    float64
		vy    float64
		scale float64
		alpha float32
	}
	layers := []layer{
		{count: 110, vx: -190, vy: 620, scale: 0.72, alpha: 0.36}, // far fine rain
		{count: 85, vx: -275, vy: 890, scale: 1.08, alpha: 0.62},  // near crisp rain
	}
	pad := 60.0
	for li, ly := range layers {
		for i := 0; i < ly.count; i++ {
			sp := 0.85 + hash3(i, li, 5)*0.30
			x0 := hash3(i, li, 1) * (bw + pad*2)
			y0 := hash3(i, li, 2) * (bh + pad*2)
			x := math.Mod(x0+t*ly.vx*sp, bw+pad*2)
			if x < 0 {
				x += bw + pad*2
			}
			y := math.Mod(y0+t*ly.vy*sp, bh+pad*2)
			x -= pad
			y -= pad
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(ly.scale, ly.scale*(0.85+hash3(i, li, 9)*0.35))
			op.GeoM.Translate(x, y)
			op.ColorScale.ScaleAlpha(ly.alpha)
			c.DrawImage(w.drop, op)
		}
	}
}

func makeRainDrop() *ebiten.Image {
	const w, h = 14, 38
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Diagonal streak from (11, 1) to (2, 36)
	for y := 0; y < h; y++ {
		frac := float64(y) / float64(h-1) // 0 at tail, 1 at tip
		cx := 11.5 - frac*9.5
		for x := 0; x < w; x++ {
			d := math.Abs(float64(x) + 0.5 - cx)
			if d < 1.35 {
				profile := math.Max(0, 1.0-d/1.35)
				taper := math.Pow(frac, 1.2) * (1.0 - 0.35*math.Max(0, (frac-0.88)/0.12))
				a := uint8(math.Min(255, profile*taper*235))
				if a > 0 {
					img.SetNRGBA(x, y, color.NRGBA{R: 196, G: 222, B: 248, A: a})
				}
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

func makeRainSplash() *ebiten.Image {
	const w, h = 16, 8
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - 8.0) / 6.5
			dy := (float64(y) + 0.5 - 4.0) / 3.0
			r := math.Hypot(dx, dy)
			d := math.Abs(r - 0.85)
			if d < 0.28 {
				a := uint8((1.0 - d/0.28) * 190)
				img.SetNRGBA(x, y, color.NRGBA{R: 196, G: 226, B: 245, A: a})
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// --- 2. WIND (강풍) ---

func (f *Field) drawWind(c *ebiten.Image, bw, bh, z, t float64) {
	w := &f.weather
	if w.streak == nil {
		w.streak = makeWindStreak()
		w.leaf = makeWindLeaf()
	}
	// Very faint warm-dry gust tint
	f.tintCanvas(c, bw, bh, color.NRGBA{R: 235, G: 220, B: 185, A: 14})

	// Wind blows along one of the 4 isometric axes (default "E": lower-right -> upper-left)
	dirX, dirY := windScreenVec(w.windDir)
	angle := math.Atan2(dirY, dirX)
	// Perpendicular vector for subtle wave oscillation across the wind path
	perpX, perpY := -dirY, dirX

	// 1. Sweeping translucent wind ribbons
	const nStreaks = 28
	span := bw + 280
	startX := bw + 140.0
	if dirX > 0 {
		startX = -140.0
	}
	for i := 0; i < nStreaks; i++ {
		speed := 460 + hash3(i, 1, 3)*280
		period := span / speed
		phase := math.Mod(t/period+hash3(i, 2, 7), 1.0)
		cycle := int(math.Floor(t/period + hash3(i, 2, 7)))
		yBase := hash3(i, cycle, 11)*(bh+320) - 160
		dist := phase * span
		wave := math.Sin(phase*math.Pi*3+float64(i)) * 12
		x := startX + dirX*dist + perpX*wave
		y := yBase + dirY*dist + perpY*wave
		fade := float32(math.Sin(phase*math.Pi) * (0.40 + hash3(i, 4, 9)*0.26))
		sx := 1.4 + hash3(i, 5, 13)*1.5
		sy := 0.7 + hash3(i, 6, 17)*0.6
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-32, -5)
		op.GeoM.Scale(sx, sy)
		op.GeoM.Rotate(angle)
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleAlpha(fade)
		c.DrawImage(w.streak, op)
	}

	// 2. Tumbling leaves & dry grass/dust motes carried by gusts
	const nLeaves = 42
	leafCols := []color.NRGBA{
		{R: 138, G: 162, B: 82, A: 225},  // olive leaf
		{R: 196, G: 152, B: 74, A: 220},  // autumn dry leaf
		{R: 214, G: 196, B: 144, A: 180}, // dry straw / dust
	}
	for i := 0; i < nLeaves; i++ {
		speed := 280 + hash3(i, 11, 2)*240
		x0 := hash3(i, 12, 3) * (bw + 160)
		y0 := hash3(i, 13, 4) * (bh + 160)
		x := math.Mod(x0+t*dirX*speed, bw+160)
		if x < 0 {
			x += bw + 160
		}
		y := math.Mod(y0+t*dirY*speed, bh+160)
		if y < 0 {
			y += bh + 160
		}
		x -= 80
		y -= 80
		y += math.Sin(t*4.5+float64(i)*1.7) * 12
		rot := t*(5.0+hash3(i, 14, 5)*6.0) + float64(i)
		sc := 0.8 + hash3(i, 15, 6)*0.9
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-3, -2)
		op.GeoM.Scale(sc, sc)
		op.GeoM.Rotate(rot)
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(leafCols[i%len(leafCols)])
		c.DrawImage(w.leaf, op)
	}
}

func makeWindStreak() *ebiten.Image {
	const w, h = 64, 10
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		u := float64(x) / float64(w-1)
		// Gentle S-curve centerline
		cy := 5.0 + math.Sin(u*math.Pi*2)*1.4
		// Tapered alpha along length
		lenA := math.Sin(u * math.Pi)
		for y := 0; y < h; y++ {
			d := math.Abs(float64(y) + 0.5 - cy)
			if d < 2.2 {
				a := uint8(math.Min(255, (1.0-d/2.2)*lenA*210))
				if a > 0 {
					img.SetNRGBA(x, y, color.NRGBA{R: 244, G: 246, B: 238, A: a})
				}
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

func makeWindLeaf() *ebiten.Image {
	const w, h = 6, 4
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Crisp pixel leaf diamond
	pts := [][2]int{{1, 1}, {2, 1}, {3, 1}, {4, 1}, {2, 0}, {3, 0}, {2, 2}, {3, 2}, {0, 2}, {5, 1}}
	for _, p := range pts {
		img.SetNRGBA(p[0], p[1], color.NRGBA{255, 255, 255, 255})
	}
	return ebiten.NewImageFromImage(img)
}

// --- 3. FOG (안개: 5타일 아군 시야 개방 + 흐르는 운무) ---

func (f *Field) drawFog(c *ebiten.Image, b image.Rectangle, bw, bh, z, t float64, units []*unitVis) {
	w := &f.weather
	if w.mist == nil {
		w.mist = makeMistPuff()
	}
	if w.disc == nil {
		w.disc = makeFogDisc()
	}
	if w.veil == nil || w.veil.Bounds() != b {
		if w.veil != nil {
			w.veil.Deallocate()
		}
		w.veil = newLayer(b.Dx(), b.Dy())
	}

	// 1. Light uniform haze even inside vision (3 cells) so the whole map feels misty
	f.tintCanvas(c, bw, bh, color.NRGBA{R: 196, G: 208, B: 204, A: 30})

	// 2. Dense milky fog-of-war shroud outside ally vision (3 cells), cleanly cut out inside
	w.veil.Fill(color.NRGBA{R: 184, G: 196, B: 192, A: 215})
	visCells := float64(w.fogVision)
	if visCells <= 0 {
		visCells = 3
	}
	radWorld := (visCells + 0.6) * 64.0
	dw := float64(w.disc.Bounds().Dx())
	for _, u := range units {
		if !u.ally || u.gone || !u.visible() {
			continue
		}
		ux, uy := f.Center(u.u, u.v)
		rx, ry := f.renderPoint(ux, uy-u.lift)
		r := radWorld * z
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendDestinationOut}
		op.GeoM.Translate(-dw/2, -dw/2)
		op.GeoM.Scale(2*r/dw, 2*r/dw*0.56)
		op.GeoM.Translate(rx, ry)
		w.veil.DrawImage(w.disc, op)
	}
	c.DrawImage(w.veil, nil)

	// 3. Slow drifting mist clouds (light across visible area, thicker feel over shroud)
	const nMist = 28
	pad := 180.0
	for i := 0; i < nMist; i++ {
		spd := 14.0 + hash3(i, 1, 19)*18.0
		if i%2 == 1 {
			spd = -spd * 0.7
		}
		x0 := hash3(i, 2, 23) * (bw + pad*2)
		y0 := hash3(i, 3, 29) * (bh + pad)
		x := math.Mod(x0+t*spd, bw+pad*2)
		if x < 0 {
			x += bw + pad*2
		}
		x -= pad
		y := y0 - pad*0.4 + math.Sin(t*0.45+float64(i))*10
		sc := (1.5 + hash3(i, 4, 31)*1.8) * math.Max(0.85, z*0.55)
		alpha := float32(0.12 + hash3(i, 5, 37)*0.12)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-64, -32)
		op.GeoM.Scale(sc, sc*0.82)
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleAlpha(alpha)
		c.DrawImage(w.mist, op)
	}
}

// makeFogDisc is fully opaque inside 0..0.72 radius (clearing the dense shroud inside 3 tiles)
// and smoothly falls off to 0 across 0.72..1.0 so the boundary into thick fog is crisp yet organic.
func makeFogDisc() *ebiten.Image {
	const s = 128
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	for y := range s {
		for x := range s {
			d := math.Hypot(float64(x)+.5-s/2, float64(y)+.5-s/2) / (s / 2)
			var a float64
			if d <= 0.68 {
				a = 1.0
			} else if d < 1.0 {
				t := (1.0 - d) / (1.0 - 0.68)
				a = t * t * (3 - 2*t)
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(255 * a)})
		}
	}
	return ebiten.NewImageFromImage(img)
}

func makeMistPuff() *ebiten.Image {
	const w, h = 128, 64
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	lobes := [][4]float64{
		{64, 34, 44, 20},
		{42, 36, 32, 16},
		{88, 36, 30, 15},
		{58, 24, 28, 14},
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var v float64
			for _, lb := range lobes {
				d := math.Hypot((float64(x)+0.5-lb[0])/lb[2], (float64(y)+0.5-lb[1])/lb[3])
				if d < 1 {
					k := 1 - d
					k = k * k * (3 - 2*k)
					if k > v {
						v = k
					}
				}
			}
			if v > 0 {
				img.SetNRGBA(x, y, color.NRGBA{R: 214, G: 224, B: 220, A: uint8(v * 200)})
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// --- 4. SNOW (눈) ---

func (f *Field) drawSnow(c *ebiten.Image, bw, bh, z, t float64) {
	w := &f.weather
	if w.flake == nil {
		w.flake = makeSnowFlake()
	}
	// Subtle crisp winter blue-white atmosphere wash
	f.tintCanvas(c, bw, bh, color.NRGBA{R: 185, G: 208, B: 238, A: 24})

	type layer struct {
		count int
		vx    float64
		vy    float64
		sway  float64
		scale float64
		alpha float32
	}
	layers := []layer{
		{count: 95, vx: -18, vy: 42, sway: 14, scale: 0.55, alpha: 0.50}, // far tiny snow
		{count: 70, vx: -28, vy: 68, sway: 20, scale: 0.90, alpha: 0.78}, // mid flakes
		{count: 35, vx: -40, vy: 96, sway: 26, scale: 1.30, alpha: 0.92}, // near foreground flakes
	}
	pad := 40.0
	for li, ly := range layers {
		for i := 0; i < ly.count; i++ {
			sp := 0.80 + hash3(i, li, 7)*0.40
			x0 := hash3(i, li, 1) * (bw + pad*2)
			y0 := hash3(i, li, 2) * (bh + pad*2)
			x := math.Mod(x0+t*ly.vx*sp, bw+pad*2)
			if x < 0 {
				x += bw + pad*2
			}
			y := math.Mod(y0+t*ly.vy*sp, bh+pad*2)
			x += math.Sin(t*(1.2+hash3(i, li, 5)*1.4)+float64(i)*2.1) * ly.sway
			x -= pad
			y -= pad
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(-3, -3)
			op.GeoM.Scale(ly.scale, ly.scale)
			op.GeoM.Translate(x, y)
			op.ColorScale.ScaleAlpha(ly.alpha)
			c.DrawImage(w.flake, op)
		}
	}
}

func makeSnowFlake() *ebiten.Image {
	const s = 6
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	for y := 0; y < s; y++ {
		for x := 0; x < s; x++ {
			d := math.Hypot(float64(x)+0.5-3.0, float64(y)+0.5-3.0) / 2.8
			if d < 1 {
				a := uint8(math.Pow(1-d, 0.85) * 255)
				img.SetNRGBA(x, y, color.NRGBA{R: 244, G: 249, B: 255, A: a})
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}
