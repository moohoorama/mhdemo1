package gui

import (
	"srpg/internal/scenes"
)

func init() { demos["sceneeditops"] = demoSceneEditOps }

// demoSceneEditOps edits the scene of demoSceneEdit: 유비 picked at its fourth line, a walk added and its cell asked
// for (frame 30), the cell given and the walk shown (60), his motions listed (90), a balloon being typed (120).
func demoSceneEditOps(d *Demo) error {
	if err := demoSceneEdit(d); err != nil {
		return err
	}
	g := d.g
	d.step = func(f int) {
		e := g.sceneEdit
		switch f {
		case 5:
			e.sel = "유비"
			segs := g.editSegments()
			g.editSeek(segs[3].ni, segs[3].li)
		case 10:
			g.editAdd("이동 넣음", scenes.Step{Actor: "유비"}, func(at editStepAt) {
				g.editPickCell("유비 이동할 칸", func(u, v int) { g.editSetStep(at, "Move", []float64{float64(u), float64(v)}) })
			})
			v := g.scene.actors["유비"]
			x, y := worldToUI(g.editFoot(v.u+3, v.v+1))
			cursorPos = func() (int, int) { return int(x), int(y) }
		case 40:
			v := g.scene.actors["유비"]
			e.pick.set(int(v.u)+3, int(v.v)+1)
			cursorPos = func() (int, int) { return -1000, -1000 }
		case 70:
			steps := g.editSteps("유비")
			at := steps[len(steps)-1]
			g.editAsk("유비의 동작", g.editMotions("유비"), func(m string) { g.editSetStep(at, "Play", m) })
		case 100:
			e.choose = nil
			g.editType("유비의 말풍선", "저기 ", nil)
			e.entry.comp, e.entry.compCaret = "누", len("누")
		}
	}
	return nil
}
