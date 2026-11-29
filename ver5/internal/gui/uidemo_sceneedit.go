package gui

import (
	"fmt"

	"srpg/internal/scenes"

	"srpg/internal/session"
)

func init() { demos["sceneedit"] = demoSceneEdit }

// demoSceneEdit opens the scene editor on the -node story node: paused at its first line with the scene's first
// named cast member picked, then playing from frame 60 on, the camera handed to the edge arrows at frame 200 and
// back to the scene's at 260.
func demoSceneEdit(d *Demo) error {
	g := d.g
	node := d.node
	if node == "" {
		return fmt.Errorf("sceneedit: name a story node with -node")
	}
	if r := g.request(session.Request{Op: "new", Seed: 1, Discard: true}); !r.OK {
		return fmt.Errorf("sceneedit: %s", r.Error)
	}
	if err := storySoFar(g, node); err != nil {
		return err
	}
	cursorPos = func() (int, int) { return -1000, -1000 }
	editCursor = func(*sceneEditor) (int, int) { return -1000, -1000 }
	d.playGame = true
	editGrowWindow = false
	g.openSceneEdit(node, 0)
	d.step = func(f int) {
		e := g.sceneEdit
		if e == nil {
			return
		}
		switch f {
		case 5:
			e.sel = editFirstNamed(g)
		case 60:
			g.editPlay(true)
		case 200:
			e.freeCam, e.camX, e.camY = true, g.camX+120, g.camY+40
		case 260:
			e.freeCam = false
		}
	}
	return nil
}

// editFirstNamed is the first cast member of the scene shown who is no extra.
func editFirstNamed(g *Game) string {
	for _, k := range g.sceneEdit.def(g).CastKeys() {
		if !scenes.Extra(k) {
			return k
		}
	}
	return ""
}
