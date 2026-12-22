package core

import (
	"encoding/json"
	"fmt"
	"github.com/mlange-42/ark/ecs"
	"maps"
	"runtime/debug"
	"slices"
	"sort"
	"srpg/internal/content"
	"strconv"
	"strings"
	"testing"
)

type Engine struct {
	// OnLine, when set, is told of every battle line as it is said: the speaker as it stands then, the line, its
	// Listener and the listeners standing on the field. A checking tool's hook; the rules never read it.
	OnLine           func(speaker Unit, text, listener string, heard []Unit)
	data             *content.Data
	state            State
	world            *ecs.World
	chars            *ecs.Map1[Character]
	units            *ecs.Map1[Unit]
	charIDs, unitIDs map[string]ecs.Entity
	events           []Event
	entered          []string // the nodes enter walked through since the engine was made or the last command (Entered)
	turnStarted      string   // the faction whose turn this command began, for turnstart conditions
	lastActor        string   // who the command in progress is for, so a duel knows who moved to meet whom
	caster           string   // who is using a skill now, and the spell points it began with (인내)
	castMP           int
	reprisalActor    string
	reprisalBonus    float64
	aimAt            string            // the target of the ordered attack under way whose first blow still takes aimShare
	aimShare         float64           // what 재기 and 격려 add to that blow, taken out as the attack began
	critLanded       bool              // a critical of the ordered attack under way hurt someone (전의)
	sweeping         bool              // 요극 is striking: its blows are not the ordered attack itself (기습)
	exposed          map[string]bool   // the foes 허점 already slowed in the ordered attack under way, once each
	frees            map[string]string // the free trait of each class asked so far (freeTrait)
	immortal         string            // who no blow brings below 1 HP (SetImmortal, simulators only)
	unchecked        bool              // a test fixture that bends the rules: Apply skips the restore check of tests
	onApply          func(Command)     // told every operation done on the engine (OnApply), for tapes
	history          *History          // where every operation done on the engine is kept (Record)
	// the experience a command earns, gathered by officer and given at its end in one sum each (Apply)
	pooling   bool
	pool      map[string]int
	pooled    []string
	readCache *engineReadCache
	pinned    map[rollKind]int // tests only, never in the state: a roll of a pinned kind takes this value (roll)
}

// rollKind is a chance roll a test may pin: a blow's hit, critical and double rolls and a support or status
// spell's hit roll. Every other roll draws from rand.
type rollKind uint8

const (
	rollHit rollKind = iota
	rollCrit
	rollDouble
	rollSpellHit
)

// roll draws a roll of kind k below n, or takes the value a test pinned for k without moving the RNG.
func (e *Engine) roll(k rollKind, n int) int {
	if v, ok := e.pinned[k]; ok {
		return v % n
	}
	return e.rand(n)
}

func copyOf[T any](v T) T { b, _ := json.Marshal(v); var c T; _ = json.Unmarshal(b, &c); return c }
func New(d *content.Data, seed uint64) *Engine {
	e := begin(d, seed, "normal")
	e.enter()
	return e
}

// NewGame is a new game at the given difficulty ("" is normal).
func NewGame(d *content.Data, seed uint64, difficulty string) (*Engine, error) {
	return NewGameWithRandom(d, seed, difficulty, content.RandomOptions{})
}

// NewGameWithRandom is a new game at the given difficulty and optional trait randomization.
func NewGameWithRandom(d *content.Data, seed uint64, difficulty string, randOpt content.RandomOptions) (*Engine, error) {
	e, err := beginAtWith(d, seed, difficulty, randOpt)
	if err != nil {
		return nil, err
	}
	e.enter()
	return e, nil
}

// beginAt is begin at the given difficulty ("" is normal).
func beginAt(d *content.Data, seed uint64, difficulty string) (*Engine, error) {
	return beginAtWith(d, seed, difficulty, content.RandomOptions{})
}

func beginAtWith(d *content.Data, seed uint64, difficulty string, randOpt content.RandomOptions) (*Engine, error) {
	if difficulty == "" {
		difficulty = "normal"
	}
	if _, ok := d.Rules.DifficultyOf(difficulty); !ok && difficulty != "normal" {
		return nil, fail("UnknownDifficulty")
	}
	return beginWith(d, seed, difficulty, randOpt), nil
}

// difficulty is what the campaign's difficulty changes; a game whose rules name none plays as normal.
func (e *Engine) difficulty() content.Difficulty {
	if v, ok := e.data.Rules.DifficultyOf(e.state.Difficulty); ok {
		return v
	}
	return content.Difficulty{ID: "normal", XPPct: 100}
}

// xpScale is the share of experience the party earns: the player's setting times the difficulty's.
func (e *Engine) xpScale() float64 {
	f := float64(e.difficulty().XPPct) / 100
	if p := e.state.XPPct; p > 0 {
		f *= float64(p) / 100
	}
	return f
}

// begin is a new game before it enters its first node.
func begin(d *content.Data, seed uint64, difficulty string) *Engine {
	return beginWith(d, seed, difficulty, content.RandomOptions{})
}

func beginWith(d *content.Data, seed uint64, difficulty string, randOpt content.RandomOptions) *Engine {
	c := d.Campaign
	s := State{Format: 5, AI: AIPolicyVersion, Difficulty: difficulty, Random: randOpt, Core: CoreVersion, Rules: RulesVersion, Content: d.Version, ContentHash: d.Hash, DataRev: d.Migration.LatestRev(),
		Seed: seed, RNG: seed, Phase: "scenario", Node: c.Start, Inventory: copyOf(c.Inventory), Warehouse: copyOf(c.Warehouse),
		Deployment: append([]string{}, c.Deployment...), Executed: map[string]bool{}, Flags: map[string]int{}, Choices: map[string]string{}, Money: c.Money}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	if s.Warehouse == nil {
		s.Warehouse = map[string]int{}
	}
	e := fromState(d, s)
	level := e.data.Rules.StageLevel(1)
	for _, id := range c.Roster {
		if level > 0 {
			e.addCharacterAt(id, id, level)
		} else {
			e.addCharacter(id, id)
		}
	}
	e.joinBefore(c.Start)
	return e
}
func fromState(d *content.Data, s State) *Engine {
	d = d.ForDifficulty(s.Difficulty).ForRandom(s.Random)
	e := &Engine{
		data:    d,
		state:   s,
		world:   ecs.NewWorld(64),
		charIDs: make(map[string]ecs.Entity, len(s.Characters)),
		unitIDs: make(map[string]ecs.Entity, len(s.Units)),
	}
	e.chars = ecs.NewMap1[Character](e.world)
	e.units = ecs.NewMap1[Unit](e.world)
	for i := range s.Characters {
		c := s.Characters[i]
		e.charIDs[c.ID] = e.chars.NewEntity(&c)
	}
	for i := range s.Units {
		u := s.Units[i]
		e.unitIDs[u.ID] = e.units.NewEntity(&u)
	}
	e.state.Characters = nil
	e.state.Units = nil
	return e
}
func (e *Engine) Snapshot() State { return cloneState(e.current()) }

func cloneState(src State) State {
	s := src
	s.Characters = cloneChars(src.Characters)
	s.Away = cloneChars(src.Away)
	s.Units = cloneUnits(src.Units)
	s.Inventory = maps.Clone(src.Inventory)
	s.Warehouse = maps.Clone(src.Warehouse)
	s.Deployment = slices.Clone(src.Deployment)
	s.Executed = maps.Clone(src.Executed)
	s.Flags = maps.Clone(src.Flags)
	s.PendingFlags = maps.Clone(src.PendingFlags)
	if src.Fired != nil {
		s.Fired = make(map[string][]int, len(src.Fired))
		for k, v := range src.Fired {
			s.Fired[k] = slices.Clone(v)
		}
	}
	s.TileStates = slices.Clone(src.TileStates)
	s.Goals = cloneGoals(src.Goals)
	s.Choices = maps.Clone(src.Choices)
	s.Learning = slices.Clone(src.Learning)
	if src.Merit != nil {
		m := Merit{
			XP:     maps.Clone(src.Merit.XP),
			From:   maps.Clone(src.Merit.From),
			Spoils: maps.Clone(src.Merit.Spoils),
		}
		s.Merit = &m
	}
	if src.Checkpoint != nil {
		cp := cloneState(*src.Checkpoint)
		s.Checkpoint = &cp
	}
	s.Guided = maps.Clone(src.Guided)
	return s
}

func cloneChars(src []Character) []Character {
	if src == nil {
		return nil
	}
	out := make([]Character, len(src))
	for i, c := range src {
		c.Learned = slices.Clone(c.Learned)
		if c.TraitsOverride != nil {
			cp := slices.Clone(*c.TraitsOverride)
			c.TraitsOverride = &cp
		}
		c.Equipment = maps.Clone(c.Equipment)
		c.Gifts = slices.Clone(c.Gifts)
		out[i] = c
	}
	return out
}

func cloneUnits(src []Unit) []Unit {
	if src == nil {
		return nil
	}
	out := make([]Unit, len(src))
	for i, u := range src {
		if u.Goal != nil {
			p := *u.Goal
			u.Goal = &p
		}
		if u.MovedFrom != nil {
			p := *u.MovedFrom
			u.MovedFrom = &p
		}
		u.Status = maps.Clone(u.Status)
		u.Items = maps.Clone(u.Items)
		out[i] = u
	}
	return out
}

func cloneGoals(src *content.Goals) *content.Goals {
	if src == nil {
		return nil
	}
	g := &content.Goals{}
	if src.Victory != nil {
		g.Victory = make([]content.Goal, len(src.Victory))
		for i, v := range src.Victory {
			v.If = slices.Clone(v.If)
			g.Victory[i] = v
		}
	}
	if src.Defeat != nil {
		g.Defeat = make([]content.Goal, len(src.Defeat))
		for i, v := range src.Defeat {
			v.If = slices.Clone(v.If)
			g.Defeat[i] = v
		}
	}
	if src.Sub != nil {
		g.Sub = make([]content.Objective, len(src.Sub))
		for i, v := range src.Sub {
			v.If = slices.Clone(v.If)
			v.Reward = maps.Clone(v.Reward)
			g.Sub[i] = v
		}
	}
	return g
}

// current is the state with its characters and units, sharing their maps and slices with the engine.
// A committed state is never changed in place (Apply runs a command on a copy and swaps it in), so
// what it shares stays as it was; readers must not change it.
func (e *Engine) current() State {
	s := e.state
	s.Characters = make([]Character, 0, len(e.charIDs))
	for _, id := range keys(e.charIDs) {
		s.Characters = append(s.Characters, *e.char(id))
	}
	s.Units = make([]Unit, 0, len(e.unitIDs))
	for _, id := range keys(e.unitIDs) {
		s.Units = append(s.Units, *e.unit(id))
	}
	return s
}
func keys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for id := range m {
		k = append(k, id)
	}
	sort.Strings(k)
	return k
}
func (e *Engine) char(id string) *Character {
	h, ok := e.charIDs[id]
	if !ok {
		return nil
	}
	return e.chars.Get(h)
}
func (e *Engine) unit(id string) *Unit {
	h, ok := e.unitIDs[id]
	if !ok {
		return nil
	}
	return e.units.Get(h)
}

// def is the data definition behind a character.
func (e *Engine) def(c *Character) content.Character { return e.data.Characters[c.Def] }
func (e *Engine) class(c *Character) content.Class   { return e.data.Classes[c.Class] }
func (e *Engine) unitClass(u *Unit) content.Class    { return e.class(e.char(u.Character)) }
func (e *Engine) unitDef(u *Unit) content.Character  { return e.def(e.char(u.Character)) }
func (e *Engine) name(c *Character) string {
	n := e.def(c).Name
	if i := strings.IndexByte(c.ID, '#'); i >= 0 {
		n += c.ID[i+1:]
	}
	return n
}

// addCharacter records a character made from definition def under id.
func (e *Engine) addCharacter(id, def string) *Character {
	return e.addCharacterAt(id, def, e.data.Characters[def].Level)
}

func (e *Engine) addCharacterAt(id, def string, level int) *Character {
	if c := e.char(id); c != nil {
		return c
	}
	d := e.data.Characters[def]
	c := Character{ID: id, Def: def, Class: e.promotedAt(def, d.Class, level), Level: level, Points: e.data.Rules.PointsPerLevel * level, Temp: d.Template, Equipment: map[string]string{}, Learned: []string{}}
	for _, eq := range d.Equipment {
		c.Equipment[e.data.Equipment[eq].Slot] = eq
	}
	e.charIDs[id] = e.chars.NewEntity(&c)
	o := e.char(id)
	e.refitGear(o)
	return o
}

// Observe is what a screen shows of the state. It shares the state's and the content's maps and
// slices instead of copying them: callers only read it.
func (e *Engine) Observe() Observation {
	if e.readCache != nil && e.readCache.hasObs {
		return e.readCache.obs
	}
	s := e.current()
	o := Observation{State: s, Dialogue: e.data.Node(s.Node)}
	if s.Phase == "deployment" || s.Phase == "battle" || s.Phase == "result" {
		m := e.stage()
		m.Tiles = slices.Clone(m.Tiles)
		for _, t := range s.TileStates {
			at := t.X*content.CellWidth + content.CellWidth - 1
			m.Tiles[t.Y] = m.Tiles[t.Y][:at] + t.State + m.Tiles[t.Y][at+1:]
		}
		if g := s.Goals; g != nil {
			m.Victory, m.Defeat, m.Sub = g.Victory, g.Defeat, g.Sub
		}
		o.Map = &m
	}
	o.UnitViews = make([]UnitView, 0, len(s.Units))
	for _, u := range s.Units {
		c := e.char(u.Character)
		o.UnitViews = append(o.UnitViews, UnitView{Unit: u, Name: e.name(c), Class: c.Class, Def: c.Def, Shoot: e.shootClass(&u), Weapon: e.weaponType(&u), Mount: e.mount(&u), Level: c.Level, XP: c.XP, XPRequired: XPPerLevel,
			XPProgress: ExperienceProgress(c.XP), Stats: e.stats(&u), Attributes: attributes(e.attributes(c)), Points: c.Points,
			Traits: e.traits(c), Skills: e.skills(c), Hidden: e.unitHidden(&u)})
	}
	for _, id := range s.Learning {
		c := e.char(id)
		o.Learners = append(o.Learners, Learner{ID: id, Name: e.name(c), Points: c.Points, Options: e.learnable(c)})
	}
	if e.readCache != nil {
		e.readCache.obs = o
		e.readCache.hasObs = true
	}
	return o
}

// ObservationCache keeps one engine's Observation until the engine is replaced or its state changes,
// so a screen that reads it every frame builds it once per change. A command counts a revision; the
// settings (SetDamagePct, SetXPPct) change the state without one, so they are compared
// too. What it returns is shared: callers read it and never change it.
type ObservationCache struct {
	e *Engine
	o Observation
}

func (c *ObservationCache) Of(e *Engine) Observation {
	s := &e.state
	if c.e != e || c.o.Revision != s.Revision || c.o.DamagePct != s.DamagePct || c.o.XPPct != s.XPPct {
		c.e, c.o = e, e.Observe()
	}
	return c.o
}

type codeError string

func (e codeError) Error() string { return string(e) }

// Data is the content bundle the engine runs.
func (e *Engine) Data() *content.Data { return e.data }
func fail(code string) error          { return codeError(code) }
func (e *Engine) Apply(c Command) (r Result, err error) {
	// A private ECS world is the transaction. Only a fully successful command is published.
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("InternalError: %v", p)
			if testing.Testing() { // a test that hits it says where
				err = fmt.Errorf("%w\n%s", err, debug.Stack())
			}
		}
	}()
	t := fromState(e.data, e.Snapshot())
	t.lastActor, t.immortal, t.unchecked, t.OnLine, t.pinned = c.Actor, e.immortal, e.unchecked, e.OnLine, e.pinned // the hook hears the lines as execute says them
	t.pooling = true
	if err = t.execute(c); err != nil {
		return Result{}, err
	}
	prevLearning := len(t.state.Learning)
	t.flushXP()
	if c.Kind == "skill" && t.data.Skills[c.Skill].Prep {
		for _, id := range t.state.Learning[prevLearning:] {
			if !contains(t.state.PendingLearning, id) {
				t.state.PendingLearning = append(t.state.PendingLearning, id)
			}
		}
		t.state.Learning = t.state.Learning[:prevLearning]
	} else if c.Kind == "attack" || c.Kind == "item" || c.Kind == "skill" || c.Kind == "wait" || c.Kind == "end_turn" {
		t.flushPendingLearning()
	}
	t.settle()
	if err = t.checkInMap(); err != nil {
		return Result{}, fmt.Errorf("%w (after %s by %s)", err, c.Kind, c.Actor)
	}
	t.state.Revision++
	if testing.Testing() && !e.unchecked {
		// Every state a command leaves must load again, or a save of it (or the move preview) breaks.
		if _, err := Restore(t.data, t.Snapshot()); err != nil {
			return Result{}, fmt.Errorf("%w (after %s by %s)", err, c.Kind, c.Actor)
		}
	}
	r = Result{t.state.Revision, t.events}
	e.replace(t)
	e.note(c)
	return r, nil
}

// OnApply has f told every operation done on this engine from now on, after it took effect: the commands Apply
// carries out and the History operations done outside it. Engines made from this one's state do not inherit it.
func (e *Engine) OnApply(f func(Command)) { e.onApply = f }

// checkInMap fails if a living unit stands outside the map: no command may leave one there.
func (e *Engine) checkInMap() error {
	if e.state.Phase != "battle" {
		return nil
	}
	s := e.data.Stages[e.state.Stage]
	for _, id := range keys(e.unitIDs) {
		if u := e.unit(id); u.HP > 0 && (u.X < 0 || u.Y < 0 || u.X >= s.Width || u.Y >= s.Height) {
			return fmt.Errorf("InternalError: unit %s at (%d,%d) is outside the %dx%d map", u.ID, u.X, u.Y, s.Width, s.Height)
		}
	}
	return nil
}

// replace makes e the engine t, keeping what lives outside the state (SetImmortal).
func (e *Engine) replace(t *Engine) {
	t.immortal, t.unchecked, t.onApply, t.history, t.OnLine, t.pinned = e.immortal, e.unchecked, e.onApply, e.history, e.OnLine, e.pinned
	*e = *t
}

// Retry takes a lost battle again from its preparation, as the party stood before it.
func (e *Engine) Retry() error {
	if err := e.retry(false); err != nil {
		return err
	}
	e.note(Command{Kind: OpRetry})
	return nil
}

// Resortie (재출진) takes a lost battle again from its preparation keeping what the officers grew in the lost try:
// their levels, experience and the trait points those brought. It makes the battle easier, so the game counts it
// (State.Resorties), and the saves and the story's end say how many times.
func (e *Engine) Resortie() error {
	if err := e.retry(true); err != nil {
		return err
	}
	e.note(Command{Kind: OpResortie})
	return nil
}

func (e *Engine) retry(keepGrowth bool) error {
	if e.state.Phase != "result" || e.state.Result != "defeat" || e.state.Checkpoint == nil {
		return fail("WrongPhase")
	}
	rev := e.state.Revision + 1
	cp := copyOf(*e.state.Checkpoint)
	resorties := e.state.Resorties
	if keepGrowth {
		resorties++
		grown := map[string]Character{}
		for _, c := range e.Snapshot().Characters { // the officers as they stand now, not as last written into the state
			grown[c.ID] = c
		}
		for i := range cp.Characters {
			c := &cp.Characters[i]
			if g, ok := grown[c.ID]; ok && g.Level > c.Level || ok && g.Level == c.Level && g.XP > c.XP {
				c.Level, c.XP, c.XPShareRemainder, c.Points = g.Level, g.XP, g.XPShareRemainder, c.Points+(g.Level-c.Level)*e.data.Rules.PointsPerLevel
			}
		}
	}
	cp.Resorties = resorties
	t, err := Restore(e.data, cp)
	if err != nil {
		return err
	}
	t.state.Revision, t.state.Guided = rev, e.state.Guided
	e.replace(t)
	return nil
}
func (e *Engine) rand(n int) int {
	e.state.RNG += 0x9e3779b97f4a7c15
	z := e.state.RNG
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31
	return int(z % uint64(n))
}
func (e *Engine) emit(k, a, t string, n int) {
	e.events = append(e.events, Event{Kind: k, Actor: a, Target: t, Amount: n})
}
func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// innate are the traits a character holds without learning them: an NPC's plan for its level and class, or the
// list its stage sets. Officers in the party hold none.
func innate(c *Character) []string {
	if c.TraitsOverride == nil {
		return nil
	}
	return *c.TraitsOverride
}

// traits is every trait the character has: innate (or set by its stage), learned, its class line's free one, given
// by equipment, and the deputy's own (innate, learned and free, not its equipment's); of one group only the highest
// stage counts, wherever it comes from.
func (e *Engine) traits(c *Character) []string {
	if e.readCache != nil && c != nil && e.char(c.ID) == c {
		if cached, ok := e.readCache.traits[c.ID]; ok {
			return cached
		}
	}
	var buf [32]string
	out := buf[:0]
	add := func(s []string) {
		for _, id := range s {
			if !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	add(innate(c))
	add(c.Learned)
	if f := e.freeTrait(c.Class); f != "" {
		add([]string{f})
	}
	for _, eq := range c.Equipment {
		add(e.data.Equipment[eq].Traits)
	}
	if d := e.char(c.Deputy); d != nil && !d.Dead {
		add(e.DeputyTraits(d.ID))
	}
	out = e.data.TraitHighest(out)
	slices.Sort(out)
	res := make([]string, len(out))
	copy(res, out)
	if e.readCache != nil && c != nil && e.char(c.ID) == c {
		e.readCache.traits[c.ID] = res
	}
	return res
}

// freeTrait is the trait a character serving in class holds for free (content.Data.FreeTrait), kept by the engine
// as it is asked for every trait lookup and the class lines do not change while the engine stands.
func (e *Engine) freeTrait(class string) string {
	if f, ok := e.frees[class]; ok {
		return f
	}
	if e.frees == nil {
		e.frees = map[string]string{}
	}
	f := e.data.FreeTrait(class)
	e.frees[class] = f
	return f
}

// fx totals one trait effect over the unit's traits and the stances its statuses put on it.
func (e *Engine) fx(u *Unit, key string) float64 {
	n := e.fxOf(e.char(u.Character), key)
	for id, st := range u.Status {
		if st.Turns > 0 {
			n += content.StatusEffects[id][key]
		}
	}
	return n
}

// fxOf totals one trait effect over the character's active traits: different traits add up, a group counts once.
func (e *Engine) fxOf(c *Character, key string) float64 {
	if e.readCache != nil && c != nil && e.char(c.ID) == c {
		return e.cachedCharFX(c)[key]
	}
	n := 0.0
	for _, id := range e.activeTraits(c) {
		n += e.data.Traits[id].Effects[key]
	}
	return n
}

// activeTraits are the traits whose effects work for the character now: all it has but those idle for want of
// what their Needs ask of its unit (TraitIdle), a deputy's judged by the unit it rides with. The spells a Need
// asks for are those the traits working without spells open (skillsFrom), as no trait that needs a spell opens one.
func (e *Engine) activeTraits(c *Character) []string {
	all := e.traits(c)
	var body map[string]bool // what the unit meets without its spells
	var idle, pending []int  // idle for good, and waiting on spells
	for i, t := range all {
		if needs := e.data.Traits[t].Needs; len(needs) > 0 {
			if body == nil {
				body = e.abilitiesOf(c, all, nil)
			}
			switch {
			case meetsNeeds(body, needs):
			case slices.ContainsFunc(needs, spellNeed):
				pending = append(pending, i)
			default:
				idle = append(idle, i)
			}
		}
	}
	if len(pending) > 0 {
		base := make([]string, 0, len(all))
		for i, t := range all {
			if !slices.Contains(idle, i) && !slices.Contains(pending, i) {
				base = append(base, t)
			}
		}
		full := e.abilitiesOf(c, all, e.skillsFrom(c, base))
		for _, i := range pending {
			if !meetsNeeds(full, e.data.Traits[all[i]].Needs) {
				idle = append(idle, i)
			}
		}
	}
	if len(idle) == 0 {
		return all
	}
	out := make([]string, 0, len(all))
	for i, t := range all {
		if !slices.Contains(idle, i) {
			out = append(out, t)
		}
	}
	return out
}
func (e *Engine) has(u *Unit, key string) bool { return e.fx(u, key) != 0 }

// ownFx totals one trait effect over the traits the character holds itself, leaving out its deputy's and
// its equipment's.
func (e *Engine) ownFx(c *Character, key string) float64 {
	n := 0.0
	for _, t := range append(slices.Clone(innate(c)), c.Learned...) {
		n += e.data.Traits[t].Effects[key]
	}
	return n
}
func (e *Engine) hasTrait(c *Character, t string) bool { return contains(e.traits(c), t) }

// TraitCost returns the points officer id pays to learn trait tid.
func (e *Engine) TraitCost(id, tid string) int {
	return max(e.data.Traits[tid].Cost, 0)
}

// learnable lists the traits the character may learn now: in the learn pool (including tiered upgrades of pool/learned traits),
// class tier & class-only requirements met, prerequisites met, not yet held itself (its line's free trait included).
func (e *Engine) learnable(c *Character) []string {
	free := e.freeTrait(c.Class)
	self := map[string]bool{}
	for _, id := range innate(c) {
		self[id] = true
	}
	for _, id := range c.Learned {
		self[id] = true
	}
	if free != "" {
		self[free] = true
	}
	for _, eq := range c.Equipment {
		for _, id := range e.data.Equipment[eq].Traits {
			self[id] = true
		}
	}
	owned := e.traits(c)
	pool := map[string]bool{}
	addWithFamily := func(t string) {
		pool[t] = true
		for _, fam := range e.data.TraitFamily(t) {
			pool[fam] = true
		}
	}
	for _, t := range e.data.Characters[c.TraitDef()].Learn {
		addWithFamily(t)
	}
	if free != "" {
		addWithFamily(free)
	}
	for _, t := range e.class(c).AllPool() {
		addWithFamily(t)
	}
	for _, t := range c.Learned {
		addWithFamily(t)
	}
	for _, eq := range c.Equipment {
		for _, t := range e.data.Equipment[eq].Learn {
			addWithFamily(t)
		}
	}
	clTier := e.class(c).Tier
	out := []string{}
	for _, t := range keys(pool) {
		if self[t] {
			continue
		}
		tr, ok := e.data.Traits[t]
		if !ok || tr.Cost <= 0 {
			continue
		}
		if tr.MinClassTier > clTier {
			continue
		}
		if len(tr.ClassOnly) > 0 && !slices.Contains(tr.ClassOnly, c.Class) {
			continue
		}
		okReq := true
		for _, q := range tr.Requires {
			if !e.data.HasTraitOrHigher(owned, q) {
				okReq = false
				break
			}
		}
		if okReq {
			out = append(out, t)
		}
	}
	return out
}
func attributes(a [6]float64) (out [6]int) {
	for i, v := range a {
		out[i] = int(v)
	}
	return out
}

// skills is every skill the character may use: given by class and equipment, or opened by the traits that work for
// it now (an idle trait opens none, D-308).
func (e *Engine) skills(c *Character) []string {
	if e.readCache != nil && c != nil && e.char(c.ID) == c {
		if cached, ok := e.readCache.skills[c.ID]; ok {
			return cached
		}
	}
	res := e.skillsFrom(c, e.activeTraits(c))
	if e.readCache != nil && c != nil && e.char(c.ID) == c {
		e.readCache.skills[c.ID] = res
	}
	return res
}

// skillsFrom is every skill the character may use holding the traits owned: given by class and equipment, or
// opened by those traits.
func (e *Engine) skillsFrom(c *Character, owned []string) []string {
	var buf [32]string
	out := buf[:0]
	add := func(id string) {
		if e.data.Skills[id].Deprecated || slices.Contains(out, id) {
			return
		}
		out = append(out, id)
	}
	for _, s := range e.class(c).Skills {
		add(s)
	}
	for _, eq := range c.Equipment {
		for _, s := range e.data.Equipment[eq].Skills {
			add(s)
		}
	}
	hasReq := func(t string, exact bool) bool {
		if exact {
			return slices.Contains(owned, t)
		}
		return e.data.HasTraitOrHigher(owned, t)
	}
	if e.readCache != nil {
		for _, sr := range e.readCache.traitSkills {
			ok := true
			for _, t := range sr.req {
				if !hasReq(t, sr.exact) {
					ok = false
					break
				}
			}
			if ok && !slices.Contains(out, sr.id) {
				out = append(out, sr.id)
			}
		}
	} else {
		for id, s := range e.data.Skills {
			if s.Deprecated || len(s.Requires) == 0 {
				continue
			}
			ok := true
			for _, t := range s.Requires {
				if !hasReq(t, s.RequiresExact) {
					ok = false
					break
				}
			}
			if ok && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return slices.Clone(out)
}

// unitSkills is every skill unit u may use right now: its character's own skills plus,
// with 책략모방 (FxSpellMimic), every stratagem of any living unit orthogonally adjacent to u (allies and foes).
func (e *Engine) unitSkills(u *Unit) []string {
	if u == nil {
		return nil
	}
	own := e.skills(e.char(u.Character))
	if u.HP <= 0 || !e.has(u, content.FxSpellMimic) {
		return own
	}
	set := map[string]bool{}
	for _, id := range own {
		set[id] = true
	}
	for _, id := range keys(e.unitIDs) {
		v := e.unit(id)
		if v == nil || v.HP <= 0 || v.ID == u.ID || dist(u.X, u.Y, v.X, v.Y) != 1 {
			continue
		}
		for _, sid := range e.skills(e.char(v.Character)) {
			s := e.data.Skills[sid]
			if s.Kind != content.KindPhysical && s.Tab != content.TabMartial {
				set[sid] = true
			}
		}
	}
	return keys(set)
}

// enter runs what a scenario node does on arrival: a preparation picks its stage, join and grant act once.
// enter runs the story from the current node up to the next one that waits for the player (or the end).
// Entered lists the nodes the story walked through to reach where the engine stands: from the engine's making
// when nothing has been applied, else during the last command. A node passed over without a line (a scene's
// place, a set) is in it too, so a point of the story is told even when the player never stood on it.
func (e *Engine) Entered() []string { return slices.Clone(e.entered) }

func (e *Engine) enter() {
	for {
		if e.state.Node == "" {
			e.state.Phase = "complete"
			return
		}
		n := e.data.Node(e.state.Node)
		e.entered = append(e.entered, n.ID)
		switch n.Kind {
		case "battle":
			e.state.Stage = e.data.StageIndex(n.Stage)
			e.releaseRequired(e.stage())
			e.fitSortie(e.stage())
			return
		case "scene":
			e.state.Place = n.Place
			e.state.Node = e.data.After(n.ID)
		case "set":
			for k, v := range n.Flags {
				e.state.Flags[k] = v
			}
			e.state.Node = e.data.After(n.ID)
		case "branch":
			next := n.Else
			for _, c := range n.Cases {
				if e.holdsAll(c.If) {
					next = c.Next
					break
				}
			}
			if next == "" {
				next = e.data.After(n.ID)
			}
			e.state.Node = next
		case "join", "grant", "leave":
			e.once(n)
			e.state.Node = e.data.After(n.ID)
		case "explore":
			if e.state.Explore != n.ID {
				x := e.data.Explores[n.Explore]
				e.state.Explore, e.state.Spot = n.ID, x.Start
				if n.Opening != "" {
					e.state.Node = n.Opening
					continue
				}
			}
			return
		case "back":
			if n.Leave {
				next := e.data.After(e.state.Explore)
				e.state.Explore, e.state.Spot = "", content.Spot{}
				e.state.Node = next
				continue
			}
			if n.Area != "" {
				e.state.Spot = e.data.Explores[e.data.Node(e.state.Explore).Explore].Arrival(n.Area, "")
				if n.At != nil {
					e.state.Spot.At = *n.At
				}
				if n.Face != "" {
					e.state.Spot.Face = n.Face
				}
			}
			e.state.Node = e.state.Explore
		case "end":
			if n.Text != "" {
				e.state.Ending = n.ID
			}
			e.state.Phase, e.state.Node, e.state.Explore = "complete", "", ""
			return
		default:
			return
		}
	}
}

// joinOrder is the battle a join node leads to. A walk event ends in a back node, so its battle is the one
// after the walk it belongs to. A join no battle follows yet is at the level of the last one fought.
func (e *Engine) joinOrder(n content.Node) int {
	if o := e.data.NextBattleOrder(n.ID); o > 0 {
		return o
	}
	for _, c := range e.data.Chapters {
		if slices.Contains(c.Events, n.ID) {
			for _, id := range c.Nodes {
				if o := e.data.NextBattleOrder(id); e.data.Node(id).Kind == "explore" && o > 0 {
					return o
				}
			}
		}
	}
	return e.data.LastBattleOrder(n.ID)
}

// joinBefore has every officer who joins in the story before the start node already in the party, so a game
// started at a later node has the party that story brings there; the chapters of the other telling (연의 26장
// before 가상 26v장) do not count.
func (e *Engine) joinBefore(start string) {
	var joins []content.Node
	var leads map[string]bool
	if len(e.data.Chapters) > 0 && len(e.data.Chapters[0].Nodes) > 0 && e.data.Chapters[0].Nodes[0] != start {
		leads = e.data.Leads(start)
	}
	for _, c := range e.data.Chapters {
		for _, id := range c.Nodes {
			if leads != nil && !leads[id] {
				continue
			}
			if id == start {
				for _, n := range joins {
					if e.char(n.Character) == nil {
						e.once(n)
					}
				}
				return
			}
			n := e.data.Node(id)
			if n.Kind == "join" {
				joins = append(joins, n)
			}
			if n.Kind == "leave" {
				joins = slices.DeleteFunc(joins, func(j content.Node) bool { return j.Character == n.Character })
			}
			if n.Kind == "explore" {
				for _, ev := range c.Events {
					if m := e.data.Node(ev); m.Kind == "join" {
						joins = append(joins, m)
					}
				}
			}
		}
	}
}

// once runs a join, leave or grant node the first time the story reaches it.
func (e *Engine) once(n content.Node) {
	if e.state.Executed[n.Event] {
		return
	}
	if n.Kind == "leave" {
		e.dismiss(n.Character, e.joinOrder(n))
		e.state.Executed[n.Event] = true
		e.emit(n.Kind, "", n.Character, 0)
		return
	}
	if n.Kind == "join" {
		if e.char(n.Character) != nil { // already back, by a battle's join event: nothing to show
			e.state.Executed[n.Event] = true
			return
		}
		kind := "join"
		if slices.ContainsFunc(e.state.Away, func(c Character) bool { return c.ID == n.Character }) {
			kind = "return" // back from a leave: shown again without the newcomer's welcome
		}
		o := e.welcome(n.Character, e.joinOrder(n))
		if kind == "join" && n.InheritOn != "" {
			e.inheritGrowth(o, e.data.Node(n.InheritOn))
		}
		if !contains(e.state.Deployment, n.Character) {
			e.state.Deployment = append(e.state.Deployment, n.Character)
		}
		e.state.Executed[n.Event] = true
		e.emit(kind, "", n.Character, n.Count)
		return
	}
	e.gain(n.Item, n.Count)
	if n.Character != "" {
		e.dress(n.Character, n.Item)
	}
	e.state.Executed[n.Event] = true
	e.emit(n.Kind, n.Character, n.Item, n.Count)
}

// dress puts a piece the story just granted on the officer it names, in the party or away; the piece it replaces
// goes to the warehouse. One they cannot carry yet (a sword before 다재다능) is a gift: they keep it on until it is
// taken off, and only then do the usual rules hold.
func (e *Engine) dress(id, piece string) {
	if o := e.char(id); o != nil {
		if !o.Dead {
			e.gift(o, piece)
		}
		return
	}
	i := slices.IndexFunc(e.state.Away, func(c Character) bool { return c.ID == id })
	if i < 0 {
		return
	}
	e.state.Away = slices.Clone(e.state.Away)
	o := &e.state.Away[i]
	o.Equipment = maps.Clone(o.Equipment)
	if o.Equipment == nil {
		o.Equipment = map[string]string{}
	}
	e.gift(o, piece)
}

// gift puts piece on o, as a gift when o cannot carry it.
func (e *Engine) gift(o *Character, piece string) {
	e.wear(o, piece)
	if !e.carries(o, e.data.Equipment[piece]) && !slices.Contains(o.Gifts, piece) {
		o.Gifts = append(slices.Clone(o.Gifts), piece)
	}
}

// ungift forgets a gift taken off: worn again, it must be carried like any piece.
func ungift(o *Character, piece string) {
	if slices.Contains(o.Gifts, piece) {
		o.Gifts = slices.DeleteFunc(slices.Clone(o.Gifts), func(g string) bool { return g == piece })
	}
}

// keeps reports whether o may go on wearing piece: one they carry, or the story's gift.
func (e *Engine) keeps(o *Character, piece string) bool {
	return slices.Contains(o.Gifts, piece) || e.carries(o, e.data.Equipment[piece])
}

// dismiss hides an officer from the party before the order-th battle: off the sortie and the party screens, but
// still the party's, wearing what they wore. The officer they kept as deputy is free again, and they wait in Away
// as they were, to come back in welcome.
func (e *Engine) dismiss(id string, order int) {
	o := e.char(id)
	if o == nil {
		return
	}
	away := copyOf(*o)
	away.Deputy, away.Left = "", order
	e.state.Away = append(slices.Clone(e.state.Away), away)
	for _, k := range keys(e.charIDs) {
		if c := e.char(k); c.Deputy == id {
			c.Deputy = ""
		}
	}
	leaving := func(d string) bool { return d == id }
	e.state.Deployment = slices.DeleteFunc(slices.Clone(e.state.Deployment), leaving)
	e.state.Learning = slices.DeleteFunc(slices.Clone(e.state.Learning), leaving)
	e.state.PendingLearning = slices.DeleteFunc(slices.Clone(e.state.PendingLearning), leaving)
	e.world.RemoveEntity(e.charIDs[id])
	delete(e.charIDs, id)
}

func (e *Engine) checkWear(o *Character, item string, eq content.Equipment) error {
	if !e.carries(o, eq) {
		return fail("IncompatibleEquipment")
	}
	if e.state.Warehouse[item] < 1 {
		return fail("MissingEquipment")
	}
	return nil
}

// HasExtraSubSlot reports whether officer id may wear a second accessory ("accessory2").
func (e *Engine) HasExtraSubSlot(id string) bool {
	if o := e.char(id); o != nil {
		return e.fxOf(o, content.FxExtraSubSlot) > 0
	}
	return false
}

// wear puts a piece from the warehouse on o; the piece it replaces goes back to the warehouse.
func (e *Engine) wear(o *Character, id string) {
	e.wearInSlot(o, id, e.data.Equipment[id].Slot)
}

func (e *Engine) wearInSlot(o *Character, id, slot string) {
	e.state.Warehouse[id]--
	if old := o.Equipment[slot]; old != "" {
		e.state.Warehouse[old]++
		ungift(o, old)
	}
	o.Equipment[slot] = id
}

// OwnerPiece is the next equip command that puts a piece from the warehouse on its Owner: an officer in the
// party who may change equipment now and can carry it, whose slot does not already hold a piece of their own.
func (e *Engine) OwnerPiece() (Command, bool) {
	for _, id := range keys(e.data.Equipment) {
		eq := e.data.Equipment[id]
		o := e.char(eq.Owner)
		if eq.Owner == "" || e.state.Warehouse[id] < 1 || o == nil || o.Dead || e.isDeputy(o.ID) || !e.carries(o, eq) {
			continue
		}
		if e.data.Equipment[o.Equipment[eq.Slot]].Owner == o.ID {
			continue
		}
		return Command{Kind: "equip", Actor: o.ID, Item: id}, true
	}
	return Command{}, false
}
func (e *Engine) execute(c Command) error {
	if len(e.state.Learning) > 0 && c.Kind != "learn" && c.Kind != "learn_close" {
		return fail("LearningPending")
	}
	switch c.Kind {
	case "next", "choose":
		if e.state.Phase != "scenario" {
			return fail("WrongPhase")
		}
		n := e.data.Node(e.state.Node)
		if c.Kind == "next" && (n.Kind == "say" || n.Kind == "narrate") {
			e.state.Node = e.data.After(n.ID)
		} else if c.Kind == "choose" && n.Kind == "choice" {
			v, ok := n.Choices[c.Option]
			if !ok {
				return fail("InvalidOption")
			}
			e.state.Choices[n.ID] = c.Option
			e.state.Node = v
		} else {
			return fail("WrongPhase")
		}
		e.enter()
		return nil
	case "continue":
		st := e.data.Stages[e.state.Stage]
		if e.state.Phase != "result" || (e.state.Result != "victory" && !st.ContinueOnDefeat) {
			return fail("WrongPhase")
		}
		next := e.data.After(e.state.Node)
		e.clearBattle()
		if next == "" {
			e.state.Phase = "complete"
			e.state.Node = ""
			return nil
		}
		e.state.Phase = "scenario"
		e.state.Node = next
		active := []string{}
		for _, id := range e.state.Deployment {
			if !e.char(id).Dead {
				active = append(active, id)
			}
		}
		e.state.Deployment = active
		e.enter()
		return nil
	case "equip", "unequip", "upgrade_equip", "deploy", "start", "deputy", "undeputy":
		if e.Deploying() {
			return e.redeploy(c)
		}
		return e.prepare(c)
	case "walk", "talk", "sortie", "buy", "sell":
		return e.explore(c)
	case "learn", "learn_close":
		return e.learn(c)
	case "learn_open":
		return e.openLearning(c)
	case "place", "unplace", "reposition", "deployment_finish":
		return e.deployCommand(c)
	case "end":
		if e.state.Phase != "battle" {
			return fail("WrongPhase")
		}
		e.endFaction()
		return nil
	}
	if c.Kind == "item" && e.state.Phase != "battle" {
		return e.promoteAway(c)
	}
	if e.state.Phase != "battle" {
		return fail("WrongPhase")
	}
	u := e.unit(c.Actor)
	if u == nil || u.HP <= 0 {
		return fail("InvalidActor")
	}
	if !u.ActsIn(e.state.Turn, e.state.Army) {
		return fail("NotYourTurn")
	}
	if u.Done {
		return fail("ActionSpent")
	}
	switch c.Kind {
	case "wait":
		dropPrep(u)
		delete(u.Status, "reprisal")
		u.Moved = true
		u.MovedFrom = nil
		u.Acted = true
		u.Done = true
		e.standFast(u)
		return nil
	case "move":
		if u.Moved {
			return fail("MoveSpent")
		}
		if confused(u) || u.Status["root"].Turns > 0 {
			return fail("Immobilized")
		}
		p := content.Point{X: c.X, Y: c.Y}
		if !containsPoint(e.moves(u), p) {
			return fail("OutOfRange")
		}
		orig := content.Point{X: u.X, Y: u.Y}
		path := e.route(u, p)
		if e.weather() == "fog" && u.Faction == "ally" && !u.AI {
			for i := 1; i < len(path); i++ {
				if o := e.occupied(path[i].X, path[i].Y); o != nil && o.Faction != u.Faction {
					// Ambush in fog: stop right before the hidden enemy, become confused, and end action
					stop := path[i-1]
					u.X, u.Y = stop.X, stop.Y
					u.Moved, u.Acted, u.Done = true, true, true
					u.MovedFrom = nil
					u.Steps = i - 1
					e.applyStatus(u, "confusion", 1, 0)
					e.events = append(e.events, Event{Kind: "move", Actor: u.ID, Path: path[:i]})
					e.events = append(e.events, Event{Kind: "status", Actor: u.ID, Target: "confusion", Amount: 1})
					return nil
				}
			}
			u.MovedFrom = &orig
		}
		u.X = c.X
		u.Y = c.Y
		u.Moved = true
		u.Steps = len(path) - 1
		e.events = append(e.events, Event{Kind: "move", Actor: u.ID, Path: path})
		return nil
	case "item", "attack", "skill":
		var err error
		if c.Kind == "item" {
			err = e.useItem(u, c)
		} else {
			err = e.useSkill(u, c)
		}
		if err == nil {
			if c.Kind == "skill" && e.data.Skills[c.Skill].Prep {
				u.Prepped = true
				return nil
			}
			dropPrep(u)
			delete(u.Status, "reprisal")
			u.Moved, u.Acted, u.Done = true, true, true
			u.MovedFrom = nil
			e.standFast(u)
		}
		return err
	}
	return fail("UnknownCommand")
}

// dropPrep takes off the unit the states its prep skills left for this turn's action (prep_*, and a buff only a
// prep put on it: Status.Prep): its action is over.
func dropPrep(u *Unit) {
	for k, st := range u.Status {
		if strings.HasPrefix(k, "prep_") || st.Prep {
			delete(u.Status, k)
		}
	}
}

func (e *Engine) flushPendingLearning() {
	for _, id := range e.state.PendingLearning {
		if !contains(e.state.Learning, id) {
			e.state.Learning = append(e.state.Learning, id)
		}
	}
	e.state.PendingLearning = nil
}

func (e *Engine) prepare(c Command) error {
	kind := e.data.Node(e.state.Node).Kind
	if e.state.Phase != "scenario" && !e.Deploying() || kind != "battle" && (kind != "explore" || c.Kind == "deploy" || c.Kind == "start") {
		return fail("WrongPhase")
	}
	if c.Kind == "deputy" || c.Kind == "undeputy" {
		return e.assignDeputy(c)
	}
	if c.Kind == "deploy" {
		s := e.stage()
		if n := e.sortieSize(c.Deployment); n < 1 || n > s.Max || !e.requiredIn(s, c.Deployment) {
			return fail("InvalidDeployment")
		}
		seen := map[string]bool{}
		for _, id := range c.Deployment {
			if ch := e.char(id); ch == nil || ch.Dead || e.isDeputy(id) || seen[id] || !e.def(ch).Playable || contains(s.Excluded, id) {
				return fail("InvalidDeployment")
			}
			seen[id] = true
		}
		for _, id := range keys(e.charIDs) {
			if e.def(e.char(id)).Lord && !seen[id] && !contains(s.Excluded, id) {
				return fail("InvalidDeployment")
			}
		}
		e.state.Deployment = append([]string{}, c.Deployment...)
		e.addReserve(s)
		return nil
	}
	if c.Kind == "upgrade_equip" {
		if c.Target != "" {
			if !e.Walking() || e.area() == nil {
				return fail("WrongPhase")
			}
			p := e.area().People[c.Target]
			if p == nil || !e.data.Shops[p.Shop].Smith {
				return fail("InvalidTarget")
			}
		}
		eq, ok := e.data.Equipment[c.Item]
		if !ok || eq.UpgradeTo == "" || eq.UpgradeCost <= 0 {
			return fail("InvalidEquipment")
		}
		if e.state.Money < eq.UpgradeCost {
			return fail("InsufficientMoney")
		}
		if c.Actor != "" {
			o := e.char(c.Actor)
			if o == nil || !e.def(o).Playable || o.Dead {
				return fail("InvalidActor")
			}
			slot := c.Slot
			if slot == "" {
				if o.Equipment[eq.Slot] == c.Item {
					slot = eq.Slot
				} else if eq.Slot == "accessory" && o.Equipment["accessory2"] == c.Item {
					slot = "accessory2"
				}
			}
			if slot == "" || o.Equipment[slot] != c.Item {
				return fail("InvalidEquipment")
			}
			e.state.Money -= eq.UpgradeCost
			o.Equipment[slot] = eq.UpgradeTo
			e.emit("upgrade", o.ID, eq.UpgradeTo, eq.UpgradeCost)
			return nil
		}
		if e.state.Warehouse[c.Item] < 1 {
			return fail("MissingEquipment")
		}
		e.state.Money -= eq.UpgradeCost
		e.state.Warehouse[c.Item]--
		if e.state.Warehouse[c.Item] == 0 {
			delete(e.state.Warehouse, c.Item)
		}
		e.state.Warehouse[eq.UpgradeTo]++
		e.emit("upgrade", "", eq.UpgradeTo, eq.UpgradeCost)
		return nil
	}
	if c.Kind == "equip" || c.Kind == "unequip" {
		o := e.char(c.Actor)
		if o == nil || !e.def(o).Playable || o.Dead || e.isDeputy(o.ID) {
			return fail("InvalidActor")
		}
		eq, ok := e.data.Equipment[c.Item]
		if !ok {
			return fail("InvalidEquipment")
		}
		slot := eq.Slot
		if eq.Slot == "accessory" && c.Slot == "accessory2" {
			slot = "accessory2"
		}
		if c.Kind == "unequip" {
			if o.Equipment[slot] != c.Item && eq.Slot == "accessory" && c.Slot == "" && o.Equipment["accessory2"] == c.Item {
				slot = "accessory2"
			}
			old := o.Equipment[slot]
			if old != c.Item {
				return fail("InvalidEquipment")
			}
			delete(o.Equipment, slot)
			e.state.Warehouse[old]++
			ungift(o, old)
			return nil
		}
		if err := e.checkWear(o, c.Item, eq); err != nil {
			return err
		}
		if eq.Slot == "accessory" {
			// Disallow wearing two identical accessories across accessory / accessory2.
			if slot == "accessory" && o.Equipment["accessory2"] == c.Item || slot == "accessory2" && o.Equipment["accessory"] == c.Item {
				return fail("DuplicateAccessory")
			}
			if slot == "accessory2" {
				if e.fxOf(o, content.FxExtraSubSlot) <= 0 {
					return fail("InvalidSlot")
				}
			} else if c.Slot == "" && o.Equipment["accessory"] != "" && o.Equipment["accessory"] != c.Item && o.Equipment["accessory2"] == "" && e.fxOf(o, content.FxExtraSubSlot) > 0 {
				slot = "accessory2"
			}
		}
		e.wearInSlot(o, c.Item, slot)
		return nil
	}
	if c.Kind != "start" {
		return fail("UnknownCommand")
	}
	if st := e.stage(); e.sortieSize(e.state.Deployment) < 1 || e.sortieSize(e.state.Deployment) > st.Max || !e.requiredIn(st, e.state.Deployment) || slices.ContainsFunc(e.state.Deployment, func(id string) bool {
		return contains(st.Excluded, id)
	}) {
		return fail("InvalidDeployment")
	}
	// Remove prior transient units and enemies from the preparation checkpoint.
	s := e.Snapshot()
	s.Units = nil
	s.Characters = nil
	s.Checkpoint = nil
	s.Merit = nil
	for _, id := range keys(e.charIDs) {
		if o := e.char(id); !o.Temp {
			s.Characters = append(s.Characters, copyOf(*o))
		}
	}
	t := fromState(e.data, s)
	e.replace(t)
	cp := e.Snapshot()
	e.state.Checkpoint = &cp
	e.state.Merit = &Merit{XP: map[string]int{}, From: map[string]int{}, Spoils: map[string]int{}}
	e.state.BattlePlunder = 0
	for _, id := range keys(e.charIDs) {
		e.state.Merit.From[id] = e.char(id).Level
	}
	e.state.Phase = "deployment"
	e.state.Turn = "ally"
	e.state.Round = 1
	e.state.Result = ""
	stage := e.data.Stages[e.state.Stage]
	e.state.Weather = stage.Weather
	e.state.WindDir = stage.WindDir
	e.state.FogVision = stage.FogVision
	for _, sp := range stage.Party {
		if !e.data.Characters[sp.Character].Template && contains(e.state.Deployment, sp.Character) {
			return fail("InvalidDeployment")
		}
		e.spawn(sp.Character, sp.Character, "ally", sp.X, sp.Y, sp)
	}
	for _, sp := range stage.Enemies {
		side := "enemy"
		if sp.Side == "third" {
			side = "third"
		}
		e.spawn(sp.Character, sp.Character, side, sp.X, sp.Y, sp)
	}
	for _, id := range keys(e.unitIDs) {
		e.faceObjective(e.unit(id), nil)
	}
	if stage.Forced { // the officers march straight onto their cells and the battle begins
		plan, err := e.DeploymentPlan()
		if err != nil {
			return err
		}
		for _, c := range plan {
			if err := e.deployCommand(c); err != nil {
				return err
			}
		}
	}
	return nil
}

// carries reports whether the character's class and traits allow wielding the equipment.
func (e *Engine) carries(o *Character, eq content.Equipment) bool {
	return e.data.Carries(e.class(o), e.traits(o), eq)
}

// stageOrder is which battle of the story the current stage is, from 1.
func (e *Engine) stageOrder() int {
	if e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return 0
	}
	return e.data.Stages[e.state.Stage].Order
}

// spawn puts a unit on the map. A template definition gets a numbered character of its own;
// a named one is the party member or boss recorded under its own id.
func (e *Engine) spawn(id, def, side string, x, y int, sp content.Spawn) *Unit {
	d := e.data.Characters[def]
	if d.Template {
		n := 1
		for e.char(def+"#"+strconv.Itoa(n)) != nil {
			n++
		}
		id = def + "#" + strconv.Itoa(n)
	}
	wasNew := e.char(id) == nil
	c := e.addCharacter(id, def)
	if side != "ally" || d.Template || sp.AI || wasNew {
		c.Temp = true
		c.Placement = true
	}
	if side != "ally" || sp.AI { // an allied army fights beside the player at the enemy's difficulty, not a step behind it
		sp.Shift += e.difficulty().EnemyShift
	}
	if c.Temp || sp.Level > 0 {
		c.Level = e.data.SpawnLevel(e.stageOrder(), sp)
	}
	if sp.Class != "" {
		c.Class = sp.Class
	}
	if c.Temp {
		c.Class = e.promotedAt(def, c.Class, c.Level)
		if held := e.data.PlannedTraits(def, c.Class, c.Level, sp.Traits); held != nil {
			c.TraitsOverride = &held
		}
		if sp.Deputy != "" && e.char(sp.Deputy) == nil {
			e.spawnDeputy(c, sp.Deputy)
		}
	} else if sp.Traits != nil {
		c.TraitsOverride = copyOf(sp.Traits)
	}
	if sp.Equipment != nil {
		c.Equipment = map[string]string{}
		for _, id := range *sp.Equipment {
			c.Equipment[e.data.Equipment[id].Slot] = id
		}
	}
	if sp.Equipment == nil && c.Temp {
		e.data.ApplyEquipmentAt(def, e.stageChapter(), c.Equipment)
		e.tierGear(c, e.stageGearTier())
	}
	for _, id := range sp.ExtraEquipment {
		c.Equipment[e.data.Equipment[id].Slot] = id
	}
	if c.Temp {
		e.refitGear(c)
	}
	color := d.Look.Faction
	if side == "enemy" && e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) {
		if f := e.data.Stages[e.state.Stage].Faction; f != "" && sp.Faction == "" {
			color = f
		}
	}
	if sp.Faction != "" {
		color = sp.Faction
	}
	u := Unit{AI: sp.AI, Policy: sp.Policy, Goal: copyGoal(sp.Goal), GoalArea: sp.GoalArea, DuelFirst: sp.DuelFirst, UseItems: sp.UseItems, Group: sp.Group, Rank: sp.Rank, ID: id, Character: id, Faction: side, Color: color, Facing: sp.Facing, X: x, Y: y, Status: map[string]Status{}, Items: map[string]int{}}
	npcStock := e.data.Rules.EnemyStock
	if side == "ally" {
		npcStock = e.data.Rules.AllyStock
	}
	if u.NPC() {
		for item, n := range npcStock {
			u.Items[item] = n
		}
	}
	st := e.stats(&u)
	u.HP = st.MaxHP
	u.MP = int(float64(st.MaxMP) * e.fx(&u, content.FxStartMana))
	if sp.HP != nil {
		u.HP = min(st.MaxHP, max(1, *sp.HP))
	}
	if sp.HPPct > 0 {
		u.HP = max(1, st.MaxHP*sp.HPPct/100)
	}
	if sp.MP != nil {
		u.MP = min(st.MaxMP, max(0, *sp.MP))
	}
	u.Status = e.startStatus(&u)
	e.unitIDs[id] = e.units.NewEntity(&u)
	return e.unit(id)
}

// spawnDeputy makes the NPC officer def ride with c as its deputy for this battle: a character with no unit of its
// own, at c's level, holding its plan for that level and the class it reaches there, and no equipment.
func (e *Engine) spawnDeputy(c *Character, def string) {
	q := e.addCharacter(def, def)
	q.Temp, q.Placement, q.Level = true, true, c.Level
	q.Class = e.promotedAt(def, e.data.Characters[def].Class, q.Level)
	if held := e.data.PlannedTraits(def, q.Class, q.Level, nil); held != nil {
		q.TraitsOverride = &held
	}
	q.Equipment = map[string]string{}
	c.Deputy = q.ID
}

// stageGearTier is the tier of plain gear the current battle's soldiers wear.
func (e *Engine) stageGearTier() int {
	if e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return 0
	}
	return e.data.Stages[e.state.Stage].GearTier
}

// stageChapter is the chapter number of the current battle, or 0 outside a chapter battle.
func (e *Engine) stageChapter() int {
	if e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return 0
	}
	return e.data.Stages[e.state.Stage].Chapter
}

// tierGear steps the plain gear c wears (a 구리검) to the tier of the story's chapter (a 철검 in the second).
// Named gear, which comes in no tiers, stays.
func (e *Engine) tierGear(c *Character, tier int) {
	for slot, id := range c.Equipment {
		c.Equipment[slot] = e.data.GearAt(id, tier)
	}
}

// refitGear swaps the gear a class stepped back to its level cannot carry (a 철창 on a 경보병) for the shop
// piece of that slot it can, nearest in price, or drops it when there is none.
func (e *Engine) refitGear(c *Character) {
	cl := e.data.Classes[c.Class]
	held := append(append([]string{}, innate(c)...), c.Learned...)
	for _, slot := range slices.Sorted(maps.Keys(c.Equipment)) {
		old := e.data.Equipment[c.Equipment[slot]]
		if e.data.Carries(cl, held, old) || slices.Contains(c.Gifts, c.Equipment[slot]) {
			continue
		}
		delete(c.Equipment, slot)
		best, gap := "", 0
		for _, id := range slices.Sorted(maps.Keys(e.data.Equipment)) {
			v := e.data.Equipment[id]
			if v.Slot != slot || v.Price <= 0 || v.Owner != "" || len(v.Traits) > 0 || !e.data.Carries(cl, held, v) {
				continue
			}
			if g := abs(v.Price - old.Price); best == "" || g < gap {
				best, gap = id, g
			}
		}
		if best != "" {
			c.Equipment[slot] = best
		}
	}
}

// promotedAt is the class an officer of def in class serves in at the level (content.Data.PromotedAt).
func (e *Engine) promotedAt(def, class string, level int) string {
	return e.data.PromotedAt(def, class, level)
}

// startStatus is what a unit is placed with: the buffs its traits grant every turn.
func (e *Engine) startStatus(u *Unit) map[string]Status {
	s := map[string]Status{}
	for id, k := range e.turnBuffs(u) {
		s[id] = Status{Turns: e.data.Rules.BuffTurns, Value: k}
	}
	return s
}

// turnBuffs are the stat buffs, in percent, the unit's traits put on it every own turn.
func (e *Engine) turnBuffs(u *Unit) map[string]int {
	out := map[string]int{}
	for id := range content.StatStatuses {
		if e.has(u, content.FxTurnBuff+id) {
			out[id] = e.data.Rules.BuffPercent
		}
	}
	for _, id := range []string{"physical_guard", "magic_guard"} {
		if e.has(u, content.FxTurnBuff+id) {
			out[id] = 1
		}
	}
	if e.weather() == "rain" { // 수영
		for id := range content.StatStatuses {
			if e.has(u, content.FxRainBuff+id) {
				out[id] = e.data.Rules.BuffPercent
			}
		}
	}
	return out
}
func (e *Engine) settle() {
	if e.state.Phase != "battle" {
		return
	}
	if limit := e.data.Stages[e.state.Stage].TurnLimit; limit > 0 && e.state.Round > limit {
		e.state.Phase, e.state.Result = "result", "defeat"
		e.emit("turn-limit", "", "", limit)
		return
	}
	e.leaveByFlight()
	e.autoDuels()
	e.battleEvents()
	if e.midAction() {
		return
	}
	stage := e.data.Stages[e.state.Stage]
	alive, fielded := map[string]bool{}, map[string]bool{}
	loss := false
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		fielded[u.Faction] = true
		if u.HP > 0 {
			alive[u.Faction] = true
		} else if u.Faction == "ally" && e.unitDef(u).Lord {
			loss = true // the campaign is lost with its lord
		}
	}
	goals := e.battleGoals()
	loss = loss || !alive["ally"] || e.anyGoal(goals.Defeat)
	win := e.anyGoal(goals.Victory) || !stage.StrictVictory && (fielded["enemy"] || fielded["third"]) && !alive["enemy"] && !alive["third"]
	if !loss && !win {
		return
	}
	e.state.Phase = "result"
	e.state.Result = "defeat"
	if loss {
		return
	}
	e.state.Result = "victory"
	if e.state.BattlePlunder > 0 {
		e.state.Money += e.state.BattlePlunder
		e.spoil(content.Plunder, e.state.BattlePlunder)
		e.state.BattlePlunder = 0
	}
	e.state.Executed["won-"+stage.ID] = true
	key := "reward-" + stage.ID
	if !e.state.Executed[key] {
		for item, n := range stage.Reward {
			e.gain(item, n)
			e.spoil(item, n)
		}
		e.state.Executed[key] = true
	}
	for _, o := range goals.Sub {
		if key := "sub-" + stage.ID + "-" + o.ID; !e.state.Executed[key] && e.holdsIn(o.If, true) {
			e.state.Executed[key] = true
			for item, n := range o.Reward {
				e.gain(item, n)
				e.spoil(item, n)
			}
			if o.Flag != "" {
				if e.state.PendingFlags == nil {
					e.state.PendingFlags = map[string]int{}
				}
				e.state.PendingFlags[o.Flag] = 1
			}
			e.events = append(e.events, Event{Kind: "objective", Target: o.ID, Text: o.Text})
		}
	}
	for k, v := range e.state.PendingFlags {
		e.state.Flags[k] = v
	}
	e.state.PendingFlags = nil
	// Officers forcibly excluded from a stage (e.g. holding another front) gain +1 level on victory.
	for _, id := range stage.Excluded {
		if o := e.char(id); o != nil && !o.Dead && !o.Temp {
			e.raiseTo(o, o.Level+1)
		}
	}
	e.emit("victory", "", stage.ID, 0)
}

// spoil records an item or money the battle won in its merit.
func (e *Engine) spoil(item string, n int) {
	if m := e.state.Merit; m != nil {
		if m.Spoils == nil {
			m.Spoils = map[string]int{}
		}
		m.Spoils[item] += n
	}
}

// midAction tells whether the unit that took the command has moved but not yet acted: nothing that a
// move would set off (a duel, a battle event, a goal) counts until its wait, attack, skill or item.
func (e *Engine) midAction() bool {
	m := e.unit(e.lastActor)
	return m != nil && m.HP > 0 && !m.Done
}

// anyGoal reports whether one of the goals holds: all conditions of a goal must.
func (e *Engine) anyGoal(goals []content.Goal) bool {
	for _, g := range goals {
		if e.holdsIn(g.If, true) {
			return true
		}
	}
	return false
}

// SubDone tells for each bonus objective of the current stage whether it holds right now.
func (e *Engine) SubDone() []bool {
	if e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return nil
	}
	var out []bool
	for _, o := range e.battleGoals().Sub {
		out = append(out, e.state.Executed["sub-"+e.data.Stages[e.state.Stage].ID+"-"+o.ID] || e.state.Phase == "battle" && e.holdsIn(o.If, true))
	}
	return out
}

// Campaign transitions retire transient units and the previous retry checkpoint.
func (e *Engine) clearBattle() {
	s := e.Snapshot()
	s.Units = nil
	s.Checkpoint = nil
	s.Learning = nil
	s.PendingFlags = nil
	s.Fired = nil
	s.TileStates = nil
	s.Goals = nil
	s.Round = 0
	s.Turn = ""
	s.Result = ""
	kept := []Character{}
	for _, o := range s.Characters {
		if !o.Temp {
			kept = append(kept, o)
		}
	}
	s.Characters = kept
	e.replace(fromState(e.data, s))
}

// SpawnPreview uses the battle initialization path for editor stat previews.
func SpawnPreview(d *content.Data, stage string, sp content.Spawn) UnitView {
	e := fromState(d, State{Difficulty: "normal", Stage: -1})
	u := e.spawn(sp.Character, sp.Character, "enemy", sp.X, sp.Y, sp)
	c := e.char(u.Character)
	c.Level = d.SpawnLevel(d.StageOrder(stage), sp)
	return UnitView{Unit: *u, Name: e.name(c), Class: c.Class, Def: c.Def, Shoot: e.shootClass(u), Weapon: e.weaponType(u), Mount: e.mount(u), Level: c.Level, Stats: e.stats(u), Traits: e.traits(c), Skills: e.unitSkills(u)}
}

// stage is the current battle's stage with the stand-ins of the required officers who are not in the party.
func (e *Engine) stage() content.Stage {
	return e.data.Stages[e.state.Stage].WithStandIns(func(id string) bool {
		o := e.char(id)
		return o != nil && !o.Dead
	})
}

// Required reports whether the current battle requires the officer, stand-ins counted.
func (e *Engine) Required(id string) bool {
	return e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) && contains(e.stage().Required, id)
}

// requiredIn reports whether the sortie holds every officer the stage requires who is able to go.
func (e *Engine) requiredIn(s content.Stage, sortie []string) bool {
	for _, id := range s.Required {
		if o := e.char(id); o != nil && !o.Dead && !e.isDeputy(id) && !contains(sortie, id) {
			return false
		}
	}
	return true
}

// addReserve puts the stage's reserve officers who are able to go into the sortie, behind the rest.
func (e *Engine) addReserve(s content.Stage) {
	for _, id := range s.Reserve {
		if o := e.char(id); o != nil && !o.Dead && !e.isDeputy(id) && !contains(e.state.Deployment, id) {
			e.state.Deployment = append(e.state.Deployment, id)
		}
	}
}

// fitSortie puts the officers a stage requires into the sortie and, when more have joined than the stage takes,
// keeps the highest-levelled of the rest (the lord always goes); the player changes it from there. The stage's
// reserve officers go on top of Max.
func (e *Engine) fitSortie(s content.Stage) {
	ids := slices.DeleteFunc(slices.Clone(e.state.Deployment), func(id string) bool {
		return contains(s.Reserve, id) || contains(s.Excluded, id)
	})
	for i := len(s.Required) - 1; i >= 0; i-- {
		id := s.Required[i]
		if o := e.char(id); o != nil && !o.Dead && !e.isDeputy(id) && !contains(ids, id) {
			ids = append([]string{id}, ids...)
		}
	}
	if s.Max > 0 && len(ids) > s.Max {
		must := func(id string) bool { return contains(s.Required, id) || e.def(e.char(id)).Lord }
		sort.SliceStable(ids, func(i, j int) bool {
			if must(ids[i]) != must(ids[j]) {
				return must(ids[i])
			}
			return e.char(ids[i]).Level > e.char(ids[j]).Level
		})
		ids = ids[:max(s.Max, len(slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !must(id) })))]
	}
	e.state.Deployment = ids
	e.addReserve(s)
}

func copyGoal(p *content.Point) *content.Point {
	if p == nil {
		return nil
	}
	q := *p
	return &q
}

// fleeing units that have reached their goal leave the field, as if retreated; the event's Text "flight"
// tells the screen they walk off instead of falling, and the fled condition remembers they got away.
func (e *Engine) leaveByFlight() {
	stage := e.data.Stages[e.state.Stage]
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		if u.HP <= 0 || !content.Leaves(u.Policy) || !slices.Contains(stage.GoalCells(u.Goal, u.GoalArea), content.Point{X: u.X, Y: u.Y}) {
			continue
		}
		u.HP = 0
		e.state.Executed["fled-"+stage.ID+"-"+u.ID] = true
		e.events = append(e.events, Event{Kind: "retreat", Actor: u.ID, Text: "flight"})
	}
}

// Ending is the Text of the end node the story stopped at, when it had one: the hero fell before the campaign's end.
func (e *Engine) Ending() string {
	if e.state.Phase != "complete" || e.state.Ending == "" {
		return ""
	}
	return e.data.Node(e.state.Ending).Text
}
