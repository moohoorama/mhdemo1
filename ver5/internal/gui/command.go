package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/replay"
	"srpg/internal/session"
)

// order is the player's command in progress, 조조전 style: pick a unit, move it
// tentatively, then choose an action and its target. The tentative move lives in a
// sandbox engine so it can be taken back; nothing reaches the session until confirmed.
type order struct {
	actor      string
	stage      string // move, menu, sub, target
	sandbox    *core.Engine
	preview    string // the skill whose row the pointer is on, its reach shown on the field
	pending    []core.Command
	sub        string // skill, item
	skillTab   string
	pick       core.Command // the chosen action, Target unset
	moves      []content.Point
	moveCosts  map[content.Point]int
	strike     []content.Point // what the actor strikes from its tentative cell
	attackFrom map[string]content.Point
	armed      hoverCell // touch: the cell tapped once, waiting for a second tap
}

func (o order) hasPendingMove() bool {
	for _, c := range o.pending {
		if c.Kind == "move" {
			return true
		}
	}
	return false
}

// engine is where the order's options are computed: the sandbox after a tentative move.
func (g *Game) engine() *core.Engine {
	if g.ord.sandbox != nil {
		return g.ord.sandbox
	}
	return g.S.Engine
}

// view is what engine shows.
func (g *Game) view() core.Observation {
	if g.ord.sandbox != nil {
		return g.sandboxView.Of(g.ord.sandbox)
	}
	return g.S.View()
}

func (g *Game) unitView(o core.Observation, id string) *core.UnitView {
	for i := range o.UnitViews {
		if o.UnitViews[i].ID == id {
			return &o.UnitViews[i]
		}
	}
	return nil
}

// targetView is the unit whose cell picks command c: its target, or for an 인수 meant for the deputy riding
// with the actor (a character with no unit of its own) the actor itself.
func (g *Game) targetView(o core.Observation, c core.Command) *core.UnitView {
	if c.Kind == "skill" && c.Target == "" && g.S.Data.Skills[c.Skill].TerrainTurns > 0 {
		return &core.UnitView{X: c.X, Y: c.Y}
	}
	if t := g.unitView(o, c.Target); t != nil || c.Kind != "item" {
		return t
	}
	return g.unitView(o, c.Actor)
}

func (g *Game) clearOrder() { g.ord = order{} }

func (g *Game) setMoveOptions(e *core.Engine, actor string) {
	g.ord.moves, g.ord.attackFrom = e.MoveAttackOptions(actor)
	g.ord.moveCosts = e.MoveCosts(actor)
}

// begin starts an order for an ally that can still act.
func (g *Game) begin(u core.UnitView) {
	g.ord = order{actor: u.ID, stage: "move"}
	g.setMoveOptions(g.S.Engine, u.ID)
	if u.Moved {
		g.ord.stage = "menu"
	}
}

// rebuildSandbox replays g.ord.pending onto a fresh snapshot of the real engine.
func (g *Game) rebuildSandbox() {
	if len(g.ord.pending) == 0 {
		g.ord.sandbox = nil
		g.ord.strike = nil
		g.setMoveOptions(g.S.Engine, g.ord.actor)
		return
	}
	sb, err := core.Restore(g.S.Data, g.S.Engine.Snapshot())
	if err != nil {
		g.ord.sandbox, g.ord.pending, g.ord.strike = nil, nil, nil
		g.setMoveOptions(g.S.Engine, g.ord.actor)
		return
	}
	for _, c := range g.ord.pending {
		if _, err := sb.Apply(c); err != nil {
			g.ord.sandbox, g.ord.pending, g.ord.strike = nil, nil, nil
			g.setMoveOptions(g.S.Engine, g.ord.actor)
			return
		}
	}
	g.ord.sandbox = sb
	g.ord.strike = sb.Ranges(g.ord.actor).Strike
	g.setMoveOptions(sb, g.ord.actor)
}

// cancel steps the order back one stage (right click or Esc); dropping the order also
// deselects the actor, as deselecting any other unit does.
func (g *Game) cancel() bool {
	switch g.ord.stage {
	case "target", "sub":
		g.ord.stage, g.ord.sub, g.ord.armed = "menu", "", hoverCell{}
	case "menu":
		if len(g.ord.pending) > 0 {
			last := g.ord.pending[len(g.ord.pending)-1]
			g.ord.pending = g.ord.pending[:len(g.ord.pending)-1]
			g.rebuildSandbox()
			g.player.Skip()
			if last.Kind == "move" {
				g.ord.stage = "move"
			} else if u := g.unitView(g.view(), g.ord.actor); u != nil && u.Moved {
				g.ord.stage = "menu"
			} else {
				g.ord.stage = "move"
			}
			break
		}
		u := g.unitView(g.S.View(), g.ord.actor)
		if u != nil && u.Moved {
			g.clearOrder()
			g.selected = ""
			break
		}
		g.ord.stage = "move"
	case "move":
		if len(g.ord.pending) > 0 {
			g.ord.pending = g.ord.pending[:len(g.ord.pending)-1]
			g.rebuildSandbox()
			g.player.Skip()
			break
		}
		g.clearOrder()
		g.selected = ""
	default:
		return false
	}
	g.sfx("ui-back")
	return true
}

// tentative moves the actor in a sandbox and walks it there.
func (g *Game) tentative(x, y int) {
	c := core.Command{Kind: "move", Actor: g.ord.actor, X: x, Y: y}
	before := g.view()
	sb, err := core.Restore(g.S.Data, g.engine().Snapshot())
	if err != nil {
		g.toast(koreanError(err.Error()), bad)
		return
	}
	r, err := sb.Apply(c)
	if err != nil {
		g.toast(koreanError(err.Error()), bad)
		return
	}
	g.sfx("ok") // the destination is given
	a := replay.New(before, c.Actor)
	a.Add(c, r.Events)
	g.ord.sandbox = sb
	g.ord.pending = append(g.ord.pending, c)
	g.ord.stage, g.ord.armed = "menu", hoverCell{}
	g.ord.strike = sb.Ranges(c.Actor).Strike
	g.player.Play([]*replay.Action{a}, sb.Observe())
}

// tentativePrep applies a Prep skill in the sandbox while keeping the actor selected.
func (g *Game) tentativePrep(c core.Command) {
	before := g.view()
	sb, err := core.Restore(g.S.Data, g.engine().Snapshot())
	if err != nil {
		g.toast(koreanError(err.Error()), bad)
		return
	}
	r, err := sb.Apply(c)
	if err != nil {
		g.toast(koreanError(err.Error()), bad)
		return
	}
	g.sfx("ok")
	a := replay.New(before, c.Actor)
	a.Add(c, r.Events)
	g.ord.sandbox = sb
	g.ord.pending = append(g.ord.pending, c)
	g.ord.sub, g.ord.armed = "", hoverCell{}
	obs := sb.Observe()
	g.ord.strike = sb.Ranges(c.Actor).Strike
	g.setMoveOptions(sb, c.Actor)
	if u := g.unitView(obs, c.Actor); u != nil && u.Moved {
		g.ord.stage = "menu"
	} else {
		g.ord.stage = "move"
	}
	g.player.Play([]*replay.Action{a}, obs)
}

// confirm sends the pending tentative commands followed by the action that completes the unit's turn.
func (g *Game) confirm(c core.Command) {
	if c.Kind == "skill" && g.S.Data.Skills[c.Skill].Prep {
		g.tentativePrep(c)
		return
	}
	g.sfx("ok")
	pending := g.ord.pending
	g.clearOrder()
	for _, pc := range pending {
		if r := g.send(session.Request{Op: "command", Command: pc}); !r.OK {
			return
		}
	}
	if c.Kind == "wait" {
		before := g.S.View()
		if r := g.send(session.Request{Op: "command", Command: c}); r.OK && len(r.Events) > 0 {
			g.replayOne(before, c, r.Events) // what the finished turn set off, such as a duel
		}
		return
	}
	g.request(session.Request{Op: "command", Command: c})
}

// options are the actor's legal commands of the picked kind.
func (g *Game) options(pick core.Command) []core.Command {
	out := []core.Command{}
	for _, c := range g.engine().LegalActions(g.ord.actor).Commands {
		if c.Kind == pick.Kind && c.Skill == pick.Skill && c.Item == pick.Item {
			out = append(out, c)
		}
	}
	return out
}

// arm makes a touch tap on a destination or target only mark it: it reports whether this
// tap was the first, the second on the same cell being the one that commands.
func (g *Game) arm(x, y int) bool {
	if !pointer.used || g.ord.armed == (hoverCell{x, y, true}) {
		return false
	}
	g.ord.armed = hoverCell{x, y, true}
	return true
}

// mapClick handles a left click on the battlefield cell (x, y).
func (g *Game) mapClick(x, y int) {
	o := g.S.View()
	if o.Phase == "deployment" {
		g.deploymentMapClick(x, y)
		return
	}
	var here *core.UnitView
	for i := range o.UnitViews {
		if u := &o.UnitViews[i]; u.HP > 0 && u.X == x && u.Y == y && u.ID != g.ord.actor {
			if g.fogHiddenUnit(o, *u) {
				continue
			}
			here = u
		}
	}
	if g.ord.actor != "" {
		if a := g.unitView(g.view(), g.ord.actor); a != nil && a.X == x && a.Y == y && g.ord.stage != "target" {
			if g.ord.stage == "move" {
				g.ord.stage = "menu"
			}
			return
		}
	}
	switch g.ord.stage {
	case "move":
		if here != nil {
			if p, ok := g.ord.attackFrom[here.ID]; ok {
				if g.arm(x, y) {
					return
				}
				a := g.unitView(o, g.ord.actor)
				if a != nil && (a.X != p.X || a.Y != p.Y) {
					g.tentative(p.X, p.Y)
					if g.ord.stage != "menu" {
						return
					}
				}
				g.ord.pick, g.ord.stage, g.ord.armed = core.Command{Kind: "attack"}, "target", hoverCell{}
				return
			}
		}
		for _, p := range g.ord.moves {
			if p.X == x && p.Y == y {
				if g.arm(x, y) {
					return
				}
				g.tentative(x, y)
				return
			}
		}
	case "target":
		var hits []core.Command
		for _, c := range g.options(g.ord.pick) {
			if t := g.targetView(g.view(), c); t != nil && t.X == x && t.Y == y {
				hits = append(hits, c)
			}
		}
		if len(hits) > 0 {
			if g.arm(x, y) {
				return
			}
			g.confirm(hits[0])
			return
		}
		g.cancel() // a cell that is not a target steps back, like a click outside the menu
		return
	case "menu", "sub":
		g.cancel()
		return
	}
	g.clearOrder()
	if here == nil {
		g.selected = ""
		if portrait {
			g.layers.tileCell = hoverCell{x, y, true}
			g.layers.dockMode = ""
		}
		return
	}
	if portrait {
		g.layers.tileCell = hoverCell{}
		g.layers.dockMode = ""
	}
	g.selected = here.ID
	if here.Faction == "ally" && !here.AI && o.Turn == "ally" && !here.Done {
		g.begin(*here)
	}
}

type menuItem struct {
	label string
	click func()
}

// entry is an action-menu line with the explanation shown while it is hovered.
type entry struct {
	menuItem
	help  string
	icon  string // line icon of a main command
	note  string // right-aligned: › for a sub-list, a cost or a count
	skill string // the skill a row of the skill list uses
	tip   string // shown beside the panel while the pointer rests on the row, for a row that cannot be used now
}

// menuItems is the action menu: actions that are unavailable stay listed, greyed out.
// Duels are not a command: they start when the paired officers attack each other.
func (g *Game) menuItems() []entry {
	legal := g.engine().LegalActions(g.ord.actor).Commands
	has := map[string]bool{}
	for _, c := range legal {
		has[c.Kind] = true
	}
	pick := func(kind string) func() {
		if !has[kind] {
			return nil
		}
		return func() { g.ord.pick, g.ord.stage = core.Command{Kind: kind}, "target" }
	}
	sub := func(kind string) func() {
		if !has[kind] {
			return nil
		}
		return func() { g.ord.sub, g.ord.stage = kind, "sub" }
	}
	attack := "무기로 공격합니다. 정해진 상대와 맞붙으면 일기토가 벌어집니다."
	if a := g.unitView(g.view(), g.ord.actor); a != nil {
		lo, hi := g.engine().AttackRange(a.ID)
		attack = fmt.Sprintf("무기로 공격합니다(사거리 %d–%d).\n정해진 상대와 맞붙으면 일기토가 벌어집니다.", lo, hi)
	}
	return []entry{
		{menuItem{"공격", pick("attack")}, attack, "attack", "", "", ""},
		{menuItem{"병법", sub("skill")}, "병법치를 써서 병법을 사용합니다.", "skill", "›", "", ""},
		{menuItem{"도구", sub("item")}, "군량·병법단 등 도구를 자신이나 인접 부대에 씁니다.", "item", "›", "", ""},
		{menuItem{"대기", func() { g.confirm(core.Command{Kind: "wait", Actor: g.ord.actor}) }}, "이번 턴 행동을 마칩니다.", "wait", "", "", ""},
	}
}

// subItems lists skills, items or traits; each opens targeting or runs at once.
func (g *Game) subItems() []entry {
	e := g.engine()
	legal := e.LegalActions(g.ord.actor).Commands
	o := g.view()
	u := g.unitView(o, g.ord.actor)
	out := []entry{}
	switch g.ord.sub {
	case "skill":
		ok := map[string]bool{}
		for _, c := range legal {
			if c.Kind == "skill" {
				ok[c.Skill] = true
			}
		}
		ids := append([]string(nil), u.Skills...)
		sort.SliceStable(ids, func(i, j int) bool { return g.S.Data.Skills[ids[i]].Cost < g.S.Data.Skills[ids[j]].Cost })
		for _, id := range ids {
			s := g.S.Data.Skills[id]
			if skillCategory(s) != g.ord.skillTab {
				continue
			}
			var click func()
			if ok[id] {
				pick := core.Command{Kind: "skill", Skill: id}
				click = func() {
					if s.Mode == content.ModeSelf {
						g.confirm(g.options(pick)[0])
						return
					}
					g.ord.pick, g.ord.stage = pick, "target"
				}
			}
			help := g.skillHelp(id, u)
			if click == nil && u.MP < s.Cost {
				help = "병법치가 모자랍니다.\n" + help
			}
			out = append(out, entry{menuItem: menuItem{s.Name, click}, help: help, note: fmt.Sprint(s.Cost), skill: id})
		}
	case "item":
		ok := map[string]bool{}
		for _, c := range legal {
			if c.Kind == "item" {
				ok[c.Item] = true
			}
		}
		for _, id := range sorted(o.Inventory) {
			if o.Inventory[id] < 1 {
				continue
			}
			pick := core.Command{Kind: "item", Item: id}
			it := entry{help: g.itemHelp(id), note: fmt.Sprintf("×%d", o.Inventory[id])}
			it.label = g.itemName(id)
			switch {
			case g.S.Data.Items[id].Effect == content.ItemPromote || g.S.Data.Items[id].Effect == content.ItemLearnTrait: // seals and manuals are used off the field
				it.help, it.tip = insuInBattle+"\n"+g.S.Data.Items[id].Desc, insuInBattle
			case ok[id]:
				it.click = func() { g.ord.pick, g.ord.stage = pick, "target" }
			}
			out = append(out, it)
		}
	}
	if len(out) == 0 {
		out = append(out, entry{menuItem: menuItem{"(없음)", nil}})
	}
	return out
}

func skillCategory(s content.Skill) string {
	switch {
	case s.Kind == content.KindPhysical || s.Tab == content.TabMartial:
		return "무예"
	case s.Kind == "magic":
		return "공격"
	case s.Kind == "status":
		return "계략"
	case s.Kind == "heal":
		return "회복"
	case s.Kind == "buff":
		return "강화"
	default:
		return "진법"
	}
}

// drawMenu draws the action menu (and an open sub-list) beside the acting unit.
func (g *Game) drawMenu(dst *ebiten.Image) {
	if g.ord.stage != "menu" && g.ord.stage != "sub" || g.busy() || portrait { // a portrait screen has the command bar
		return
	}
	v := g.vis[g.ord.actor]
	if v == nil {
		return
	}
	cx, cy := g.field.Center(v.u, v.v)
	sx, sy := worldToUI(g.toScreen(cx, cy-v.lift))
	g.drawMenuAt(dst, sx, sy)
}

func (g *Game) drawMenuAt(dst *ebiten.Image, sx, sy float64) {
	x := int(sx + 16*g.zoom)
	g.menuAnim.touch(fmt.Sprintf("%s/%d", g.ord.actor, len(g.ord.pending)), g.uiSeconds)
	help := ""
	held := map[string]int{"skill": 1, "item": 2}[g.ord.sub]
	if g.ord.stage != "sub" {
		held = -1
	}
	r := g.drawPanel(dst, panelSpec{items: g.menuItems(), x: x, y: int(sy) - 110, w: 112, gauge: -1, anim: &g.menuAnim, hoveredOut: &help, held: held})
	if g.ord.stage == "sub" {
		g.drawSubMenu(dst, r)
	} else {
		g.subAnim = panelAnim{}
	}
	if g.ord.stage != "sub" { // the skill and item panels open below the menu, over where it would stand
		g.label(dst, "우클릭/Esc: 취소", float64(r.Min.X), float64(r.Max.Y+4), 12, muted)
	}
	if help != "" && g.ord.stage == "menu" {
		g.tooltip(dst, help, r.Max.X+6, r.Min.Y)
	}
}

// drawSubMenu draws the skill or item list the menu opened, beside the menu panel r; a portrait screen lays it across
// the width above the command bar, where r is empty.
func (g *Game) drawSubMenu(dst *ebiten.Image, r image.Rectangle) {
	key := g.ord.actor + "/" + g.ord.stage
	{
		g.subAnim.touch(key+"/"+g.ord.sub, g.uiSeconds)
		tabWidth := 0
		var tabs []entry
		if g.ord.sub == "skill" {
			present := map[string]bool{}
			if u := g.unitView(g.view(), g.ord.actor); u != nil {
				for _, id := range u.Skills {
					present[skillCategory(g.S.Data.Skills[id])] = true
				}
			}
			if !present[g.ord.skillTab] {
				g.ord.skillTab = ""
			}
			for _, name := range []string{"무예", "공격", "계략", "회복", "강화", "진법"} {
				if !present[name] {
					continue
				}
				if g.ord.skillTab == "" {
					g.ord.skillTab = name
				}
				category := name
				tabs = append(tabs, entry{menuItem: menuItem{name, func() { g.ord.skillTab = category }}, icon: "skill"})
			}
			if len(tabs) > 0 {
				tabWidth = 76
			}
		}
		spec := panelSpec{items: g.subItems(), x: r.Max.X + 4 + tabWidth, y: r.Min.Y + 32, w: 230, gauge: -1, descLines: 3, anim: &g.subAnim, held: -1}
		if tabWidth > 0 {
			spec.minRows = len(tabs)
		}
		if portrait {
			b := g.panelBounds()
			spec.x, spec.y, spec.w = b.Min.X+tabWidth, b.Max.Y, b.Dx()-tabWidth
		}
		if spec.x+spec.w > g.panelBounds().Max.X {
			spec.x = r.Min.X - 4 - spec.w // no room on the right: open to the left
		}
		if u := g.unitView(g.view(), g.ord.actor); u != nil && g.ord.sub == "skill" {
			spec.header = fmt.Sprintf("병법치 %d / %d", u.MP, u.Stats.MaxMP)
			spec.gauge = float64(u.MP) / float64(max(1, u.Stats.MaxMP))
		} else {
			spec.header = "도구"
		}
		tip, hover := "", -1
		spec.tipOut, spec.hoverOut = &tip, &hover
		if tabWidth > 0 {
			bounds := g.panelBounds()
			spec.x = max(bounds.Min.X+tabWidth, min(bounds.Max.X-spec.w, spec.x))
			tabSpec := panelSpec{items: tabs, x: spec.x - tabWidth, y: spec.y, w: tabWidth, gauge: -1, anim: &g.subAnim, held: -1, minRows: max(len(tabs), len(spec.items))}
			for i, tab := range tabs {
				if tab.label == g.ord.skillTab {
					tabSpec.held = i
				}
			}
			// Both panels share their top edge even when the list is taller.
			h := max(g.panelHeight(spec), g.panelHeight(tabSpec))
			spec.y = max(bounds.Min.Y, min(bounds.Max.Y-h, spec.y))
			tabSpec.y = spec.y
			g.drawPanel(dst, tabSpec)
		}
		sr := g.drawPanel(dst, spec)
		g.ord.preview = ""
		if g.ord.sub == "skill" && hover >= 0 {
			g.ord.preview = spec.items[hover].skill
		}
		if tip != "" && !portrait {
			g.tooltip(dst, tip, sr.Max.X+6, sr.Min.Y)
		}
	}
}

// marks are the cells tinted on the field for the current order or selection.
func (g *Game) marks(o core.Observation) []Highlight {
	out := g.orderMarks(o)
	if a := g.ord.armed; a.ok && (g.ord.stage == "move" || g.ord.stage == "target") {
		out = append(out, Highlight{a.x, a.y, color.RGBA{255, 235, 140, 170}})
	}
	return out
}

func (g *Game) orderMarks(o core.Observation) []Highlight {
	if o.Phase == "deployment" {
		return g.deploymentMarks()
	}
	out := []Highlight{}
	add := func(p content.Point, c color.RGBA) { out = append(out, Highlight{p.X, p.Y, c}) }
	if g.threatAll {
		for _, p := range g.threatUnion(o) {
			add(p, color.RGBA{235, 40, 30, 92})
		}
	}
	if sel := g.unitView(o, g.selected); sel != nil && sel.HP > 0 && g.ord.actor == "" {
		g.rangeMarks(sel.ID, add)
		add(content.Point{X: sel.X, Y: sel.Y}, color.RGBA{255, 214, 96, 150})
	}
	if g.busy() || g.ord.actor == "" {
		return out
	}
	e := g.engine()
	eo := g.view()
	a := g.unitView(eo, g.ord.actor)
	if a == nil {
		return out
	}
	switch g.ord.stage {
	case "move":
		for _, p := range g.ord.moves {
			add(p, moveWaveColor(g.moveCellColor(e, a.ID, p), g.ord.moveCosts[p], g.uiSeconds))
		}
		for _, u := range o.UnitViews {
			if _, ok := g.ord.attackFrom[u.ID]; ok {
				add(content.Point{X: u.X, Y: u.Y}, color.RGBA{240, 70, 50, 150})
			}
		}
	case "sub":
		if id := g.ord.preview; id != "" {
			for _, p := range g.skillReach(e, a.ID, id) {
				add(p, color.RGBA{230, 90, 60, 60})
			}
		}
	case "target":
		pick := g.ord.pick
		pick.Actor = a.ID
		for _, p := range e.ActionCells(pick) {
			if g.field.Inside(p.X, p.Y) && g.field.Tile(p.X, p.Y) != '~' {
				add(p, color.RGBA{230, 90, 60, 60})
			}
		}
		for _, c := range g.options(g.ord.pick) {
			if t := g.targetView(eo, c); t != nil {
				add(content.Point{X: t.X, Y: t.Y}, color.RGBA{240, 70, 50, 150})
			}
		}
		for _, p := range g.areaMarks(e, eo, *a) {
			add(p.cell, p.color)
		}
	}
	add(content.Point{X: a.X, Y: a.Y}, color.RGBA{255, 214, 96, 150})
	return out
}

// skillReach is the cells a skill picked from the list could be aimed at: the actor's own cell for a self skill.
func (g *Game) skillReach(e *core.Engine, actor, skill string) []content.Point {
	if g.S.Data.Skills[skill].Mode == content.ModeSelf {
		if a := g.unitView(g.view(), actor); a != nil {
			return []content.Point{{X: a.X, Y: a.Y}}
		}
		return nil
	}
	var out []content.Point
	for _, p := range e.ActionCells(core.Command{Kind: "skill", Skill: skill, Actor: actor}) {
		if g.field.Inside(p.X, p.Y) && g.field.Tile(p.X, p.Y) != '~' {
			out = append(out, p)
		}
	}
	return out
}

func containsCell(cells []content.Point, x, y int) bool {
	for _, p := range cells {
		if p.X == x && p.Y == y {
			return true
		}
	}
	return false
}

type areaMark struct {
	cell  content.Point
	color color.RGBA
}

// areaMarks tints the cells the picked skill covers around the cell under the cursor: the
// 3x3 of a square, the cross, the line from the caster toward the target; units it hits are
// tinted stronger (the core's preview names them).
func (g *Game) areaMarks(e *core.Engine, o core.Observation, a core.UnitView) []areaMark {
	if !g.hover.ok || g.ord.pick.Kind != "skill" {
		return nil
	}
	var c *core.Command
	for _, opt := range g.options(g.ord.pick) {
		if t := g.targetView(o, opt); t != nil && t.X == g.hover.x && t.Y == g.hover.y {
			cmd := opt
			c = &cmd
		}
	}
	if c == nil {
		return nil
	}
	s := g.S.Data.Skills[c.Skill]
	shape := e.SkillShape(c.Actor, c.Skill)
	hx, hy := g.hover.x, g.hover.y
	var cells []content.Point
	switch shape {
	case content.ShapeSquare:
		for y := hy - 1; y <= hy+1; y++ {
			for x := hx - 1; x <= hx+1; x++ {
				cells = append(cells, content.Point{X: x, Y: y})
			}
		}
	case content.ShapeCross:
		cells = []content.Point{{X: hx, Y: hy}, {X: hx + 1, Y: hy}, {X: hx - 1, Y: hy}, {X: hx, Y: hy + 1}, {X: hx, Y: hy - 1}}
	case content.ShapeLine:
		dx, dy := sign(hx-a.X), 0
		if abs(hy-a.Y) > abs(hx-a.X) {
			dx, dy = 0, sign(hy-a.Y)
		}
		for i := 1; i <= s.Length; i++ {
			cells = append(cells, content.Point{X: a.X + dx*i, Y: a.Y + dy*i})
		}
	}
	out := []areaMark{}
	for _, p := range cells {
		if g.field.Inside(p.X, p.Y) {
			out = append(out, areaMark{p, color.RGBA{255, 170, 60, 90}})
		}
	}
	if p, err := e.Preview(*c); err == nil {
		for _, id := range p.Targets {
			if t := g.unitView(o, id); t != nil {
				out = append(out, areaMark{content.Point{X: t.X, Y: t.Y}, color.RGBA{255, 120, 40, 140}})
			}
		}
	}
	return out
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// terrainMoveColor maps a unit's terrain factor percentage to a move-tile tint.
func terrainMoveColor(factor int) color.RGBA {
	switch {
	case factor < 80:
		return color.RGBA{220, 60, 50, 115} // 빨강
	case factor < 90:
		return color.RGBA{235, 130, 45, 115} // 주황
	case factor < 100:
		return color.RGBA{230, 200, 55, 115} // 노랑
	case factor < 110:
		return color.RGBA{145, 215, 70, 115} // 연두
	case factor < 120:
		return color.RGBA{55, 190, 90, 115} // 초록
	default:
		return color.RGBA{60, 140, 235, 115} // 파랑
	}
}

func (g *Game) moveCellColor(e *core.Engine, id string, p content.Point) color.RGBA {
	if t, ok := e.Terrain(id, p.X, p.Y); ok {
		return terrainMoveColor(int(math.Round(t.Factor * 100)))
	}
	return terrainMoveColor(100)
}

// moveWaveColor applies a subtle 1-second sinusoidal brightness wave that ripples
// outward from the acting unit by movement cost without dimming tiles into looking impassable.
func moveWaveColor(base color.RGBA, cost int, seconds float64) color.RGBA {
	const (
		cycleFrames = 60.0 // 1 second at 60 fps
		costPhase   = 8.0  // frames of phase lag per movement cost (outward ripple)
	)
	frame := seconds * 60.0
	wave := math.Sin((frame - float64(cost)*costPhase) / cycleFrames * 2 * math.Pi)
	mul := 1.0 + 0.09*wave
	return color.RGBA{
		R: clampByte(math.Round(float64(base.R) * mul)),
		G: clampByte(math.Round(float64(base.G) * mul)),
		B: clampByte(math.Round(float64(base.B) * mul)),
		A: clampByte(math.Round(float64(base.A) + 10*wave)),
	}
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// rangeMarks tints what a unit not under orders can do next time it acts: terrain-tinted where it can move, red where it
// can strike from there, violet where only its stratagems reach.
func (g *Game) rangeMarks(id string, add func(content.Point, color.RGBA)) {
	r := g.ranges(id)
	done := map[content.Point]bool{}
	for _, p := range r.Move {
		if !done[p] {
			done[p] = true
			add(p, g.moveCellColor(g.S.Engine, id, p))
		}
	}
	for _, layer := range []struct {
		cells []content.Point
		c     color.RGBA
	}{{r.Attack, color.RGBA{240, 60, 30, 100}}, {r.Spell, color.RGBA{150, 80, 230, 100}}} {
		for _, p := range layer.cells {
			if !done[p] {
				done[p] = true
				add(p, layer.c)
			}
		}
	}
}

// rangeBorder is what the unit picked, or the unit under orders before it picks an action, strikes from
// where it stands, to ring in red. The blue fill of an order is where the unit can move.
func (g *Game) rangeBorder(o core.Observation) []content.Point {
	if g.busy() || o.Phase != "battle" {
		return nil
	}
	if g.ord.actor != "" {
		switch {
		case g.ord.stage != "move" && g.ord.stage != "menu":
			return nil
		case g.ord.sandbox != nil:
			return g.ord.strike
		}
		return g.ranges(g.ord.actor).Strike
	}
	if sel := g.unitView(o, g.selected); sel != nil && sel.HP > 0 {
		return g.ranges(sel.ID).Strike
	}
	return nil
}

func (g *Game) ranges(id string) core.Ranges {
	key := fmt.Sprint(g.S.View().Revision, id)
	if r, ok := g.threats[key]; ok {
		return r
	}
	if len(g.threats) > 64 {
		g.threats = map[string]core.Ranges{}
	}
	r := g.S.Engine.Ranges(id)
	g.threats[key] = r
	return r
}

func (g *Game) threatUnion(o core.Observation) []content.Point {
	set := map[content.Point]bool{}
	for _, u := range o.UnitViews {
		if u.Faction != "ally" && u.HP > 0 && !g.fogHiddenUnit(o, u) {
			r := g.ranges(u.ID)
			for _, p := range append(r.Attack, r.Spell...) {
				if !g.fogHiddenCell(o, p.X, p.Y) {
					set[p] = true
				}
			}
		}
	}
	out := make([]content.Point, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Y*1000+out[i].X < out[j].Y*1000+out[j].X })
	return out
}

// forecast shows the expected outcome when the cursor is on a valid target: each side's
// 병력, 병법치 and 경험치 after a normal and a critical blow, and the odds. The panel sits
// beside the target, clear of every unit, and never takes the cursor from the map.
func (g *Game) forecast(dst *ebiten.Image) {
	if portrait || g.ord.stage != "target" || !g.hover.ok || g.busy() {
		return
	}
	e := g.engine()
	o := g.view()
	var c *core.Command
	for _, opt := range g.options(g.ord.pick) {
		if t := g.unitView(o, opt.Target); t != nil && t.X == g.hover.x && t.Y == g.hover.y {
			cmd := opt
			c = &cmd
		}
	}
	if c == nil {
		return
	}
	p, err := e.Preview(*c)
	if err != nil {
		return
	}
	a, t := g.unitView(o, c.Actor), g.unitView(o, c.Target)
	counter := e.CounterDamage(*c) * 2 / 3 // CounterDamage's maximum includes the critical blow
	// only the aimed target's own share: a splash or pierce adds the others' damage to MaxDamage
	dmg, crit := p.Damage[t.ID], p.CritDamage[t.ID]
	lines := []string{}
	switch {
	case dmg >= t.HP:
		lines = append(lines, "격파!")
	case crit >= t.HP:
		lines = append(lines, "치명타 시 격파!")
	}
	if p.Effect != "" && p.MaxDamage == 0 && p.Healing == 0 {
		if effect := statusLabels[p.Effect]; effect != "" {
			lines = append(lines, "효과: "+effect)
		}
	}
	if len(p.Targets) > 1 {
		lines = append(lines, "대상 "+strings.Join(names(g, p.Targets), " · "))
	}
	self := t.ID == a.ID
	hostile := t.Faction != a.Faction
	w, h := 336, 58+len(lines)*18
	if portrait {
		w = safe.Dx() - 24
	}
	h += sideHeight(a)
	if !self {
		h += sideHeight(t) + 34
		if hostile {
			h += 70
		}
	}
	var r image.Rectangle
	if portrait {
		r = g.forecastCard([]string{t.ID, a.ID}, w, h)
	} else {
		r = g.besideTarget(o, t, w, h)
	}
	title := map[string]string{"attack": "공격", "skill": g.skillName(c.Skill), "item": g.itemName(c.Item)}[c.Kind]
	g.titled(dst, r, title)
	x, y := r.Min.X+16, r.Min.Y+18
	odds := fmt.Sprintf("명중 %.0f%%", p.Hit)
	if c.Kind == "item" {
		odds = "효과 확정"
	} else {
		odds += fmt.Sprintf("     치명 %.0f%%     2회 %.0f%%", p.Crit, p.Double)
	}
	if self {
		y = g.side(dst, a, x, y, sideChange{hp: [2]int{p.Healing, p.Healing}, mp: p.MPRecovery - p.Cost, xp: [2]int{p.XP, p.CritXP}})
		rect(dst, float32(x), float32(y+3), float32(w-32), 1, goldDim)
		g.label(dst, odds, float64(x), float64(y+8), 16, gold)
	} else {
		if hostile {
			g.label(dst, "공격", float64(x), float64(y), 14, gold)
			y += 22
		}
		y = g.side(dst, t, x, y, sideChange{hp: [2]int{p.Healing - dmg, p.Healing - crit}, mp: p.MPRecovery})
		g.label(dst, odds, float64(x), float64(y+4), 16, gold)
		y += 26
		rect(dst, float32(x), float32(y+3), float32(w-32), 1, goldDim)
		back := [2]int{-counter, -counter}
		if dmg >= t.HP {
			back[0] = 0
		}
		if crit >= t.HP {
			back[1] = 0
		}
		if hostile {
			label := "반격 불가"
			if _, _, _, ok := e.CounterOdds(*c); ok {
				label = "반격 · 적 생존 시"
			}
			g.label(dst, label, float64(x), float64(y+8), 14, gold)
			y += 22
		}
		y = g.side(dst, a, x, y+8, sideChange{hp: back, mp: -p.Cost, xp: [2]int{p.XP, p.CritXP}})
		if hit, critical, double, ok := e.CounterOdds(*c); hostile && ok {
			g.label(dst, fmt.Sprintf("명중 %.0f%%   치명 %.0f%%   2회 %.0f%%", hit, critical, double), float64(x), float64(y+4), 14, gold)
			y += 26
		}
		rect(dst, float32(x), float32(y+3), float32(w-32), 1, goldDim)
	}
	g.label(dst, strings.Join(lines, "\n"), float64(x), float64(y+34), 12, ink)
}

// sideChange is what an action does to one unit: 병력 after a normal and a critical
// blow, 병법치, and raw experience after a normal and a critical blow.
type sideChange struct {
	hp [2]int
	mp int
	xp [2]int
}

func sideHeight(u *core.UnitView) int {
	if u.Faction == "ally" {
		return 84
	}
	return 64
}

// side is one unit's half of the forecast: name, level and gauges with the change marked.
// It returns the y below it.
func (g *Game) side(dst *ebiten.Image, u *core.UnitView, x, y int, ch sideChange) int {
	team := color.NRGBA{R: 120, G: 180, B: 240, A: 255}
	if u.Faction == "enemy" {
		team = bad
	} else if u.Faction == "third" {
		team = color.NRGBA{R: 245, G: 166, B: 54, A: 255}
	}
	g.label(dst, u.Name, float64(x), float64(y), 16, team)
	lv, def := fmt.Sprintf("Lv%d  ", u.Level), ""
	if u.Faction == "ally" && !u.AI {
		def = u.Def
	}
	g.label(dst, lv, float64(x)+g.width(u.Name, 16)+8, float64(y+3), 12, muted)
	g.classRank(dst, def, u.Class, u.Level, "", float64(x)+g.width(u.Name, 16)+8+g.width(lv, 12), float64(y+3), 12, muted)
	y += 26
	clamp := func(v, hi int) int { return max(0, min(hi, v)) }
	hp := u.Stats.MaxHP
	g.gauge(dst, x, y, "병력", u.HP, clamp(u.HP+ch.hp[0], hp), clamp(u.HP+ch.hp[1], hp), hp, hpColor(float64(u.HP)/float64(max(1, hp))), "")
	mp := max(0, u.MP+ch.mp) // a drink may pour past the max
	g.gauge(dst, x, y+20, "병법치", u.MP, mp, mp, u.Stats.MaxMP, mpColor(max(u.MP, mp), u.Stats.MaxMP, g.uiSeconds), "")
	if u.Faction == "ally" {
		now := int(u.XPProgress)
		gain := func(n int) int { return now + n*100/max(1, u.XPRequired) }
		g.gauge(dst, x, y+40, "경험치", now, gain(ch.xp[0]), gain(ch.xp[1]), 100, xpC, "LV UP")
		return y + 58
	}
	return y + 38
}

// gauge draws one forecast bar: the value now and after a normal and a critical blow.
// Losses are red (the extra a critical blow takes darker), gains pale. full replaces a
// value that reaches maxV (a level up).
func (g *Game) gauge(dst *ebiten.Image, x, y int, name string, now, normal, crit, maxV int, c color.NRGBA, full string) {
	g.label(dst, name, float64(x), float64(y-3), 12, muted)
	bx, bw := float32(x+48), float32(120)
	at := func(v int) float32 { return bx + 1 + (bw-2)*float32(min(v, maxV))/float32(max(1, maxV)) }
	span := func(from, to int, c color.Color) {
		if to < from {
			from, to = to, from
		}
		rect(dst, at(from), float32(y+1), at(to)-at(from), 8, c)
	}
	bar(dst, bx, float32(y), bw, 10, float64(min(now, normal, crit))/float64(max(1, maxV)), c)
	if crit < normal {
		span(crit, normal, color.NRGBA{R: 150, G: 30, B: 24, A: 255})
	}
	if normal < now {
		span(normal, now, color.NRGBA{R: 240, G: 70, B: 50, A: 255})
	}
	if normal > now {
		span(now, normal, color.NRGBA{R: 200, G: 245, B: 170, A: 255})
	}
	if crit > normal {
		span(normal, crit, color.NRGBA{R: 255, G: 250, B: 210, A: 255})
	}
	show := func(v int) string {
		if full != "" && v >= maxV {
			return full
		}
		return fmt.Sprint(v)
	}
	s, col := fmt.Sprintf("%d / %d", now, maxV), ink
	if full != "" {
		s = fmt.Sprint(now)
	}
	if normal != now || crit != now {
		s, col = show(now)+" → "+show(normal), gold
		if crit != normal {
			s += "  (치명 " + show(crit) + ")"
		}
	}
	g.label(dst, s, float64(bx+bw+8), float64(y-3), 12, col)
}

// unitBox is the area a unit's sprite covers on screen, in UI px.
func (g *Game) unitBox(v *unitVis) image.Rectangle {
	cx, cy := g.field.Center(v.u, v.v)
	sx, sy := worldToUI(g.toScreen(cx, cy-v.lift))
	k := g.zoom * worldPx / uiPx
	half, top := 16*K*k, (v.top+8)*k
	return image.Rect(int(sx-half), int(sy-top), int(sx+half), int(sy+8*K*k))
}

// besideTarget places a w×h panel to the right of the target, else to its left, moving
// it up or down until it covers no unit; failing that, no unit but the HUD may be covered.
func (g *Game) besideTarget(o core.Observation, t *core.UnitView, w, h int) image.Rectangle {
	boxes := []image.Rectangle{}
	for _, u := range o.UnitViews {
		if v := g.vis[u.ID]; v != nil && u.HP > 0 {
			boxes = append(boxes, g.unitBox(v))
		}
	}
	tb := image.Rect(uiW/2, uiH/2, uiW/2, uiH/2)
	if v := g.vis[t.ID]; v != nil {
		tb = g.unitBox(v)
	}
	const gap = 10
	clear := func(r image.Rectangle, avoid []image.Rectangle) bool {
		for _, b := range avoid {
			if r.Overlaps(b) {
				return false
			}
		}
		return true
	}
	mid := (tb.Min.Y+tb.Max.Y)/2 - h/2
	for _, hud := range []bool{false, true} {
		avoid := boxes
		if !hud {
			avoid = append(append([]image.Rectangle{}, boxes...), g.blocks...)
		}
		for dy := 0; dy <= uiH; dy += 24 {
			for _, y := range []int{mid - dy, mid + dy} {
				y = max(48, min(uiH-h-8, y))
				for _, x := range []int{tb.Max.X + gap, tb.Min.X - gap - w} {
					if r := image.Rect(x, y, x+w, y+h); x >= 8 && x+w <= uiW-8 && clear(r, avoid) {
						return r
					}
				}
			}
		}
	}
	x := tb.Max.X + gap
	if x+w > uiW-8 {
		x = tb.Min.X - gap - w
	}
	x = max(8, min(uiW-w-8, x))
	y := max(48, min(uiH-h-8, mid))
	return image.Rect(x, y, x+w, y+h)
}

func names(g *Game, ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = g.name(id)
	}
	return out
}
