package gui

import (
	"srpg/internal/scenes"
)

func init() { demos["sceneeditops"] = demoSceneEditOps }

// demoSceneEditOps edits the scene of demoSceneEdit: its first named cast member picked at its fourth line, a walk
// added and its cell asked for (frame 30), the cell given and the walk shown (60), their motions listed (90), a
// balloon being typed (120).
func demoSceneEditOps(d *Demo) error {
	if err := demoSceneEdit(d); err != nil {
		return err
	}
	g := d.g
	who := ""
	d.step = func(f int) {
		e := g.sceneEdit
		switch f {
		case 5:
			who = editFirstNamed(g)
			e.sel = who
			segs := g.editSegments()
			g.editSeek(segs[3].ni, segs[3].li)
		case 10:
			g.editAdd("이동 넣음", scenes.Step{Actor: who}, func(at editStepAt) {
				g.editPickCell(who+" 이동할 칸", func(u, v int) { g.editSetStep(at, "Move", []float64{float64(u), float64(v)}) })
			})
			v := g.scene.actors[who]
			x, y := worldToUI(g.editFoot(v.u+3, v.v+1))
			cursorPos = func() (int, int) { return int(x), int(y) }
		case 40:
			v := g.scene.actors[who]
			e.pick.set(int(v.u)+3, int(v.v)+1)
			cursorPos = func() (int, int) { return -1000, -1000 }
		case 70:
			steps := g.editSteps(who)
			at := steps[len(steps)-1]
			g.editAsk(who+"의 동작", g.editMotions(who), func(m string) { g.editSetStep(at, "Play", m) })
		case 100:
			e.choose = nil
			g.editType(who+"의 말풍선", "저기 ", nil)
			e.entry.comp, e.entry.compCaret = "누", len("누")
		}
	}
	return nil
}
