package core

import (
	"encoding/json"
	"fmt"

	"srpg/internal/content"
)

// History is a game as little as plays it again: where it began — a new game's seed and difficulty, or the state
// it was taken up from — and every operation done on the engine since, in order. The engine is deterministic, so
// Replay rebuilds every state the game passed through. Commands are kept as Apply took them; the operations that
// change the state outside Apply are kept as commands of their own kinds (OpRetry, OpResortie, OpScale, OpGuided,
// OpReseed).
type History struct {
	Seed       uint64 `json:",omitempty"`
	Difficulty string `json:",omitempty"`
	Start      *State `json:",omitempty"` // set when the game did not begin as a new game
	Ops        []Op
}

// Op is one operation of a history, written with the fields it sets only.
type Op Command

// the operations a history keeps besides Apply's commands
const (
	OpRetry    = "@retry"    // Retry
	OpResortie = "@resortie" // Resortie
	OpScale    = "@scale"    // SetDamagePct (Option damage) or SetXPPct (Option xp) to Count
	OpGuided     = "@guided"     // MarkGuided(Option)
	OpReseed     = "@reseed"     // Reseed
	OpDifficulty = "@difficulty" // SetDifficulty(Option)
)

func (o Op) MarshalJSON() ([]byte, error) {
	m := map[string]any{"Kind": o.Kind}
	for k, v := range map[string]string{"Actor": o.Actor, "Target": o.Target, "Skill": o.Skill, "Item": o.Item, "Trait": o.Trait, "Option": o.Option} {
		if v != "" {
			m[k] = v
		}
	}
	if o.X != 0 || o.Y != 0 {
		m["X"], m["Y"] = o.X, o.Y
	}
	if o.Count != 0 {
		m["Count"] = o.Count
	}
	if o.Deployment != nil {
		m["Deployment"] = o.Deployment
	}
	return json.Marshal(m)
}

// Record has the engine keep every operation done on it from now on in h. Engines made from its state do not.
func (e *Engine) Record(h *History) { e.history = h }

// History is what the engine keeps (Record), or nil.
func (e *Engine) History() *History { return e.history }

// note keeps one operation in the history, and tells OnApply.
func (e *Engine) note(c Command) {
	if e.history != nil {
		e.history.Ops = append(e.history.Ops, Op(c))
	}
	if e.onApply != nil {
		e.onApply(c)
	}
}

// Reseed moves the random draw on, as a battle taken again from an earlier state does to play out differently.
func (e *Engine) Reseed() {
	e.state.RNG += 0x9e3779b97f4a7c15
	e.note(Command{Kind: OpReseed})
}

// NewFromHistory makes the engine a history begins with: its start state, or the new game.
func NewFromHistory(d *content.Data, h History) (*Engine, error) {
	if h.Start != nil {
		return RestoreChanged(d, *h.Start)
	}
	return NewGame(d, h.Seed, h.Difficulty)
}

// Do carries out one operation of a history on the engine.
func (e *Engine) Do(o Op) (Result, error) {
	c := Command(o)
	switch c.Kind {
	case OpDifficulty:
		return Result{}, e.SetDifficulty(c.Option)
	case OpRetry:
		return Result{}, e.Retry()
	case OpResortie:
		return Result{}, e.Resortie()
	case OpScale:
		switch c.Option {
		case "damage":
			e.SetDamagePct(c.Count)
		case "xp":
			e.SetXPPct(c.Count)
		default:
			return Result{}, fmt.Errorf("history: scale %q", c.Option)
		}
		return Result{}, nil
	case OpGuided:
		e.MarkGuided(c.Option)
		return Result{}, nil
	case OpReseed:
		e.Reseed()
		return Result{}, nil
	}
	return e.Apply(c)
}
