package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strings"

	"srpg/internal/scenes"

	"github.com/hajimehoshi/ebiten/v2"
)

// The side panel: what the person picked is and does, each thing with the buttons that change it. A place is
// changed by clicking a cell on the story screen, a direction by its arrow, a motion from the list of those the
// person's sheet has, words by typing; nothing needs the file's field names.

type editKind int

const (
	kRaw editKind = iota
	kCell
	kVia
	kDir
	kMotion
	kCast
	kEmote
	kEffect
	kTime
	kEase
	kText
	kBool
	kNum
	kInt
)

// stepFields is how the panel shows and changes each step field, with its name in Korean and, for numbers, the step
// its −/+ buttons take.
var stepFields = map[string]struct {
	label string
	kind  editKind
	step  float64
}{
	"Move": {"이동", kCell, 0}, "Via": {"거쳐 가는 칸", kVia, 0}, "Enter": {"등장 칸", kCell, 0}, "Exit": {"퇴장", kBool, 0},
	"Out": {"나갈 출구", kText, 0}, "Back": {"뒷걸음", kBool, 0}, "Place": {"순간이동", kCell, 0}, "End": {"걸은 뒤 방향", kDir, 0},
	"Face": {"방향", kDir, 0}, "Look": {"잠깐 보기", kDir, 0}, "Play": {"동작", kMotion, 0}, "Pose": {"자세", kMotion, 0},
	"Emote": {"감정", kEmote, 0}, "Say": {"말풍선", kText, 0}, "Wait": {"기다림(초)", kNum, .1}, "After": {"늦게 시작(초)", kNum, .1},
	"Speed": {"빠르기", kNum, .1}, "Free": {"걸으며 진행", kBool, 0}, "Stop": {"다음 칸에서 멈춤", kBool, 0}, "Ease": {"곧게 가기", kEase, 0},
	"Strike": {"친다(대상)", kCast, 0}, "Motion": {"치는 동작", kMotion, 0}, "React": {"맞는 동작", kMotion, 0}, "Push": {"밀어냄(칸)", kNum, .5},
	"Crit": {"치명타", kBool, 0}, "Gather": {"기 모음(초)", kNum, .1}, "Through": {"꿰뚫고 지나감(칸)", kNum, .5}, "Kill": {"베어 쓰러뜨림", kBool, 0},
	"Fall": {"쓰러짐", kBool, 0}, "Dead": {"죽음", kBool, 0}, "Hop": {"뛰기(번)", kInt, 1}, "Brawl": {"계속 싸움(대상)", kCast, 0},
	"Drop": {"낙마(대상)", kCast, 0}, "Tempo": {"동작 빠르기", kNum, .1}, "Intro": {"첫 등장 소개", kText, 0},
	"Effect": {"효과", kEffect, 0}, "At": {"효과 칸", kCell, 0}, "Shake": {"흔들림(초)", kNum, .1}, "Cam": {"카메라(사람)", kCast, 0},
	"CamAt": {"카메라(칸)", kCell, 0}, "Zoom": {"확대", kInt, 1}, "ZoomTime": {"확대 시간(초)", kNum, .1}, "Time": {"시간대", kTime, 0}, "Music": {"음악", kText, 0}, "Sprite": {"모습", kText, 0},
	"Follow": {"카메라 따라가기", kCast, 0}, "Patrol": {"오가기 칸", kCell, 0}, "Chatter": {"웅성거림", kText, 0}, "Lag": {"첫 웅성 대기(초)", kNum, .1},
	"Arrow": {"화살 떨어질 칸", kCell, 0}, "FireArrow": {"불화살", kBool, 0}, "Shout": {"외침", kText, 0}, "ShoutSize": {"외침 크기", kNum, 2},
	"IfWalking": {"걷는 중일 때만", kBool, 0},
}

// koNames are the motions, effects, times of day and easings as the panel shows them.
var koNames = map[string]string{
	"action": "손짓", "bow": "읍", "idle": "서기", "prostrate": "부복", "sit": "앉음", "walk": "걷기", "attack": "공격",
	"hit": "맞음", "block": "막기", "exhausted": "지침", "lie": "누움", "prone": "엎드림", "sitground": "땅에 앉음",
	"fist": "주먹 듦", "point": "삿대질", "draw": "칼 뽑음", "throne": "옥좌", "pant": "헐떡임", "cleave": "내려베기",
	"brace": "버팀", "kneel": "무릎 꿇음", "spell": "책략", "item": "도구", "salute": "경례",
	"fire": "모닥불", "smallfire": "화톳불", "bigfire": "큰불", "smoke": "연기", "blaze": "타는 집의 연기와 불티", "embers": "날리는 불티(화면 전체)", "dustcloud": "흙먼지", "steam": "김", "petals": "꽃잎",
	"birds": "새 떼", "glint": "반짝임", "flash": "번쩍", "lightning": "번개", "none": "효과 모두 지움",
	"halberd": "화극", "halberd_throw": "화극 던짐", "sunrays": "햇살 줄기", "bambooleaves": "대나무 잎",
	"day": "낮", "dusk": "해질녘", "sunset": "붉은 노을", "storm": "먹구름", "ashen": "불탄 잿빛", "night": "밤", "deepnight": "깊은 밤", "vigil": "깊은 밤(사람은 보임)", "dawn": "새벽", "memory": "회상",
	"line": "고르게", "in": "점점 빠르게", "out": "점점 느리게",
}

// koName is a motion's or an effect's name in Korean, with the file's word after it when it has one.
func koName(s string) string {
	if n, ok := koNames[s]; ok {
		return n
	}
	return s
}

func stepLabel(field string) string {
	if f, ok := stepFields[field]; ok {
		return f.label
	}
	return field
}

var dirs = []string{"NW", "NE", "SW", "SE"}

// editPanel lays rows of text and buttons down the side panel, scrolled, registering only what shows.
type editPanel struct {
	g   *Game
	dst *ebiten.Image
	r   image.Rectangle
	y   int
}

func (p *editPanel) visible(top, h int) bool { return top >= p.r.Min.Y && top+h <= p.r.Max.Y }

func (p *editPanel) text(s string, size float64, c color.Color) {
	for _, l := range p.g.breakRunes(s, size, float64(p.r.Dx()-24)) {
		if p.visible(p.y, int(size)+4) {
			p.g.label(p.dst, l, float64(p.r.Min.X+12), float64(p.y), size, c)
		}
		p.y += int(size*1.5) + 1
	}
}

type editItem struct {
	label string
	on    bool
	fn    func()
}

// buttons lays a row of buttons from x, going on to the next row when the panel is full.
func (p *editPanel) buttons(x int, items ...editItem) {
	x0 := x
	for _, it := range items {
		w := int(p.g.width(it.label, 13)) + 18
		if x+w > p.r.Max.X-10 && x > x0 {
			x, p.y = x0, p.y+30
		}
		if p.visible(p.y, 26) {
			p.g.editBtn(p.dst, image.Rect(x, p.y, x+w, p.y+26), it.label, it.on, it.fn)
		}
		x += w + 4
	}
	p.y += 30
}

// field is a row: its name, its value, and the buttons that change it on the same row when they fit.
func (p *editPanel) field(label, value string, items ...editItem) {
	x := p.r.Min.X + 16
	if p.visible(p.y, 22) {
		p.g.label(p.dst, label, float64(x), float64(p.y+4), 12, muted)
		p.g.label(p.dst, value, float64(x+96), float64(p.y+4), 13, ink)
	}
	bx := x + 96 + int(p.g.width(value, 13)) + 10
	if value == "" {
		bx = x + 96
	}
	if len(items) == 0 {
		p.y += 26
		return
	}
	need := 0
	for _, it := range items {
		need += int(p.g.width(it.label, 13)) + 22
	}
	if bx+need > p.r.Max.X-10 && value != "" {
		p.y += 26
		bx = x + 96
	}
	p.buttons(bx, items...)
}

func (p *editPanel) gap(h int) { p.y += h }

func (p *editPanel) rule() {
	if p.visible(p.y, 2) {
		rect(p.dst, float32(p.r.Min.X+10), float32(p.y), float32(p.r.Dx()-20), 1, editLine)
	}
	p.y += 8
}

func cellText(c []float64) string {
	if len(c) != 2 {
		return "-"
	}
	return fmt.Sprintf("(%g, %g)", c[0], c[1])
}

// editMotions is the motions the cast member's sheet has, sorted.
func (g *Game) editMotions(key string) []string {
	a := g.sceneEdit.def(g).Cast[key]
	art := g.actorArt(key, a.Sprite, a.Faction, a.Mount)
	if art == nil {
		return nil
	}
	var out []string
	for m := range art.Animations {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}

// editAsk opens a list to choose from in the panel, each option by its Korean name.
func (g *Game) editAsk(title string, opts []string, set func(string)) {
	names := map[string]string{}
	for _, o := range opts {
		names[o] = koName(o)
	}
	g.sceneEdit.choose = &editChoice{title: title, opts: opts, names: names, set: set}
	g.sceneEdit.panelTop = 0
}

// editPickCell asks for a cell on the story screen.
func (g *Game) editPickCell(label string, set func(u, v int)) {
	g.sceneEdit.pick = &editPickCell{label: label, set: set}
}

// editType opens the text box in the panel for words.
func (g *Game) editType(label, now string, set func(string)) {
	e := g.sceneEdit
	e.entry, e.entryLabel, e.entrySet, e.panelTop = newTextEntry(now, false), label, set, 0
}

func (g *Game) drawEditSide(dst *ebiten.Image, r image.Rectangle) {
	e := g.sceneEdit
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), editPane)
	def := e.def(g)
	if def == nil {
		return
	}
	p := &editPanel{g: g, dst: dst, r: r, y: r.Min.Y + 10 - int(e.panelTop)}
	switch {
	case e.entry != nil:
		p.y = r.Min.Y + 10
		p.text("글 입력 · "+e.entryLabel, 14, gold)
		box := image.Rect(r.Min.X+12, p.y, r.Max.X-12, p.y+34)
		rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), color.NRGBA{R: 20, G: 16, B: 14, A: 255})
		strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx()-1), float32(box.Dy()-1), 1, goldDim)
		g.drawEntry(dst, e.entry, box, 14)
		p.y += 42
		p.buttons(r.Min.X+12, editItem{"확인", false, g.editEntryDone}, editItem{"취소", false, func() { e.entry = nil }})
		p.text("Enter 확인 · Esc 취소", 12, muted)
		return
	case e.choose != nil:
		p.y = r.Min.Y + 10
		c := e.choose
		p.text(c.title, 14, gold)
		var items []editItem
		for _, o := range c.opts {
			label := o
			if n, ok := c.names[o]; ok {
				label = n
			}
			items = append(items, editItem{label, false, func() { e.choose = nil; c.set(o) }})
		}
		items = append(items, editItem{"취소", false, func() { e.choose = nil }})
		p.buttons(r.Min.X+12, items...)
		return
	}
	if e.pick != nil {
		p.text("화면에서 칸을 누르세요 · "+e.pick.label, 14, editTarget)
		p.buttons(r.Min.X+12, editItem{"취소", false, func() { e.pick = nil }})
		p.rule()
	}
	if e.sel == "" || def.Cast[e.sel].At == nil && !def.Cast[e.sel].Stay {
		p.text("화면에서 사람을 누르면 그 사람의 자리와 동작을 고칠 수 있다.", 13, muted)
	} else {
		g.drawEditCast(p, def)
		p.rule()
		g.drawEditStepsOf(p, def)
	}
	if errs := g.checkScene(def); len(errs) > 0 {
		p.rule()
		p.text("검사", 13, bad)
		for _, err := range errs {
			p.text("! "+err, 12, bad)
		}
	}
	total := p.y + int(e.panelTop) - r.Min.Y
	e.panelTop = max(0, min(e.panelTop, float64(total-r.Dy()+40)))
}

// drawEditCast is the cast member's start: place, facing, off the stage or not, resting pose.
func (g *Game) drawEditCast(p *editPanel, def *scenes.Scene) {
	e := g.sceneEdit
	key := e.sel
	a := def.Cast[key]
	p.text("■ "+key, 16, gold)
	p.gap(4)
	p.text("장면 시작", 13, goldDim)
	p.field("자리", cellText(a.At), editItem{"칸 지정", false, func() {
		g.editPickCell(key+" 시작 자리", func(u, v int) {
			g.editSetCast(key, "시작 자리 바꿈", func(a *scenes.Actor) { a.At = []float64{float64(u), float64(v)} })
		})
	}})
	var faces []editItem
	for _, d := range dirs {
		faces = append(faces, editItem{faceName(d), a.Face == d, func() {
			g.editSetCast(key, "시작 방향 바꿈", func(a *scenes.Actor) { a.Face = d })
		}})
	}
	p.field("방향", "", faces...)
	p.field("무대 밖 시작", onOff(a.Off), editItem{"바꾸기", false, func() {
		g.editSetCast(key, "무대 밖 시작 바꿈", func(a *scenes.Actor) { a.Off = !a.Off })
	}})
	p.field("안 돌아봄", onOff(a.Hold), editItem{"바꾸기", false, func() {
		g.editSetCast(key, "돌아보기 바꿈", func(a *scenes.Actor) { a.Hold = !a.Hold })
	}})
	pose := koName(a.Pose)
	if pose == "" {
		pose = "서 있음"
	}
	p.field("자세", pose, editItem{"목록", false, func() {
		g.editAsk(key+"의 시작 자세", append([]string{"서 있음"}, g.editMotions(key)...), func(m string) {
			g.editSetCast(key, "시작 자세 바꿈", func(a *scenes.Actor) { a.Pose = strings.TrimPrefix(m, "서 있음") })
		})
	}})
	if a.Stay {
		p.field("탐험 자리", "이어받음", editItem{"끄기", false, func() {
			g.editSetCast(key, "탐험 자리 이어받기 끔", func(a *scenes.Actor) { a.Stay = false })
		}})
	}
	if a.Sprite != "" {
		p.field("모습", a.Sprite)
	}
}

func onOff(b bool) string {
	if b {
		return "예"
	}
	return "아니오"
}

// drawEditStepsOf is what the cast member does before the line shown: a card for each step, and buttons to add one.
func (g *Game) drawEditStepsOf(p *editPanel, def *scenes.Scene) {
	e := g.sceneEdit
	key := e.sel
	p.text(fmt.Sprintf("이 줄 앞 동작 · %d번째 줄", g.lineIndex+1), 13, goldDim)
	p.buttons(p.r.Min.X+12, editItem{"함께 넣기", e.together, func() { e.together = !e.together }})
	add := func(label string, st scenes.Step, then func(at editStepAt)) editItem {
		st.Actor = key
		return editItem{"+" + label, false, func() { g.editAdd(label+" 넣음", st, then) }}
	}
	pickInto := func(field, label string) func(at editStepAt) {
		return func(at editStepAt) {
			g.editPickCell(label, func(u, v int) { g.editSetStep(at, field, []float64{float64(u), float64(v)}) })
		}
	}
	face := "SE"
	if v := g.scene.actors[key]; v != nil {
		face = v.dir
	}
	p.buttons(p.r.Min.X+12,
		add("이동", scenes.Step{}, pickInto("Move", key+" 이동할 칸")),
		add("방향", scenes.Step{Face: face}, nil),
		add("동작", scenes.Step{}, func(at editStepAt) {
			g.editAsk(key+"의 동작", g.editMotions(key), func(m string) { g.editSetStep(at, "Play", m) })
		}),
		add("자세", scenes.Step{}, func(at editStepAt) {
			g.editAsk(key+"의 자세", append([]string{"idle"}, g.editMotions(key)...), func(m string) { g.editSetStep(at, "Pose", m) })
		}),
		add("감정", scenes.Step{Emote: "!"}, nil),
		add("등장", scenes.Step{}, func(at editStepAt) {
			g.editPickCell(key+" 나타날 칸", func(u, v int) {
				g.editSetStep(at, "Enter", []float64{float64(u), float64(v)})
				g.editPickCell(key+" 걸어갈 칸", func(u, v int) { g.editSetStep(at, "Move", []float64{float64(u), float64(v)}) })
			})
		}),
		add("퇴장", scenes.Step{Exit: true}, nil),
		add("말풍선", scenes.Step{}, func(at editStepAt) {
			g.editType(key+"의 말풍선", "", func(s string) { g.editSetStep(at, "Say", s) })
		}),
		add("기다림", scenes.Step{Wait: 1}, nil),
	)
	steps := g.editSteps(key)
	if len(steps) == 0 {
		p.text("(없음)", 13, muted)
	}
	for _, at := range steps {
		st := at.step(def)
		if st == nil {
			continue
		}
		p.gap(4)
		if p.visible(p.y, 2) {
			rect(p.dst, float32(p.r.Min.X+10), float32(p.y-2), 3, 20, editTarget)
		}
		group := fmt.Sprintf("  그룹 %d", at.gi+1)
		if n := len(def.Line(at.node, at.li)[at.gi]); n > 1 {
			group += fmt.Sprintf(" (다른 %d개와 함께)", n-1)
		}
		p.field(group, "", editItem{"▲", false, func() { g.editShift(at, -1) }}, editItem{"▼", false, func() { g.editShift(at, 1) }},
			editItem{"지움", false, func() { g.editDelete(at) }})
		g.drawEditStepFields(p, at, *st)
	}
}

// drawEditStepFields is a row for each field the step sets, and a button to set another.
func (g *Game) drawEditStepFields(p *editPanel, at editStepAt, st scenes.Step) {
	key := g.sceneEdit.sel
	v := reflect.ValueOf(st)
	t := v.Type()
	var unset []string
	for i := range t.NumField() {
		name := t.Field(i).Name
		if name == "Actor" {
			continue
		}
		f := v.Field(i)
		if f.IsZero() {
			if _, ok := stepFields[name]; ok {
				unset = append(unset, name)
			}
			continue
		}
		g.drawEditField(p, at, name, f)
	}
	names := map[string]string{}
	for _, n := range unset {
		names[n] = stepLabel(n)
	}
	p.buttons(p.r.Min.X+112, editItem{"+ 다른 것", false, func() {
		g.sceneEdit.choose = &editChoice{title: key + "에게 더할 것", opts: unset, names: names, set: func(name string) { g.editStartField(at, name) }}
	}})
}

// editStartField sets a field the step did not have: a place or a choice is asked for first, a switch turns on,
// a number starts at one.
func (g *Game) editStartField(at editStepAt, name string) {
	key := g.sceneEdit.sel
	f := stepFields[name]
	switch f.kind {
	case kCell:
		g.editPickCell(key+" "+f.label, func(u, v int) { g.editSetStep(at, name, []float64{float64(u), float64(v)}) })
	case kVia:
		g.editPickCell(key+" "+f.label, func(u, v int) { g.editSetStep(at, name, [][]float64{{float64(u), float64(v)}}) })
	case kDir:
		g.editSetStep(at, name, "SE")
	case kMotion:
		g.editAsk(key+"의 "+f.label, g.editMotions(key), func(m string) { g.editSetStep(at, name, m) })
	case kCast:
		g.editAsk(f.label, g.sceneEdit.def(g).CastKeys(), func(m string) { g.editSetStep(at, name, m) })
	case kEmote:
		g.editSetStep(at, name, "!")
	case kEffect:
		g.editAsk(f.label, scenes.Effects(), func(m string) { g.editSetStep(at, name, m) })
	case kTime:
		g.editAsk(f.label, []string{"day", "dusk", "sunset", "storm", "ashen", "night", "deepnight", "vigil", "dawn", "memory"}, func(m string) { g.editSetStep(at, name, m) })
	case kEase:
		g.editAsk(f.label, []string{"line", "in", "out"}, func(m string) { g.editSetStep(at, name, m) })
	case kText:
		g.editType(key+"의 "+f.label, "", func(s string) { g.editSetStep(at, name, s) })
	case kBool:
		g.editSetStep(at, name, true)
	case kNum, kInt:
		g.editSetStep(at, name, 1)
	}
}

// drawEditField is one set field of a step, with what changes it.
func (g *Game) drawEditField(p *editPanel, at editStepAt, name string, f reflect.Value) {
	e := g.sceneEdit
	key := e.sel
	meta, known := stepFields[name]
	label := stepLabel(name)
	clear := editItem{"지움", false, func() { g.editSetStep(at, name, nil) }}
	if !known {
		b, _ := json.Marshal(f.Interface())
		p.field(label, string(b), clear)
		return
	}
	switch meta.kind {
	case kCell:
		c, _ := f.Interface().([]float64)
		p.field(label, cellText(c), editItem{"칸 지정", false, func() {
			g.editPickCell(key+" "+label, func(u, v int) { g.editSetStep(at, name, []float64{float64(u), float64(v)}) })
		}}, clear)
	case kVia:
		via, _ := f.Interface().([][]float64)
		var parts []string
		for _, c := range via {
			parts = append(parts, cellText(c))
		}
		p.field(label, strings.Join(parts, " → "), editItem{"모퉁이 더함", false, func() {
			g.editPickCell(key+" 거쳐 갈 칸", func(u, v int) {
				g.editSetStep(at, name, append(slices.Clone(via), []float64{float64(u), float64(v)}))
			})
		}}, clear)
	case kDir:
		var items []editItem
		for _, d := range dirs {
			items = append(items, editItem{faceName(d), f.String() == d, func() { g.editSetStep(at, name, d) }})
		}
		p.field(label, "", append(items, clear)...)
	case kMotion:
		p.field(label, koName(f.String()), editItem{"목록", false, func() {
			opts := g.editMotions(key)
			if name == "Pose" {
				opts = append([]string{"idle"}, opts...)
			}
			g.editAsk(key+"의 "+label, opts, func(m string) { g.editSetStep(at, name, m) })
		}}, clear)
	case kCast:
		p.field(label, f.String(), editItem{"목록", false, func() {
			g.editAsk(label, e.def(g).CastKeys(), func(m string) { g.editSetStep(at, name, m) })
		}}, clear)
	case kEmote:
		var items []editItem
		for _, m := range []string{"!", "…", "?", "♪"} {
			items = append(items, editItem{m, f.String() == m, func() { g.editSetStep(at, name, m) }})
		}
		p.field(label, "", append(items, clear)...)
	case kEffect, kTime, kEase:
		opts := scenes.Effects()
		if meta.kind == kTime {
			opts = []string{"day", "dusk", "sunset", "storm", "ashen", "night", "deepnight", "vigil", "dawn", "memory"}
		} else if meta.kind == kEase {
			opts = []string{"line", "in", "out"}
		}
		p.field(label, koName(f.String()), editItem{"목록", false, func() { g.editAsk(label, opts, func(m string) { g.editSetStep(at, name, m) }) }}, clear)
	case kText:
		now := f.String()
		shown := now
		if len([]rune(shown)) > 12 {
			shown = string([]rune(shown)[:12]) + "…"
		}
		p.field(label, shown, editItem{"고치기", false, func() { g.editType(key+"의 "+label, now, func(s string) { g.editSetStep(at, name, s) }) }}, clear)
	case kBool:
		p.field(label, onOff(f.Bool()), clear)
	case kNum:
		x := f.Float()
		step := meta.step
		p.field(label, fmt.Sprintf("%g", x),
			editItem{"−", false, func() { g.editSetStep(at, name, roundTo(max(0, x-step), step)) }},
			editItem{"+", false, func() { g.editSetStep(at, name, roundTo(x+step, step)) }}, clear)
	case kInt:
		x := f.Interface()
		var n float64
		switch x := x.(type) {
		case int:
			n = float64(x)
		case float64:
			n = x
		}
		p.field(label, fmt.Sprintf("%g", n),
			editItem{"−", false, func() { g.editSetStep(at, name, max(0, n-1)) }},
			editItem{"+", false, func() { g.editSetStep(at, name, n+1) }}, clear)
	default:
		b, _ := json.Marshal(f.Interface())
		p.field(label, string(b), clear)
	}
}

// roundTo rounds x to a multiple of step, so that 0.1 added three times shows as 0.3.
func roundTo(x, step float64) float64 {
	return math.Round(math.Round(x/step)*step*1000) / 1000
}

// editEntryDone sets what was typed.
func (g *Game) editEntryDone() {
	e := g.sceneEdit
	s, set := e.entry.finish(), e.entrySet
	e.entry = nil
	if set != nil {
		set(s)
	}
}
