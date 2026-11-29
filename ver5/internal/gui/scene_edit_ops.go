package gui

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"

	"srpg/internal/scenes"
)

// The scene editor's changes: each goes through editChange, which keeps the scene as it was for 되돌리기 and plays
// the line shown again from its start, so the change is seen at once.

// editPickCell is a cell to be clicked on the story screen for a step or the cast.
type editPickCell struct {
	label string
	set   func(u, v int)
}

// editChoice is a list to choose one from, shown in the side panel.
type editChoice struct {
	title string
	opts  []string
	names map[string]string // the option as shown, when it is not its own name
	set   func(string)
}

// editChange changes the scene shown through fn, undoably, and shows the line again.
func (g *Game) editChange(what string, fn func(def *scenes.Scene)) {
	e := g.sceneEdit
	def := e.def(g)
	if def == nil {
		return
	}
	e.undo = append(e.undo, def.Clone())
	e.redo = nil
	fn(def)
	e.dirty = true
	g.editReplay()
	g.editSay(false, "%s", what)
}

// editReplay plays the line shown again from its start.
func (g *Game) editReplay() {
	e := g.sceneEdit
	li, playing := g.lineIndex, e.playing
	g.editSeek(e.ni, li)
	e.playing = playing
}

func (g *Game) editUndo() {
	e := g.sceneEdit
	if len(e.undo) == 0 {
		return
	}
	e.redo = append(e.redo, e.def(g).Clone())
	prev := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	g.scenes.Replace(prev)
	e.dirty = true
	g.editReplay()
	g.editSay(false, "되돌림")
}

func (g *Game) editRedo() {
	e := g.sceneEdit
	if len(e.redo) == 0 {
		return
	}
	e.undo = append(e.undo, e.def(g).Clone())
	next := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	g.scenes.Replace(next)
	e.dirty = true
	g.editReplay()
	g.editSay(false, "다시 함")
}

// editSave checks the scene and writes its file; a scene the checks find wrong is not written.
func (g *Game) editSave() {
	e := g.sceneEdit
	def := e.def(g)
	if def == nil || !e.dirty {
		return
	}
	tidy(def)
	if errs := g.checkScene(def); len(errs) > 0 {
		g.editSay(true, "저장 못 함: %s", errs[0])
		return
	}
	if err := g.scenes.Save(def.File); err != nil {
		g.editSay(true, "저장 못 함: %v", err)
		return
	}
	e.dirty = false
	e.stamps = g.editStamps() // the file just written is no change from outside
	g.editSay(false, "저장함: %s", filepath.Base(def.File))
}

// editRevert throws the changes away and reads the scene files again.
func (g *Game) editRevert() {
	e := g.sceneEdit
	b, err := scenes.Load(filepath.Join(g.root, "assets", "scenes"))
	if err != nil {
		g.editSay(true, "다시 읽기 실패: %v", err)
		return
	}
	g.scenes = b
	e.dirty, e.undo, e.redo = false, nil, nil
	e.stamps = g.editStamps()
	g.editReplay()
	g.editSay(false, "파일대로 되돌림")
}

// tidy drops the empty groups and the empty lines at the end of each node's beats, and nodes left with none.
func tidy(def *scenes.Scene) {
	for node, lines := range def.Beats {
		for li, line := range lines {
			lines[li] = slices.DeleteFunc(line, func(g []scenes.Step) bool { return len(g) == 0 })
		}
		for len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
			lines = lines[:len(lines)-1]
		}
		if len(lines) == 0 {
			delete(def.Beats, node)
		} else {
			def.Beats[node] = lines
		}
	}
}

// editStepAt says which step a card shows: the group and the place in it, in the line shown.
type editStepAt struct {
	node   string
	li, gi int
	si     int
}

func (at editStepAt) step(def *scenes.Scene) *scenes.Step {
	lines := def.Beats[at.node]
	if at.li >= len(lines) || at.gi >= len(lines[at.li]) || at.si >= len(lines[at.li][at.gi]) {
		return nil
	}
	return &lines[at.li][at.gi][at.si]
}

// editSteps is where the actor's steps are in the line shown, in playing order.
func (g *Game) editSteps(actor string) []editStepAt {
	e := g.sceneEdit
	def := e.def(g)
	node := e.node(g)
	var out []editStepAt
	for gi, group := range def.Line(node, g.lineIndex) {
		for si, st := range group {
			if st.Actor == actor {
				out = append(out, editStepAt{node, g.lineIndex, gi, si})
			}
		}
	}
	return out
}

// editAdd puts a new step of the actor's into the line shown: in a group of its own after the others, or with the
// last group when e.together.
func (g *Game) editAdd(what string, st scenes.Step, then func(at editStepAt)) {
	e := g.sceneEdit
	node, li := e.node(g), g.lineIndex
	var at editStepAt
	g.editChange(what, func(def *scenes.Scene) {
		if def.Beats == nil {
			def.Beats = map[string][][][]scenes.Step{}
		}
		lines := def.Beats[node]
		for len(lines) <= li {
			lines = append(lines, [][]scenes.Step{})
		}
		line := lines[li]
		if e.together && len(line) > 0 {
			line[len(line)-1] = append(line[len(line)-1], st)
			at = editStepAt{node, li, len(line) - 1, len(line[len(line)-1]) - 1}
		} else {
			line = append(line, []scenes.Step{st})
			at = editStepAt{node, li, len(line) - 1, 0}
		}
		lines[li] = line
		def.Beats[node] = lines
	})
	if then != nil {
		then(at)
	}
}

// editDelete takes the step away, and its group with it when it was alone.
func (g *Game) editDelete(at editStepAt) {
	g.editChange("단계 지움", func(def *scenes.Scene) {
		line := def.Beats[at.node][at.li]
		group := slices.Delete(line[at.gi], at.si, at.si+1)
		if len(group) == 0 {
			line = slices.Delete(line, at.gi, at.gi+1)
		} else {
			line[at.gi] = group
		}
		def.Beats[at.node][at.li] = line
	})
}

// editShift moves the step one group earlier (way -1) or later (+1): into the group before or after, or into a
// group of its own at the start or end of the line.
func (g *Game) editShift(at editStepAt, way int) {
	g.editChange("순서 바꿈", func(def *scenes.Scene) {
		line := def.Beats[at.node][at.li]
		st := line[at.gi][at.si]
		line[at.gi] = slices.Delete(line[at.gi], at.si, at.si+1)
		switch to := at.gi + way; {
		case to < 0:
			line = slices.Insert(line, 0, []scenes.Step{st})
		case to >= len(line):
			line = append(line, []scenes.Step{st})
		default:
			line[to] = append(line[to], st)
		}
		line = slices.DeleteFunc(line, func(g []scenes.Step) bool { return len(g) == 0 })
		def.Beats[at.node][at.li] = line
	})
}

// editSetStep sets one field of a step by its Go name.
func (g *Game) editSetStep(at editStepAt, field string, val any) {
	g.editChange(fmt.Sprintf("%s 바꿈", stepLabel(field)), func(def *scenes.Scene) {
		if st := at.step(def); st != nil {
			setField(reflect.ValueOf(st).Elem(), field, val)
		}
	})
}

// editSetCast changes the cast member's start.
func (g *Game) editSetCast(key, what string, fn func(a *scenes.Actor)) {
	g.editChange(what, func(def *scenes.Scene) {
		a := def.Cast[key]
		fn(&a)
		def.Cast[key] = a
	})
}

// setField sets field of struct v to val, or to its zero value when val is nil.
func setField(v reflect.Value, field string, val any) {
	f := v.FieldByName(field)
	if !f.IsValid() {
		return
	}
	if val == nil {
		f.Set(reflect.Zero(f.Type()))
		return
	}
	x := reflect.ValueOf(val)
	if x.Type().ConvertibleTo(f.Type()) {
		f.Set(x.Convert(f.Type()))
	}
}
