package gui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/duelview"
)

func (g *Game) duelView(e core.Event) *duelview.View {
	ally := e.Actor
	var melee map[string]string
	for _, d := range g.S.Data.Stages[g.player.final.Stage].Duels {
		if d.ID == e.DuelID {
			ally, melee = d.Ally, d.Melee
		}
	}
	supports := append([]string(nil), g.assets.Duels[e.DuelID].Supports...)
	lead, key := e.Actor, e.First
	if e.Fighter != "" {
		lead = e.Fighter
	}
	if lead != ally {
		key = lead
		for i, id := range supports {
			if id == lead {
				supports[i] = ally
			}
		}
	}
	v := &duelview.View{Bubble: g.assets.Bubble, Story: g.assets.Duels.StoryFor(e.DuelID, e.Outcome, key), Decor: g.duelDecor()}
	if s := smallScreen(); s < 1 {
		v.BubbleScale = 2
	}
	for i, id := range []string{lead, e.Target} {
		u := g.unitView(g.player.final, id)
		if u == nil {
			if ch := g.characterRecord(g.player.final, id); ch != nil { // a deputy has no unit of his own
				v.Fighters[i] = g.duelFighter(ch.Def, ch.Class, g.S.Data.Equipment[ch.Equipment["weapon"]].Type, g.mountOf(*ch), g.S.Data.Characters[ch.Def].Look.Faction)
			}
			continue
		}
		v.Fighters[i] = g.duelFighter(u.Def, u.Class, u.Weapon, u.Mount, u.Color)
		if class := melee[u.Def]; class != "" {
			v.Fighters[i].Alt = v.Fighters[i].Art
			v.Fighters[i].Art = g.battleClassArt(u.Def, class, "", u.Mount, u.Color)
		}
	}
	stand := lead
	if g.unitView(g.player.final, stand) == nil {
		stand = e.Actor
		if owner := g.servedBy(g.player.final, lead); owner != "" {
			stand = owner
		}
	}
	if a, t := g.unitView(g.player.final, stand), g.unitView(g.player.final, e.Target); a != nil && t != nil {
		v.Axis = duelAxis(t.X-a.X, t.Y-a.Y)
	}
	for i, id := range supports {
		c := g.S.Data.Characters[id]
		v.Fighters[i+2] = g.duelFighter(id, c.Class, g.startingWeapon(c), "", c.Look.Faction)
		if u := g.unitView(g.player.final, id); u != nil {
			v.Fighters[i+2] = g.duelFighter(u.Def, u.Class, u.Weapon, u.Mount, u.Color)
		}
	}
	if a, t := g.unitView(g.player.final, stand), g.unitView(g.player.final, e.Target); a != nil && t != nil && g.field != nil {
		v.Staged = true
		v.Tint = g.groundTint()
		ax, ay := g.field.Center(float64(a.X), float64(a.Y))
		tx, ty := g.field.Center(float64(t.X), float64(t.Y))
		v.Focus = [2]float64{(ax + tx) / 2, (ay + ty) / 2}
	}
	return v
}

// duelAxis names the screen direction of a map offset on the (u-v, u+v) isometric grid.
func duelAxis(dx, dy int) string {
	axis := "S"
	if dx+dy < 0 {
		axis = "N"
	}
	if dx-dy < 0 {
		return axis + "W"
	}
	return axis + "E"
}

// SkipDuel finishes only the presentation, leaving its aftermath queued.
func (p *Player) SkipDuel() {
	if p.Duel == nil {
		return
	}
	p.g.skipCutIn()
	p.Duel.Finish()
	// A duel is a replay barrier: it is the sole running action.
	for _, r := range p.running {
		r.left = min(r.left, duelview.Transition.Intro())
	}
}

func (g *Game) updateDuel() {
	if g.overlay() != "" {
		g.keys()
		if mouseJustPressed(ebiten.MouseButtonLeft) {
			g.leftClick()
		}
		return
	}
	if keyJustPressed(ebiten.KeyEnter) || g.Debug && keyJustPressed(ebiten.KeySpace) || keyJustPressed(ebiten.KeyEscape) {
		g.player.SkipDuel()
	}
	if keyJustPressed(ebiten.KeyF) {
		g.setSpeed(nextSpeed[g.speed])
	}
	if keyJustPressed(ebiten.KeyF12) {
		g.capture = true
	}
	if mouseJustPressed(ebiten.MouseButtonLeft) {
		x, y := cursorPos()
		for i := len(g.buttons) - 1; i >= 0; i-- {
			if image.Pt(x, y).In(g.buttons[i].rect) {
				g.pressButton(i)
				break
			}
		}
	}
}

func (g *Game) drawDuel(dst *ebiten.Image) {
	v := g.player.Duel
	v.Quiet = v.Staged && !(g.cutIn.view == v && g.cutIn.done) // no lines until the cut-in is over
	pan, _, ui := v.Phase()
	if !g.duelCamHeld {
		g.duelCam, g.duelCamHeld = [2]float64{g.camX, g.camY}, true
	}
	if v.Cover() < 1 {
		g.camX = g.duelCam[0] + (v.Focus[0]-g.duelCam[0])*pan
		g.camY = g.duelCam[1] + (v.Focus[1]-g.duelCam[1])*pan
		b := dst.Bounds()
		if g.duelMap == nil || g.duelMap.Bounds() != b {
			if g.duelMap != nil {
				g.duelMap.Deallocate()
				g.duelUI.Deallocate()
			}
			g.duelMap, g.duelUI = newLayer(b.Dx(), b.Dy()), newLayer(b.Dx(), b.Dy())
		}
		g.duelMap.Fill(color.NRGBA{R: 16, G: 13, B: 12, A: 255})
		g.layer = layerMap
		g.play(g.duelMap)
		g.duelUI.Clear()
		if pan < 1 {
			g.layer = layerUI
			g.play(g.duelUI)
		}
		g.layer = layerAll
		g.buttons, g.blocks = nil, nil
		v.Compose(dst, g.duelMap, g.duelUI)
		g.drawDuelPreviewInfo(dst)
		g.duelLeftPanel(dst, v)
		return
	}
	v.Draw(dst)
	g.drawCutIn(dst)
	g.drawDuelPreviewInfo(dst)
	g.duelLeftPanel(dst, v)
	if v.Staged && !v.Quiet && ui >= 1 {
		g.drawDuelCards(dst, v)
	}
}

func (g *Game) duelLeftPanel(dst *ebiten.Image, v *duelview.View) {
	sub := ""
	if v.Fighters[0].Name != "" && v.Fighters[1].Name != "" {
		sub = v.Fighters[0].Name + " vs " + v.Fighters[1].Name
	}
	g.leftPanel(dst, "일기토", sub, "", g.speedSlot(), &cornerSlot{label: "건너뛰기", click: g.player.SkipDuel})
}

// groundTint is the average colour of the battle map's ground pattern; structures, props
// and water are ignored.
func (g *Game) groundTint() color.NRGBA {
	assets := g.assets
	if g.field != nil {
		assets = g.field.A // the map's own grass
	}
	tile := assets.pattern()
	b := tile.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	tile.ReadPixels(pix)
	var r, gr, bl, a float64
	for i := 0; i < len(pix); i += 4 {
		r, gr, bl, a = r+float64(pix[i]), gr+float64(pix[i+1]), bl+float64(pix[i+2]), a+float64(pix[i+3])
	}
	if a == 0 {
		return color.NRGBA{}
	}
	return color.NRGBA{uint8(r / a * 255), uint8(gr / a * 255), uint8(bl / a * 255), 255}
}

func (g *Game) duelFighter(id, classID, weapon, mount, faction string) duelview.Fighter {
	c := g.S.Data.Characters[id]
	class := g.S.Data.Classes[classID]
	return duelview.Fighter{Name: c.Name, Art: g.battleClassArt(id, classID, weapon, mount, faction), Troops: g.art(class.Sprite, faction, content.Look{}), Portrait: g.portraitArt(c, classID), CutIn: g.cutInArt(c, classID)}
}
