package gui

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
)

// weatherLayers holds the active battlefield weather state.
// Supported kinds: "" (clear), "rain", "wind", "fog", "snow".
// Style presets: 1 (subtle), 2 (balanced, default), 3 (dramatic).
type weatherLayers struct {
	kind         string
	windDir      string // "E"(우하→좌상), "S"(좌하→우상), "W"(좌상→우하), "N"(우상→좌하)
	fogVision       int    // cells visible around each ally in fog (default 3)
	fogMaskOn       bool
	fogCells        []content.Point
	fogPrevCells    []content.Point
	fogTransStart   float64
	fogTransDur     float64
	fogShroud       *ebiten.Image
	fogLight        *ebiten.Image
	style        int    // 1..3 visual preset (0 defaults to 2)
	clockSec     float64
	hasClock     bool
	intensity    float64 // 0..1 active visual strength when intensitySet is true
	intensitySet bool
	rampStart    float64
	rampTarget   float64
	rampStartSec float64
	rampDur      float64

	wash *ebiten.Image // 1x1 white pixel for subtle atmosphere tint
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

// SetFogVisionCells sets the visible tile coordinates for fog-of-war masking and smoothly
// transitions between the previous and new visibility sets over 0.45 seconds.
// Passing nil disables the fog mask (showing the full map under ambient fog).
func (f *Field) SetFogVisionCells(cells []content.Point, nowSec float64) {
	w := &f.weather
	if cells == nil {
		w.fogMaskOn = false
		w.fogCells = nil
		w.fogPrevCells = nil
		w.fogTransDur = 0
		return
	}
	if w.fogMaskOn && equalPointSlices(w.fogCells, cells) {
		return
	}
	if w.fogMaskOn && len(w.fogCells) > 0 {
		w.fogPrevCells = w.fogCells
		w.fogTransStart = nowSec
		w.fogTransDur = 0.45
	} else {
		w.fogPrevCells = nil
		w.fogTransDur = 0
	}
	w.fogMaskOn = true
	w.fogCells = cells
}

func equalPointSlices(a, b []content.Point) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SetWeatherClock sets the unscaled real-time clock (in seconds) for weather overlays
// so rain, wind, fog, and snow always animate at 1x speed regardless of game speed (1x/2x/4x/8x).
func (f *Field) SetWeatherClock(sec float64) {
	f.weather.clockSec = sec
	f.weather.hasClock = true
}

func (f *Field) weatherTime(clockMS float64) float64 {
	if f.weather.hasClock {
		return f.weather.clockSec
	}
	return clockMS / 1000.0
}

func parseWeatherSpec(spec string) (kind string, style int, clear bool) {
	if spec == "" || spec == "none" || spec == "clear" {
		return "", 0, true
	}
	k, s, has := strings.Cut(spec, ":")
	if has {
		if v, err := strconv.Atoi(s); err == nil && v >= 1 && v <= 3 {
			style = v
		}
	}
	return k, style, false
}

// SetWeatherFade changes weather to spec ("rain", "rain:1", "rain:2", ..., or "none"/"clear"),
// smoothly ramping intensity over fadeSec seconds starting at nowSec.
func (f *Field) SetWeatherFade(spec string, fadeSec, nowSec float64) {
	w := &f.weather
	kind, style, clear := parseWeatherSpec(spec)
	cur := f.weatherIntensity(nowSec)
	if w.kind == "" {
		cur = 0
	}
	if clear {
		if fadeSec <= 0 || w.kind == "" || cur <= 0.001 {
			w.kind = ""
			w.style = 0
			w.intensity = 0
			w.intensitySet = true
			w.rampDur = 0
			return
		}
		w.intensitySet = true
		w.rampStart = cur
		w.rampTarget = 0
		w.rampStartSec = nowSec
		w.rampDur = fadeSec
		return
	}
	if fadeSec <= 0 {
		f.SetWeather(kind)
		f.SetWeatherStyle(style)
		w.intensity = 1
		w.intensitySet = true
		w.rampDur = 0
		return
	}
	start := 0.0
	if w.kind == kind && cur > 0.001 {
		start = cur
		if style > 0 && style > w.effectiveStyle() {
			start = math.Min(cur, 0.45)
		}
	}
	f.SetWeather(kind)
	f.SetWeatherStyle(style)
	w.intensity = start
	w.intensitySet = true
	w.rampStart = start
	w.rampTarget = 1
	w.rampStartSec = nowSec
	w.rampDur = fadeSec
}

// SnapWeatherFade immediately finishes any in-progress weather ramp (used when settling past beats).
func (f *Field) SnapWeatherFade() {
	w := &f.weather
	if w.rampDur > 0 {
		w.intensity = w.rampTarget
		w.rampDur = 0
		w.intensitySet = true
		if w.intensity <= 0.001 {
			w.kind = ""
		}
	}
}

func (f *Field) weatherIntensity(nowSec float64) float64 {
	w := &f.weather
	if !w.intensitySet {
		return 1
	}
	if w.rampDur <= 0 {
		return math.Max(0, math.Min(1, w.intensity))
	}
	u := (nowSec - w.rampStartSec) / w.rampDur
	if u <= 0 {
		return math.Max(0, math.Min(1, w.rampStart))
	}
	if u >= 1 {
		return math.Max(0, math.Min(1, w.rampTarget))
	}
	// Smoothstep easing so rain starts gently with a few drops and builds naturally
	s := u * u * (3 - 2*u)
	return math.Max(0, math.Min(1, w.rampStart+(w.rampTarget-w.rampStart)*s))
}

func scaleTint(col color.NRGBA, intensity float64) color.NRGBA {
	col.A = uint8(math.Round(float64(col.A) * intensity))
	return col
}

func scaleCount(n int, intensity float64) int {
	c := int(math.Round(float64(n) * intensity))
	if c < 0 {
		return 0
	}
	if c > n {
		return n
	}
	return c
}

func particleAlphaMul(intensity float64) float32 {
	return float32(math.Min(1.0, 0.35+0.65*intensity))
}

// defaultWeatherStyle returns the confirmed default preset per weather kind
// (rain: 2, wind/fog/snow: 3).
func defaultWeatherStyle(kind string) int {
	if kind == "rain" {
		return 2
	}
	return 3
}

// SetWeatherStyle selects a visual intensity/perspective preset (1=subtle, 2=balanced, 3=dramatic).
// Passing 0 resets to the weather kind's default preset.
func (f *Field) SetWeatherStyle(style int) {
	if style < 0 || style > 3 {
		style = 0
	}
	f.weather.style = style
}

func (w *weatherLayers) effectiveStyle() int {
	if w.style >= 1 && w.style <= 3 {
		return w.style
	}
	return defaultWeatherStyle(w.kind)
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

// windMirrorSign returns (flipX, flipY) to orient the base lower-left->upper-right 2:1 diagonal
// wind streak sprite along any of the 4 isometric directions without rotation.
func windMirrorSign(dir string) (float64, float64) {
	switch dir {
	case "S", "NE": // (+x, -y) matches base sprite
		return 1, 1
	case "W", "SE": // (+x, +y) flip vertically
		return 1, -1
	case "N", "SW": // (-x, +y) flip both
		return -1, -1
	default: // "E", "NW", "" (-x, -y) flip horizontally
		return -1, 1
	}
}

func (w *weatherLayers) dispose() {
	if w.wash != nil {
		w.wash.Deallocate()
		w.wash = nil
	}
	if w.fogShroud != nil {
		w.fogShroud.Deallocate()
		w.fogShroud = nil
	}
	if w.fogLight != nil {
		w.fogLight.Deallocate()
		w.fogLight = nil
	}
}

// weatherCam maps 3D world-space particles (wx, wy, h) onto f.Canvas using
// weak-perspective projection centered on the camera:
//   p(h) = 1 + h * perspK
//   sx   = screenCX + (wx - camCX) * z * p(h)
//   sy   = screenCY + (wy - h - camCY) * z * p(h)
// At ground level (h == 0), p == 1 and projection matches f.renderPoint(wx, wy) 1:1.
// Higher particles scroll slightly faster than the ground for a subtle 3D parallax feel.
type weatherCam struct {
	camCX, camCY       float64
	screenCX, screenCY float64
	bw, bh             float64
	z                  float64
	wrapW, wrapH       float64
}

func (f *Field) newWeatherCam(bw, bh float64) weatherCam {
	z := f.renderZoom
	var camCX, camCY float64
	if z > 0 {
		camCX = f.renderX + bw/(2*z)
		camCY = f.renderY + bh/(2*z)
	} else {
		z = 1
		camCX = bw * 0.5
		camCY = bh * 0.5
	}
	// Fixed world wrap tile >= viewport world span + generous margin so particles never pop
	wrapW := math.Max(1100.0, bw/z+360.0)
	wrapH := math.Max(720.0, bh/z+320.0)
	return weatherCam{
		camCX:    camCX,
		camCY:    camCY,
		screenCX: bw * 0.5,
		screenCY: bh * 0.5,
		bw:       bw,
		bh:       bh,
		z:        z,
		wrapW:    wrapW,
		wrapH:    wrapH,
	}
}

func (cam weatherCam) project(wx, wy, h, perspK float64) (sx, sy, p float64) {
	p = 1.0 + h*perspK
	sx = cam.screenCX + (wx-cam.camCX)*cam.z*p
	sy = cam.screenCY + (wy-h-cam.camCY)*cam.z*p
	return sx, sy, p
}

func (cam weatherCam) visible(sx, sy, pad float64) bool {
	return sx >= -pad && sx <= cam.bw+pad && sy >= -pad && sy <= cam.bh+pad
}

// wrapNear wraps a world coordinate smoothly into [center - span/2, center + span/2).
func wrapNear(val, center, span float64) float64 {
	d := math.Mod(val-center, span)
	if d < -span*0.5 {
		d += span
	} else if d >= span*0.5 {
		d -= span
	}
	return center + d
}

// drawWeatherShot blits one pixel-art frame from f.A.Weather with FilterPixelated.
func drawWeatherShot(c *ebiten.Image, sh Shot, frame int, sx, sy, scaleX, scaleY float64, alpha float32) {
	if len(sh.Frames) == 0 || alpha <= 0.01 {
		return
	}
	if frame < 0 {
		frame = 0
	}
	frame %= len(sh.Frames)
	im := sh.Frames[frame]
	anc := sh.anchor(frame)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	op.GeoM.Translate(-anc[0], -anc[1])
	op.GeoM.Scale(scaleX, scaleY)
	op.GeoM.Translate(math.Round(sx), math.Round(sy))
	op.ColorScale.ScaleAlpha(alpha)
	c.DrawImage(im, op)
}

// drawWeather renders the active weather overlay on f.Canvas after drawNight and before status badges.
func (f *Field) drawWeather(clockMS float64, units []*unitVis) {
	w := &f.weather
	if w.kind == "" || f.A == nil || len(f.A.ensureWeather()) == 0 {
		return
	}
	c := f.Canvas
	b := c.Bounds()
	bw, bh := float64(b.Dx()), float64(b.Dy())
	if bw <= 0 || bh <= 0 {
		return
	}
	cam := f.newWeatherCam(bw, bh)
	t := f.weatherTime(clockMS)
	intensity := f.weatherIntensity(t)
	if intensity <= 0.001 {
		return
	}
	style := w.effectiveStyle()

	switch w.kind {
	case "rain":
		f.drawRain(c, cam, t, style, intensity)
	case "wind":
		f.drawWind(c, cam, t, style, intensity)
	case "fog":
		f.drawFog(c, cam, t, style, intensity)
	case "snow":
		f.drawSnow(c, cam, t, style, intensity)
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

// --- 1. RAIN (비: 3D 낙하 → 지면 착지 파문 연동) ---

type rainPreset struct {
	perspK      float64
	tint        color.NRGBA
	count       int
	hMax        float64
	fallSpeed   float64
	windDriftX  float64
	splashRatio float64 // fraction of drops that trigger a ground splash at h=0
	bigSplash   bool
	stormFlash  bool
	alphaMul    float32
}

var rainPresets = [3]rainPreset{
	// v1: 가랑비 · 절제 원근 (전장 시인성 최우선)
	{
		perspK:      0.0009,
		tint:        color.NRGBA{R: 16, G: 28, B: 48, A: 32},
		count:       190,
		hMax:        240,
		fallSpeed:   330,
		windDriftX:  -65,
		splashRatio: 0.34,
		bigSplash:   false,
		stormFlash:  false,
		alphaMul:    0.76,
	},
	// v2: 표준 장대비 · 균형 3D (낙하→지면 파문 연동 강조)
	{
		perspK:      0.0017,
		tint:        color.NRGBA{R: 14, G: 26, B: 50, A: 48},
		count:       340,
		hMax:        280,
		fallSpeed:   430,
		windDriftX:  -95,
		splashRatio: 0.50,
		bigSplash:   false,
		stormFlash:  false,
		alphaMul:    0.90,
	},
	// v3: 폭우 · 강한 원근 (굵은 빗줄기 + 큰 파문 + 먼 번개 섬광)
	{
		perspK:      0.0026,
		tint:        color.NRGBA{R: 10, G: 20, B: 42, A: 66},
		count:       520,
		hMax:        320,
		fallSpeed:   540,
		windDriftX:  -135,
		splashRatio: 0.65,
		bigSplash:   true,
		stormFlash:  true,
		alphaMul:    1.0,
	},
}

func (f *Field) drawRain(c *ebiten.Image, cam weatherCam, t float64, style int, intensity float64) {
	pr := rainPresets[style-1]
	sh := f.A.Weather
	dropS := sh["rain_drop_s"]
	dropM := sh["rain_drop_m"]
	dropL := sh["rain_drop_l"]
	splashS := sh["rain_splash"]
	splashB := sh["rain_splash_big"]

	if !f.night.storm { // black clouds have darkened it already
		f.tintCanvas(c, cam.bw, cam.bh, scaleTint(pr.tint, intensity))
	}
	aMul := pr.alphaMul * particleAlphaMul(intensity)
	count := scaleCount(pr.count, intensity)

	// Occasional distant lightning flash for v3 storm
	if pr.stormFlash && intensity > 0.5 {
		flashCycle := math.Mod(t, 4.2)
		var flashA float64
		if flashCycle > 3.60 && flashCycle < 3.72 {
			flashA = math.Sin((flashCycle - 3.60) / 0.12 * math.Pi) * 0.22 * intensity
		} else if flashCycle > 3.76 && flashCycle < 3.86 {
			flashA = math.Sin((flashCycle - 3.76) / 0.10 * math.Pi) * 0.12 * intensity
		}
		if flashA > 0.01 {
			f.tintCanvas(c, cam.bw, cam.bh, color.NRGBA{R: 215, G: 230, B: 255, A: uint8(flashA * 255)})
		}
	}

	// Each raindrop owns a deterministic 3D world landing point (landX, landY, 0) wrapped around cam.
	// Phase 0..fallEnd: falls from h=hMax down to h=0 while drifting along windDriftX.
	// Phase fallEnd..1: lands at h=0 and plays the 4-frame isometric pixel splash right on that ground point.
	const fallEnd = 0.74
	for i := 0; i < count; i++ {
		speedMul := 0.84 + hash3(i, 1, 5)*0.34
		fallDur := pr.hMax / (pr.fallSpeed * speedMul)
		period := fallDur / fallEnd
		phaseOffset := hash3(i, 2, 7)
		u := t/period + phaseOffset
		cycle := int(math.Floor(u))
		phase := u - float64(cycle)

		// World landing spot changes every cycle so splashes feel organic, wrapped around camera
		lx0 := hash3(i, cycle, 11) * cam.wrapW
		ly0 := hash3(i, cycle, 13) * cam.wrapH
		landX := wrapNear(lx0, cam.camCX, cam.wrapW)
		landY := wrapNear(ly0, cam.camCY, cam.wrapH)

		if phase < fallEnd {
			fp := phase / fallEnd // 0 (top) -> 1 (ground)
			rem := 1.0 - fp
			h := pr.hMax * rem
			wx := landX - pr.windDriftX*rem
			wy := landY
			sx, sy, p := cam.project(wx, wy, h, pr.perspK)
			if !cam.visible(sx, sy, 48) {
				continue
			}

			// Select pixel-art drop sprite by style & altitude tier
			tier := hash3(i, 3, 17)
			var spr Shot
			var baseAlpha float32
			if style == 1 {
				if tier < 0.55 {
					spr, baseAlpha = dropS, 0.58
				} else {
					spr, baseAlpha = dropM, 0.72
				}
			} else if style == 2 {
				if tier < 0.35 {
					spr, baseAlpha = dropS, 0.56
				} else if tier < 0.80 {
					spr, baseAlpha = dropM, 0.76
				} else {
					spr, baseAlpha = dropL, 0.88
				}
			} else {
				if tier < 0.20 {
					spr, baseAlpha = dropS, 0.60
				} else if tier < 0.58 {
					spr, baseAlpha = dropM, 0.80
				} else {
					spr, baseAlpha = dropL, 0.94
				}
			}

			// Slight fade-in near top of spawn volume
			fade := float32(1.0)
			if fp < 0.12 {
				fade = float32(fp / 0.12)
			}
			sc := cam.z * p * 0.80
			drawWeatherShot(c, spr, i&1, sx, sy, sc, sc, baseAlpha*aMul*fade)
		} else {
			// Ground splash at exact h = 0 (1:1 locked to world terrain)
			if hash3(i, 4, 19) > pr.splashRatio {
				continue
			}
			sp := (phase - fallEnd) / (1.0 - fallEnd) // 0..1
			sx, sy, _ := cam.project(landX, landY, 0, pr.perspK)
			if !cam.visible(sx, sy, 32) {
				continue
			}
			spr := splashS
			if pr.bigSplash && hash3(i, 5, 23) < 0.45 {
				spr = splashB
			}
			frame := int(sp * float64(len(spr.Frames)))
			if frame >= len(spr.Frames) {
				frame = len(spr.Frames) - 1
			}
			sc := cam.z * 0.78
			drawWeatherShot(c, spr, frame, sx, sy, sc, sc, 0.78*aMul)
		}
	}
}

// --- 2. WIND (강풍: 4방위 2:1 도트 바람 띠 + 3D 고도별 낙엽/먼지) ---

type windPreset struct {
	perspK      float64
	tint        color.NRGBA
	streaks     int
	leaves      int
	dust        int
	speedMul    float64
	hMax        float64
	largeStreak float64 // probability of wind_streak_l
	alphaMul    float32
}

var windPresets = [3]windPreset{
	// v1: 산들돌풍 · 절제 원근
	{
		perspK:      0.0009,
		tint:        color.NRGBA{R: 235, G: 222, B: 188, A: 10},
		streaks:     22,
		leaves:      38,
		dust:        24,
		speedMul:    0.85,
		hMax:        180,
		largeStreak: 0.22,
		alphaMul:    0.76,
	},
	// v2: 표준 강풍 · 균형 3D
	{
		perspK:      0.0018,
		tint:        color.NRGBA{R: 235, G: 220, B: 182, A: 16},
		streaks:     38,
		leaves:      66,
		dust:        42,
		speedMul:    1.05,
		hMax:        220,
		largeStreak: 0.50,
		alphaMul:    0.90,
	},
	// v3: 태풍급 돌풍 · 강한 원근
	{
		perspK:      0.0027,
		tint:        color.NRGBA{R: 228, G: 206, B: 164, A: 24},
		streaks:     56,
		leaves:      98,
		dust:        64,
		speedMul:    1.32,
		hMax:        260,
		largeStreak: 0.74,
		alphaMul:    1.0,
	},
}

const windTimeScale = 0.5

func (f *Field) drawWind(c *ebiten.Image, cam weatherCam, t float64, style int, intensity float64) {
	t *= windTimeScale
	pr := windPresets[style-1]
	sh := f.A.Weather
	streakS := sh["wind_streak_s"]
	streakL := sh["wind_streak_l"]
	leafG := sh["wind_leaf_green"]
	leafA := sh["wind_leaf_autumn"]
	straw := sh["wind_straw"]
	dust := sh["wind_dust"]

	f.tintCanvas(c, cam.bw, cam.bh, scaleTint(pr.tint, intensity))
	aMul := pr.alphaMul * particleAlphaMul(intensity)
	nStreaks := scaleCount(pr.streaks, intensity)
	nLeaves := scaleCount(pr.leaves, intensity)
	nDust := scaleCount(pr.dust, intensity)

	dirX, dirY := windScreenVec(f.weather.windDir)
	perpX, perpY := -dirY, dirX
	flipX, flipY := windMirrorSign(f.weather.windDir)

	// 1. Pixel-perfect 2:1 isometric diagonal wind streaks at varying 3D heights
	for i := 0; i < nStreaks; i++ {
		spd := (290 + hash3(i, 1, 3)*180) * pr.speedMul
		h := 24 + hash3(i, 2, 7)*pr.hMax
		x0 := hash3(i, 3, 11) * cam.wrapW
		y0 := hash3(i, 4, 13) * cam.wrapH
		wx := wrapNear(x0+t*dirX*spd, cam.camCX, cam.wrapW)
		wy := wrapNear(y0+t*dirY*spd, cam.camCY, cam.wrapH)

		// Gentle wave perpendicular to wind axis
		wave := math.Sin(t*3.2+float64(i)*1.9) * 8.0
		wx += perpX * wave
		wy += perpY * wave

		sx, sy, p := cam.project(wx, wy, h, pr.perspK)
		if !cam.visible(sx, sy, 90) {
			continue
		}

		// Pulse alpha smoothly so gusts swell and fade naturally
		gust := 0.35 + 0.65*math.Pow(0.5+0.5*math.Sin(t*(1.4+hash3(i, 5, 17)*1.2)+float64(i)*2.3), 1.4)
		spr := streakS
		if hash3(i, 6, 19) < pr.largeStreak {
			spr = streakL
		}
		frame := int(t*9.0+float64(i)) % len(spr.Frames)
		sc := cam.z * p * (0.85 + hash3(i, 7, 23)*0.45)
		alpha := float32(gust*(0.42+hash3(i, 8, 29)*0.32)) * aMul
		drawWeatherShot(c, spr, frame, sx, sy, flipX*sc, flipY*sc, alpha)
	}

	// 2. Tumbling 3D pixel leaves & straw across low-to-high altitudes
	leafSets := [3]Shot{leafG, leafA, straw}
	for i := 0; i < nLeaves; i++ {
		spd := (180 + hash3(i, 11, 2)*160) * pr.speedMul
		baseH := 8 + hash3(i, 12, 5)*pr.hMax
		h := baseH + math.Sin(t*(2.2+hash3(i, 13, 7)*1.8)+float64(i)*1.7)*18.0
		if h < 2 {
			h = 2
		}
		x0 := hash3(i, 14, 11) * cam.wrapW
		y0 := hash3(i, 15, 13) * cam.wrapH
		wx := wrapNear(x0+t*dirX*spd, cam.camCX, cam.wrapW)
		wy := wrapNear(y0+t*dirY*spd, cam.camCY, cam.wrapH)

		swirl := math.Sin(t*3.8+float64(i)*2.1) * 10.0
		wx += perpX * swirl
		wy += perpY * swirl

		sx, sy, p := cam.project(wx, wy, h, pr.perspK)
		if !cam.visible(sx, sy, 32) {
			continue
		}
		spr := leafSets[i%len(leafSets)]
		frame := int(t*(7.0+hash3(i, 16, 17)*6.0)+float64(i)) % len(spr.Frames)
		sc := cam.z * p * (0.68 + hash3(i, 17, 19)*0.34)
		drawWeatherShot(c, spr, frame, sx, sy, sc, sc, 0.92*aMul)
	}

	// 3. Low-altitude ground dust / sand specks skimming over terrain
	for i := 0; i < nDust; i++ {
		spd := (220 + hash3(i, 21, 3)*140) * pr.speedMul
		h := 2 + hash3(i, 22, 5)*46.0
		x0 := hash3(i, 23, 7) * cam.wrapW
		y0 := hash3(i, 24, 11) * cam.wrapH
		wx := wrapNear(x0+t*dirX*spd, cam.camCX, cam.wrapW)
		wy := wrapNear(y0+t*dirY*spd, cam.camCY, cam.wrapH)

		sx, sy, p := cam.project(wx, wy, h, pr.perspK)
		if !cam.visible(sx, sy, 16) {
			continue
		}
		sc := cam.z * p * 0.72
		drawWeatherShot(c, dust, i%len(dust.Frames), sx, sy, sc, sc, 0.65*aMul)
	}
}

// --- 3. FOG (안개: 디더링 도트 운무의 3D 저·중·상층 시차) ---

type fogLayerSpec struct {
	sprite string
	count  int
	hMin   float64
	hMax   float64
	speed  float64
	scale  float64
	alpha  float32
}

type fogPreset struct {
	perspK float64
	tint   color.NRGBA
	layers []fogLayerSpec
}

var fogPresets = [3]fogPreset{
	// v1: 옅은 아침안개 · 절제 원근
	{
		perspK: 0.0008,
		tint:   color.NRGBA{R: 196, G: 210, B: 206, A: 24},
		layers: []fogLayerSpec{
			{sprite: "fog_band", count: 16, hMin: 4, hMax: 24, speed: 12, scale: 1.75, alpha: 0.26},
			{sprite: "fog_wisp", count: 20, hMin: 40, hMax: 110, speed: -16, scale: 1.55, alpha: 0.22},
		},
	},
	// v2: 표준 운무 · 균형 3D (저층 지면 고정 + 중·상층 시차)
	{
		perspK: 0.0017,
		tint:   color.NRGBA{R: 192, G: 206, B: 204, A: 38},
		layers: []fogLayerSpec{
			{sprite: "fog_band", count: 20, hMin: 2, hMax: 20, speed: 14, scale: 1.95, alpha: 0.32},
			{sprite: "fog_cloud", count: 22, hMin: 45, hMax: 115, speed: -18, scale: 1.85, alpha: 0.28},
			{sprite: "fog_wisp", count: 18, hMin: 125, hMax: 195, speed: 22, scale: 1.65, alpha: 0.24},
		},
	},
	// v3: 짙은 자욱한 안개 · 강한 원근
	{
		perspK: 0.0026,
		tint:   color.NRGBA{R: 186, G: 202, B: 200, A: 54},
		layers: []fogLayerSpec{
			{sprite: "fog_band", count: 24, hMin: 2, hMax: 24, speed: 16, scale: 2.15, alpha: 0.38},
			{sprite: "fog_cloud", count: 28, hMin: 50, hMax: 130, speed: -22, scale: 2.05, alpha: 0.36},
			{sprite: "fog_cloud", count: 20, hMin: 145, hMax: 230, speed: 26, scale: 1.95, alpha: 0.30},
		},
	},
}

func (f *Field) drawFog(c *ebiten.Image, cam weatherCam, t float64, style int, intensity float64) {
	pr := fogPresets[style-1]
	sh := f.A.Weather

	f.drawFogShroud(c, cam, t, intensity)
	f.tintCanvas(c, cam.bw, cam.bh, scaleTint(pr.tint, intensity))
	aMul := float32(intensity)

	// Use slightly larger wrap box for wide fog clouds so they never clip at screen edges
	wrapW := cam.wrapW + 240
	wrapH := cam.wrapH + 160

	for li, ly := range pr.layers {
		spr := sh[ly.sprite]
		if len(spr.Frames) == 0 {
			continue
		}
		for i := 0; i < ly.count; i++ {
			spd := ly.speed * (0.75 + hash3(i, li, 5)*0.55)
			h := ly.hMin + hash3(i, li, 7)*(ly.hMax-ly.hMin)
			x0 := hash3(i, li, 11) * wrapW
			y0 := hash3(i, li, 13) * wrapH
			wx := wrapNear(x0+t*spd, cam.camCX, wrapW)
			wy := wrapNear(y0+math.Sin(t*0.35+float64(i+li*7))*10.0, cam.camCY, wrapH)

			sx, sy, p := cam.project(wx, wy, h, pr.perspK)
			if !cam.visible(sx, sy, 220) {
				continue
			}
			sc := cam.z * p * ly.scale * (0.85 + hash3(i, li, 17)*0.35)
			pulse := float32(0.82 + 0.18*math.Sin(t*0.6+float64(i)*1.3))
			drawWeatherShot(c, spr, i%len(spr.Frames), sx, sy, sc, sc, ly.alpha*pulse*aMul)
		}
	}
}

// drawFogShroud overlays a dense fog shroud over cells outside the turn-start ally reach vision,
// smoothly blending newly revealed and newly obscured cells against the previous fog map.
func (f *Field) drawFogShroud(c *ebiten.Image, cam weatherCam, nowSec, intensity float64) {
	w := &f.weather
	if !w.fogMaskOn || f.renderZoom <= 0 {
		return
	}
	b := c.Bounds()
	if w.fogShroud == nil || w.fogShroud.Bounds() != b {
		if w.fogShroud != nil {
			w.fogShroud.Deallocate()
		}
		w.fogShroud = newLayer(b.Dx(), b.Dy())
	}
	if w.fogLight == nil {
		w.fogLight = softDisc()
	}
	w.fogShroud.Fill(color.NRGBA{R: 122, G: 138, B: 144, A: uint8(math.Round(218 * intensity))})

	discW := float64(w.fogLight.Bounds().Dx())
	rad := 52.0 * f.renderZoom
	sx := rad * 2 / discW
	sy := sx * 0.72
	punch := func(p content.Point, alpha float64) {
		if alpha <= 0.005 {
			return
		}
		wx, wy := f.Center(float64(p.X), float64(p.Y))
		wy -= f.Lift(p.X, p.Y)
		cx, cy := f.renderPoint(wx, wy)
		if cx < -rad || cx > cam.bw+rad || cy < -rad || cy > cam.bh+rad {
			return
		}
		op := &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationOut}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(cx-rad, cy-rad*0.72)
		if alpha < 1 {
			op.ColorScale.ScaleAlpha(float32(alpha))
		}
		w.fogShroud.DrawImage(w.fogLight, op)
	}

	if w.fogTransDur > 0 && len(w.fogPrevCells) > 0 {
		u := (nowSec - w.fogTransStart) / w.fogTransDur
		if u < 1 {
			if u < 0 {
				u = 0
			}
			s := u * u * (3 - 2*u)
			curSet := make(map[content.Point]bool, len(w.fogCells))
			for _, p := range w.fogCells {
				curSet[p] = true
			}
			prevSet := make(map[content.Point]bool, len(w.fogPrevCells))
			for _, p := range w.fogPrevCells {
				prevSet[p] = true
			}
			for p := range curSet {
				if prevSet[p] {
					punch(p, 1) // stayed visible
				} else {
					punch(p, s) // newly revealed: fog clearing smoothly
				}
			}
			for p := range prevSet {
				if !curSet[p] {
					punch(p, 1-s) // newly hidden: fog rolling back in smoothly
				}
			}
			c.DrawImage(w.fogShroud, nil)
			return
		}
		w.fogPrevCells = nil
		w.fogTransDur = 0
	}

	for _, p := range w.fogCells {
		punch(p, 1)
	}
	c.DrawImage(w.fogShroud, nil)
}

// --- 4. SNOW (눈: 3D 낙하 + 고도별 도트 눈송이 크기·시차) ---

type snowPreset struct {
	perspK   float64
	tint     color.NRGBA
	count    int
	hMax     float64
	fallSpd  float64
	driftX   float64
	driftY   float64
	swayAmp  float64
	crystals float64 // ratio of large snow_crystal flakes
	alphaMul float32
}

var snowPresets = [3]snowPreset{
	// v1: 싸락눈 · 절제 원근
	{
		perspK:   0.0009,
		tint:     color.NRGBA{R: 185, G: 208, B: 238, A: 18},
		count:    195,
		hMax:     220,
		fallSpd:  34,
		driftX:   -14,
		driftY:   6,
		swayAmp:  12,
		crystals: 0.08,
		alphaMul: 0.80,
	},
	// v2: 함박눈 · 균형 3D
	{
		perspK:   0.0018,
		tint:     color.NRGBA{R: 185, G: 208, B: 238, A: 26},
		count:    320,
		hMax:     270,
		fallSpd:  46,
		driftX:   -26,
		driftY:   10,
		swayAmp:  18,
		crystals: 0.26,
		alphaMul: 0.94,
	},
	// v3: 눈보라 · 강한 원근 (상층 큰 결정 눈송이 + 대각선 바람)
	{
		perspK:   0.0028,
		tint:     color.NRGBA{R: 178, G: 204, B: 236, A: 36},
		count:    460,
		hMax:     320,
		fallSpd:  72,
		driftX:   -88,
		driftY:   24,
		swayAmp:  22,
		crystals: 0.38,
		alphaMul: 1.0,
	},
}

func (f *Field) drawSnow(c *ebiten.Image, cam weatherCam, t float64, style int, intensity float64) {
	pr := snowPresets[style-1]
	sh := f.A.Weather
	dot := sh["snow_dot"]
	cross := sh["snow_cross"]
	crystal := sh["snow_crystal"]

	f.tintCanvas(c, cam.bw, cam.bh, scaleTint(pr.tint, intensity))
	aMul := pr.alphaMul * particleAlphaMul(intensity)
	count := scaleCount(pr.count, intensity)

	for i := 0; i < count; i++ {
		spdMul := 0.75 + hash3(i, 1, 7)*0.55
		// Continuous 3D vertical fall loop h in [0, hMax)
		h := pr.hMax - math.Mod(hash3(i, 2, 11)*pr.hMax+t*pr.fallSpd*spdMul, pr.hMax)
		hFrac := h / pr.hMax // 0 (near ground) .. 1 (high sky)

		x0 := hash3(i, 3, 13) * cam.wrapW
		y0 := hash3(i, 4, 17) * cam.wrapH
		sway := math.Sin(t*(1.1+hash3(i, 5, 19)*1.3)+float64(i)*2.1) * pr.swayAmp
		wx := wrapNear(x0+t*pr.driftX*spdMul+sway, cam.camCX, cam.wrapW)
		wy := wrapNear(y0+t*pr.driftY*spdMul, cam.camCY, cam.wrapH)

		sx, sy, p := cam.project(wx, wy, h, pr.perspK)
		if !cam.visible(sx, sy, 32) {
			continue
		}

		// Pick sprite by flake tier (higher / closer flakes show finer crystal detail)
		tier := hash3(i, 6, 23)
		var spr Shot
		var scBase float64
		var aBase float32
		if tier < pr.crystals {
			spr, scBase, aBase = crystal, 0.72, 0.92
		} else if tier < pr.crystals+0.44 {
			spr, scBase, aBase = cross, 0.76, 0.84
		} else {
			spr, scBase, aBase = dot, 0.85, 0.72
		}

		// Smooth fade-in at top of volume and soft melt-out right as h approaches 0
		fade := float32(1.0)
		if hFrac > 0.90 {
			fade = float32((1.0 - hFrac) / 0.10)
		} else if hFrac < 0.08 {
			fade = float32(hFrac / 0.08)
		}

		frame := int(t*3.0+float64(i)) % len(spr.Frames)
		sc := cam.z * p * scBase
		drawWeatherShot(c, spr, frame, sx, sy, sc, sc, aBase*aMul*fade)
	}
}
