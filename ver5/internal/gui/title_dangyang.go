package gui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/scenes"
)

const chargeFrames = 768

func dangyangShot(template *scenes.Shot) *scenes.Shot {
	shot := *template
	shot.Cast = map[string]scenes.Actor{"hero": template.Cast["hero"]}
	for i := range chargeWaves {
		for _, role := range []string{"rider", "fallen", "horse"} {
			shot.Cast[fmt.Sprintf("%s#%d", role, i)] = template.Cast[role]
		}
	}
	return &shot
}

// Blend the final stretch of road into the start without resetting the riders.
func (g *Game) drawDangyang(dst *ebiten.Image) {
	r := g.reel
	n := int(math.Round(r.t*60)) % chargeFrames
	g.drawCharge(dst, n, 45+float64(n)/16)
	if n < chargeFrames-40 {
		return
	}
	if r.overlap == nil || r.overlap.Bounds() != dst.Bounds() {
		if r.overlap != nil {
			r.overlap.Deallocate()
		}
		r.overlap = ebiten.NewImage(dst.Bounds().Dx(), dst.Bounds().Dy())
	}
	r.overlap.Clear()
	g.drawCharge(r.overlap, n, 45+float64(n-chargeFrames)/16)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(n-chargeFrames+40) / 40)
	dst.DrawImage(r.overlap, op)
}

func (g *Game) chargePose(v *unitVis, id string, n int) {
	v.art = g.assets.Lib.Art("title_"+id, nil)
	v.dir = "SW"
	v.still = false
	chargeFrame(v, "idle", n)
}

func chargeFrame(v *unitVis, name string, n int) {
	v.anim = name
	ms := v.art.Animations[name].MS
	v.animT = .001
	for _, d := range ms[:n] {
		v.animT += float64(d) / 1000
	}
}

type chargeApproach struct {
	hit, side, kind, duration int
	spread                    float64
	cross, second             int
}

// Each pair shares a windup. The second cut interrupts the first recovery.
var chargeWaves = []chargeApproach{
	{99, -1, 0, 127, 0.93, 0, 0},
	{111, 1, 1, 145, 0.90, 0, 1},
	{184, -1, 2, 137, 1.12, 0, 0},
	{314, 1, 0, 148, 0.77, 0, 0},
	{326, -1, 0, 112, 0.91, 1, 1},
	{382, 1, 2, 106, 0.54, 0, 0},
	{507, 1, 0, 105, 1.13, 0, 0},
	{554, -1, 2, 114, 0.82, 0, 0},
	{687, -1, 2, 107, 0.97, 0, 0},
	{699, 1, 1, 113, 1.02, 0, 1},
}

func (g *Game) drawCharge(dst *ebiten.Image, n int, road float64) {
	s := g.scene
	s.camU, s.camV = 6, road
	g.camX, g.camY = g.sceneCam()
	hero := s.actors["hero"]
	hero.u, hero.v = 6+.16*math.Sin(float64(n)*math.Pi/96), road
	g.chargePose(hero, "qingRide", (n+2)/4%4)
	s.dust = nil
	for p := n % 11; p < 24; p += 11 {
		s.dust = append(s.dust, dustPuff{hero.u + .09*math.Cos(float64(n-p)), road - .20 - float64(p)/16, float64(p) / 60})
	}
	for i, w := range chargeWaves {
		k := (n-w.hit+chargeFrames*3/2)%chargeFrames - chargeFrames/2
		flank := float64(w.side)
		heroDir, riderPose := "R", "weiL0"
		if w.side < 0 {
			heroDir, riderPose = "L", "weiR0"
		}
		if k >= -8+4*w.second && k <= 11 {
			g.chargePose(hero, fmt.Sprint("qing", heroDir, w.kind), min(7, (k+8)/2)+max(0, k-9))
		}
		id := fmt.Sprint("#", i)
		rider, foot, horse := s.actors["rider"+id], s.actors["fallen"+id], s.actors["horse"+id]
		rider.gone, foot.gone, horse.gone = true, true, true
		if k < -w.duration-82 || k > 145 {
			continue
		}
		t := float64(max(0, k-2)) / 60
		contact := hero.u + .78*flank
		if k < 3 {
			rider.gone = false
			q := float64(max(0, -k)) / float64(w.duration)
			dist := 4.4 * q
			rider.u = contact + flank*w.spread*q
			if w.cross == 1 {
				// Stay behind the outside rider until there is room to cut inside.
				a := min(1., max(0., (q-.24)/.55))
				rider.u += (2.14 + q*.85) * a * a * (3 - 2*a)
			}
			rider.v = road - .05 - dist
			if w.second == 1 && k >= -24 && k < -12 {
				g.chargePose(rider, riderPose, 0)
			} else if k >= -12 {
				g.chargePose(rider, riderPose, (k+12)/3)
			} else {
				g.chargePose(rider, "weiRide", ((k+chargeFrames/2)/3)%4)
			}
			if k < -34 {
				age := float64((n + 3*i) % 12)
				s.dust = append(s.dust, dustPuff{rider.u, rider.v - .32 - .1*age, age / 60})
			}
		} else {
			horse.gone = false
			horse.u, horse.v = contact+flank*min(.87, t*.99), road-.05-t*min(2.9, t*3.5)
			horse.dir = "SW"
			g.chargePose(horse, "bay", (k/3)%4)
			foot.gone = false
			foot.u, foot.v = contact+flank*min(1.22, t*2.8), road-.05-t*3.75+min(.33, t*1.78)
			foot.dir = "SW"
			foot.lift = max(0, 15+36*t-175*t*t)
			foot.fall = &fallState{t: .52 + 1.5*t, sign: flank}
			chargeFrame(foot, "hit", 2)
		}
	}
	for _, w := range chargeWaves {
		if n-w.hit >= -21 && n-w.hit <= 12 {
			s.dust = nil
		}
	}
	g.drawScene(dst, nil)
	inWorld(func() {
		x, y := g.field.Center(hero.u, hero.v)
		x, y = g.toScreen(x, y-g.field.groundLift(hero.u, hero.v))
		z := g.zoom
		for _, w := range chargeWaves {
			k := n - w.hit
			sign := float64(w.side)
			if k < 0 || k > 5 {
				continue
			}
			cx, cy := 24., -18.
			if sign < 0 {
				cx, cy = -21, -39
			}
			dt := k
			for j := range 8 {
				a := float64(j) * 2.4
				r := float64(dt) * (1 + .4*math.Sin(a))
				reach := r + float64(7-dt)*.72
				c := color.NRGBA{255, 221, 116, uint8(255 - 28*dt)}
				if j%2 == 0 {
					c.R = 236
					c.G = 250
					c.B = 255
				}
				chargeStreak(dst, x+z*(cx+r*math.Cos(a)), y+z*(cy+r*math.Sin(a)), x+z*(cx+reach*math.Cos(a)), y+z*(cy+reach*math.Sin(a)), z, c)
			}
		}
	})
}

func chargeStreak(dst *ebiten.Image, x, y, xx, yy, size float64, c color.NRGBA) {
	steps := int(math.Max(math.Abs(xx-x), math.Abs(yy-y))) + 1
	for j := 0; j <= steps; j++ {
		q := float64(j) / float64(steps)
		rect(dst, float32(math.Round(x+(xx-x)*q-size/2)), float32(math.Round(y+(yy-y)*q-size/2)), float32(size), float32(size), c)
	}
}
