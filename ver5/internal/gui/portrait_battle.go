package gui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
)

// A portrait battle has three layers over the map (docs/todo/portrait-mode.md 6.3): the left corner panel as a strip
// across the top, and across the bottom either the sheet (the HUD's tabs and their content) or, while an officer is
// being ordered, the command bar that covers it. The sheet and the bar are drawn out to the screen's edges; their text
// and buttons stay inside the safe area.

// battleLayers is what the portrait battle layers last drew.
type battleLayers struct {
	top, bottom int             // the map's view: under the strip, over the sheet or the bar as drawn
	target      int             // where the bottom layer's top edge settles
	grip        image.Rectangle // the strip along the sheet's top edge that drags its height
	dragging    bool
	dragOff     int
	body        int  // the content height the player dragged the sheet to; 0 follows the tab
	miniBig     bool // the minimap overlay is enlarged
	seen        string
}

// hudTabsHeight is the sheet's tab row: a row of touch buttons in portrait.
func hudTabsHeight() int {
	if portrait {
		return touchH
	}
	return hudTabsH
}

// battleLayered reports whether the screen is a battle with the layers over its map.
func (g *Game) battleLayered() bool {
	if !portrait || g.S == nil || g.S.Screen != "playing" || g.field == nil || g.scene != nil || g.exploring() || g.reelPlaying() {
		return false
	}
	p := g.S.View().Phase
	return (p == "battle" || p == "result") && g.layers.bottom > g.layers.top+100
}

// battleBias is how far the camera stands below the point it frames on a layered battle screen.
func (g *Game) battleBias() float64 {
	if !g.battleLayered() {
		return 0
	}
	return g.mapBias()
}

// sheetRoom is the tallest the sheet gets: the share of the screen the player's thumb and the map can spare.
func (g *Game) sheetRoom() int {
	return min(int(float64(uiH)*.45), safe.Max.Y-12-g.leftBottom-160)
}

// sheetBodyHeight is the sheet's content height for a tab: the tab's own, the player's drag, or none for the minimap,
// which is an overlay on the map. A landscape panel always takes the tab's.
func (g *Game) sheetBodyHeight(tab string, o core.Observation, room int) int {
	if !portrait {
		return g.hudBodyHeight(tab, o, room)
	}
	switch {
	case tab == "minimap":
		return 0
	case g.layers.body > 0:
		return g.layers.body
	}
	return g.hudBodyHeight(tab, o, room)
}

// sheetWindow is the window the sheet is drawn as: its rim runs off the screen's sides and bottom.
func sheetWindow(r image.Rectangle) image.Rectangle {
	return image.Rect(-8, r.Min.Y, uiW+8, uiH+8)
}

// commandBarH is the command bar's height inside the window: buttons of touchH between paddings.
const commandBarH = cornerPad + touchH + cornerPad

// commandBarTop is the top edge of the command bar, its buttons clear of the gesture edge.
func commandBarTop() int { return safe.Max.Y - 12 - commandBarH }

// commandBarUp reports whether the officer's orders show as the bar over the sheet.
func (g *Game) commandBarUp() bool {
	return portrait && (g.ord.stage == "menu" || g.ord.stage == "sub") && g.ord.actor != "" && !g.busy()
}

// drawCommandBar is the action menu as a row across the bottom: 취소 and the commands of menuItems; a sub list opens
// above it.
func (g *Game) drawCommandBar(dst *ebiten.Image) {
	top := commandBarTop()
	bar := image.Rect(0, top, uiW, uiH)
	g.layers.top, g.layers.bottom, g.layers.target = g.leftBottom, top, top
	g.hudRect = bar
	g.window(dst, sheetWindow(bar))
	g.block(bar)
	g.menuAnim.touch(fmt.Sprintf("%s/%p", g.ord.actor, g.ord.move), g.uiSeconds)
	items := g.menuItems()
	rects := commandBarRects(len(items))
	g.mBtn(dst, rects[0], "취소", false, func() { g.cancel() })
	held := map[string]string{"skill": "병법", "item": "도구"}[g.ord.sub]
	first := true
	for i, it := range items {
		label := it.label
		if it.note != "" {
			label += " " + it.note
		}
		click := it.click
		isHeld := g.ord.stage == "sub" && it.label == held
		if isHeld {
			click = func() { g.ord.stage, g.ord.sub = "menu", "" }
		}
		main := isHeld || g.ord.stage != "sub" && first && click != nil
		if click != nil {
			first = false
		}
		g.mBtn(dst, rects[i+1], label, main, click)
	}
	if g.ord.stage == "sub" {
		g.drawSubMenu(dst, image.Rectangle{})
	} else {
		g.subAnim = panelAnim{}
	}
}

// commandBarRects are the bar's buttons, the cancel narrower, across the safe width.
func commandBarRects(items int) []image.Rectangle {
	total := safe.Dx() - 24 - 2*cornerPad
	units := float64(items) + .75
	unit := float64(total-items*cornerGap) / units
	y0 := commandBarTop() + cornerPad
	x := float64(safe.Min.X + 12 + cornerPad)
	out := make([]image.Rectangle, 0, items+1)
	for i := 0; i <= items; i++ {
		w := unit
		if i == 0 {
			w = unit * .75
		}
		out = append(out, image.Rect(int(x+.5), y0, int(x+w+.5), y0+touchH))
		x += w + cornerGap
	}
	return out
}

// forecastCard is the full-width card the attack forecast takes in portrait: over what stands at the bottom, or under
// the strip when the target or the actor would show behind it.
func (g *Game) forecastCard(ids []string, w, h int) image.Rectangle {
	x := safe.Min.X + 12
	r := image.Rect(x, g.layers.bottom-6-h, x+w, g.layers.bottom-6)
	for _, id := range ids {
		if v := g.vis[id]; v != nil && r.Overlaps(g.unitBox(v)) {
			top := g.layers.top + 24
			return image.Rect(x, top, x+w, top+h)
		}
	}
	return r
}

// miniOverlay is where the minimap shows on the map in portrait: its upper right; a tap enlarges it.
func (g *Game) miniOverlay() image.Rectangle {
	w, h := g.miniSize()
	right, top := safe.Max.X-12, g.leftBottom+10
	return image.Rect(right-int(w)-20, top, right, top+int(h)+20)
}

func (g *Game) drawMiniOverlay(dst *ebiten.Image, o core.Observation) {
	r := g.miniOverlay()
	g.window(dst, r)
	g.drawMinimap(dst, o, float64(r.Min.X+10), float64(r.Min.Y+10))
}

// updateSheetDrag drags the sheet's top edge: up opens it taller, down far enough folds it.
func (g *Game) updateSheetDrag() bool {
	if !portrait || !g.battleLayered() || g.commandBarUp() || g.overlay() != "" || len(g.modals) > 0 || g.input {
		g.layers.dragging = false
		return false
	}
	x, y := cursorPos()
	if mouseJustPressed(ebiten.MouseButtonLeft) && image.Pt(x, y).In(g.layers.grip) && !g.dragging {
		g.layers.dragging, g.layers.dragOff = true, y-g.layers.grip.Min.Y
	}
	if !g.layers.dragging {
		return false
	}
	if !mousePressed(ebiten.MouseButtonLeft) {
		g.layers.dragging = false
		return true
	}
	tabs := hudTabsHeight()
	body := safe.Max.Y - 12 - (y - g.layers.dragOff) - hudGripH - tabs
	switch {
	case body < 40:
		g.infoFolded = true
	default:
		g.infoFolded = false
		g.layers.body = min(body, g.sheetRoom()-hudGripH-tabs)
	}
	return true
}

// keepActorInView moves the camera once when the ordered officer (or the selected one) would stand behind a layer: the
// map's view shrinks with the sheet, and the officer must stay in it.
func (g *Game) keepActorInView() {
	if !g.battleLayered() || g.busy() || g.pan != nil || g.cameraLocked() || g.dragging {
		return
	}
	id := g.ord.actor
	if id == "" {
		id = g.selected
	}
	v := g.vis[id]
	if v == nil {
		g.layers.seen = ""
		return
	}
	key := fmt.Sprint(id, g.ord.stage, g.layers.top, g.layers.target)
	if key == g.layers.seen {
		return
	}
	g.layers.seen = key
	view := g.mapView()
	if b := g.unitBox(v); !b.In(view) {
		g.panTo(g.field.Center(v.u, v.v))
	}
}

// battleHeadRight writes the side to move and the turn on the left panel's head, ending at right.
func (g *Game) battleHeadRight(dst *ebiten.Image, o core.Observation, right, y float64) {
	side := g.armyName(o.Turn, o.Army) + " 차례"
	turn := fmt.Sprintf("%d턴", o.Round)
	if st := g.S.Data.Stages[o.Stage]; st.TurnLimit > 0 {
		turn = fmt.Sprintf("%d/%d턴", o.Round, st.TurnLimit)
	}
	x := right - g.width(turn, 13)
	g.label(dst, turn, x, y+2, 13, muted)
	x -= 8 + g.width(side, 15)
	g.label(dst, side, x, y, 15, g.armyColor(o.Turn, o.Army))
}
