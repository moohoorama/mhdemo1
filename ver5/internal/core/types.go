package core

import "srpg/internal/content"

const CoreVersion = "2"
const AIPolicyVersion = "greedy-12"
const RulesVersion = "rules-16"

// Character is a persistent record: a party member, or a troop made for one battle (Temp).
type Character struct {
	ID, Def, Class, Deputy string
	Temp, Dead             bool
	XPShareRemainder       int
	Level, XP, Points      int
	Learned                []string
	ManualLearned          []string  `json:",omitempty"` // traits taught via learn_trait manuals; preserved across officer-trait revisions
	TraitSource            string    `json:",omitempty"` // inherited personal trait pool; identity and stats still use Def
	TraitsOverride         *[]string `json:",omitempty"`
	Placement              bool      `json:",omitempty"`
	Equipment              map[string]string
	Gifts                  []string `json:",omitempty"` // pieces the story put on them that they cannot carry yet: worn until taken off
	Left                   int      `json:",omitempty"` // away from the party: the order of the battle they were to fight next
}

// TraitDef identifies the officer whose personal traits this character can learn.
func (c Character) TraitDef() string {
	if c.TraitSource != "" {
		return c.TraitSource
	}
	return c.Def
}

type Status struct {
	Turns, Value int
	Source       string
	Prep         bool `json:",omitempty"` // put on its caster by a prep skill that ends with its action (저격's reach), and by nothing since
}
type Unit struct {
	AI, DuelFirst, UseItems              bool           `json:",omitempty"`
	Policy                               string         `json:",omitempty"` // hold, react, assault, march or flee; none only on a player unit
	Goal                                 *content.Point `json:",omitempty"` // the cell a marching or fleeing unit makes for
	GoalArea                             int            `json:",omitempty"` // or, instead, the stage area whose nearest cell it makes for
	ID, Character, Faction, Color        string
	Group                                string `json:",omitempty"`
	Facing                               string `json:",omitempty"`
	X, Y, HP, MP                         int
	Moved, Acted, Attacked, Done, Spared bool
	Prepped                              bool           `json:",omitempty"` // used a Prep skill this turn: no more skills, move & basic attack still open
	InvulnTurns                          int            `json:",omitempty"` // damage immunity until next own turn (reform 호운)
	MoveLocked                           bool           `json:",omitempty"`
	WalkedLastTurn                       bool           `json:",omitempty"`
	Steps                                int            `json:",omitempty"` // cells walked this turn (돌진, 충격)
	MovedFrom                            *content.Point `json:",omitempty"` // pre-move cell kept until Done in fog so uncommitted moves do not reveal fog
	LastSteps                            int            `json:",omitempty"` // cells walked in its own last turn, kept through the other side's turn until its own begins (기동공격, 기동방어)
	Comeback                             int            `json:",omitempty"` // HP recovered since its last ordered attack, up to its full strength: 재기 adds its share of max HP to the next one's first blow
	Rank                                 string         `json:",omitempty"` // the stage's rank for the spawn
	Status                               map[string]Status
	Items                                map[string]int
}

// NPC reports whether the unit keeps its own items instead of drawing on the party Inventory.
func (u Unit) NPC() bool { return u.Faction != "ally" || u.AI }

// ActsIn reports whether the unit moves in the turn: the player's units in the ally turn, an AI ally in
// the support turn of its army, an enemy in the enemy turn of its army. An empty army is the whole side.
func (u Unit) ActsIn(turn, army string) bool {
	if u.AI && u.Faction == "ally" {
		return turn == "support" && (army == "" || u.Color == army)
	}
	return u.Faction == turn && (turn == "ally" || army == "" || u.Color == army)
}

type State struct {
	Format                            int
	Core, Rules, Content, ContentHash string
	DataRev                           int `json:",omitempty"` // last applied Migration.Revisions entry (0 for legacy saves)
	AI, Difficulty                    string
	Random                            content.RandomOptions `json:",omitempty"`
	Revision                          uint64
	Seed, RNG                         uint64
	Phase, Node, Turn, Result, Place  string
	Army                              string `json:",omitempty"` // in an AI turn (support, enemy): the faction color of the army moving now
	Stage, Round                      int
	Characters                        []Character
	Away                              []Character `json:",omitempty"` // officers who left the party, kept as they left until they come back
	Units                             []Unit
	Inventory                         map[string]int
	Warehouse                         map[string]int
	Money                             int
	Explore                           string       `json:",omitempty"` // the explore node the hero walks, while there or in one of its events
	Spot                              content.Spot `json:",omitempty"` // where the hero stands in it
	Deployment                        []string
	Executed                          map[string]bool
	Flags                             map[string]int    // story flags set by set nodes
	PendingFlags                      map[string]int    `json:",omitempty"` // flags a battle sets; they join Flags when it is won
	Fired                             map[string][]int  `json:",omitempty"` // battle event key -> the rounds an event with Every ran in
	TileStates                        []TileState       `json:",omitempty"` // states an event put on cells, for Turns more rounds (0: for good)
	Weather                           string            `json:",omitempty"` // active battlefield weather ("", "rain", "wind", "fog", "snow")
	WindDir                           string            `json:",omitempty"` // active wind direction ("E", "S", "W", "N"; "" defaults to "E")
	FogVision                         int               `json:",omitempty"` // ally vision radius in cells when Weather == "fog" (0 defaults to 3)
	Goals                             *content.Goals    `json:",omitempty"` // the battle's goals once an event changed them; nil keeps the stage's
	Choices                           map[string]string // choice node -> the option taken
	DamagePct, XPPct                  int               `json:",omitempty"` // damage dealt and experience gained in percent; 0 is 100
	Learning                          []string          // characters whose learning window is open, in order
	PendingLearning                   []string          `json:",omitempty"` // deferred from a Prep skill until the actor finishes its turn
	Merit                             *Merit            `json:",omitempty"` // what the battle fought last has brought, from its start
	BattlePlunder                     int               `json:",omitempty"` // plunder money accumulated during battle, granted on victory (preserved across save/load)
	Checkpoint                        *State            `json:",omitempty"`
	Ending                            string            `json:",omitempty"` // the end node the story stopped at, when it has a Text (the hero fell)
	Guided                            map[string]bool   `json:",omitempty"` // the screen's guides (gear, promote, story) whose first showing the player has seen
	Resorties                         int               `json:",omitempty"` // battles taken again with the levels the lost try had gained (Resortie): the easier way, so the game remembers it
}

// Merit is what a battle has brought, for its result window: each officer's experience, the level each started
// it at, and the items and money it won. It is kept in the state, so a game loaded in the middle still has it.
type Merit struct {
	XP, From, Spoils map[string]int `json:",omitempty"`
}

// CutStep is one step of a played cutscene as the replay shows it: a move comes with the cells
// walked, and a group of units has been told apart into one step per unit.
type CutStep struct {
	Kind, Unit, Target, Motion, Facing, Text string
	To                                       *content.Point  `json:",omitempty"`
	Path                                     []content.Point `json:",omitempty"`
	Seconds                                  float64         `json:",omitempty"`
	NoFocus                                  bool            `json:",omitempty"`
}

// TileState is the state an event put on a cell (fire on grass) until it runs out. A cell without one
// has the state its stage gave it; NoLayer clears that.
type TileState struct {
	X, Y  int
	State string
	Turns int
}
type Stats struct{ Attack, Defense, Mind, Agility, Morale, MaxHP, MaxMP, Recovery int }
type UnitView struct {
	Unit
	Name, Class, Def      string
	Shoot                 string `json:",omitempty"` // class whose look it takes when its attack shoots from range
	Weapon                string `json:",omitempty"` // type of the equipped weapon
	Mount                 string `json:",omitempty"` // the equipped horse whose own colours the rider's look takes (Equipment.Palette)
	Level, XP, XPRequired int
	XPProgress            float64
	Stats                 Stats
	Attributes            [6]int // 통솔/무력/지력/민첩/운/매력 after the deputy blend
	Points                int
	Traits, Skills        []string
	Hidden                bool `json:",omitempty"` // fog: enemy outside allied vision
}

// Learner is what a learning window shows for one character.
type Learner struct {
	ID, Name string
	Points   int
	Options  []string // traits the character may learn now, whether affordable or not
}
type Observation struct {
	State
	Dialogue  content.Node
	Map       *content.Stage `json:",omitempty"`
	UnitViews []UnitView
	Learners  []Learner
}
type Command struct {
	Kind, Actor, Target, Skill, Item, Trait string
	Slot                                    string `json:",omitempty"` // equip/unequip/upgrade_equip: optional explicit slot ("accessory", "accessory2")
	Option                                  string // choose: the option; item (promotion): the class picked
	X, Y                                    int
	Count                                   int `json:",omitempty"` // buy, sell: how many
	Deployment                              []string
}
type Event struct {
	Speech                    []content.Speech `json:",omitempty"`
	Cutscene                  [][]CutStep      `json:",omitempty"` // cutscene: what the groups of steps came to, for the replay
	Unit                      *Unit            `json:",omitempty"`
	DuelID                    string           `json:",omitempty"`
	Outcome                   string           `json:",omitempty"`
	First                     string           `json:",omitempty"` // duel: the officer who moved to meet the other
	Fighter                   string           `json:",omitempty"` // duel: allied opener when different from the Actor's officer
	Kind, Actor, Target, Text string
	Amount                    int
	MPAmount                  int             `json:",omitempty"` // item (hp_mp): MP restored alongside Amount HP
	Path                      []content.Point `json:",omitempty"` // move: cells walked, both ends included
	Facing                    string          `json:",omitempty"` // move: the way the unit faces when it gets there
}
type Result struct {
	Revision uint64
	Events   []Event
}
type Preview struct {
	Cost, MaxDamage     int // MaxDamage: every target's critical damage together
	Healing, MPRecovery int
	Effect              string
	Hit, Crit, Double   float64 // percent; Crit is 0 for actions that do no damage, Double for spells too
	XP, CritXP          int     // the actor's experience in 1/100 percent of a level if it lands, normally and critically
	Targets             []string
	Damage              map[string]int `json:",omitempty"` // each target's damage from a normal hit
	CritDamage          map[string]int `json:",omitempty"` // each target's damage from a critical hit
}
type Options struct{ Commands []Command }
