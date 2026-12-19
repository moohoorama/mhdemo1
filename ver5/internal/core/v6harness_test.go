package core

// ver6 육성 개편 테스트 하네스. 쓰는 법은 docs/ver6/tests-guide.md에 있다.
//
// 전장(arena)은 16×12 평지 하나뿐인 시험용 시나리오이고, 특성·병법·장비·아이템·병종·지형 정의와 Rules는
// 실제 assets/data에서 가져온다. 실제 데이터는 테스트 바이너리당 한 번만 읽고(sync.Once), 테스트마다 정의
// 사전을 복사해 쓴다. 영역별 테스트(v6_<영역>_<주제>_test.go, 빌드 태그 v6a…v6e·v6s·v6p)는 엔진 내부
// 함수를 직접 부르지 말고 이 파일의 v6H 메서드만 쓴다. 구현이 내부 함수 이름을 바꾸면 여기만 고친다.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"srpg/internal/content"
)

const (
	v6StageID = "V6"
	v6NodeID  = "v6-arena"
	v6Width   = 16
	v6Height  = 12
	v6Plain   = "l--" // 평지: 모든 이동 계열의 지형 배율 1.0
	v6LordDef = "v6_lord"
)

var (
	v6BaseOnce sync.Once
	v6BaseData *content.Data
	v6BaseErr  error
)

// v6Base is the shipped data, read once per test binary. Never change it: take v6Data.
func v6Base(t testing.TB) *content.Data {
	t.Helper()
	v6BaseOnce.Do(func() { v6BaseData, v6BaseErr = content.Load("../../assets/data") })
	if v6BaseErr != nil {
		t.Fatalf("load assets/data: %v", v6BaseErr)
	}
	return v6BaseData
}

// v6Data is a copy of the shipped data a test may change, with the arena scenario in place of the story:
// traits and skills are deep copies, the other definition maps shallow ones (replace an entry whole, never
// change a slice or map inside it in place).
func v6Data(t testing.TB) *content.Data {
	t.Helper()
	base := v6Base(t)
	d := *base
	d.Traits = copyOf(base.Traits)
	d.Skills = copyOf(base.Skills)
	d.Equipment = copyOf(base.Equipment)
	d.Items = maps.Clone(base.Items)
	d.Classes = maps.Clone(base.Classes)
	d.Characters = maps.Clone(base.Characters)
	row := strings.Repeat(v6Plain, v6Width)
	tiles := make([]string, v6Height)
	for i := range tiles {
		tiles[i] = row
	}
	d.Stages = []content.Stage{{ID: v6StageID, Name: "v6 arena", Width: v6Width, Height: v6Height, Max: 1, Order: 1,
		StrictVictory: true, Tiles: tiles, Allies: []content.Point{{X: 0, Y: 0}}}}
	d.Nodes = []content.Node{{ID: v6NodeID, Kind: "battle", Stage: v6StageID}}
	d.Chapters, d.Forks, d.Explores = nil, nil, nil
	d.Campaign = content.Campaign{Start: v6NodeID, Roster: []string{v6LordDef}, Deployment: []string{v6LordDef}, Inventory: map[string]int{}}
	d.Characters[v6LordDef] = content.Character{Name: "v6 lord", Class: "light_infantry", Stats: [6]int{50, 50, 50, 50, 50, 50}, Level: 1, Lord: true, Playable: true}
	return &d
}

// v6StoryData is a copy of the shipped data with the story kept (for NewAtWith, waypoints, the campaign and
// the randomizer: the system tests). Its definition maps are copied as in v6Data; the story is shared, so
// never change stages or nodes in it.
func v6StoryData(t testing.TB) *content.Data {
	t.Helper()
	base := v6Base(t)
	d := *base
	d.Traits = copyOf(base.Traits)
	d.Skills = copyOf(base.Skills)
	d.Equipment = copyOf(base.Equipment)
	d.Items = maps.Clone(base.Items)
	d.Classes = maps.Clone(base.Classes)
	d.Characters = maps.Clone(base.Characters)
	return &d
}

// v6H is one arena battle. Apply replaces the engine's units, so fetch them again (h.unit) after every command.
type v6H struct {
	t testing.TB
	e *Engine
	// KeepLearning leaves the learning window to the test (system tests); otherwise every command closes it.
	KeepLearning bool
}

// v6Arena starts a battle on the arena at the hard difficulty (no hidden hit or luck bias), the player's
// turn of round 1, with nobody on the field: the test places every unit. Enemy elimination does not win
// (StrictVictory) and experience is cut to almost nothing (XPPct 1) so that nobody levels up mid-test;
// system tests that need experience set h.e.state.XPPct back to 0.
func v6Arena(t testing.TB) *v6H {
	t.Helper()
	e, err := NewGame(v6Data(t), 6, "hard")
	if err != nil {
		t.Fatalf("arena: %v", err)
	}
	h := &v6H{t: t, e: e}
	h.do(Command{Kind: "start"})
	plan, err := e.DeploymentPlan()
	if err != nil {
		t.Fatalf("arena deployment: %v", err)
	}
	for _, c := range plan {
		h.do(c)
	}
	if e.state.Phase != "battle" {
		t.Fatalf("arena: phase %q after deployment", e.state.Phase)
	}
	e.unchecked = true
	delete(e.unitIDs, v6LordDef) // the lord only opened the battle; the field is the test's
	e.state.XPPct = 1
	return h
}

// --- 정의 확인: 없는 id는 조용히 넘기지 않고 즉시 실패한다 ---

func (h *v6H) needTraits(ids ...string) {
	h.t.Helper()
	for _, id := range ids {
		if _, ok := h.e.data.Traits[id]; !ok {
			h.t.Fatalf("unknown trait %s", id)
		}
	}
}
func (h *v6H) needSkill(id string) content.Skill {
	h.t.Helper()
	if id == "" {
		return h.e.basic()
	}
	s, ok := h.e.data.Skills[id]
	if !ok {
		h.t.Fatalf("unknown skill %s", id)
	}
	return s
}
func (h *v6H) needClass(id string) content.Class {
	h.t.Helper()
	c, ok := h.e.data.Classes[id]
	if !ok {
		h.t.Fatalf("unknown class %s", id)
	}
	return c
}
func (h *v6H) needEquip(id string) content.Equipment {
	h.t.Helper()
	eq, ok := h.e.data.Equipment[id]
	if !ok {
		h.t.Fatalf("unknown equipment %s", id)
	}
	return eq
}

// --- 유닛 ---

// v6Unit is a unit a test places. Zero values take the defaults in brackets.
type v6Unit struct {
	Side  string // "ally" [ally] or "enemy"
	Class string // a classes.json id [light_infantry]; never promoted by level
	Level int    // [20]
	// Stats are the officer's attributes (content.Character.Stats) [all 50]: [0] 통솔 → 방어, [1] 무력 → 공격
	// (안하무인·비장 비교), [2] 지력 → 정신 (심모 비교·책략 방어), [3] 민첩 → 순발, [4] → 사기, [5] 매력 → 병력·부관 반영률.
	// Keep them at most 120.
	Stats  [6]int
	X, Y   int
	Traits []string // learned traits (Character.Learned); an unknown id fails the test
	Equip  []string // equipment it wears; an unknown id or one its class cannot carry fails the test
	Deputy *v6Unit  // a deputy riding with it (Side, X, Y and Deputy are ignored); its attributes blend in where higher
}

func (h *v6H) define(id string, u *v6Unit) string {
	h.t.Helper()
	if u.Class == "" {
		u.Class = "light_infantry"
	}
	if u.Level == 0 {
		u.Level = 20
	}
	if u.Stats == ([6]int{}) {
		u.Stats = [6]int{50, 50, 50, 50, 50, 50}
	}
	h.needClass(u.Class)
	h.needTraits(u.Traits...)
	def := "v6def_" + id
	h.e.data.Characters[def] = content.Character{Name: id, Class: u.Class, Stats: u.Stats, Level: u.Level, Playable: true}
	return def
}

// outfit gives character c its class, level, learned traits and equipment as u says.
func (h *v6H) outfit(c *Character, u v6Unit) {
	h.t.Helper()
	c.Class, c.Level = u.Class, u.Level
	c.TraitsOverride = nil
	c.Learned = slices.Clone(u.Traits)
	if c.Learned == nil {
		c.Learned = []string{}
	}
	c.Equipment = map[string]string{}
	cl := h.e.data.Classes[u.Class]
	for _, id := range u.Equip {
		eq := h.needEquip(id)
		if !h.e.data.Carries(cl, u.Traits, eq) {
			h.t.Fatalf("class %s cannot carry %s", u.Class, id)
		}
		slot := eq.Slot
		if slot == "accessory" && c.Equipment["accessory"] != "" {
			slot = "accessory2"
		}
		c.Equipment[slot] = id
	}
}

// place puts a unit on the field as the game places a party officer: its character holds the traits, the
// equipment and the deputy first, then spawn gives it full HP, the spell points a battle starts with and
// the buffs its traits grant at placement. An enemy is placed the same way and then turned to the enemy.
func (h *v6H) place(id string, u v6Unit) *Unit {
	h.t.Helper()
	if u.Side == "" {
		u.Side = "ally"
	}
	if u.Side != "ally" && u.Side != "enemy" {
		h.t.Fatalf("unit %s: side %q", id, u.Side)
	}
	if h.e.unit(id) != nil || h.e.char(id) != nil {
		h.t.Fatalf("unit %s placed twice", id)
	}
	if u.X < 0 || u.Y < 0 || u.X >= v6Width || u.Y >= v6Height || h.e.occupied(u.X, u.Y) != nil {
		h.t.Fatalf("unit %s: cell (%d,%d) is off the field or taken", id, u.X, u.Y)
	}
	def := h.define(id, &u)
	c := h.e.addCharacterAt(id, def, u.Level)
	h.outfit(c, u)
	if u.Deputy != nil {
		dep := *u.Deputy
		did := id + "_dep"
		ddef := h.define(did, &dep)
		d := h.e.addCharacterAt(did, ddef, dep.Level)
		h.outfit(d, dep)
		d.Temp, d.Placement = true, true
		c.Deputy = did
	}
	h.e.spawn(id, def, "ally", u.X, u.Y, content.Spawn{})
	v := h.e.unit(id)
	if u.Side == "enemy" {
		c.Temp, c.Placement = true, true
		v.Faction, v.Color = "enemy", "red"
		v.Items = maps.Clone(h.e.data.Rules.EnemyStock)
		if v.Items == nil {
			v.Items = map[string]int{}
		}
	}
	return h.unit(id)
}

// unit is the unit as it stands now; char its character (the deputy of x is x+"_dep").
func (h *v6H) unit(id string) *Unit {
	h.t.Helper()
	u := h.e.unit(id)
	if u == nil {
		h.t.Fatalf("no unit %s", id)
	}
	return u
}
func (h *v6H) char(id string) *Character {
	h.t.Helper()
	c := h.e.char(id)
	if c == nil {
		h.t.Fatalf("no character %s", id)
	}
	return c
}

// learn adds learned traits to a unit's or deputy's character; forget takes traits off wherever the
// character holds them (learned or set by a stage). Neither recomputes HP or the placement buffs.
func (h *v6H) learn(id string, traits ...string) {
	h.t.Helper()
	h.needTraits(traits...)
	c := h.char(id)
	c.Learned = append(c.Learned, traits...)
}
func (h *v6H) forget(id string, traits ...string) {
	h.t.Helper()
	c := h.char(id)
	drop := func(s []string) []string {
		return slices.DeleteFunc(slices.Clone(s), func(x string) bool { return slices.Contains(traits, x) })
	}
	c.Learned = drop(c.Learned)
	if c.TraitsOverride != nil {
		left := drop(*c.TraitsOverride)
		c.TraitsOverride = &left
	}
}

// traitsOf is every trait the unit counts now (own, learned, equipment, deputy and, after ver6, free).
func (h *v6H) traitsOf(id string) []string { h.t.Helper(); return h.e.traits(h.char(id)) }

// skillsOf is the skills the unit can pick now.
func (h *v6H) skillsOf(id string) []string { h.t.Helper(); return h.e.unitSkills(h.unit(id)) }

func (h *v6H) setHP(id string, hp int) { h.t.Helper(); h.unit(id).HP = hp }
func (h *v6H) setMP(id string, mp int) { h.t.Helper(); h.unit(id).MP = mp }

// moveTo puts a unit on another cell without a move command (no steps walked).
func (h *v6H) moveTo(id string, x, y int) {
	h.t.Helper()
	if q := h.e.occupied(x, y); q != nil && q.ID != id {
		h.t.Fatalf("cell (%d,%d) is taken by %s", x, y, q.ID)
	}
	u := h.unit(id)
	u.X, u.Y = x, y
}

// stats are the unit's battle stats now; maxHP its full strength.
func (h *v6H) stats(id string) Stats { h.t.Helper(); return h.e.stats(h.unit(id)) }
func (h *v6H) maxHP(id string) int   { h.t.Helper(); return h.stats(id).MaxHP }

// --- 상태 ---

// status sets a status as it stands (turns left, value); buff and debuff set a stat buff (+BuffPercent) or
// debuff (−BuffPercent) of the rules' length. unstatus removes statuses, clearStatus all of them.
func (h *v6H) status(id, name string, turns, value int) {
	h.t.Helper()
	u := h.unit(id)
	if u.Status == nil {
		u.Status = map[string]Status{}
	}
	u.Status[name] = Status{Turns: turns, Value: value}
}
func (h *v6H) buff(id string, stats ...string) {
	h.t.Helper()
	for _, s := range stats {
		h.status(id, s, h.e.data.Rules.BuffTurns, h.e.data.Rules.BuffPercent)
	}
}
func (h *v6H) debuff(id string, stats ...string) {
	h.t.Helper()
	for _, s := range stats {
		h.status(id, s, h.e.data.Rules.BuffTurns, -h.e.data.Rules.BuffPercent)
	}
}
func (h *v6H) unstatus(id string, names ...string) {
	h.t.Helper()
	for _, n := range names {
		delete(h.unit(id).Status, n)
	}
}
func (h *v6H) clearStatus(id string) { h.t.Helper(); h.unit(id).Status = map[string]Status{} }
func (h *v6H) statusOf(id, name string) Status {
	h.t.Helper()
	return h.unit(id).Status[name]
}

// --- 지형·흔적·날씨 ---

// ground sets the cell at (x, y) to a three-glyph cell: ground, structure, state ("n--" 산, "lt-" 평지에 숲,
// "l-e" 평지에 불씨). mark lays an element's mark (fire, water, earth) for its rounds; weather sets the
// stage's weather ("rain", "wind", "fog", "snow"; wind blows from the east unless dir says).
func (h *v6H) ground(x, y int, cell string) {
	h.t.Helper()
	if _, ok := content.ParseCell(cell); !ok {
		h.t.Fatalf("cell %q is not three glyphs", cell)
	}
	s := &h.e.data.Stages[h.e.state.Stage]
	tiles := slices.Clone(s.Tiles)
	row := []byte(tiles[y])
	copy(row[x*content.CellWidth:], cell)
	tiles[y] = string(row)
	s.Tiles = tiles
}
func (h *v6H) mark(x, y int, element string, rounds int) {
	h.t.Helper()
	h.e.placeMark(x, y, element, rounds)
}
func (h *v6H) weather(w, dir string) {
	h.t.Helper()
	s := &h.e.data.Stages[h.e.state.Stage]
	s.Weather, s.WindDir = w, dir
}
func (h *v6H) cell(x, y int) string { h.t.Helper(); return h.e.Cell(x, y).String() }

// --- 난수 고정 ---

// pin fixes every roll of one kind at v (0–99) without moving the RNG: a roll succeeds when v is below the
// chance in percent. hit 0 lands every blow whose chance is above 0; crit 99 makes only certain criticals
// (forced, or a chance of 100 or more); double v strikes twice only when the double chance is above v.
func (h *v6H) pin(k rollKind, v int) {
	if h.e.pinned == nil {
		h.e.pinned = map[rollKind]int{}
	}
	h.e.pinned[k] = v
}
func (h *v6H) unpin(k rollKind) { delete(h.e.pinned, k) }

// sure pins the usual clean exchange: every blow lands, no critical but a certain one, no double but a
// certain one, every support or status spell lands.
func (h *v6H) sure() {
	h.pin(rollHit, 0)
	h.pin(rollCrit, 99)
	h.pin(rollDouble, 99)
	h.pin(rollSpellHit, 0)
}

// --- 명령 ---

// do applies a command and fails the test if it is refused; try returns the refusal instead.
func (h *v6H) do(c Command) Result {
	h.t.Helper()
	r, err := h.try(c)
	if err != nil {
		h.t.Fatalf("%+v: %v", c, err)
	}
	return r
}
func (h *v6H) try(c Command) (Result, error) {
	h.t.Helper()
	r, err := h.e.Apply(c)
	if err == nil && !h.KeepLearning {
		h.e.state.Learning, h.e.state.PendingLearning = nil, nil
	}
	return r, err
}
func (h *v6H) attack(a, v string) Result {
	h.t.Helper()
	return h.do(Command{Kind: "attack", Actor: a, Target: v})
}

// skill uses a skill on a unit (a self skill takes its user); skillAt on a cell.
func (h *v6H) skill(a, skill, target string) Result {
	h.t.Helper()
	h.needSkill(skill)
	return h.do(Command{Kind: "skill", Actor: a, Skill: skill, Target: target})
}
func (h *v6H) skillAt(a, skill string, x, y int) Result {
	h.t.Helper()
	h.needSkill(skill)
	return h.do(Command{Kind: "skill", Actor: a, Skill: skill, X: x, Y: y})
}
func (h *v6H) move(a string, x, y int) Result {
	h.t.Helper()
	return h.do(Command{Kind: "move", Actor: a, X: x, Y: y})
}
func (h *v6H) wait(a string) Result { h.t.Helper(); return h.do(Command{Kind: "wait", Actor: a}) }

// endSide ends the side whose turn it is; the next side's turn starts (its turn-start rules run). No AI
// plays: in the enemy turn the test commands the enemy units itself.
func (h *v6H) endSide() Result { h.t.Helper(); return h.do(Command{Kind: "end"}) }

// nextOwnTurn ends sides until the player's turn starts again (ally → enemy → ally).
func (h *v6H) nextOwnTurn() []Result {
	h.t.Helper()
	var out []Result
	for range 6 {
		out = append(out, h.endSide())
		if h.e.state.Turn == "ally" {
			return out
		}
	}
	h.t.Fatalf("the player's turn never came back")
	return nil
}

// --- 사건 모으기 ---

// v6Blow is one blow as the events tell it: who struck whom, whether it was the attack's second strike,
// whether it landed, whether it was critical, and the damage it dealt (a missed blow can deal some: 급소).
// Text says what stopped a blocked blow ("ward_physical").
type v6Blow struct {
	Actor, Target           string
	Second, Hit, Crit, Miss bool
	Damage                  int
	Text                    string
}

// v6Blows reads the blows of a command's events in order. Damage a unit pays itself (skill HP cost) is not
// a blow. Read it from attack and skill results, not from the end of a side (poison and fire are no blows).
func v6Blows(r Result) []v6Blow {
	type key struct{ a, v string }
	second, crit := map[key]bool{}, map[key]bool{}
	var out []v6Blow
	for i := 0; i < len(r.Events); i++ {
		ev := r.Events[i]
		k := key{ev.Actor, ev.Target}
		switch ev.Kind {
		case "double":
			second[k] = true
		case "critical":
			crit[k] = true
		case "miss":
			b := v6Blow{Actor: ev.Actor, Target: ev.Target, Second: second[k], Miss: true, Text: ev.Text}
			if i+1 < len(r.Events) && r.Events[i+1].Kind == "damage" && r.Events[i+1].Actor == ev.Actor && r.Events[i+1].Target == ev.Target {
				i++
				b.Damage = r.Events[i].Amount
			}
			delete(second, k)
			out = append(out, b)
		case "damage":
			if ev.Actor == ev.Target || ev.Actor == "" {
				continue
			}
			out = append(out, v6Blow{Actor: ev.Actor, Target: ev.Target, Second: second[k], Hit: true, Crit: crit[k], Damage: ev.Amount})
			delete(second, k)
			delete(crit, k)
		}
	}
	return out
}

// blows are the blows actor struck at target in r ("" matches anyone).
func (h *v6H) blows(r Result, actor, target string) []v6Blow {
	var out []v6Blow
	for _, b := range v6Blows(r) {
		if (actor == "" || b.Actor == actor) && (target == "" || b.Target == target) {
			out = append(out, b)
		}
	}
	return out
}

// heals are the HP recoveries ("heal" events) target received in r, in order.
func (h *v6H) heals(r Result, target string) []int {
	var out []int
	for _, ev := range r.Events {
		if ev.Kind == "heal" && ev.Target == target {
			out = append(out, ev.Amount)
		}
	}
	return out
}

// events are the events of a kind in r.
func (h *v6H) events(r Result, kind string) []Event {
	var out []Event
	for _, ev := range r.Events {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// --- 순수 계산 (보조: 정확한 계수 비교는 대조 실행으로) ---

// rawDamage is the unrounded damage of a plain first blow of a at v with skill ("" the basic attack) as
// the units stand now: base × every coefficient, before the share, iron armour and the floor. With no
// coefficient term on either side it is B, the base of 0.2·0.3절.
func (h *v6H) rawDamage(a, v, skill string) float64 {
	h.t.Helper()
	return h.e.damage(h.unit(a), h.unit(v), h.needSkill(skill))
}

// hitChance, critChance and doubleChance are the chances in percent the rules give now, before any
// difficulty bias (the arena's hard difficulty has none).
func (h *v6H) hitChance(a, v, skill string) float64 {
	h.t.Helper()
	return h.e.hitChanceFor(h.unit(a), h.unit(v), h.needSkill(skill), true)
}
func (h *v6H) critChance(a, v, skill string) float64 {
	h.t.Helper()
	return h.e.critChance(h.unit(a), h.unit(v), h.needSkill(skill))
}
func (h *v6H) doubleChance(a, v, skill string) float64 {
	h.t.Helper()
	return h.e.doubleChance(h.unit(a), h.unit(v), h.needSkill(skill))
}

// --- 대조 실행 ---

// fork is an independent copy of the battle as it stands, sharing the data: change only the state in a
// fork (traits, statuses, cells of units), never the data, or the change leaks into h.
func (h *v6H) fork() *v6H {
	f := fromState(h.e.data, h.e.Snapshot())
	f.unchecked = true
	f.pinned = maps.Clone(h.e.pinned)
	return &v6H{t: h.t, e: f, KeepLearning: h.KeepLearning}
}

// baseWithout is B for a's plain blow at v measured on a fork from which strip took every coefficient term
// (the traits and statuses under test): rawDamage there.
func (h *v6H) baseWithout(a, v, skill string, strip func(f *v6H)) float64 {
	h.t.Helper()
	f := h.fork()
	if strip != nil {
		strip(f)
	}
	return f.rawDamage(a, v, skill)
}

// v6Floor is the damage a blow of coefficient k deals on base b: floor(b × k) as hand-reckoned, with a hair
// of slack for binary fractions (0.7 is not exact). Use it for every expected damage.
func v6Floor(b, k float64) int { return int(math.Floor(b*k + 1e-9)) }

// --- 기대값 ---

// v6Case is one designed case of testdata/v6/expected-<영역>.json (format in tests-guide.md).
type v6Case struct {
	ID        string         `json:"id"`
	Trait     string         `json:"trait"`
	Name      string         `json:"name"`
	Kind      string         `json:"kind"`
	Related   []string       `json:"related"`
	Stage     int            `json:"stage"`
	Opponent  bool           `json:"opponent"`
	Section   int            `json:"section,omitempty"`
	Setup     string         `json:"setup"`
	Action    string         `json:"action"`
	Expect    map[string]any `json:"expect"`
	Calc      string         `json:"calc"`
	Doc       string         `json:"doc"`
	Decisions []string       `json:"decisions"`
	Go        string         `json:"go"`
}

type v6File struct {
	Note  string   `json:"note,omitempty"`
	Cases []v6Case `json:"cases"`
}

var (
	v6FilesMu sync.Mutex
	v6Files   = map[string]map[string]v6Case{}
)

const v6ExpectDir = "testdata/v6"

// v6ReadFile reads one expected file strictly: unknown fields are errors.
func v6ReadFile(path string) (v6File, error) {
	var f v6File
	b, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return f, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// v6CaseOf is the case of that id. A case missing from its file fails the test, and so does a case run
// under another test name than its go field says (the link the coverage test reads).
func v6CaseOf(t testing.TB, id string) v6Case {
	t.Helper()
	domain, _, ok := strings.Cut(id, "-")
	if !ok {
		t.Fatalf("case id %q has no domain", id)
	}
	v6FilesMu.Lock()
	cases, loaded := v6Files[domain]
	if !loaded {
		f, err := v6ReadFile(filepath.Join(v6ExpectDir, "expected-"+domain+".json"))
		if err != nil {
			v6FilesMu.Unlock()
			t.Fatalf("expected file of domain %s: %v", domain, err)
		}
		cases = map[string]v6Case{}
		for _, c := range f.Cases {
			cases[c.ID] = c
		}
		v6Files[domain] = cases
	}
	v6FilesMu.Unlock()
	c, ok := cases[id]
	if !ok {
		t.Fatalf("case %s is not in expected-%s.json", id, domain)
	}
	if c.Go != t.Name() {
		t.Errorf("case %s runs as %s but its go field says %s", id, t.Name(), c.Go)
	}
	return c
}

// v6Expect is the expect object of the case: every number a test compares comes from here, never from
// the test code.
func v6Expect(t testing.TB, id string) v6X {
	t.Helper()
	c := v6CaseOf(t, id)
	return v6X{t: t, path: id, m: c.Expect}
}

// v6X reads expected values; a missing key or a value of another type fails the test.
type v6X struct {
	t    testing.TB
	path string
	m    map[string]any
}

func (x v6X) get(k string) any {
	x.t.Helper()
	v, ok := x.m[k]
	if !ok {
		x.t.Fatalf("%s: expect has no %q", x.path, k)
	}
	return v
}
func (x v6X) Has(k string) bool    { _, ok := x.m[k]; return ok }
func (x v6X) IsNull(k string) bool { x.t.Helper(); return x.get(k) == nil }
func (x v6X) Keys() []string       { return slices.Sorted(maps.Keys(x.m)) }
func (x v6X) Float(k string) float64 {
	x.t.Helper()
	f, ok := x.get(k).(float64)
	if !ok {
		x.t.Fatalf("%s.%s: %v is not a number", x.path, k, x.m[k])
	}
	return f
}
func (x v6X) Int(k string) int {
	x.t.Helper()
	f := x.Float(k)
	if f != math.Trunc(f) {
		x.t.Fatalf("%s.%s: %v is not an integer", x.path, k, f)
	}
	return int(f)
}
func (x v6X) Bool(k string) bool {
	x.t.Helper()
	b, ok := x.get(k).(bool)
	if !ok {
		x.t.Fatalf("%s.%s: %v is not a bool", x.path, k, x.m[k])
	}
	return b
}
func (x v6X) Str(k string) string {
	x.t.Helper()
	s, ok := x.get(k).(string)
	if !ok {
		x.t.Fatalf("%s.%s: %v is not a string", x.path, k, x.m[k])
	}
	return s
}
func (x v6X) list(k string) []any {
	x.t.Helper()
	l, ok := x.get(k).([]any)
	if !ok {
		x.t.Fatalf("%s.%s: %v is not a list", x.path, k, x.m[k])
	}
	return l
}
func (x v6X) Floats(k string) []float64 {
	x.t.Helper()
	var out []float64
	for i, v := range x.list(k) {
		f, ok := v.(float64)
		if !ok {
			x.t.Fatalf("%s.%s[%d]: %v is not a number", x.path, k, i, v)
		}
		out = append(out, f)
	}
	return out
}
func (x v6X) Ints(k string) []int {
	x.t.Helper()
	var out []int
	for i, f := range x.Floats(k) {
		if f != math.Trunc(f) {
			x.t.Fatalf("%s.%s[%d]: %v is not an integer", x.path, k, i, f)
		}
		out = append(out, int(f))
	}
	return out
}
func (x v6X) Strs(k string) []string {
	x.t.Helper()
	var out []string
	for i, v := range x.list(k) {
		s, ok := v.(string)
		if !ok {
			x.t.Fatalf("%s.%s[%d]: %v is not a string", x.path, k, i, v)
		}
		out = append(out, s)
	}
	return out
}
func (x v6X) Sub(k string) v6X {
	x.t.Helper()
	m, ok := x.get(k).(map[string]any)
	if !ok {
		x.t.Fatalf("%s.%s: %v is not an object", x.path, k, x.m[k])
	}
	return v6X{t: x.t, path: x.path + "." + k, m: m}
}

// --- 커버리지 메타 테스트 ---

const v6CatalogPath = "../../docs/ver6/catalog.json"

// v6SystemSections are the sections of rules-systems.md whose rules the S domain covers, two cases each.
var v6SystemSections = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}

var v6CaseID = regexp.MustCompile(`^([A-ESX])-([a-z0-9_]+)-([0-9]+)$`)

// v6TestBodies maps each Test function of the package's test files (every build tag) to the string
// literals in its body, so that a case's go field can be checked without compiling the tagged files.
func v6TestBodies(t *testing.T) map[string]map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]bool{}
	fs := token.NewFileSet()
	for _, path := range files {
		f, err := parser.ParseFile(fs, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Body == nil {
				continue
			}
			lits := map[string]bool{}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if b, ok := n.(*ast.BasicLit); ok && b.Kind == token.STRING {
					if s, err := strconv.Unquote(b.Value); err == nil {
						lits[s] = true
					}
				}
				return true
			})
			if prev, dup := out[fn.Name.Name]; dup {
				t.Errorf("test %s is declared twice (%s)", fn.Name.Name, path)
				maps.Copy(lits, prev)
			}
			out[fn.Name.Name] = lits
		}
	}
	return out
}

// TestV6Coverage checks the designed ver6 cases: every catalog trait has a single, a boundary and a combo
// case, every rules-systems.md section (1–12) two cases, and every case names the test that runs it
// (go = "TestFunc/<case id>" with the id written in that function). Malformed files, duplicate or
// ill-formed ids, unknown traits and empty fields always fail. Missing coverage and broken links fail only
// with V6_COVERAGE=1 (the freeze); otherwise they are reported. The share of combos with an opponent's
// trait is reported per domain and never fails.
func TestV6Coverage(t *testing.T) {
	strict := os.Getenv("V6_COVERAGE") == "1"
	gap := t.Logf
	if strict {
		gap = t.Errorf
	}
	var catalog struct {
		Traits []struct {
			ID, Name, Domain string
			Stages           []struct{ ID string }
		} `json:"traits"`
	}
	b, err := os.ReadFile(v6CatalogPath)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if err := json.Unmarshal(b, &catalog); err != nil {
		t.Fatalf("catalog: %v", err)
	}
	domainOf := map[string]string{}
	stageOf := map[string]bool{}
	for _, tr := range catalog.Traits {
		domainOf[tr.ID] = tr.Domain
		for _, s := range tr.Stages {
			stageOf[s.ID] = true
		}
	}

	files, _ := filepath.Glob(filepath.Join(v6ExpectDir, "expected-*.json"))
	type tally struct{ single, boundary, combo int }
	byTrait := map[string]*tally{}
	bySection := map[int]int{}
	combos, opponents := map[string]int{}, map[string]int{}
	seen := map[string]string{}
	var all []v6Case
	for _, path := range files {
		domain := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "expected-"), ".json")
		f, err := v6ReadFile(path)
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		for _, c := range f.Cases {
			where := filepath.Base(path) + " " + c.ID
			if prev, dup := seen[c.ID]; dup {
				t.Errorf("%s: id already used in %s", where, prev)
			}
			seen[c.ID] = filepath.Base(path)
			m := v6CaseID.FindStringSubmatch(c.ID)
			switch {
			case m == nil:
				t.Errorf("%s: id is not <영역>-<특성 id>-<번호>", where)
				continue
			case m[1] != domain:
				t.Errorf("%s: id's domain %s is not the file's %s", where, m[1], domain)
			}
			if !slices.Contains([]string{"single", "boundary", "combo"}, c.Kind) {
				t.Errorf("%s: kind %q", where, c.Kind)
			}
			for name, v := range map[string]string{"name": c.Name, "setup": c.Setup, "action": c.Action, "calc": c.Calc, "doc": c.Doc, "go": c.Go} {
				if strings.TrimSpace(v) == "" {
					t.Errorf("%s: empty %s", where, name)
				}
			}
			if len(c.Expect) == 0 {
				t.Errorf("%s: empty expect", where)
			}
			if c.Kind == "combo" && len(c.Related) == 0 {
				t.Errorf("%s: a combo names its related traits", where)
			}
			for _, r := range c.Related {
				if domainOf[r] == "" && !stageOf[r] {
					t.Errorf("%s: related %q is no catalog trait or stage", where, r)
				}
			}
			if domain == "S" {
				if !slices.Contains(v6SystemSections, c.Section) {
					t.Errorf("%s: section %d is not one of rules-systems.md 1–12", where, c.Section)
				}
				if m[2] != strconv.Itoa(c.Section) {
					t.Errorf("%s: an S id is S-<section>-<n>, section %d", where, c.Section)
				}
				bySection[c.Section]++
			} else if domain == "X" {
				// 보충 사례(D-310): 여러 영역의 특성을 가로지르므로 영역·집계를 보지 않고, 특성이 있으면 catalog에 있는지만 본다.
				if c.Trait != "" && domainOf[c.Trait] == "" {
					t.Errorf("%s: trait %q is not in catalog.json", where, c.Trait)
				}
			} else {
				if m[2] != c.Trait {
					t.Errorf("%s: id names %s but trait is %s", where, m[2], c.Trait)
				}
				switch d := domainOf[c.Trait]; {
				case d == "":
					t.Errorf("%s: trait %q is not in catalog.json", where, c.Trait)
					continue
				case d != domain:
					t.Errorf("%s: %s belongs to domain %s", where, c.Trait, d)
				}
				if byTrait[c.Trait] == nil {
					byTrait[c.Trait] = &tally{}
				}
				switch c.Kind {
				case "single":
					byTrait[c.Trait].single++
				case "boundary":
					byTrait[c.Trait].boundary++
				case "combo":
					byTrait[c.Trait].combo++
				}
			}
			if c.Kind == "combo" {
				combos[domain]++
				if c.Opponent {
					opponents[domain]++
				}
			}
			all = append(all, c)
		}
	}

	bodies := v6TestBodies(t)
	broken := 0
	for _, c := range all {
		fn, sub, _ := strings.Cut(c.Go, "/")
		parts := strings.Split(sub, "/")
		switch lits, ok := bodies[fn]; {
		case !ok:
			gap("%s: test %s is not in any test file", c.ID, fn)
			broken++
		case parts[len(parts)-1] != c.ID:
			gap("%s: go %s does not end in the case id", c.ID, c.Go)
			broken++
		case !lits[c.ID]:
			gap("%s: %s never names the case id", c.ID, fn)
			broken++
		}
	}

	missing := map[string][]string{}
	for _, tr := range catalog.Traits {
		n := byTrait[tr.ID]
		if n == nil {
			n = &tally{}
		}
		var lack []string
		if n.single < 1 {
			lack = append(lack, "single")
		}
		if n.boundary < 1 {
			lack = append(lack, "boundary")
		}
		if n.combo < 1 {
			lack = append(lack, "combo")
		}
		if len(lack) > 0 {
			missing[tr.Domain] = append(missing[tr.Domain], fmt.Sprintf("%s(%s) %s", tr.Name, tr.ID, strings.Join(lack, "·")))
		}
	}
	domains := slices.Sorted(maps.Keys(missing))
	for _, d := range domains {
		sort.Strings(missing[d])
		gap("domain %s: %d traits short of single·boundary·combo: %s", d, len(missing[d]), strings.Join(missing[d], ", "))
	}
	for _, s := range v6SystemSections {
		if bySection[s] < 2 {
			gap("domain S: rules-systems.md §%d has %d cases, needs 2", s, bySection[s])
		}
	}
	for _, d := range []string{"A", "B", "C", "D", "E", "S", "X"} {
		if combos[d] > 0 {
			t.Logf("domain %s: %d of %d combos hold an opponent's trait (%.0f%%; the guide asks for half or more)", d, opponents[d], combos[d], 100*float64(opponents[d])/float64(combos[d]))
		}
	}
	t.Logf("ver6 cases: %d in %d files, %d traits fully covered of %d, %d broken links", len(all), len(files),
		len(catalog.Traits)-func() int {
			n := 0
			for _, l := range missing {
				n += len(l)
			}
			return n
		}(), len(catalog.Traits), broken)
}

// --- 하네스 자체 시험 (태그 없음, 개편 전후 모두 통과해야 한다) ---

type v6Stop struct{}

// v6Rec stands in for a test to catch what the harness reports: Fatalf stops the function under check.
type v6Rec struct {
	testing.TB
	msg string
}

func (r *v6Rec) Helper()                   {}
func (r *v6Rec) Error(a ...any)            { r.msg = fmt.Sprint(a...) }
func (r *v6Rec) Errorf(f string, a ...any) { r.msg = fmt.Sprintf(f, a...) }
func (r *v6Rec) Fatal(a ...any)            { r.msg = fmt.Sprint(a...); panic(v6Stop{}) }
func (r *v6Rec) Fatalf(f string, a ...any) { r.msg = fmt.Sprintf(f, a...); panic(v6Stop{}) }
func (r *v6Rec) FailNow()                  { panic(v6Stop{}) }

// v6FailMessage is what the harness reported running f, "" when it reported nothing.
func v6FailMessage(t *testing.T, f func(tb testing.TB)) (msg string) {
	r := &v6Rec{TB: t}
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(v6Stop); !ok {
				panic(p)
			}
			msg = r.msg
		}
	}()
	f(r)
	return r.msg
}

func TestV6Harness(t *testing.T) {
	duel := func(tb testing.TB) *v6H {
		h := v6Arena(tb)
		h.place("a", v6Unit{X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		return h
	}

	t.Run("the arena is an empty open field in the player's turn", func(t *testing.T) {
		h := v6Arena(t)
		if h.e.state.Phase != "battle" || h.e.state.Turn != "ally" || len(h.e.unitIDs) != 0 {
			t.Fatalf("phase %s turn %s units %v", h.e.state.Phase, h.e.state.Turn, keys(h.e.unitIDs))
		}
		for y := range v6Height {
			for x := range v6Width {
				if c := h.cell(x, y); c != v6Plain {
					t.Fatalf("cell (%d,%d) is %s", x, y, c)
				}
			}
		}
		h.ground(3, 3, "n--")
		if h.cell(3, 3) != "n--" || v6Arena(t).cell(3, 3) != v6Plain {
			t.Fatal("a cell set in one arena must stay there")
		}
	})

	t.Run("unknown ids fail at once", func(t *testing.T) {
		for want, f := range map[string]func(tb testing.TB){
			"unknown trait v6_none":     func(tb testing.TB) { v6Arena(tb).place("a", v6Unit{Traits: []string{"v6_none"}}) },
			"unknown class v6_none":     func(tb testing.TB) { v6Arena(tb).place("a", v6Unit{Class: "v6_none"}) },
			"unknown equipment v6_none": func(tb testing.TB) { v6Arena(tb).place("a", v6Unit{Equip: []string{"v6_none"}}) },
			"unknown skill v6_none":     func(tb testing.TB) { duel(tb).skill("a", "v6_none", "d") },
			"unknown trait v6_dep":      func(tb testing.TB) { v6Arena(tb).place("a", v6Unit{Deputy: &v6Unit{Traits: []string{"v6_dep"}}}) },
			"unknown trait v6_late":     func(tb testing.TB) { duel(tb).learn("a", "v6_late") },
		} {
			if got := v6FailMessage(t, f); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}
	})

	t.Run("a case missing from its file fails", func(t *testing.T) {
		msg := v6FailMessage(t, func(tb testing.TB) { v6Expect(tb, "A-v6_none-1") })
		if !strings.Contains(msg, "is not in expected-A.json") {
			t.Fatalf("got %q", msg)
		}
	})

	t.Run("each test has its own data", func(t *testing.T) {
		h := v6Arena(t)
		h.e.data.Traits["v6_tmp"] = content.Trait{}
		for k := range h.e.data.Traits["drain"].Effects {
			h.e.data.Traits["drain"].Effects[k] = 99
		}
		g := v6Arena(t)
		if _, ok := g.e.data.Traits["v6_tmp"]; ok {
			t.Fatal("a trait added in one test leaked")
		}
		for k, v := range g.e.data.Traits["drain"].Effects {
			if v == 99 {
				t.Fatalf("an effect changed in one test leaked: %s", k)
			}
		}
	})

	t.Run("a plain blow deals floor(B) and the counter half", func(t *testing.T) {
		h := duel(t)
		B, back := h.rawDamage("a", "d", ""), h.rawDamage("d", "a", "")
		r := h.attack("a", "d")
		bs, cs := h.blows(r, "a", "d"), h.blows(r, "d", "a")
		if len(bs) != 1 || bs[0].Damage != v6Floor(B, 1) || bs[0].Second || bs[0].Crit {
			t.Fatalf("blows %+v, B %v", bs, B)
		}
		if len(cs) != 1 || cs[0].Damage != v6Floor(back, 0.5) {
			t.Fatalf("counter %+v, B %v", cs, back)
		}
	})

	t.Run("pins decide the rolls without moving the RNG", func(t *testing.T) {
		h := duel(t)
		h.pin(rollDouble, 0)
		B := h.rawDamage("a", "d", "")
		rng := h.e.state.RNG
		bs := h.blows(h.attack("a", "d"), "a", "d")
		if len(bs) != 2 || !bs[1].Second || bs[1].Damage != v6Floor(B, 0.5) {
			t.Fatalf("blows %+v, B %v", bs, B)
		}
		if h.e.state.RNG != rng {
			t.Fatal("a pinned exchange moved the RNG")
		}
		m := duel(t)
		m.pin(rollHit, 99) // equal agility: 80% to hit
		r := m.attack("a", "d")
		if bs := m.blows(r, "a", "d"); len(bs) != 1 || !bs[0].Miss || bs[0].Damage != 0 {
			t.Fatalf("miss %+v", bs)
		}
		u := duel(t)
		u.unpin(rollHit)
		rng = u.e.state.RNG
		u.attack("a", "d")
		if u.e.state.RNG == rng {
			t.Fatal("an unpinned hit roll must draw")
		}
	})

	t.Run("a fork is independent of its battle", func(t *testing.T) {
		h := duel(t)
		hp := h.unit("d").HP
		f := h.fork()
		f.status("d", "defense", 3, 20)
		f.attack("a", "d")
		if h.unit("d").HP != hp || h.statusOf("d", "defense").Turns != 0 {
			t.Fatal("the fork changed its battle")
		}
		if f.e.pinned[rollHit] != 0 || len(f.e.pinned) != 4 {
			t.Fatalf("pins %v", f.e.pinned)
		}
	})

	t.Run("sides pass without AI", func(t *testing.T) {
		h := duel(t)
		h.endSide()
		if h.e.state.Turn != "enemy" {
			t.Fatalf("turn %s", h.e.state.Turn)
		}
		h.attack("d", "a")
		h.nextOwnTurn()
		if h.e.state.Turn != "ally" || h.e.state.Round != 2 {
			t.Fatalf("turn %s round %d", h.e.state.Turn, h.e.state.Round)
		}
	})

	t.Run("a deputy lends its traits, an enemy fights for the enemy", func(t *testing.T) {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"diagonal"}}})
		h.place("d", v6Unit{Side: "enemy", X: 9, Y: 9})
		if !slices.Contains(h.traitsOf("a"), "diagonal") || h.char("a").Deputy != "a_dep" {
			t.Fatalf("traits %v", h.traitsOf("a"))
		}
		if h.unit("d").Faction != "enemy" || h.unit("a").HP != h.maxHP("a") {
			t.Fatal("placement")
		}
		same := v6Arena(t)
		same.place("a", v6Unit{X: 5, Y: 6})
		if same.stats("a") != h.stats("a") {
			t.Fatal("a deputy with lower attributes must not change the stats")
		}
	})
}
