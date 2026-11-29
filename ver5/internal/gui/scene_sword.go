package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The "sword_throw" scene effect: a sword struck out of a rider's hands. It flies up from the actor the step names,
// spinning end over end, and comes down point first at the step's At, where it stands driven into the ground,
// leaning a little, hilt up, until a "sword_take" step at that cell takes it (a rider bending from the saddle pulls it
// out as he passes). The sword is the 검 sheet's blade: a dull grey blade with a paler edge, a gold guard and a
// dark grip, drawn as ascii dots like the halberd (scene_shot.go).
var swordArt = []string{
	"..k..",
	".kgk.",
	".kwk.",
	".kwk.",
	".kwk.",
	"kgggk",
	"kgGgk",
	".kek.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	".kbe.",
	"..ke.",
	"..k..",
}

var swordColors = map[rune]color.RGBA{
	'k': {0x1c, 0x18, 0x14, 255}, 'g': {0xd0, 0xa0, 0x30, 255}, 'G': {0x90, 0x68, 0x18, 255},
	'w': {0x5a, 0x38, 0x18, 255}, 'b': {0x8a, 0x96, 0xa6, 255}, 'e': {0xc3, 0xcc, 0xd8, 255},
}

// swordBury is how many rows of the blade, from the point, go into the ground.
const swordBury = 4

var swordImage, swordStuck = func() (*ebiten.Image, *ebiten.Image) {
	w, h := len(swordArt[0]), len(swordArt)
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y, row := range swordArt {
		for x, ch := range row {
			if c, ok := swordColors[ch]; ok {
				im.SetRGBA(x, y, c)
			}
		}
	}
	whole := ebiten.NewImageFromImage(im)
	return whole, whole.SubImage(image.Rect(0, 0, w, h-swordBury)).(*ebiten.Image)
}()

const (
	swordFlight = .62                // seconds in the air
	swordPeak   = 46.0               // how high the arc climbs above its ends, canvas px
	swordTurns  = 3.25               // turns it makes on the way, ending point down
	swordLean   = 20 * math.Pi / 180 // how far from upright it stands once driven in (70 degrees off the ground)
	swordLift   = 26.0               // canvas px above the thrower's feet where it leaves his hands
)

// drawThrownSword draws a "sword_throw" effect t seconds after it was struck loose: on its arc from the thrower's
// hands (fx, fy, canvas) to the ground at (x, y), then standing in the ground, hilt up, leaning toward where it flew.
func (g *Game) drawThrownSword(dst *ebiten.Image, x, y, fx, fy, t float64) {
	cx, cy := float64(len(swordArt[0]))/2, float64(len(swordArt)-swordBury)
	lean := swordLean
	if x < fx { // it leans on the way it was going
		lean = -lean
	}
	if k := t / swordFlight; k < 1 {
		px := fx + (x-fx)*k
		py := fy - swordLift*(1-k) + (y-fy)*k - swordPeak*4*k*(1-k)
		// the hilt goes round the blade's middle; it turns swordTurns times and ends point down at the lean
		a := lean + 2*math.Pi*swordTurns*(1-k)*(1-k*.35)
		g.drawHalberdAt(dst, swordImage, cx, float64(len(swordArt))/2, px, py, a)
		return
	}
	g.drawHalberdAt(dst, swordStuck, cx, cy, x, y, lean)
}

// swordLanded reports whether a "sword_throw" effect has just come down this frame.
func swordLanded(e *sceneEffect, dt float64) bool {
	return e.kind == "sword_throw" && e.t < swordFlight && e.t+dt >= swordFlight
}
