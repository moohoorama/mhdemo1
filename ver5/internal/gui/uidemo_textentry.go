package gui

import (
	"fmt"

	"srpg/internal/session"
)

func init() { demos["textentry"] = demoTextEntry }

// demoTextEntry opens the F12 comment window on the -node walk (a story node) and types a comment into it as the input method would:
// finished syllables, then one still being composed (underlined, the caret after it), then a line break.
func demoTextEntry(d *Demo) error {
	g := d.g
	if d.node == "" {
		return fmt.Errorf("textentry: name a walk's story node with -node")
	}
	g.request(session.Request{Op: "jump", Seed: 1, Node: d.node})
	g.layOutExplore(g.S.View())
	cursorPos = func() (int, int) { return -1000, -1000 }
	d.step = func(f int) {
		switch f {
		case 10:
			g.openFeedback()
		case 20:
			g.fb.entry.insert("장비가 주점에 안 가요. 관우는 수염을 쓸어내리며 고개를 젓는데, 이 줄은 길어서 다음 줄로 넘어간다")
		case 30:
			g.fb.entry.insert("\n두 번째 줄 ")
			g.fb.entry.comp, g.fb.entry.compCaret = "한", len("한")
		}
	}
	return nil
}
