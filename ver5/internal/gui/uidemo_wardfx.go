package gui

import (
	"fmt"
	"maps"
	"os"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

func init() {
	demos["wardfx"] = func(d *Demo) error {
		if err := d.battle(d.stage); err != nil {
			return err
		}
		g := d.g
		snap := g.S.Engine.Snapshot()
		var ally1, ally2, enemy string
		var ax, ay int
		for _, u := range snap.Units {
			if u.Faction == "ally" {
				if ally1 == "" {
					ally1, ax, ay = u.ID, u.X, u.Y
				} else if ally2 == "" {
					ally2 = u.ID
				}
			} else if u.Faction == "enemy" && u.HP > 0 && enemy == "" && strings.Contains(u.ID, "#") {
				enemy = u.ID
			}
		}
		var physWard, magicWard, magicAtk string
		for id, sk := range g.S.Data.Skills {
			switch {
			case sk.Effect == "ward_physical" && sk.Shape == content.ShapeSingle && physWard == "":
				physWard = id
			case sk.Effect == "ward_magic" && sk.Shape == content.ShapeSingle && magicWard == "":
				magicWard = id
			case sk.Kind == content.KindMagic && sk.Shape == content.ShapeSingle && magicAtk == "":
				magicAtk = id
			}
		}
		g.S.Data.Skills = maps.Clone(g.S.Data.Skills)
		var reqs []string
		for _, id := range []string{physWard, magicWard, magicAtk} {
			sk := g.S.Data.Skills[id]
			sk.Cost = 0
			g.S.Data.Skills[id] = sk
			reqs = append(reqs, sk.Requires...)
		}
		e := g.S.Engine
		free := func(x, y int, id string) bool {
			for _, u := range snap.Units {
				if u.HP > 0 && u.X == x && u.Y == y && u.ID != id {
					return false
				}
			}
			return e.StepCost(id, x, y) > 0
		}
		dirs := [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
		mx, my, ex, ey := -1, -1, -1, -1
		for _, p := range dirs {
			if mx < 0 && free(ax+p[0], ay+p[1], ally2) {
				mx, my = ax+p[0], ay+p[1]
			}
		}
		for _, p := range dirs {
			if ex < 0 && (ax+p[0] != mx || ay+p[1] != my) && free(ax+p[0], ay+p[1], enemy) {
				ex, ey = ax+p[0], ay+p[1]
			}
		}
		d.edit(func(s *core.State) {
			for i := range s.Characters {
				if s.Characters[i].ID == ally1 {
					s.Characters[i].Learned = append(s.Characters[i].Learned, reqs...)
				}
			}
			for i := range s.Units {
				u := &s.Units[i]
				switch u.ID {
				case ally1:
					u.Status = map[string]core.Status{}
				case ally2:
					if mx >= 0 {
						u.X, u.Y = mx, my
					}
					u.Status = map[string]core.Status{}
				case enemy:
					if ex >= 0 {
						u.X, u.Y = ex, ey
					}
					u.Status = map[string]core.Status{}
				}
			}
		})
		g.zoom, g.zoomFrom, g.zoomTo = 2.2, 2.2, 2.2
		g.camX, g.camY = g.field.Center(float64(ax)+.4, float64(ay)+.4)
		d.step = func(f int) {
			switch f {
			case 15: // cast 물리 방호 on ally2
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "skill", Actor: ally1, Target: ally2, Skill: physWard}})
				fmt.Fprintf(os.Stderr, "frame %d %s ok=%v err=%v\n", f, physWard, r.OK, r.Error)
			case 110: // cast 책략 방책 on ally1
				d.edit(func(s *core.State) {
					for i := range s.Units {
						if s.Units[i].ID == ally1 {
							s.Units[i].Acted, s.Units[i].Done = false, false
						}
					}
				})
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "skill", Actor: ally1, Target: ally1, Skill: magicWard}})
				fmt.Fprintf(os.Stderr, "frame %d %s ok=%v err=%v\n", f, magicWard, r.OK, r.Error)
			case 205: // showcase all 3 active states: ally2=방호, ally1=방책, enemy=방호+방책 stacked
				d.edit(func(s *core.State) {
					for i := range s.Units {
						u := &s.Units[i]
						switch u.ID {
						case ally1:
							u.Acted, u.Done = false, false
							u.Status = map[string]core.Status{"ward_magic": {Turns: 2}}
						case ally2:
							u.Status = map[string]core.Status{"ward_physical": {Turns: 2}}
						case enemy:
							u.Status = map[string]core.Status{"ward_physical": {Turns: 2}, "ward_magic": {Turns: 2}}
						}
					}
				})
			case 270: // trigger 방호 block on enemy
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "attack", Actor: ally1, Target: enemy}})
				fmt.Fprintf(os.Stderr, "frame %d attack(ward_physical block) ok=%v err=%v\n", f, r.OK, r.Error)
			case 350: // trigger 방책 block on enemy
				d.edit(func(s *core.State) {
					for i := range s.Units {
						if s.Units[i].ID == ally1 {
							s.Units[i].Acted, s.Units[i].Attacked, s.Units[i].Moved, s.Units[i].Done = false, false, false, false
						}
					}
				})
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "skill", Actor: ally1, Target: enemy, Skill: magicAtk}})
				fmt.Fprintf(os.Stderr, "frame %d %s(ward_magic block) ok=%v err=%v\n", f, magicAtk, r.OK, r.Error)
			}
		}
		return nil
	}

	demos["wardfx-spread"] = func(d *Demo) error {
		if err := d.battle(d.stage); err != nil {
			return err
		}
		g := d.g
		snap := g.S.Engine.Snapshot()
		var allies []string
		var cx, cy int
		for _, u := range snap.Units {
			if u.Faction == "ally" && u.HP > 0 {
				if len(allies) == 0 {
					cx, cy = u.X, u.Y
				}
				allies = append(allies, u.ID)
			}
		}
		var physSpread, magicSpread string
		for id, sk := range g.S.Data.Skills {
			switch {
			case sk.Effect == "ward_physical" && sk.Shape == content.ShapeCross && physSpread == "":
				physSpread = id
			case sk.Effect == "ward_magic" && sk.Shape == content.ShapeCross && magicSpread == "":
				magicSpread = id
			}
		}
		g.S.Data.Skills = maps.Clone(g.S.Data.Skills)
		var reqs []string
		for _, id := range []string{physSpread, magicSpread} {
			sk := g.S.Data.Skills[id]
			sk.Cost = 0
			g.S.Data.Skills[id] = sk
			reqs = append(reqs, sk.Requires...)
		}
		// Place up to 5 allies in a crisp cross (+) centered at (cx, cy); move any blocking enemy out of the way.
		cross := [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}}
		occupied := map[[2]int]bool{}
		for _, p := range cross {
			occupied[[2]int{cx + p[0], cy + p[1]}] = true
		}
		caster := allies[0]
		d.edit(func(s *core.State) {
			for i := range s.Characters {
				if s.Characters[i].ID == caster {
					s.Characters[i].Learned = append(s.Characters[i].Learned, reqs...)
				}
			}
			// Relocate any non-cross unit standing on the cross cells
			bump := 0
			for i := range s.Units {
				u := &s.Units[i]
				if u.Faction != "ally" && occupied[[2]int{u.X, u.Y}] {
					u.X, u.Y = cx+3+bump, cy-2
					bump++
				}
			}
			for idx, id := range allies {
				if idx >= len(cross) {
					break
				}
				for i := range s.Units {
					if s.Units[i].ID == id {
						s.Units[i].X = cx + cross[idx][0]
						s.Units[i].Y = cy + cross[idx][1]
						s.Units[i].Status = map[string]core.Status{}
					}
				}
			}
		})
		g.zoom, g.zoomFrom, g.zoomTo = 2.0, 2.0, 2.0
		g.camX, g.camY = g.field.Center(float64(cx), float64(cy))
		d.step = func(f int) {
			switch f {
			case 20: // cast 방호 확산 on all 5 allies in cross
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "skill", Actor: caster, Target: caster, Skill: physSpread}})
				fmt.Fprintf(os.Stderr, "frame %d %s ok=%v err=%v\n", f, physSpread, r.OK, r.Error)
			case 170: // cast 방책 확산 on all 5 allies in cross (stacks on top of 방호)
				d.edit(func(s *core.State) {
					for i := range s.Characters {
						if s.Characters[i].ID == caster {
							s.Characters[i].XP = 0
						}
					}
					for i := range s.Units {
						if s.Units[i].ID == caster {
							s.Units[i].Acted, s.Units[i].Attacked, s.Units[i].Moved, s.Units[i].Done = false, false, false, false
						}
					}
				})
				r := g.request(session.Request{Op: "command", Command: core.Command{Kind: "skill", Actor: caster, Target: caster, Skill: magicSpread}})
				fmt.Fprintf(os.Stderr, "frame %d %s ok=%v err=%v\n", f, magicSpread, r.OK, r.Error)
			}
		}
		return nil
	}
}
