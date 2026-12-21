package gui

import (
	"cmp"
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildYilingContacts(t *testing.T) {
	if os.Getenv("YILING_BUILD") != "1" {
		t.Skip("offline melee placement")
	}
	const dir = "../../assets/graphics/title/yiling"
	raw, err := os.ReadFile(dir + "/shot.json")
	require.NoError(t, err)
	var s yilingShot
	require.NoError(t, json.Unmarshal(raw, &s))
	s.companies()
	require.NoError(t, s.loadTracks(dir))
	s.fight()
	c := yilingContacts{Steps: map[string][]yilingAdvance{}}
	for i := range s.Troops {
		p := &s.Troops[i]
		for j, l := range p.Legs[:len(p.Legs)-1] {
			_, a := l.steps()
			b, _ := p.Legs[j+1].steps()
			start, end := a*6, b*6
			if p.death > 0 {
				end = min(end, p.death)
			}
			if end <= start {
				break
			}
			closeGap := func(stop int) {
				if stop-start < 165 {
					return
				}
				s.closeGap(p, l.Dest, start, stop, &c)
			}
			for _, m := range p.moves {
				if m.tick >= start && m.tick <= end {
					closeGap(m.tick)
					start = m.tick
				}
			}
			closeGap(end)
		}
		if len(p.advances) > 0 {
			c.Steps[p.Name] = p.advances
		}
		for _, hit := range c.Strikes {
			if hit.Attacker == p.Name {
				p.moves = append(p.moves, yilingMove{tick: hit.Tick, duration: 28 + p.seed%9, anim: "attack"})
			}
		}
		slices.SortFunc(p.moves, func(a, b yilingMove) int { return a.tick - b.tick })
	}
	require.NotEmpty(t, c.Strikes)
	require.NotEmpty(t, c.Steps)
	out, err := json.Marshal(c)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dir+"/contacts.json", out, 0644))
}

// Search grid positions for a short clear walk into reach. Check the entire
// exchange, including approach and withdrawal, against moving neighbours.
func (s *yilingShot) closeGap(p *yilingTroop, zone, start, end int, c *yilingContacts) {
	mid := (start + end) / 2
	x, y, _, _, _ := s.pose(p, mid)
	var targets []*yilingTroop
	for i := range s.Troops {
		q := &s.Troops[i]
		if q.Red == p.Red {
			continue
		}
		at := q.local(mid % yilingFrames)
		if q.death > 0 && at >= q.death {
			continue
		}
		_, _, z, _, _ := s.pose(q, at)
		if z == zone {
			targets = append(targets, q)
		}
	}
	type candidate struct {
		pt   yilingPoint
		cost float64
	}
	var choices []candidate
	for dx := -48; dx <= 48; dx += 3 {
		for dy := -32; dy <= 32; dy += 2 {
			u, v := x+float64(dx), y+float64(dy)
			dist := math.Hypot(u-x, 1.5*(v-y))
			if dist > 48 {
				continue
			}
			for _, q := range targets {
				a, b, _, _, _ := s.pose(q, q.local(mid%yilingFrames))
				d := math.Hypot(a-u, 1.35*(b-v))
				if d <= p.reach && d >= 17 {
					choices = append(choices, candidate{yilingPoint{u, v}, dist + math.Abs(d-.68*p.reach)*1.5})
				}
			}
		}
	}
	slices.SortFunc(choices, func(a, b candidate) int { return cmp.Compare(a.cost, b.cost) })
	var neighbours [][]yilingPoint
	for tick := start + 27; tick <= end-27; tick++ {
		var pts []yilingPoint
		for k := range s.Troops {
			q := &s.Troops[k]
			if p == q {
				continue
			}
			at := q.local(tick % yilingFrames)
			if q.death > 0 && at >= q.death {
				continue
			}
			a, b, z, _, _ := s.pose(q, at)
			if z >= 0 && math.Abs(x-a) < 70 && math.Abs(y-b) < 50 {
				pts = append(pts, yilingPoint{a, b})
			}
		}
		neighbours = append(neighbours, pts)
	}
choose:
	for _, ch := range choices {
		travel := int(math.Ceil(math.Hypot(ch.pt[0]-x, ch.pt[1]-y) / 1.35))
		step := yilingAdvance{start + 27, end - 27, travel, yilingPoint{x, y}, ch.pt}
		for k, pts := range neighbours {
			pos, _ := step.position(k + step.Start)
			for _, v := range pts {
				dx, dy := pos[0]-v[0], 1.5*(pos[1]-v[1])
				if dx*dx+dy*dy < 256 {
					continue choose
				}
			}
		}
		var strikes []yilingStrike
		last := start
		for end-last >= 165 {
			best := math.Inf(1)
			var hit yilingStrike
			for tick := max(last+53, step.Start+travel+20); tick <= min(last+166, step.End-travel-20); tick++ {
				for _, q := range targets {
					at := q.local(tick % yilingFrames)
					if q.death > 0 && at >= q.death {
						continue
					}
					a, b, z, _, _ := s.pose(q, at)
					d := math.Hypot(ch.pt[0]-a, 1.35*(ch.pt[1]-b))
					if z != zone || d > p.reach {
						continue
					}
					score := math.Abs(float64(tick-last-95)) + d*.25
					for _, m := range q.moves {
						if m.tick == at && m.anim != "attack" {
							score += 25
							continue
						}
						if m.tick+m.duration/2+10 >= at && m.tick-m.duration/2-10 <= at {
							score = math.Inf(1)
							break
						}
					}
					if score < best {
						best = score
						hit = yilingStrike{p.Name, q.Name, tick}
					}
				}
			}
			if hit.Tick == 0 {
				break
			}
			strikes = append(strikes, hit)
			last = hit.Tick
		}
		if end-last >= 180 || len(strikes) == 0 {
			continue
		}
		if travel > 0 {
			p.advances = append(p.advances, step)
		}
		for _, hit := range strikes {
			for _, q := range targets {
				if hit.Target != q.Name {
					continue
				}
				at := q.local(hit.Tick % yilingFrames)
				if !slices.ContainsFunc(q.moves, func(m yilingMove) bool { return m.tick == at }) {
					q.moves = append(q.moves, yilingMove{tick: at, anim: "block", duration: 20})
					slices.SortFunc(q.moves, func(a, b yilingMove) int { return a.tick - b.tick })
				}
			}
		}
		c.Strikes = append(c.Strikes, strikes...)
		return
	}
}
