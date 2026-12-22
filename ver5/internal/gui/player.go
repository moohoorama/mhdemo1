package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/duelview"
	"srpg/internal/replay"
	"srpg/internal/sprite"
)

const (
	stepTime        = .28 // seconds per cell while walking
	battleMoveRate  = 1.2 // the battlefield's troops walk this many times faster than stepTime
	battleStepTime  = stepTime / battleMoveRate
	knockTime       = .4 // seconds a knocked-back unit slides its cell
	stagger         = .2 // minimum delay between two actions starting
	shakeTime       = .45
	shakePx         = 3.0
	critShake       = 2.8 // a critical blow shakes the target this many times harder
	chargeTime      = .75 // seconds a unit gathers itself, whitening, before a critical blow
	greyTime        = .6  // seconds a slain scene actor's colours take to drain
	shakeHz         = 11.0
	blinkTime       = 1.2
	leaveTime       = 1.0  // seconds a unit takes to walk off the battle area when it leaves by flight
	leaveCells      = 1.5  // how far past its cell it walks out
	doorLeaveCells  = 0.65 // how far into a building doorway a scene actor walks while fading out
	arrowSecPerCell = .07 // an arrow's flight time per cell of distance
	healPause       = .3  // seconds a pouch heal's number is read before the next swing
)

var directions = []string{"E", "SE", "S", "SW", "W", "NW", "N", "NE"} // by screen angle from +x

// facing is the screen direction of a map step: the iso projection turns (du, dv) into screen x/y.
func facing(du, dv float64) string {
	sx, sy := (du-dv)*16, (du+dv)*8
	a := math.Mod(math.Atan2(sy, sx)*180/math.Pi+360, 360)
	return directions[int((a+22.5)/45)%8]
}

// unitVis is what the screen shows of a unit. The rules state is already final when a
// replay starts; these fields catch up action by action.
type unitVis struct {
	id           string
	quick        float64 // the motion quickAnim plays this many times its own speed (a duel's sharp blows); others at 1
	quickAnim    string
	ally         bool
	art          *sprite.Art
	look         string // the class and weapon art was picked for; a change picks it again
	u, v, lift   float64
	front        float64 // depth order: the unit is drawn as if this far down the map, after the cliff blocks it stands among
	dir, anim    string
	facing       string // the facing the rules state last gave; a change turns the unit to it
	animT        float64
	walk         *walkState
	shakeSign    float64
	shakeT       float64
	shakeAmp     float64
	charge       float64    // 0..1: how white the sprite is drawn while gathering a critical blow
	charging     bool       // holds the first attack frame and whitens
	killed       bool       // a scene actor slain: its colours drain to grey
	fall         *fallState // a scene actor struck down, going to the ground (scene_melee.go)
	hops         int        // jumps left of a cheer
	hopT         float64    // seconds into the current jump
	grey         float64    // 0..1: how far they have drained
	dying        float64    // < 0: alive
	leave        *walkState // walking off the battle area, fading out; t runs to leaveTime
	noFocus      bool       // the camera does not follow this unit's walk (a cutscene step's NoFocus)
	fogHidden    bool       // hidden outside ally reach vision during fog weather
	fogFade      float64    // 0 = visible, 1 = fully faded out in fog
	fogFadeInit  bool       // snaps initial fogFade on first observation
	arriving     float64    // a scene actor walking on: seconds left of fading in, from arrivingDur (or leaveTime)
	arrivingDur  float64    // total fade-in seconds for arriving (0 means leaveTime)
	offFloor     float64    // 0..1: how far a scene actor has gone from sight past a room's floor (exitGround.offFloor)
	gone, greyed bool
	ranged       bool
	shoot        *sprite.Art // the look it shoots from range in (mounted_range), nil when it has none
	shootClass   string
	siege        bool    // attacks are stones lobbed along an arc
	mounted      bool    // rides a horse: takes the long boat on water
	boatAxis     string  // "u" or "v": how its boat lies, kept while it faces straight N, E, S or W
	wade         float64 // 0..1: how far it has sunk into a ford it stands on (field_wade.go)
	flood        float64 // canvas pixels of a flood standing over its feet (field_surge.go)
	fade         float64 // 0..1: how far a flood has washed it out of the picture (field_surge_show.go)
	inactive     bool
	actor        bool    // a scene actor: no HP bar, rests standing or in its pose
	over         float64 // share of a cell the last step of a walk ran past its end: a path's next step starts that far in
	still        bool    // a story cast member: stands on the idle's first frame, without the battle idle's loop (and slumps on the exhausted one's)
	pose         string  // a scene actor's resting motion (sit, lie …); "" stands
	gait         string  // a scene actor's walking motion (a rider leaning over the neck); "" walks
	shownHP      int
	shownMP      int
	maxMP        int
	maxHP        int
	flash        float64
	top          float64
	status       map[string]core.Status
	bar          barState
}
type walkState struct {
	fu, fv, tu, tv, fl, tl, t float64
	dur                       float64            // seconds for the cell, stepTime when 0
	ease                      bool               // fast at first and slowing to a stop (sin of 0..90°), else even
	accel                     float64            // when > 0: setting off at this share of the mean pace and gathering speed to the end
	marks                     []float64          // shares of dur at which mark is called, in order
	mark                      func(u, v float64) // called at each mark with where the unit is
}

func (u *unitVis) frozenRest() bool {
	return u.still && (u.anim == "idle" || u.anim == "exhausted" && u.pose == "exhausted") || !u.actor && u.inactive && (u.anim == "idle" || u.anim == "exhausted")
}

func (u *unitVis) frame() int {
	if u.frozenRest() {
		return 0
	}
	return u.art.FrameIndex(u.anim, u.animT*1000)
}
func (u *unitVis) play(anim string) {
	if _, ok := u.art.Animations[anim]; !ok {
		anim = "idle"
	}
	u.anim, u.animT, u.quick = anim, 0, 0
}

// playQuick plays anim at k times its own speed.
func (u *unitVis) playQuick(anim string, k float64) {
	u.play(anim)
	u.quick, u.quickAnim = k, u.anim
}

// walking is the motion u walks in: its scene gait when its sheet has it, else the walk.
func (u *unitVis) walking() string {
	if _, ok := u.art.Animations[u.gait]; ok && u.gait != "" {
		return u.gait
	}
	return "walk"
}

func (u *unitVis) rest() string {
	if !u.actor && u.shownHP*2 <= u.maxHP {
		return "exhausted"
	}
	if _, ok := u.art.Animations[u.pose]; ok && u.actor {
		return u.pose
	}
	if u.actor && u.pose == "pant" { // worn out, on its knees and breathing hard
		return "exhausted"
	}
	return "idle"
}
func (u *unitVis) face(tu, tv float64) {
	if tu != u.u || tv != u.v {
		u.dir = facing(tu-u.u, tv-u.v)
	}
}
func (u *unitVis) visible() bool {
	if u.fogFade >= 0.99 {
		return false
	}
	if u.dying >= 0 {
		return int(u.dying*12)%2 == 0
	}
	return true
}
func (u *unitVis) shakeOffset() float64 {
	if u.shakeT <= 0 {
		return 0
	}
	t := shakeTime - u.shakeT
	return u.shakeSign * shakePx * max(1, u.shakeAmp) * math.Sin(2*math.Pi*shakeHz*t) * min(1, u.shakeT/shakeTime)
}
func (u *unitVis) update(dt float64) {
	const fogFadeDur = 0.30
	if !u.fogFadeInit {
		u.fogFadeInit = true
		if u.fogHidden {
			u.fogFade = 1
		}
	} else if u.fogHidden {
		u.fogFade = math.Min(1, u.fogFade+dt/fogFadeDur)
	} else {
		u.fogFade = math.Max(0, u.fogFade-dt/fogFadeDur)
	}
	if u.killed {
		u.grey = math.Min(1, u.grey+dt/greyTime)
	}
	if u.charging {
		u.charge = math.Min(1, u.charge+dt/chargeTime)
	} else {
		if u.frozenRest() {
			u.animT = 0
		} else if u.quick > 0 && u.anim == u.quickAnim {
			u.animT += dt * u.quick
		} else if w := u.walk; w != nil && w.ease && u.anim == u.walking() {
			dur := w.dur
			if dur <= 0 {
				dur = stepTime
			}
			raw := math.Min(1, w.t/dur)
			// Match walk animation cadence to the sin(raw*pi/2) ease-out instantaneous velocity.
			u.animT += dt * math.Max(0.22, (math.Pi/2)*math.Cos(raw*math.Pi/2))
		} else {
			u.animT += dt
		}
		u.charge = math.Max(0, u.charge-dt*5)
	}
	if u.walk == nil {
		u.over = 0
	}
	if w := u.walk; w != nil {
		dur := w.dur
		if dur <= 0 {
			dur = stepTime
		}
		u.over = math.Max(0, w.t+dt-dur) / dur
		w.t = math.Min(dur, w.t+dt)
		raw := w.t / dur
		k := raw
		if w.ease {
			k = math.Sin(raw * math.Pi / 2)
		} else if w.accel > 0 {
			k = w.accel*raw + (1-w.accel)*raw*raw
		}
		u.u, u.v = w.fu+(w.tu-w.fu)*k, w.fv+(w.tv-w.fv)*k
		u.lift = w.fl + (w.tl-w.fl)*k
		for len(w.marks) > 0 && raw >= w.marks[0] {
			w.marks = w.marks[1:]
			w.mark(u.u, u.v)
		}
		if w.t >= dur {
			u.walk = nil
		}
	}
	a := u.art.Animations[u.anim]
	if !a.Loop && u.animT >= u.art.Length(u.anim) && u.dying < 0 {
		if u.actor && u.walk != nil { // a motion played on the way: it walks on, not stands sliding
			u.play(u.walking())
		} else {
			u.play(u.rest())
		}
	}
	u.advanceFall(dt)
	u.advanceHop(dt)
	u.shakeT = math.Max(0, u.shakeT-dt)
	u.flash = math.Max(0, u.flash-dt*4)
	u.bar.update(float64(u.shownHP)/float64(max(1, u.maxHP)), dt)
	if u.dying >= 0 {
		u.dying += dt
		u.gone = u.dying >= blinkTime
	}
	u.arriving = math.Max(0, u.arriving-dt)
	if l := u.leave; l != nil && !u.gone {
		end := l.leaveDur()
		l.t = math.Min(end, l.t+dt)
		k := l.t / end
		u.u, u.v = l.fu+(l.tu-l.fu)*k, l.fv+(l.tv-l.fv)*k
		u.gone = l.t >= end
	}
}

// leaving is how far u has walked off the battle area, 0..1, or how much of its walk on a scene
// actor still has to fade in, or how far past a room's floor it is, whichever hides it more; 0 when it is neither.
func (u *unitVis) leaving() float64 {
	if u.leave == nil {
		dur := u.arrivingDur
		if dur <= 0 {
			dur = leaveTime
		}
		return math.Max(u.offFloor, u.arriving/dur)
	}
	return math.Max(u.offFloor, u.leave.t/u.leave.leaveDur())
}

// leaveDur is how long a walk off takes: its own dur (a scene actor walks off at its walking pace), else leaveTime.
func (w *walkState) leaveDur() float64 {
	if w.dur > 0 {
		return w.dur
	}
	return leaveTime
}

// popup is floating text over a unit (damage, healing, names of skills).
type popup struct {
	unit *unitVis
	text string
	t    float64
	row  int        // stacked above the unit's other fresh popups
	kind numberKind // brush-written damage or heal number; zero for plain text
	bits []spatter  // ink drops or light motes of a number
	// brush draws a word in the painted brush glyphs (EXP, 막음!); other words use wordFace
	brush bool
	fill  color.NRGBA // a word's colour; zero is white
}

type beat struct {
	dur float64
	fn  func()
}
type running struct {
	index int
	beats []beat
	i     int
	left  float64
}

// Player shows resolved actions with claim replay: an action starts as soon as every
// action it waits for is done (and at least `stagger` after the previous start).
type Player struct {
	g       *Game
	actions []*replay.Action
	done    []bool
	started []float64 // when each action started on the replay's clock; -1 before
	clock   float64
	waiting []int
	running []*running
	gap     float64
	final   core.Observation
	// looks are the cells' states shown while a replay runs: those of the field before it, changed
	// by each terrain event when the replay reaches it, so a fire starts when its cutscene says so
	looks  map[image.Point]string
	Duel   *duelview.View
	Speech []*battleBubble
	Fading []*battleBubble // lines done with, fading out
	// SpeechScale draws the battlefield bubbles this many times larger, for a close-up; 0: as usual
	SpeechScale float64
	// nextLine asks the replay to move on from the line on screen (a click once it is all out)
	nextLine bool
	// ai marks an AI army's turn: its actions start on screen and log as they start (ai_view.go)
	ai bool
	// aimed is the action the camera last glided to; it starts even if not all of it fits
	aimed int
	// from is the state the AI turn started in, whose army the HUD names while it plays
	from core.Observation
	// sounds wait to be played so they peak on the moment they belong to
	sounds []delayedSfx
}

func (p *Player) Busy() bool { return len(p.waiting)+len(p.running) > 0 }

// Play queues actions; final is the observation after all of them (synced at the end).
func (p *Player) Play(actions []*replay.Action, final core.Observation) {
	p.play(actions, final, false)
}

// PlayAI queues the AI army's turn that started in from: each action waits to be on screen and
// writes the battle log when it starts.
func (p *Player) PlayAI(from core.Observation, actions []*replay.Action, final core.Observation) {
	p.play(actions, final, true)
	p.from = from
}

// shownTurn is o with the turn the screen is playing: that of an AI turn until its replay ends,
// though the rules have moved on.
func (p *Player) shownTurn(o core.Observation) core.Observation {
	if p.ai && p.Busy() {
		o.Turn, o.Army, o.Round = p.from.Turn, p.from.Army, p.from.Round
	}
	return o
}

func (p *Player) play(actions []*replay.Action, final core.Observation, ai bool) {
	p.g.dropSpeech()
	p.actions, p.final, p.ai, p.aimed = actions, final, ai, -1
	p.done = make([]bool, len(actions))
	p.started = make([]float64, len(actions))
	for i := range p.started {
		p.started[i] = -1
	}
	p.clock = 0
	p.waiting = p.waiting[:0]
	p.running = p.running[:0]
	for i := range actions {
		p.waiting = append(p.waiting, i)
	}
	p.gap = stagger
	p.looks = nil
	if len(actions) == 0 {
		p.g.sync(final)
		return
	}
	p.looks = p.g.shownLooks(final)
}

// eventPlaying reports whether a battle event (a cutscene, a forced move, units arriving or lines said) is among the
// actions playing: the camera is the event's then, and a click, a drag, an arrow key or the edge arrow does not take it away.
func (p *Player) eventPlaying() bool {
	for _, r := range p.running {
		for _, st := range p.actions[r.index].Steps {
			for _, e := range st.Events {
				if e.Kind == "cutscene" || e.Kind == "unit-arrival" || e.Kind == "speech" || e.Kind == "move" && (st.Command.Kind != "move" || e.Actor != st.Command.Actor) {
					return true
				}
			}
		}
	}
	return false
}

func (p *Player) Update(dt float64) {
	p.updateSounds(dt)
	if !p.Busy() {
		return
	}
	if p.Duel != nil {
		from := p.Duel.Time
		p.Duel.Advance(p.cutInStep(dt)) // the duel's clock waits for the cut-in
		p.g.duelSounds(p.Duel, from)
	}
	p.gap += dt
	p.clock += dt
	if p.gap >= stagger {
		ready := []int{}
		for k, i := range p.waiting {
			ok := true
			for _, j := range p.actions[i].After {
				ok = ok && p.done[j]
			}
			for _, l := range p.actions[i].Trail {
				ok = ok && p.started[l.Index] >= 0 && p.clock >= p.started[l.Index]+l.Steps*battleStepTime
			}
			if ok {
				ready = append(ready, k)
			}
		}
		if k := p.nextShown(ready); k >= 0 {
			i := p.waiting[k]
			p.waiting = append(p.waiting[:k], p.waiting[k+1:]...)
			p.logAction(i)
			p.started[i] = p.clock
			r := &running{index: i, beats: p.g.perform(p.actions[i]), i: -1}
			p.running = append(p.running, r)
			p.gap = 0
		}
	}
	if p.nextLine {
		p.nextLine = false
		walking := false
		for _, v := range p.g.vis {
			walking = walking || v.walk != nil
		}
		if !walking { // the line on screen is cut short; a walk under way is not
			for _, r := range p.running {
				r.left = min(r.left, 0)
			}
		}
	}
	for _, r := range p.running {
		r.left -= dt
		for r.left <= 0 && r.i < len(r.beats) {
			r.i++
			if r.i < len(r.beats) {
				r.beats[r.i].fn()
				r.left += r.beats[r.i].dur
			}
		}
	}
	kept := p.running[:0]
	for _, r := range p.running {
		if r.i >= len(r.beats) {
			p.done[r.index] = true
			id := p.actions[r.index].Actor
			if v, u := p.g.unitAt(id), p.g.unitView(p.final, id); v != nil && u != nil {
				v.inactive = p.final.Phase != "battle" || !u.ActsIn(p.final.Turn, p.final.Army) || u.Done
			}
		} else {
			kept = append(kept, r)
		}
	}
	p.running = kept
	if !p.Busy() {
		p.Duel = nil
		p.g.dropSpeech()
		p.looks = nil
		p.g.sync(p.final)
	}
}

// Skip shows the final state at once; the outcome is already decided.
func (p *Player) Skip() {
	if !p.Busy() {
		return
	}
	for _, i := range p.waiting {
		p.logAction(i)
	}
	p.waiting, p.running, p.Duel, p.sounds = nil, nil, nil, nil
	p.g.dropSpeech()
	p.looks = nil
	p.g.popups = nil
	p.g.sync(p.final)
}

// logAction writes an AI action's commands to the battle log as it is shown.
func (p *Player) logAction(i int) {
	if p.ai {
		for _, s := range p.actions[i].Steps {
			p.g.logCommand(s.Command, s.Events)
		}
	}
}

func (g *Game) unitAt(id string) *unitVis { return g.vis[id] }

// perform turns one action into timed beats; each beat's function runs when it starts.
func (g *Game) perform(a *replay.Action) []beat {
	beats := []beat{}
	add := func(d float64, f func()) { beats = append(beats, beat{d, f}) }
	steps := []replay.Step{}
	for _, s := range a.Steps {
		steps = append(steps, splitFollowups(s.Command, s.Events)...)
	}
	for _, s := range steps {
		c, events := s.Command, s.Events
		actor := g.unitAt(c.Actor)
		switch c.Kind {
		case "move":
			for _, e := range events {
				if e.Kind != "move" || actor == nil {
					continue
				}
				for _, p := range e.Path[1:] {
					cell := p
					add(battleStepTime, func() { g.stepTo(actor, cell) })
				}
				add(0, func() { actor.play(actor.rest()) })
			}
		case "attack", "skill":
			target := g.unitAt(c.Target)
			if target == nil && c.Kind == "skill" && g.S.Data.Skills[c.Skill].TerrainTurns > 0 {
				target = &unitVis{u: float64(c.X), v: float64(c.Y), lift: g.field.Lift(c.X, c.Y)}
			}
			if actor == nil {
				continue
			}
			combatEvents := events
			for i, e := range events {
				if e.Kind == "duel" {
					combatEvents = events[:i]
					break
				}
			}
			blow, counters := splitCounters(c.Actor, combatEvents)
			for i, part := range splitDouble(blow) {
				crit := false
				for _, e := range part {
					crit = crit || e.Kind == "critical"
				}
				if i > 0 {
					add(.15, func() {})
				}
				g.swing(add, actor, target, c, part, crit)
			}
			for _, k := range counters {
				back := g.unitAt(k.by)
				if back == nil {
					continue
				}
				aim := actor
				for _, e := range k.events {
					if e.Kind == "damage" || e.Kind == "miss" {
						aim = g.unitAt(e.Target)
						break
					}
				}
				add(.15, func() {})
				counterCommand := core.Command{Kind: "attack"}
				for _, event := range k.events {
					if event.Kind == "counter-spell" {
						counterCommand = core.Command{Kind: "skill", Skill: event.Text}
					}
				}
				for _, part := range splitDouble(k.events) {
					crit := false
					for _, e := range part {
						crit = crit || e.Kind == "critical"
					}
					g.swing(add, back, aim, counterCommand, part, crit)
				}
			}
		case "item":
			ev := events
			add(.6, func() {
				for _, e := range ev {
					t := g.unitAt(e.Target)
					if e.Kind != "item" || t == nil {
						continue
					}
					switch g.S.Data.Items[c.Item].Effect {
					case content.ItemMP:
						g.spawn("item_mp", nil, t, .7, white)
						t.shownMP += e.Amount // a drink pours past the max
						g.say(t, fmt.Sprintf("MP +%d", e.Amount))
					case content.ItemHPMP:
						g.spawn("item_hp", nil, t, .7, white)
						g.spawn("item_mp", nil, t, .7, white)
						t.shownHP = min(t.maxHP, t.shownHP+e.Amount)
						t.shownMP += e.MPAmount
						g.say(t, fmt.Sprintf("HP +%d / MP +%d", e.Amount, e.MPAmount))
					case content.ItemCure:
						g.spawn("item_cure", nil, t, .7, white)
						g.say(t, "상태 회복")
					default:
						g.spawn("item_hp", nil, t, .7, white)
						t.shownHP = min(t.maxHP, t.shownHP+e.Amount)
						g.say(t, fmt.Sprintf("HP +%d", e.Amount))
					}
				}
			})
		case "learn":
			add(.6, func() { g.say(actor, "학습: "+g.traitName(c.Trait)) })
		case "end":
			ev := events
			if i := slices.IndexFunc(ev, func(e core.Event) bool { return e.Kind == "duel" }); i >= 0 {
				ev = ev[:i] // The duel's aftermath plays after its presentation.
			}
			add(0, func() { g.strike(nil, ev) })
			for _, e := range events {
				if e.Kind == "turn" {
					turn := e
					add(1.0, func() { g.showTurn(turn.Amount, turn.Target, turn.Text) })
				}
			}
		default:
			add(.1, func() {})
		}
		// forced moves (an event action) walk together, and a cutscene plays its groups of steps
		var walkCells []content.Point
		for _, e := range events {
			if e.Kind == "move" && (c.Kind != "move" || e.Actor != c.Actor) {
				walkCells = append(walkCells, g.walkCells(e.Path)...)
			}
		}
		cam := [2]float64{g.camX, g.camY}
		walks, start := g.glideFirst(&cam, walkCells, 0)
		for _, e := range events {
			if e.Kind == "move" && (c.Kind != "move" || e.Actor != c.Actor) {
				walks = append(walks, g.walkTimeline(e.Actor, e.Path, e.Facing, start)...)
			}
		}
		if len(walks) > 0 {
			addTimeline(add, walks, timelineEnd(walks))
		}
		for _, e := range events {
			if u := g.unitAt(e.Actor); e.Kind == "retreat" && e.Text == "flight" && u != nil {
				dir := heading(e.Actor, events)
				add(leaveTime, func() { g.leaveField(u, dir) })
			}
		}
		// the camera goes first to where a run of arrivals or of terrain changes happens, so the
		// player sees an army come in or a fire start instead of a screen that seems to wait
		looking := ""
		look := func(kind string, x, y int, cue string) {
			if looking != kind {
				looking = kind
				add(panTime, func() {
					g.panToCell(x, y)
					g.sfx(cue)
				})
			}
		}
		for i, e := range events {
			if e.Kind != "terrain" && e.Kind != "unit-arrival" {
				looking = ""
			}
			switch e.Kind {
			case "duel":
				view := g.duelView(e)
				ev := events[i+1:]
				if j := slices.IndexFunc(ev, func(e core.Event) bool { return e.Kind == "duel" }); j >= 0 {
					ev = ev[:j]
				}
				add(view.Length()+cutInLength(view), func() {
					g.player.Duel = view
					if !view.Staged { // a staged duel's gong waits for its cut-in's clash
						g.sfx("duel-start")
					}
				})
				add(blinkTime, func() { g.player.Duel = nil; g.strike(nil, ev) })
			case "status":
				// an event's stat change on many units at once shows on all of them together
				if i > 0 && events[i-1].Kind == "status" && events[i-1].Text == e.Text {
					continue
				}
				var run []core.Event
				for _, f := range events[i:] {
					if f.Kind != "status" || f.Text != e.Text {
						break
					}
					run = append(run, f)
				}
				add(1.2, func() {
					for _, f := range run {
						t := g.unitAt(f.Target)
						kind, tint := "debuff", buffTint[f.Text]
						if f.Amount > 0 {
							kind = "buff"
							if tint.A == 0 {
								tint = healC
							}
						} else if tint.A == 0 {
							tint = debuffDefaultC
						}
						g.spawn(kind, nil, t, 1.1, tint)
						g.say(t, statusChange(f.Text, f.Amount))
					}
				})
			case "cutscene":
				entries, total := g.cutsceneTimeline(e.Cutscene)
				addTimeline(add, entries, total)
			case "goals":
				add(.3, func() {
					g.modals = append(g.modals, &modal{kind: "objective"})
					g.sfx("goals")
				})
			case "terrain":
				event := e
				if x, y, ok := g.areaCenter(e.Amount); ok {
					look("terrain", x, y, "")
				}
				if g.S.Data.States[e.Target].Blaze > 0 { // a fire catches where it was lit and spreads a cell a frame
					if i > 0 && events[i-1].Kind == "terrain" && g.S.Data.States[events[i-1].Target].Blaze > 0 {
						break // the first fire of the run spreads them all
					}
					var run []core.Event
					for _, r := range events[i:] {
						if r.Kind != "terrain" || g.S.Data.States[r.Target].Blaze == 0 {
							break
						}
						run = append(run, r)
					}
					g.spreadFire(add, run)
					break
				}
				wait := .4
				if i > 0 && events[i-1].Kind == "terrain" { // a run of changes comes up together
					wait = .03
				}
				add(wait, func() { g.changeLooks(event) })
			case "mark":
				// spell swings already reveal marks at hit so tiles catch fire beneath the spell effect
				if c.Kind == "skill" {
					break
				}
				event, wait := e, .3
				if i > 0 && events[i-1].Kind == "mark" {
					wait = 0
				}
				add(wait, func() { g.markLook(event) })
			case "unit-arrival":
				event := e
				if e.Unit != nil {
					cue := "reinforce-ally"
					if e.Unit.Faction != "ally" {
						cue = "reinforce-enemy"
					}
					look("arrival", e.Unit.X, e.Unit.Y, cue)
				}
				add(.15, func() {
					if event.Unit == nil {
						return
					}
					if line, _ := g.eventText(event); line != "" {
						g.logPending = append(g.logPending, line)
					}
					if final := g.unitView(g.player.final, event.Actor); final != nil {
						view := *final
						view.Unit = *event.Unit
						g.syncUnit(view, g.player.final)
					}
				})
			case "speech":
				// the lines are said one after another, each in its own bubble
				for _, line := range e.Speech {
					lines := []content.Speech{line}
					add(max(2.4, 1.5+float64(len([]rune(line.Text)))*.09), func() {
						g.showBattleSpeech(lines)
						g.logPending = append(g.logPending, g.name(line.Actor)+": "+line.Text)
					})
				}
				add(0, func() { g.dropSpeech() })
			}
		}
		for _, e := range events {
			if e.Kind == "victory" {
				stageID := e.Target
				add(0, func() { g.showVictory(stageID) })
			}
		}
	}
	if len(beats) == 0 {
		add(.1, func() {})
	}
	return beats
}

// splitFollowups preserves the completed original exchange before each extra attack and each next
// target of a skill that strikes them one by one.
func splitFollowups(c core.Command, events []core.Event) []replay.Step {
	steps := []replay.Step{{Command: c}}
	for _, e := range events {
		switch e.Kind {
		case "followup-start", "next-strike":
			steps = append(steps, replay.Step{Command: core.Command{Kind: "attack", Actor: e.Actor, Target: e.Target}})
		case "followup-end":
		default:
			i := len(steps) - 1
			steps[i].Events = append(steps[i].Events, e)
		}
	}
	return steps
}

// counter is a counter-attack inside an action's events: who strikes back and what it does.
type counter struct {
	by     string
	events []core.Event
}

// splitCounters separates the counter-attacks (and assists) from an attack's events. A counter is a
// blow (critical, damage, miss) by someone other than the actor, with the retreats its blows
// cause; each one is shown as its own swing after the attack lands. A pouch heal goes with the
// swing that last hurt its eater, though the engine only eats once every blow is in. A counter's
// knockback is part of its swing, so the pushed unit is not moved by the blow it has not yet received. The life a counter drains goes with its swing too.
func splitCounters(actor string, events []core.Event) ([]core.Event, []counter) {
	blow, counters := []core.Event{}, []counter{}
	struck := map[string]string{}
	hurtBy := map[string]int{} // 1 + the counter whose swing last hurt each unit, 0 for the attack's own
	for _, e := range events {
		back := e.Actor != actor && e.Actor != "" && (e.Kind == "critical" || e.Kind == "damage" || e.Kind == "miss" || e.Kind == "double" || e.Kind == "counter-spell" || e.Kind == "knockback")
		switch {
		case back && (len(counters) == 0 || counters[len(counters)-1].by != e.Actor):
			counters = append(counters, counter{by: e.Actor, events: []core.Event{e}})
		case back || e.Kind == "retreat" && len(counters) > 0 && struck[e.Actor] == counters[len(counters)-1].by:
			k := &counters[len(counters)-1]
			k.events = append(k.events, e)
		case e.Kind == "heal" && e.Actor != actor && len(counters) > 0 && counters[len(counters)-1].by == e.Actor:
			k := &counters[len(counters)-1]
			k.events = append(k.events, e)
		case e.Kind == "pouch-heal" && hurtBy[e.Actor] > 0:
			k := &counters[hurtBy[e.Actor]-1]
			k.events = append(k.events, e)
		default:
			blow = append(blow, e)
		}
		if e.Kind == "damage" {
			struck[e.Target] = e.Actor
			hurtBy[e.Target] = 0
			if back {
				hurtBy[e.Target] = len(counters)
			}
		}
	}
	return blow, counters
}

// splitDouble separates an attack's second blows, which follow its first "double" event,
// so they are shown as a second swing.
func splitDouble(events []core.Event) [][]core.Event {
	for i, e := range events {
		if e.Kind == "double" {
			return [][]core.Event{events[:i], events[i:]}
		}
	}
	return [][]core.Event{events}
}

// swing adds the beats of one blow: the attack motion (preceded, for a critical blow, by
// holding its first frame while the unit glows white) and then the impact.
func (g *Game) swing(add func(float64, func()), actor, target *unitVis, c core.Command, events []core.Event, crit bool) {
	ms := actor.art.Animations["attack"].MS
	gather := float64(ms[0]+ms[1]) / 1000
	follow := float64(ms[2]+ms[3])/1000 + .25
	kind := g.effectKind(actor, c)
	shooting := g.shootsFromRange(actor, target, c, events)
	if shooting && kind == "slash" {
		kind = "arrow"
	}
	// 화시: a burning arrow flies like a shot (from the shoot look of a unit that has one) and bursts into flame where it lands
	sk := g.S.Data.Skills[c.Skill]
	fireShot := kind == "fire" && c.Kind == "skill" && sk.Kind == content.KindPhysical && sk.Mode == content.ModeRanged &&
		target != nil && target != actor && (actor.ranged || actor.shoot != nil || actor.shootClass != "")
	shooting = shooting || fireShot && (actor.shoot != nil || actor.shootClass != "")
	look := actor.art
	tint := buffTint[g.S.Data.Skills[c.Skill].Effect]
	aimed := target != nil && target != actor
	// seconds from the motion's start to the blow leaving (the end of the gathering frames) and to it landing
	release := gather
	if crit {
		release += chargeTime
	}
	transportShot := kind == "heal_orb" && aimed
	var flight float64
	switch {
	case kind == "stone" && aimed:
		flight = g.lobFlight(actor, target)
	case (kind == "arrow" || fireShot) && aimed:
		flight = math.Max(.12, math.Hypot(target.u-actor.u, target.v-actor.v)*arrowSecPerCell)
	case transportShot:
		flight = math.Max(.55, math.Min(1.35, math.Hypot(target.u-actor.u, target.v-actor.v)*.11))
	case isSpell(kind) && target != nil:
		flight = g.assets.effect(kind).Hit
	}
	var hits, heals []core.Event
	for _, e := range events {
		if e.Kind == "pouch-heal" || e.Kind == "heal" && e.Actor == e.Target {
			heals = append(heals, e)
		} else {
			hits = append(hits, e)
		}
	}
	spell := c.Kind == "skill" && g.S.Data.Skills[c.Skill].Kind != "physical"
	start := func() {
		if target != nil && target != actor {
			actor.face(target.u, target.v)
		}
		if shooting && actor.shoot != nil {
			actor.art = actor.shoot
		}
		actor.play("attack")
		// each sound peaks on its moment: the swing halfway through it, a shot as it leaves, the blow as it lands
		p := &g.player
		switch {
		case spell: // a spell is heard when it lands
		case kind == "arrow" || kind == "stone" || fireShot:
			p.sfxAt("shoot", release)
		case crit:
			p.sfxAt("swing-crit", release-gather/2)
		default:
			p.sfxAt("swing", release-gather/2)
		}
		if spell {
			p.sfxFrom(g.S.Data.Skills[c.Skill].Lead, release)
			p.sfxAt(g.skillCue(c.Skill), release+flight)
		}
		if fireShot && slices.ContainsFunc(hits, func(e core.Event) bool { return e.Kind == "damage" }) {
			p.sfxAt(g.skillCue(c.Skill), release+flight) // the flame takes with 초열's sound
		}
		wardBlocked := slices.ContainsFunc(hits, func(e core.Event) bool {
			return e.Kind == "miss" && (e.Text == "ward_physical" || e.Text == "ward_magic")
		})
		for _, cue := range strikeCues(hits) {
			if spell && cue == "block" && !wardBlocked { // a stratagem is not blocked but misses unless a ward deflected it
				cue = "spell-miss"
			}
			p.sfxAt(cue, release+flight)
		}
		if c.Kind == "skill" {
			g.say(actor, g.skillName(c.Skill))
		}
		if transportShot {
			g.spawn("transport_cast", actor, actor, release+0.18, white)
		}
		for _, e := range events {
			if e.Kind == "cost" {
				actor.shownMP = max(0, actor.shownMP-e.Amount)
				g.say(actor, fmt.Sprintf("MP -%d", e.Amount))
			}
		}
	}
	if crit {
		add(chargeTime, func() {
			start()
			actor.charging = true
		})
	}
	add(gather, func() {
		if crit {
			actor.charging = false
		} else {
			start()
		}
	})
	if kind == "stone" && aimed {
		// leaves the bucket as attack frame 2 starts, and the blow lands with it
		add(flight, func() { g.throw(actor, target, flight) })
	}
	if kind == "arrow" && aimed {
		// released on the third frame, it lands after its flight
		add(flight, func() { g.spawn("arrow", actor, target, flight, spark) })
	}
	if fireShot && aimed {
		add(flight, func() { g.spawn("burning_shot", actor, target, flight, fireArrowC) })
	}
	if transportShot {
		add(flight, func() {
			g.spawn("transport_flight", actor, target, flight, white)
			if g.field != nil {
				d := math.Hypot(target.u-actor.u, target.v-actor.v)
				cells := []content.Point{
					{X: int(math.Round(actor.u)), Y: int(math.Round(actor.v))},
					{X: int(math.Round(target.u)), Y: int(math.Round(target.v))},
				}
				if d >= 4 || !g.onScreen(cells) {
					ax, ay := g.field.Center(actor.u, actor.v)
					tx, ty := g.field.Center(target.u, target.v)
					zoomMin := g.zoom * math.Max(0.56, 1.0-d*0.032)
					g.panZoomTrack(ax, ay-actor.lift, tx, ty-target.lift, flight, zoomMin)
				}
			}
		})
	}
	if isSpell(kind) && target != nil {
		// the look starts as the cast is released; the blow lands (and the damage shows) at its Hit
		sh := g.assets.effect(kind)
		add(flight, func() { g.spawn(kind, actor, target, sh.length(), tint) })
	}
	wait := follow
	for _, e := range events {
		if e.Kind == "retreat" {
			wait = math.Max(wait, blinkTime)
		} else if e.Kind == "damage" {
			wait = math.Max(wait, shakeTime)
		}
	}
	if crit {
		wait = math.Max(wait, shakeTime*1.6)
	}
	add(wait, func() {
		actor.art = look
		g.impact(kind, actor, target, hits, tint)
		g.showStrike(actor, hits)
		for _, e := range hits {
			if e.Kind == "mark" {
				g.markLook(e)
			}
		}
	})
	if len(heals) == 0 {
		return
	}
	hurt := 0.0 // the eaters' hit motions play out before the beans are eaten
	for _, e := range heals {
		if u := g.unitAt(e.Actor); u != nil {
			hurt = math.Max(hurt, u.art.Length("hit"))
		}
	}
	add(math.Max(0, hurt-wait), func() {})
	add(healPause, func() { g.strike(actor, heals) })
}

// shootsFromRange tells whether the basic attack is a shot in the actor's shoot look: it has one and its
// melee weapon does not reach the target, judged where both stand when the action ends (where the target
// stood before a knockback among the events).
func (g *Game) shootsFromRange(actor, target *unitVis, c core.Command, events []core.Event) bool {
	if actor == nil || target == nil || actor == target || (actor.shoot == nil && actor.shootClass == "") || c.Kind != "attack" {
		return false
	}
	cell := func(v *unitVis) (int, int) {
		for _, w := range g.player.final.UnitViews {
			if w.ID == v.id {
				return w.X, w.Y
			}
		}
		return int(math.Round(v.u)), int(math.Round(v.v))
	}
	ax, ay := cell(actor)
	tx, ty := cell(target)
	for _, e := range events {
		if e.Kind == "knockback" && e.Target == target.id && len(e.Path) == 2 {
			tx, ty = e.Path[0].X, e.Path[0].Y
		}
		if e.Kind == "knockback" && e.Target == actor.id && len(e.Path) == 2 { // pushed by a counter (돌파)
			ax, ay = e.Path[0].X, e.Path[0].Y
		}
	}
	return g.S.Engine.ShootsAt(actor.id, content.Point{X: ax, Y: ay}, tx, ty)
}

// heading is the direction of id's last step among events, zero when it did not walk.
func heading(id string, events []core.Event) image.Point {
	for i := len(events) - 1; i >= 0; i-- {
		if e := events[i]; e.Kind == "move" && e.Actor == id && len(e.Path) > 1 {
			a, b := e.Path[len(e.Path)-2], e.Path[len(e.Path)-1]
			return image.Pt(b.X-a.X, b.Y-a.Y)
		}
	}
	return image.Point{}
}

// leaveField walks u off the battle area across the nearest edge (the way it was heading when it
// stands on a corner), darkening like the ground there and fading out; off the edge it fades in place.
func (g *Game) leaveField(u *unitVis, dir image.Point) {
	cu, cv := int(math.Round(u.u)), int(math.Round(u.v))
	out := func(d image.Point) bool { return d != (image.Point{}) && !g.field.Inside(cu+d.X, cv+d.Y) }
	var d image.Point
	for _, c := range []image.Point{dir, {1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		if out(c) {
			d = c
			break
		}
	}
	tu, tv := u.u+float64(d.X)*leaveCells, u.v+float64(d.Y)*leaveCells
	u.shownHP = 0
	u.walk = nil
	u.face(tu, tv)
	u.play("walk")
	u.leave = &walkState{fu: u.u, fv: u.v, tu: tu, tv: tv}
}

// stepTo walks a unit one cell on the battle map, a footstep or, for a rider, a hoof beat with it; the boat's water
// sound while a boat carries it over water.
func (g *Game) stepTo(u *unitVis, p content.Point) {
	if cue := g.field.stepCue(u, p); cue != "" {
		g.sfx(cue)
	}
	g.walkTo(u, float64(p.X), float64(p.Y))
	u.walk.dur = battleStepTime
}

// stepCue is the sound of u's step onto cell p: a footstep or hoof beat, but the boat's water sound from water to water,
// where the boat glides (2.5 s long: each cell's swell overlaps the last into one wave and the tail rings on). A step between the bank and the
// water keeps its footstep, as the unit walks its land half.
func (f *Field) stepCue(u *unitVis, p content.Point) string {
	water := func(x, y int) bool { return f.Tile(x, y) == '~' }
	if f.Map.SunkWater && water(int(math.Round(u.u)), int(math.Round(u.v))) && water(p.X, p.Y) {
		return "boat"
	}
	if u.mounted {
		return "hoof"
	}
	return "step"
}

// walkTo starts one walking step to a (fractional) cell position.
func (g *Game) walkTo(u *unitVis, tu, tv float64) {
	u.face(tu, tv)
	u.walk = &walkState{fu: u.u, fv: u.v, tu: tu, tv: tv, fl: u.lift,
		tl: g.field.Lift(int(math.Round(tu)), int(math.Round(tv)))}
	if w := u.walking(); u.anim != w {
		u.play(w)
	}
}

// say puts a word over a unit in wordFace: names of statuses, skills and traits, changes of HP or MP, 상태 회복.
func (g *Game) say(u *unitVis, text string) { g.sayStyled(u, text, false, color.NRGBA{}) }

// sayBrush puts one of the few fixed words of a blow's outcome over a unit in the painted brush glyphs.
func (g *Game) sayBrush(u *unitVis, text string) { g.sayStyled(u, text, true, color.NRGBA{}) }

// sayMoney shows money a blow earned (탈취) over the unit that struck it.
func (g *Game) sayMoney(u *unitVis, amount int) {
	g.sayStyled(u, fmt.Sprintf("돈 +%d", amount), false, healC)
}

func (g *Game) sayStyled(u *unitVis, text string, brush bool, fill color.NRGBA) {
	if u == nil {
		return
	}
	row := 0
	for _, p := range g.popups {
		if p.unit == u && p.t < .45 {
			row++
		}
	}
	g.popups = append(g.popups, &popup{unit: u, text: text, row: row, brush: brush, fill: fill})
}

// expShown converts raw experience to the 0..100 scale the experience bar uses.
func (g *Game) expShown(id string, raw int) int {
	if u := g.unitView(g.S.View(), id); u != nil {
		return max(1, int(math.Round(float64(raw)*100/float64(max(1, u.XPRequired)))))
	}
	return raw
}

// strike plays and shows the outcome events of a blow.
func (g *Game) strike(attacker *unitVis, events []core.Event) {
	for _, cue := range strikeCues(events) {
		g.sfx(cue)
	}
	g.showStrike(attacker, events)
}

// strikeCues are the sounds of a blow's outcome: a hit, a critical hit or a block.
func strikeCues(events []core.Event) []string {
	crit := map[string]bool{}
	for _, e := range events {
		if e.Kind == "critical" {
			crit[e.Target] = true
		}
	}
	var out []string
	for _, e := range events {
		cue := ""
		switch {
		case e.Kind == "damage" && crit[e.Target]:
			cue = "crit"
		case e.Kind == "damage":
			cue = "hit"
		case e.Kind == "miss":
			cue = "block"
		}
		if cue != "" && !slices.Contains(out, cue) {
			out = append(out, cue)
		}
	}
	return out
}

// showStrike shows the outcome events of a blow: damage with a hit reaction that shakes away
// from the attacker, misses, healing and effects, retreats blinking out.
func (g *Game) showStrike(attacker *unitVis, events []core.Event) {
	crit := map[string]bool{}
	for _, e := range events {
		if e.Kind == "critical" {
			crit[e.Target] = true
		}
	}
	for _, e := range events {
		t := g.unitAt(e.Target)
		switch e.Kind {
		case "damage":
			if t == nil {
				continue
			}
			was := t.shownHP
			t.shownHP = max(0, was-e.Amount)
			if t.ally && t.shownHP > 0 && t.shownHP*4 <= t.maxHP && was*4 > t.maxHP { // one of ours down to a quarter
				g.sfx("danger")
			}
			t.play("hit")
			t.flash = .25
			src := g.unitAt(e.Actor)
			if src == nil {
				src = attacker
			}
			t.shakeSign = 1
			if src != nil {
				sx, _ := g.field.Center(src.u, src.v)
				tx, _ := g.field.Center(t.u, t.v)
				if sx > tx {
					t.shakeSign = -1
				}
			}
			t.shakeT, t.shakeAmp = shakeTime, 1
			if crit[e.Target] {
				t.shakeT, t.shakeAmp, t.flash = shakeTime*1.6, critShake, .5
				g.sayNumber(t, numberCrit, e.Amount)
				continue
			}
			g.sayNumber(t, numberDamage, e.Amount)
		case "miss": // the target blocks: its block motion when the sprite has one, else a flinch
			if t != nil {
				if _, ok := t.art.Animations["block"]; ok {
					t.play("block")
				} else {
					t.shakeSign, t.shakeT = 1, shakeTime*.6
				}
				if src := g.unitAt(e.Actor); src != nil {
					t.face(src.u, src.v)
				}
			}
			g.sayBrush(t, "막음!")
		case "heal":
			if e.Text != "" { // shown by the event it rides with (recover-hp, item, pouch-heal)
				break
			}
			if t != nil {
				t.shownHP = min(t.maxHP, t.shownHP+e.Amount)
			}
			g.sayNumber(t, numberHeal, e.Amount)
		case "recover-hp", "pouch-heal":
			if u := g.unitAt(e.Actor); u != nil {
				u.shownHP = min(u.maxHP, u.shownHP+e.Amount)
				g.sayNumber(u, numberHeal, e.Amount)
			}
		case "recover-mp":
			if u := g.unitAt(e.Actor); u != nil {
				u.shownMP = min(u.maxMP, u.shownMP+e.Amount)
				g.say(u, fmt.Sprintf("MP +%d", e.Amount))
			}
		case "experience":
			g.sayBrush(g.unitAt(e.Actor), fmt.Sprintf("EXP +%d", g.expShown(e.Actor, e.Amount)))
		case "plunder":
			g.sayMoney(g.unitAt(e.Actor), e.Amount)
		case "effect":
			if t != nil {
				t.flash = .3
			}
		case "retreat", "death":
			if u := g.unitAt(e.Actor); u != nil && e.Text != "flight" {
				g.sfx(g.fallCue(e.Actor))
				u.shownHP = 0
				u.dying = 0
			}
		case "knockback": // shoved a cell back in its hit motion: fast at first, then sliding to a stop in a trail of dust
			if t != nil && len(e.Path) == 2 {
				to := e.Path[1]
				t.walk = &walkState{fu: t.u, fv: t.v, tu: float64(to.X), tv: float64(to.Y), fl: t.lift, tl: g.field.Lift(to.X, to.Y),
					dur: knockTime, ease: true, marks: []float64{0, .4, 1}, mark: func(u, v float64) { g.dustAt(u, v, t.lift) }}
			}
		}
	}
}

// fireStep is how long a fire takes to catch the next cell.
const fireStep = 1.0 / 60

// spreadFire adds the beats of a run of fires the events light: one cell catches per frame, outward from where the
// officers stand who set it, and the replay goes on once it has taken them all.
func (g *Game) spreadFire(add func(float64, func()), run []core.Event) {
	var cells []litCell
	for _, e := range run {
		look := g.S.Data.States[e.Target].Look
		for _, c := range g.areaCells(e.Amount) {
			cells = append(cells, litCell{c, look})
		}
	}
	var order []litCell
	for k := range cells {
		add(fireStep, func() {
			if k == 0 {
				g.sfx("fire-big")
				order = slices.Clone(cells)
				g.spreadOrder(order)
			}
			if g.player.looks != nil && k < len(order) {
				g.setLook(order[k].at, order[k].look)
			}
		})
	}
	add(.4, func() {})
}
