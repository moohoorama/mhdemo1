package gui

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/sprite"
)

// The route sets how far a group can thin out before the next encounter.
// Each threshold permits a lethal hit, with priority for rear strikes.
type yilingLosses struct{ after []int }

func (l *yilingLosses) exposed(t int) bool { return l != nil && len(l.after) > 0 && t >= l.after[0] }

// Join the last wave to its continuation across the loop boundary. Each
// fighter now has one uninterrupted clock from entry until exit or death.
func (s *yilingShot) companies() {
	starts := map[[2]int][]yilingLeg{}
	var troops []yilingTroop
	for _, p := range s.Troops {
		if p.Home > 0 {
			starts[[2]int{p.Home, p.Slot}] = p.Legs
			delete(s.Scene.Cast, p.Name)
			continue
		}
		troops = append(troops, p)
	}
	rng := rand.New(rand.NewPCG(40, 222))
	var ranks [2]*yilingLosses
	for i := range troops {
		if troops[i].Home == -1 {
			if troops[i].Slot%6 == 0 {
				ranks = [2]*yilingLosses{{}, {}}
			}
			troops[i].losses = ranks[troops[i].Slot%2]
		}
		p := &troops[i]
		l := p.Legs[len(p.Legs)-1]
		for _, next := range starts[[2]int{l.Dest, l.Slot}] {
			next.Start += yilingFrames / 60
			next.End += yilingFrames / 60
			p.Legs = append(p.Legs, next)
		}
	}
	s.Troops = troops
	// Extra ranks thin out in stages. Only the leg where a man becomes
	// vulnerable is assigned here. Contact with an enemy decides the fall.
	for _, p := range troops {
		if p.Home != -1 {
			continue
		}
		rank := p.Slot % 6
		if rank == 5 {
			continue
		}
		q := p
		q.Name = "rear-" + p.Name
		q.Legs = append([]yilingLeg(nil), p.Legs...)
		dx, dy := float64(19+rng.IntN(12)), float64(13+rng.IntN(9))
		if rank < 2 {
			dy = -dy
		}
		if rank == 2 || rank == 3 {
			dx = -dx
		}
		delay := rng.Float64() * .45
		for j := range q.Legs {
			l := &q.Legs[j]
			if j == 0 {
				l.From[0] += dx * 2
				l.From[1] += dy * 2
				l.Start += delay
			} else {
				l.From = q.Legs[j-1].To
			}
			l.To[0] += dx
			l.To[1] += dy
			l.End += delay * .6
		}
		stop := min([]int{0, 1, 1, 2, len(q.Legs) - 2}[rank], len(q.Legs)-2)
		arrive, leave := q.Legs[stop].End, q.Legs[stop+1].Start
		q.losses.after = append(q.losses.after, int(60*(arrive-.35+rng.Float64()*(leave-arrive)*.65)))
		slices.Sort(q.losses.after)
		s.Scene.Cast[q.Name] = s.Scene.Cast[p.Name]
		s.Troops = append(s.Troops, q)
	}
	for i := range s.Troops {
		p := &s.Troops[i]
		p.seed = rng.IntN(10000)
		p.stride = 17 + rng.IntN(9)
		c := s.Scene.Cast[p.Name]
		p.reach = 34
		switch rng.IntN(6) {
		case 0:
			c.Sprite = s.Pike
			p.reach = 49
		case 1:
			c.Sprite = s.Heavy
			p.reach = 37
		}
		if p.Home < -1 || strings.HasPrefix(p.Name, "rear-") {
			c.Sprite = s.Pike
			p.reach = 51
		}
		s.Scene.Cast[p.Name] = c
		// Stagger the break by file. A pursuer reacts after its opponent pulls
		// away, while the other files are still engaged.
		rank := p.Slot % 6 / 2
		if strings.HasPrefix(p.Name, "rear-") {
			rank += 3
		}
		for j := range p.Legs {
			l := &p.Legs[j]
			order := (rank*5 + l.Path*2 + int(l.End/8)) % 6
			spread := .19*float64(order) + float64((p.seed+j*71)%15)*.01
			shift := -1.31 + spread
			if p.Red {
				shift += .28
			}
			if p.Home < -1 {
				shift = -.72 + float64(p.Slot)*.29
			}
			if j == 0 {
				shift += .87
			}
			if j > 0 {
				shift = max(shift, p.Legs[j-1].End+.62-l.Start)
			}
			// Leave room for the fleeing rear guard at the exit.
			if l.Dest < 0 && p.Red {
				shift += .15
			}
			l.Start += shift
			if l.Dest > 0 {
				l.End += -.06 + spread*.51
				// The shorter branch reaches the first bend before the far wing.
				if l.Dest == 2 && l.End-l.Start+shift < 2.8 {
					l.End -= .1
				}
			} else {
				l.End += shift
			}
		}
	}
}

type yilingMove struct {
	tick, duration int
	anim, dir      string
	dx, dy         float64
	rear           bool
}

func (p *yilingTroop) local(t int) int {
	if t < int(p.Legs[0].Start*60) {
		return t + yilingFrames
	}
	return t
}

type yilingContact struct {
	i    int
	x, y float64
	face string
}

func directionYiling(x, y float64) string {
	return content.Toward(content.Point{}, content.Point{X: int(10 * (x + 2*y)), Y: int(10 * (2*y - x))})
}

// Resolve exchanges once on the route clock. Reserve both actors through
// impact so a blocked blow, recoil or dodge always has a matching attacker.
func (s *yilingShot) fight() {
	rng := rand.New(rand.NewPCG(222, 45))
	ready := make([]int, len(s.Troops))
	opponent := make([]*yilingTroop, len(s.Troops))
	// A detachment joining a column that entered in the previous cycle
	// must share that column's combat clock, even before the first split.
	offset := make([]int, len(s.Troops))
	for i, p := range s.Troops {
		if p.Home >= -1 {
			continue
		}
		for _, q := range s.Troops {
			if q.Red {
				continue
			}
			for j, l := range q.Legs {
				if j+1 < len(q.Legs) && l.Dest == p.Legs[0].Dest && math.Abs(q.Legs[j+1].Start-p.Legs[1].Start-yilingFrames/60) < 3 {
					offset[i] = yilingFrames
				}
			}
		}
	}
	var near []yilingContact
	// Start before the first entries and simulate the following cycle far
	// enough to finish every journey, including contacts across the seam.
	for t := 0; t < 2*yilingFrames; t += 3 {
		near = near[:0]
		for i := range s.Troops {
			p := &s.Troops[i]
			tick := t - offset[i]
			if p.death != 0 || t < ready[i] || tick < int(p.Legs[0].Start*60)+16 || tick >= int(p.Legs[len(p.Legs)-1].End*60) {
				continue
			}
			x, y, zone, _, face := s.pose(p, tick)
			if zone < 0 || x < 4 || x > 1276 || y < 10 || y > 845 {
				continue
			}
			near = append(near, yilingContact{i, x, y, face})
		}
		rng.Shuffle(len(near), func(i, j int) { near[i], near[j] = near[j], near[i] })
		slices.SortStableFunc(near, func(a, b yilingContact) int { return ready[a.i] - ready[b.i] })
		for _, a := range near {
			ta := t - offset[a.i]
			p := &s.Troops[a.i]
			if a.face != "" || ready[a.i] > t || p.death != 0 || (t-ready[a.i] < 30 && rng.IntN(3+p.seed%5) != 0) {
				continue
			}
			best := math.Inf(1)
			var target yilingContact
			for _, b := range near {
				q := &s.Troops[b.i]
				if q.Red == p.Red || ready[b.i] > t || q.death != 0 {
					continue
				}
				dx, dy := b.x-a.x, b.y-a.y
				d := math.Hypot(dx, dy*1.35)
				if d > p.reach || d < 8 {
					continue
				}
				// Keep trading with the opponent in front until they disengage.
				score := d + rng.Float64()*4
				if opponent[a.i] == q {
					score -= 14
				}
				if opponent[b.i] == p {
					score -= 8
				}
				score -= float64(min(180, t-ready[b.i])) * .32
				if q.losses.exposed(t - offset[b.i]) {
					score -= 30
				}
				if score < best {
					best, target = score, b
				}
			}
			if math.IsInf(best, 1) {
				continue
			}
			b := target
			tb := t - offset[b.i]
			q := &s.Troops[b.i]
			dx, dy := b.x-a.x, b.y-a.y
			dist := math.Hypot(dx, dy)
			dx /= dist
			dy /= dist
			dir, back := directionYiling(dx, dy), directionYiling(-dx, -dy)
			duration := 24 + p.seed%14 + rng.IntN(6)
			if p.reach > 40 {
				duration += 6
			}
			// Reserve the whole swing and the short step into and out of it.
			margin := duration/2 + yilingPlant
			_, _, before, _, _ := s.pose(p, ta-margin)
			_, _, after, _, _ := s.pose(p, ta+margin)
			if before <= 0 || before != after {
				continue
			}
			p.moves = append(p.moves, yilingMove{tick: ta, duration: duration, anim: "attack", dir: dir})
			rear := b.face != "" && b.face == dir
			if b.face == "" && len(q.moves) > 0 {
				last := q.moves[len(q.moves)-1]
				rear = last.dir == dir && tb-last.tick < 55 && opponent[b.i] != p
				if rear {
					b.face = last.dir
				}
			}
			anim, push := "hit", 9.
			fatal := q.losses.exposed(tb) && (rear || rng.IntN(3) == 0)
			if fatal {
				q.death = tb
				q.losses.after = q.losses.after[1:]
			} else if !rear {
				switch rng.IntN(6) {
				case 0, 1, 2:
					anim, push = "block", 3
				case 3:
					anim, push = "walk", 12
					dx, dy = -dy, dx
				}
			}
			if rear {
				back = b.face
			}
			q.moves = append(q.moves, yilingMove{tb, 21, anim, back, dx * push, dy * push, rear})
			opponent[a.i], opponent[b.i] = q, p
			ready[a.i] = t + duration + 8 + rng.IntN(22)
			ready[b.i] = t + 35 + rng.IntN(9)
		}
	}
}

// Match battle slash timing and chest height. A parry only throws sparks.
func (s *yilingShot) clashes(g *Game, dst *ebiten.Image, t int) {
	sh := g.assets.effect("spark")
	slash := g.assets.effect("slash")
	for i := range s.Troops {
		p := &s.Troops[i]
		now := p.local(t)
		for j := len(p.moves) - 1; j >= 0; j-- {
			m := p.moves[j]
			age := now - m.tick
			if age < 0 {
				continue
			}
			if age < 33 && m.anim == "hit" {
				x, y, _, _, _ := s.pose(p, m.tick)
				wx, wy := g.field.Center(guanduCell(int(math.Round(x)), int(math.Round(y))))
				slash.draw(dst, slash.frameOver(float64(age)/33), wx, wy-g.scene.actors[p.Name].top*.55, g.toScreen, g.zoom)
			}
			if age < 10 && m.anim == "block" {
				x, y, _, _, _ := s.pose(p, m.tick)
				wx, wy := g.field.Center(guanduCell(int(x-2*m.dx), int(y-2*m.dy)-15))
				for k := range 5 {
					a := float64(k)*1.13 + float64(p.seed)
					d := float64(age) * (1 + float64(k%3)*.44)
					sh.drawTint(dst, 0, wx+d*math.Cos(a), wy+d*(math.Sin(a)-.55), g.toScreen, g.zoom, spark, 1-float64(age)/10)
				}
			}
			break
		}
	}
}

const yilingPlant = 10

func (s *yilingShot) animate(a *unitVis, p *yilingTroop, t int) {
	t = p.local(t)
	age := t - p.death
	a.gone = p.death > 0 && age >= 60*39
	if a.gone {
		return
	}
	at := t
	if p.death > 0 && age >= 0 {
		at = p.death
	}
	x, y, z, _, face := s.pose(p, at)
	a.gone = z < 0
	if a.gone {
		return
	}
	a.art, a.fall, a.flash, a.lift = p.art, nil, 0, 0
	a.dir = face
	a.anim = "walk"
	phase := math.Mod(float64(t)/float64(p.stride)+float64(p.seed%11)/11, 1)
	a.animT = phase * a.art.Length("walk")
	if z > 0 {
		a.anim = "idle"
		a.animT = float64((t+p.seed)%43) / 60
		a.dir = "SE"
		if p.Red {
			a.dir = "NW"
		}
	}
	// Face the next threat during a pause, including the first exchange
	// after a retreat. Never carry the old facing into a new encounter.
	watch := ""
	for i := len(p.moves) - 1; i >= 0; i-- {
		m := p.moves[i]
		dt := t - m.tick
		if dt < -m.duration/2 {
			if z > 0 && dt >= -86 && !m.rear {
				watch = m.dir
				a.dir = watch
			}
			continue
		}
		if (dt > m.duration/2 && m.anim != "hit" || dt > m.duration) && at == t {
			if z > 0 && watch == "" && dt < 86 {
				a.dir = m.dir
			}
			break
		}
		if m.anim == "hit" && dt < 0 {
			continue
		}
		a.dir = m.dir
		a.anim = m.anim
		k := float64(dt)/float64(m.duration) + .5
		if m.anim == "hit" {
			k = float64(dt) / float64(m.duration)
		}
		a.animT = k * a.art.Length(a.anim)
		// The stance stays planted. Only a fatal fall leaves the foot cell.
		shift := 0.
		if p.death > 0 && age >= 0 {
			sign := math.Copysign(1, m.dx)
			shift = math.Min(1, float64(age)/8)
			if age < 39 {
				a.fall = &fallState{sign: sign, t: float64(age) * 1.1 / 39}
				if age >= 10 {
					a.anim = "exhausted"
				}
			} else {
				x += sign * 10
				a.anim, a.animT = "idle", 0
				a.art = yilingBuried(p.body, max(0, (age-420)*64/(60*39-420)))
			}
		}
		x += shift * m.dx
		y += shift * m.dy
		break
	}
	if z == 0 && a.anim == "walk" {
		// Two footfalls per walk cycle, independent of forward progress.
		a.lift = math.Round(.85 * (1 - math.Cos(4*math.Pi*phase)))
	}
	a.u = 24 + (y-425)/32 + (x-640)/64
	a.v = 24 + (y-425)/32 - (x-640)/64
}

// Fixed ordered coverage in sprite coordinates, never a translucent ghost.
func yilingBuried(body *sprite.Art, step int) *sprite.Art {
	if step == 0 {
		return body
	}
	return body.Variant(fmt.Sprintf("soil-%d", step), func(img *image.RGBA, cell, pivot [2]int) {
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				u, v := x%cell[0], y%cell[1]
				rank := 0
				for range 3 {
					rank = 4*rank + 2*((u^v)&1) + (v & 1)
					u >>= 1
					v >>= 1
				}
				c := img.RGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if rank < step {
					c.R, c.G, c.B, c.A = 0, 0, 0, 0
				} else {
					c.R = uint8((int(c.R)*(80-step) + 108*step) / 80)
					c.G = uint8((int(c.G)*(80-step) + 71*step) / 80)
					c.B = uint8((int(c.B)*(80-step) + 42*step) / 80)
				}
				img.SetRGBA(x, y, c)
			}
		}
	})
}
