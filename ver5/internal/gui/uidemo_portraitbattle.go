package gui

import (
	"image"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

func init() {
	demos["portrait-battle"] = demoPortraitBattle
	demos["portrait-btn-styles"] = demoPortraitBtnStyles
}

func demoPortraitBtnStyles(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	actor, _, err := d.pairOwn()
	if err != nil {
		return err
	}
	snap := g.S.Engine.Snapshot()
	for i, u := range snap.Units {
		if u.ID == actor {
			for j, c := range snap.Characters {
				if c.ID == u.Character {
					traits := []string{"fire", "water", "earth"}
					snap.Characters[j].TraitsOverride = &traits
				}
			}
			snap.Units[i].MP = 92
		}
	}
	if g.S.Engine, err = core.Restore(g.S.Data, snap); err != nil {
		return err
	}
	g.sync(g.S.View())
	d.step = func(f int) {
		switch f {
		case 10:
			u := g.unitView(g.S.View(), actor)
			g.mapClick(u.X, u.Y)
			g.ord.stage = "menu"
			g.layers.btnStyle = 0
		case 30:
			g.layers.btnStyle = 1
		case 50:
			g.layers.btnStyle = 2
		}
	}
	return nil
}

// demoPortraitBattle plays a portrait battle by tapping, the way a thumb does: select an officer (frame 30), move
// (70), the command bar (130), its 병법 list (150) and 도구 list (210), the attack forecast (270), the blow (300),
// the sheet's unit list (350), log (380), another officer's detail (410), folded (450) and open again (480), the
// minimap overlay (510) and its enlarged form (540), the end-of-phase question (570) and the enemy's turn (640).
// Run it with -size 1080x2400 -uiscale 130.
func demoPortraitBattle(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	actor, enemy, err := d.pairOwn()
	if err != nil {
		return err
	}
	snap := g.S.Engine.Snapshot()
	for i, u := range snap.Units {
		if u.ID == actor {
			for j, c := range snap.Characters {
				if c.ID == u.Character {
					traits := []string{"fire", "water", "earth"}
					snap.Characters[j].TraitsOverride = &traits
				}
			}
			snap.Units[i].MP = 92
		}
	}
	if g.S.Engine, err = core.Restore(g.S.Data, snap); err != nil {
		return err
	}
	g.sync(g.S.View())
	click := func(prefix string) bool {
		for _, b := range g.buttons {
			if strings.HasPrefix(b.label, prefix) && !b.denied {
				b.click()
				return true
			}
		}
		return false
	}
	aim := func(id string) {
		if t := g.unitView(g.S.View(), id); t != nil {
			g.hover = hoverCell{t.X, t.Y, true}
		}
	}
	var other string
	d.step = func(f int) {
		if f > 0 && f%10 == 0 { // a touch screen has no pointer fading the sheet; rest the cursor on it
			c := g.hudInfo.Min.Add(image.Pt(60, 8))
			cursorPos = func() (int, int) { return c.X, c.Y }
		}
		g.keepActorInView()
		switch f {
		case 25:
			g.camY -= 520 // the officer would stand behind the sheet: selecting brings the camera up
		case 30:
			u := g.unitView(g.S.View(), actor)
			g.mapClick(u.X, u.Y)
		case 70:
			u, t := g.unitView(g.S.View(), actor), g.unitView(g.S.View(), enemy)
			dest := content.Point{X: u.X, Y: u.Y}
			for _, p := range g.ord.moves {
				if abs(p.X-t.X)+abs(p.Y-t.Y) == 1 && (p.X != u.X || p.Y != u.Y) {
					dest = p
					break
				}
			}
			if dest.X != u.X || dest.Y != u.Y {
				g.mapClick(dest.X, dest.Y)
			} else {
				g.ord.stage = "menu"
			}
		case 150:
			click("병법")
		case 190:
			click("명령")
		case 210:
			click("도구")
		case 250:
			click("명령")
		case 262:
			click("공격")
			aim(enemy)
		case 300:
			for _, c := range g.options(g.ord.pick) {
				if t := g.targetView(g.view(), c); t != nil {
					g.confirm(c)
					break
				}
			}
		case 340:
			g.hover = hoverCell{}
			g.selected = ""
			g.ord.stage, g.ord.sub, g.ord.actor = "", "", ""
			g.hudBase = "units"
			g.layers.dockMode = "units"
		case 370:
			g.hudBase = "log"
			g.layers.dockMode = "log"
		case 400:
			for _, u := range g.S.View().UnitViews {
				if u.Faction == "ally" && u.ID != actor && other == "" {
					other = u.ID
				}
			}
			g.selected, g.hudBase = other, "units"
			g.layers.dockMode = ""
			g.layers.infoUnit = other
			g.detailTab = 0
		case 440:
			g.layers.infoUnit = ""
			g.infoFolded = true
		case 470:
			g.infoFolded = false
			g.selected, g.hudBase = "", "minimap"
		case 540:
			for _, b := range g.buttons {
				if b.rect.Eq(image.Rectangle(g.miniOverlay())) || b.rect.In(g.miniOverlay()) && b.label == "" && b.rect.Dx() > 100 {
					b.click()
					break
				}
			}
		case 570:
			g.layers.miniBig = false
			click("진영 종료")
		case 630:
			g.closeOverlays()
			g.endTurn()
		}
	}
	return nil
}

// pairOwn is pair for the first ally the player commands.
func (d *Demo) pairOwn() (ally, enemy string, err error) {
	g := d.g
	snap := g.S.Engine.Snapshot()
	var ax, ay int
	for _, u := range snap.Units {
		if u.Faction == "ally" && !u.AI && ally == "" {
			ally, ax, ay = u.ID, u.X, u.Y
		}
	}
	for i, u := range snap.Units {
		if u.Faction == "enemy" && enemy == "" {
			enemy = u.ID
			snap.Units[i].X, snap.Units[i].Y = ax+1, ay
		}
	}
	for i, u := range snap.Units {
		if u.ID != enemy && u.ID != ally && u.X == ax+1 && u.Y == ay {
			snap.Units[i].X, snap.Units[i].Y = ax, ay+1
		}
	}
	if g.S.Engine, err = core.Restore(g.S.Data, snap); err != nil {
		return
	}
	g.sync(g.S.View())
	g.camX, g.camY = g.field.Center(float64(ax)+.5, float64(ay)+.5)
	return
}
