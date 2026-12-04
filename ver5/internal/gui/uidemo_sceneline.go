package gui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
	"srpg/internal/session"
)

func init() { demos["sceneline"] = demoSceneLine }

// sceneLineFrames is how long the sceneline demo shows each node before it goes to the next.
const sceneLineFrames = 60

// demoSceneLine shows story nodes as they stand when their first line comes up (-stage c14-lg01,c17-h19,...): for
// each node in turn it plays that node's scene from its first node with every beat run to its end, then holds the
// picture sceneLineFrames frames. Frame 50 of each hold (-at 50,110,170,...) is the still to check who looks at whom.
func demoSceneLine(d *Demo) error {
	g := d.g
	g.request(session.Request{Op: "new", Seed: 1})
	g.S.Settings.InstantText = true
	base := g.S.Engine.Snapshot()
	nodes := strings.Split(d.stage, ",")
	shown := ""
	d.replace = true
	d.step = func(f int) {
		node := nodes[min(f/sceneLineFrames, len(nodes)-1)]
		if node == shown {
			return
		}
		shown = node
		if err := g.playSceneTo(base, node); err != nil {
			fmt.Println("sceneline:", err)
		}
	}
	d.overlay = func(dst *ebiten.Image) {
		dst.Fill(color.Black)
		if shown == "" {
			return
		}
		o := g.S.View()
		o.Node, o.Dialogue = shown, g.S.Data.Node(shown)
		g.scenario(dst, o)
	}
	return nil
}

// playSceneTo plays the scene that stages node from its first node, every beat to its end, and stops with node's
// first line showing; base is the game it starts each time from.
func (g *Game) playSceneTo(base core.State, node string) error {
	def, _ := g.scenes.For(node)
	if def == nil {
		return fmt.Errorf("node %s is in no scene", node)
	}
	g.scene, g.field = nil, nil
	e, err := core.Restore(g.S.Data, base)
	if err != nil {
		return err
	}
	g.S.Engine = e
	if err := storySoFar(g, def.Nodes[0]); err != nil {
		return err
	}
	for _, id := range def.Nodes {
		n := g.S.Data.Node(id)
		o := g.S.View()
		o.Node, o.Dialogue = id, n
		if g.scene != nil {
			g.scene.node = ""
		}
		if !g.enterScene(o) {
			return fmt.Errorf("scene %s does not open at %s", def.ID, id)
		}
		lines := g.nodeLines(n)
		for i := 0; i <= len(lines); i++ {
			if i == len(lines) && len(def.Line(id, i)) == 0 {
				break
			}
			g.lineIndex = i
			g.startLine(i)
			var speakers []string
			if i < len(lines) {
				speakers = lines[i].speakers
			}
			settleScene(g, speakers)
			if id == node {
				return nil
			}
		}
	}
	return nil
}

// settleScene runs the scene until its beats have played and the camera has come to rest, as a reader would see it
// when the line shows.
func settleScene(g *Game, speakers []string) {
	const dt = 1.0 / 60
	for f := 0; f < 60*60 && (g.sceneBusy() || g.intro != nil); f++ {
		g.uiSeconds += dt
		g.updateScene(dt)
	}
	for range 120 {
		g.uiSeconds += dt
		g.updateScene(dt)
		g.turnToSpeakers(speakers) // as drawSceneMap does each frame
	}
}
