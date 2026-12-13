package autoplay

import (
	"math"
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
)

// Explore visits reachable shops for promotions and supplies before following the story.
func (g *Genome) Explore(d *content.Data, e *core.Engine) []core.Command {
	x := e.ExploreFile()
	start := e.Observe().Spot.Area
	type visit struct {
		area string
		path []core.Command
	}
	queue := []visit{{area: start}}
	seen := map[string]bool{start: true}
	var best []core.Command
	bestScore := 0.0
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		t, err := core.Restore(d, e.Snapshot())
		if err != nil {
			continue
		}
		for _, c := range v.path {
			if _, err = t.Apply(c); err != nil {
				break
			}
		}
		if err != nil {
			continue
		}
		for _, who := range t.Visitors() {
			if who.Do != "shop" {
				continue
			}
			shop := x.Areas[v.area].People[who.Key].Shop
			if c, score := g.purchase(d, t, shop); score > bestScore {
				c.Target = who.Key
				best, bestScore = append(slices.Clone(v.path), c), score
			}
		}
		for i, open := range t.OpenExits() {
			to := x.Areas[v.area].Exits[i].To
			if !open || to == "" || seen[to] {
				continue
			}
			seen[to] = true
			at := x.Arrival(to, v.area)
			path := append(slices.Clone(v.path), core.Command{Kind: "walk", Option: to, X: at.At[0], Y: at.At[1], Target: at.Face})
			queue = append(queue, visit{to, path})
		}
	}
	if len(best) > 0 {
		return best
	}
	return e.ExploreNext()
}

func (g *Genome) purchase(d *content.Data, e *core.Engine, shop string) (core.Command, float64) {
	o := e.Observe()
	party := Officers(d, e)
	party = party[:min(8, len(party))]
	hp, mp := 0, 0
	for _, c := range party {
		st, err := e.CharacterStats(c.ID)
		if err == nil {
			hp += st.MaxHP
			mp += st.MaxMP
		}
	}
	stockHP, stockMP := 0, 0
	for id, n := range o.Inventory {
		it := d.Items[id]
		if it.Effect == content.ItemHP {
			stockHP += n * it.Amount
		} else if it.Effect == content.ItemMP {
			stockMP += n * it.Amount
		} else if it.Effect == content.ItemHPMP {
			stockHP += n * it.Amount
			stockMP += n * it.MPAmount
		}
	}
	all := Officers(d, e)
	reserve := g.sealReserve(d, o, all)
	var best core.Command
	bestScore := 0.0
	for _, id := range sortedKeys(o.Warehouse) {
		n := o.Warehouse[id]
		eq, ok := d.Equipment[id]
		if n < 1 || !ok || (eq.Slot != "armor" && eq.Slot != "weapon") || eq.Owner != "" || len(eq.Traits) > 0 || d.Price(id) <= 0 {
			continue
		}
		need := g.equipNeed(d, all, id, eq)
		if n > need && 40.0 > bestScore {
			best, bestScore = core.Command{Kind: "sell", Item: id, Count: n - need}, 40.0
			break
		}
	}
	for _, id := range d.Shops[shop].Items {
		price := d.Ask(shop, id)
		if price <= 0 || o.Money < price {
			continue
		}
		if eq, ok := d.Equipment[id]; ok {
			if eq.Slot != "armor" && eq.Slot != "weapon" {
				continue
			}
			need := g.equipNeed(d, party, id, eq) - o.Warehouse[id]
			spare := max(0, o.Money-reserve) / price
			count := min(need, spare)
			if count <= 0 {
				continue
			}
			score := 20.0
			if eq.Slot == "armor" {
				score = 30.0
			}
			score += g.gearScore(eq) * 0.001
			if score > bestScore {
				best, bestScore = core.Command{Kind: "buy", Item: id, Count: count}, score
			}
			continue
		}
		it := d.Items[id]
		score, count := 0.0, 0
		switch it.Effect {
		case content.ItemPromote:
			for _, c := range all {
				cl := d.Classes[c.Class]
				if it.Tier == cl.Tier+1 && cl.Tier < len(d.Rules.PromoteLevels) && c.Level >= d.Rules.PromoteLevels[cl.Tier] && len(d.Promotes(c.Def, c.Class)) > 0 {
					count++
				}
			}
			count -= o.Inventory[id]
			score = 100
		case "hp", "mp":
			need, average := hp-stockHP, float64(hp)/float64(max(1, len(party)))
			priority := 10.0
			if it.Effect == "mp" {
				need, average, priority = mp/2-stockMP, float64(mp)/float64(max(1, len(party))), 1
			}
			if it.Amount > 0 {
				count = int(math.Ceil(float64(need) / float64(it.Amount)))
				useful := min(float64(it.Amount), average/2)
				score = priority * useful / float64(price) * min(1, float64(it.Amount)/max(1, average/2))
			}
		}
		if it.Effect == content.ItemPromote {
			count = min(count, o.Money/price)
		} else {
			spare := max(0, o.Money-reserve) / price // supplies leave the money promotions soon need
			if it.Effect == "hp" && it.Amount > 0 && stockHP < hp/minHealStock {
				// but not the least the party must carry into a battle
				spare = max(spare, min(o.Money/price, int(math.Ceil(float64(hp/minHealStock-stockHP)/float64(it.Amount)))))
				score = max(score, 25.0)
			}
			count = min(count, spare)
		}
		if count > 0 && score > bestScore {
			best, bestScore = core.Command{Kind: "buy", Item: id, Count: count}, score
		}
	}
	return best, bestScore
}

// minHealStock: the party carries healing worth at least 1/minHealStock of its full HP, whatever money promotions
// are kept for.
const minHealStock = 4

func (g *Genome) equipNeed(d *content.Data, officers []core.Character, id string, eq content.Equipment) int {
	s := g.gearScore(eq)
	need := 0
	for _, c := range officers {
		if eq.Owner != "" && eq.Owner != c.Def {
			continue
		}
		if !d.Carries(d.Classes[c.Class], c.Learned, eq) {
			continue
		}
		if curID := c.Equipment[eq.Slot]; curID != "" {
			cur := d.Equipment[curID]
			if cur.Owner == c.Def || g.gearScore(cur) >= s {
				continue
			}
		}
		need++
	}
	return need
}

// sealReserve is the money kept for the promotion items the party will need within a few levels and does not
// hold yet: each officer who may be promoted at its tier counts one item of the next tier at its price.
func (g *Genome) sealReserve(d *content.Data, o core.Observation, party []core.Character) int {
	need := map[int]int{}
	for _, c := range party {
		cl := d.Classes[c.Class]
		if cl.Tier < len(d.Rules.PromoteLevels) && c.Level+3 >= d.Rules.PromoteLevels[cl.Tier] && len(d.Promotes(c.Def, c.Class)) > 0 {
			need[cl.Tier+1]++
		}
	}
	reserve := 0
	for id, it := range d.Items {
		if it.Effect == content.ItemPromote && need[it.Tier] > 0 {
			n := max(0, need[it.Tier]-o.Inventory[id])
			reserve += n * it.Price
			need[it.Tier] = 0
		}
	}
	return reserve
}

func (r *RulePlayer) Explore(e *core.Engine) []core.Command   { return r.G.Explore(r.D, e) }
func (s *Searcher) Explore(e *core.Engine) []core.Command     { return s.G.Explore(s.D, e) }
func (v *ValuePlayer) Explore(e *core.Engine) []core.Command  { return v.G.Explore(v.D, e) }
func (p *PolicyPlayer) Explore(e *core.Engine) []core.Command { return p.G.Explore(p.D, e) }
