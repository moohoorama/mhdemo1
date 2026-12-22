// Package scenes reads the story scenes (assets/scenes/*.json): for each stretch of story nodes, the scene map,
// who stands where, and what they do before each line. It is GUI data, not rules content; the GUI plays it and the
// CLI prints it in letters.
package scenes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"srpg/internal/assetpack"
	"srpg/internal/content"
)

// Step is one thing a beat does. Steps of a group start together; the group ends when every walk, motion, bubble
// and wait of it has ended.
type Step struct {
	Actor       string
	Move        []float64   // walk to [u, v], along u first, then v
	Via         [][]float64 // corners [u, v] the walk to Move passes first, in order, each reached along u first
	Enter       []float64   // appear at [u, v] first (an actor that starts off the stage), then walk to Move
	Exit        bool        // leave the stage when the walk ends
	Out         string      // with Exit: the map exit to leave by (the map's "exits"); the nearest one when empty
	Back        bool        // the walk keeps the way the actor faces: giving ground to a blow, backing away
	Strike      string      // the actor strikes this cast member: its motion, then the target's React, sparks, a flash and a shake as the blow lands
	Motion      string      // the striker's motion for a Strike ("attack" when empty or not on the sheet)
	React       string      // the target's motion as a Strike lands ("block" when empty): block, hit or a sheet's own
	Push        float64     // cells a Strike drives its target back along the blow, still bracing
	Crit        bool        // a Strike is a critical blow: a burst of sparks and a double flash as it lands
	Gather      float64     // seconds a Strike's striker gathers itself, whitening, before the motion
	Through     float64     // a Strike dealt dashing through: the striker comes out this many cells beyond the target as it lands
	FaceTarget  bool        // with Strike: turn to face the target even while walking/riding (crowd-sim melee)
	Speed       float64     // walking speed, 1 when 0 (2 runs, .6 drags)
	After       float64     // seconds after the group starts
	Face        string      // turn this way for good: a diagonal (NE, SE, SW, NW), or a cast member to turn toward wherever they stand then; with Move, once the walk is done
	Look        string      // turn this way, or toward this cast member, for a moment, then back
	Play        string
	Emote       string
	Say         string // a speech bubble on the map, without the dialogue scroll
	Wait        float64
	Intro       string // an officer's first appearance
	Effect      string // petals, fire, bonfire (a brazier fire lighting far), smallfire, smoke, steam, birds, glint, flash, halberd, halberd_throw, sword_throw (from the actor to At), sword_take, none
	At          []float64
	Shake       float64 // seconds of screen shake
	Sound       string  `json:",omitempty"` // a sound cue (assets/sounds, no extension) played as the step starts
	Cam         string  // look at this actor
	CamAt       []float64
	Zoom        float64 // camera zoom, whole numbers only (pixel art); in a story scene only with ZoomTime
	ZoomTime    float64 `json:",omitempty"` // seconds a story scene's camera takes to draw back or close in to Zoom, going to its shot meanwhile
	Time        string  // day (""), dusk, night or dawn from now on
	Map         string  `json:",omitempty"` // the ground is this map from now on, the cast staying where it is (a bridge cut down behind a flash)
	Weather     string  `json:",omitempty"` // "rain", "wind", "fog", "snow" (optional ":1"..":3"), or "none"/"clear" to stop
	WeatherFade float64 `json:",omitempty"` // seconds to ramp weather intensity smoothly (0 = immediate)
	Music       string  `json:",omitempty"` // the theme from now to the scene's end, in place of its own (assets/music/themes, no extension); "-" is silence
	Sprite      string  // the actor stands as this sprite from now on
	Prop        []any   // [name, u, v] puts a map prop down, [name] takes it away, [name, actor] makes it move with that actor; "name#2" is one more of that prop
	Gate        string  // "open" or "closed": the scene map's gates that have a picture of both (sgate_open, sgate_closed) swing that way
	Hide        bool    // the actor is off the stage at once, where it is: taken up into someone's arms (whose Sprite now carries it)
	Pose        string  // the motion the actor rests in from now on (sit, lie, kneel …); "idle" stands again
	Gait        string  // the motion the actor walks or rides in from now on, one of its sheet's looping rows; "walk" again when "-"
	Ease        string  // with Move: one stroke straight to the end at Speed on average, "line" even, "in" checked then gathering speed (a rider closing for the next blow), "out" fast then slowing to a stop
	Dead        bool    // the actor is killed where it is: its colours drain to grey and stay so
	Patrol      []float64
	// walk to [u, v] and back, over and over, without holding up the beats (a sentry); a Move ends it
	Chatter   string    // short bubbles the actor keeps saying now and then, "|" between them; "-" stops
	Lag       float64   // with Chatter: seconds before its first bubble (staggers a murmur across a crowd); an empty entry between the "|" is a turn of silence
	If        []string  // Ambient only: the step runs when these story conditions hold (carts there only once won back)
	Shoot     *Shoot    // the actor looses an arrow at the stage's halberd and the camera chases it
	Arrow     []float64 // with Play "attack": the actor's arrow leaves as the bow is let go and lands on this [u, v] (volleys from a wall)
	FireArrow bool      // with Arrow: the arrow flies burning and goes on burning a while where it comes down
	ArrowAt   string    // with Arrow: the cast member the arrow comes down on; as it lands they answer with React ("block" when empty: shield up, the block's sparks; "hit": they reel) and the arrow does not stand in the ground
	Shout     string    // the actor cries these words out: big bold letters stamped over its head, rising and fading (not a balloon)
	ShoutSize float64   // with Shout: the letters' size in UI px (30 when 0)
	Tempo     float64   // with Strike or Play: the motions (the blow and the answer to it) play this many times their speed
	Free      bool      // the walk goes on without holding up the beats: people talking as they ride
	Stop      bool      // the actor stops walking at the next whole cell
	Follow    string    // the camera keeps on this actor from now on ("-" stops)
	Place     []float64 // the actor is at [u, v] at once (in the dark of a fade: time has passed)
	IfWalking bool      // the step runs only while its actor is still on its way (a line for players who read fast)
	Surge     string    // the flood of this baked surge (assets/graphics/effects/flood) plays, led by the actor across the ford; the rest of the cast stands on the cliff over the dam
	Army      []string  // with Surge: the cast keys of a footman and a horseman, whose sprites and faction the army that wades the ford wears
	DamPlace  string    // with Surge: where the corner says the story is while the show looks up the river at the dam (the scene's Place names the ford)
	Bound     *bool     // false unties a bound prisoner (the rope comes off and he may gesture again), true binds one
	Fall      bool      // the actor is struck down: reels, sinks to its knees and falls over (a commoner sheet lies on its prone frame)
	Kill      bool      // with Strike: the target falls as the blow lands
	Hop       int       // the actor jumps this many times where it stands (a cheer)
	Brawl     string    // the actor keeps trading blows with this cast member, without holding up the beats, until either falls; "-" stops
	Drop      string    // an off-stage cast member that appears where the actor is and falls (a rider thrown from the saddle; Sprite gives the actor its riderless horse)
	End       string    // with Move: the facing the actor takes once the walk is done, a diagonal or a cast member to turn toward
	Ink       string    // a cue of an ink-map show over the scene: "<show> open|marks|close", "<show> wash|fade|stroke|mark|unmark|clash|unclash <id>" (graphics/inkmap)
	Fade      string    // "out" fades the stage to black while the action goes on; "in" brings it back
}

// Shoot is an arrow loosed at the halberd standing on the stage (the scene's halberd effect), flown over the map with
// the camera scrolling after it.
type Shoot struct {
	Time float64 // seconds in the air (1 when 0)
	Peak float64 // how high the arc climbs above its ends, in canvas px (60 when 0)
	Say  string  // a bubble over the shooter while the bow is held drawn
}

// Actor is where a cast member starts. A cast key with "#" ("병사#2") is an extra: no name plate, no portrait;
// the part before "#" may still be a character.
type Actor struct {
	At      []float64
	Face    string
	Faction string
	Sprite  string
	Mount   string   // an equipped horse (equipment id) whose colours a mounted sprite takes, as in battle
	Off     bool     // starts off the stage, until a step Enters it
	Hold    bool     // never turns by itself toward whoever speaks
	Pose    string   // the motion it rests in (sit, lie, kneel …) instead of standing idle
	Stay    bool     // on an explore walk's own stage: stands where the walk left it, whatever its At and Face (those are for the scene opened off the walk)
	If      []string // stands only when these story conditions hold (an officer who lived through an earlier battle)
	Palette string   `json:",omitempty"` // a palette of the scene's (Scene.Palettes) worn over the sprite's own colours
	Dust    bool     `json:",omitempty"` // a horseman whose ride kicks up dust
	Bound   bool     // a prisoner with a rope round his arms: walks and turns, but never gestures, bows or plays a motion
}

// CheckIgnore records an intentional placement overlap (for check_scenes.py) together with its reason.
type CheckIgnore struct {
	Who    string
	Prop   string
	Reason string
}

// Scene is one stretch of story nodes staged on one map.
type Scene struct {
	ID             string   `json:"-"`
	File           string   `json:"-"` // the file it was read from
	CastOrder      []string `json:"-"` // the cast keys in the order the file lists them
	Map            string
	Time           string
	Weather        string             `json:",omitempty"` // initial weather: "", "rain", "wind", "fog", "snow" (optional ":1"..":3")
	Cut            bool               `json:",omitempty"` // fade into a fresh scene even when the map stays the same
	FadeIn         float64            `json:",omitempty"` // seconds to fade in from black when the scene opens (0 uses default)
	Glow           string             // a far light washing over the screen from one corner: "fire_nw" (a city burning beyond the north-west)
	Music          string             // the theme while it plays (assets/music/themes, no extension): a light-hearted scene's own; empty goes by the map
	Grass          *content.GrassTint `json:",omitempty"` // the grass here when the map stands for another land; nil keeps the map's
	Snow           float64            `json:",omitempty"` // 0..1: snow lies on the scene; its trees and bushes are the snow pictures and the grass white unless Grass says otherwise
	Steps          float64            `json:",omitempty"` // the walkers' footsteps and hoof beats at this share of their volume; 0 keeps them whole
	Nodes          []string
	NoSkip         []string                             `json:",omitempty"` // nodes whose beats play out whole: a click waits for them (a duel whose blows and pushes land in turn)
	Mute           []string                             `json:",omitempty"` // nodes whose speakers get no talking bubble on the map: the dialogue scroll alone carries the line
	Focus          []string                             `json:",omitempty"` // nodes whose beats and lines bring their actors into view
	NarrationBelow []string                             `json:",omitempty"` // narration nodes that leave the centre of the map visible
	CheckIgnore    []CheckIgnore                        `json:",omitempty"` // intentional prop overlaps ignored by check_scenes.py, each with a reason
	Ambient        []Step                               // run once as the scene opens (fires, braziers, smoke, sentries, chatter)
	Palettes       map[string]map[string]content.Colors `json:",omitempty"` // colours by name, tag group -> shades, for the cast to wear (Actor.Palette)
	Cast           map[string]Actor
	Beats          map[string][][][]Step // node -> per speaker line -> groups of steps
}

type file struct {
	Scenes map[string]*Scene
}

// Book is every scene, and which scene each node is staged in.
type Book struct {
	Scenes map[string]*Scene
	byNode map[string]*Scene
	files  map[string][]string // file path -> its scene IDs in the order written
}

// Load reads every assets/scenes/*.json. A node staged in two scenes is an error.
func Load(dir string) (*Book, error) {
	if raw, ok, err := assetpack.ReadRel("gob/scenes.gob"); ok {
		if err != nil {
			return nil, err
		}
		return DecodeGobBytes(raw)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no scene files in %s", dir)
	}
	sort.Strings(paths)
	b := NewBook()
	for _, p := range paths {
		if err := b.Add(p); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// NewBook is a book with no scenes yet.
func NewBook() *Book {
	return &Book{Scenes: map[string]*Scene{}, byNode: map[string]*Scene{}, files: map[string][]string{}}
}

// Add reads one more scene file into the book, for a trial chapter kept outside assets/scenes.
func (b *Book) Add(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return b.AddBytes(path, raw)
}

// AddBytes reads a scene file's contents into the book as the file at path.
func (b *Book) AddBytes(path string, raw []byte) error {
	name := filepath.Base(path)
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	order, err := sceneOrder(raw)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	for _, id := range order.scenes {
		s := f.Scenes[id]
		if _, dup := b.Scenes[id]; dup {
			return fmt.Errorf("%s: scene %s is defined twice", name, id)
		}
		s.ID, s.File, s.CastOrder = id, path, order.cast[id]
		b.Scenes[id] = s
		b.files[path] = append(b.files[path], id)
		for _, n := range s.Nodes {
			if other := b.byNode[n]; other != nil {
				return fmt.Errorf("node %s is in scenes %s and %s", n, other.ID, id)
			}
			b.byNode[n] = s
		}
		for _, n := range slices.Concat(s.NoSkip, s.Mute, s.Focus, s.NarrationBelow) {
			if !slices.Contains(s.Nodes, n) {
				return fmt.Errorf("%s: scene %s names node %s that it does not stage", name, id, n)
			}
		}
	}
	return nil
}

type order struct {
	scenes []string
	cast   map[string][]string
}

// sceneOrder is the order a scene file writes its scenes and each scene's cast in.
func sceneOrder(raw []byte) (order, error) {
	var top struct{ Scenes json.RawMessage }
	if err := json.Unmarshal(raw, &top); err != nil {
		return order{}, err
	}
	ids, err := objectKeys(top.Scenes)
	if err != nil {
		return order{}, err
	}
	var each map[string]struct{ Cast json.RawMessage }
	if err := json.Unmarshal(top.Scenes, &each); err != nil {
		return order{}, err
	}
	o := order{scenes: ids, cast: map[string][]string{}}
	for id, s := range each {
		if len(s.Cast) == 0 || string(s.Cast) == "null" {
			continue
		}
		if o.cast[id], err = objectKeys(s.Cast); err != nil {
			return order{}, fmt.Errorf("scene %s cast: %w", id, err)
		}
	}
	return o, nil
}

// Files is the scene files read, sorted.
func (b *Book) Files() []string {
	out := make([]string, 0, len(b.files))
	for p := range b.files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// File is the scenes of one file, in the order it writes them.
func (b *Book) File(path string) []*Scene {
	var out []*Scene
	for _, id := range b.files[path] {
		out = append(out, b.Scenes[id])
	}
	return out
}

// Save writes the file the scene came from again, with every scene of it as the book now holds them.
func (b *Book) Save(path string) error {
	return WriteFile(path, b.File(path))
}

// Replace puts s in the book in place of the scene of its ID (an edit), staging its nodes in it.
func (b *Book) Replace(s *Scene) {
	if old := b.Scenes[s.ID]; old != nil {
		for _, n := range old.Nodes {
			if b.byNode[n] == old {
				delete(b.byNode, n)
			}
		}
	}
	b.Scenes[s.ID] = s
	for _, n := range s.Nodes {
		b.byNode[n] = s
	}
}

// For is the scene node is staged in and the node's place in it; nil when it has none.
func (b *Book) For(node string) (*Scene, int) {
	if b == nil {
		return nil, -1
	}
	s := b.byNode[node]
	if s == nil {
		return nil, -1
	}
	for i, n := range s.Nodes {
		if n == node {
			return s, i
		}
	}
	return nil, -1
}

// Line is the groups that play before speaker line i of node.
func (s *Scene) Line(node string, i int) [][]Step {
	if lines := s.Beats[node]; i < len(lines) {
		return lines[i]
	}
	return nil
}

// Extra reports whether a cast key names an extra ("병사#2").
func Extra(key string) bool { return strings.Contains(key, "#") }

// Base is the character name of a cast key: the part before "#".
func Base(key string) string {
	base, _, _ := strings.Cut(key, "#")
	return base
}

// Diagonal reports whether dir is one of the four ways a person can be told to face.
func Diagonal(dir string) bool { return diagonal[dir] }
