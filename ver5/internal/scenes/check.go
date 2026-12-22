package scenes

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"srpg/internal/content"
)

// Env is what checking a scene needs to know of the game beyond the scene file.
type Env struct {
	Data *content.Data
	// Sprite reports whether a sprite sheet of that id exists.
	Sprite func(id string) bool
	// Motion reports whether the sheet the cast member stands in (its own, or pick when set) has that motion.
	Motion func(key, pick, motion string) bool
	// Prop reports whether a map prop or extra picture of that name exists.
	Prop func(name string) bool
}

var (
	diagonal = map[string]bool{"NW": true, "NE": true, "SW": true, "SE": true}
	times    = map[string]bool{"": true, "day": true, "dusk": true, "sunset": true, "storm": true, "ashen": true, "night": true, "vigil": true, "dawn": true, "memory": true}
	weathers = map[string]bool{"rain": true, "wind": true, "fog": true, "snow": true}
	effects  = map[string]bool{"": true, "none": true, "petals": true, "fire": true, "smallfire": true, "bigfire": true, "smoke": true, "dustcloud": true,
		"steam": true, "birds": true, "glint": true, "flash": true, "lightning": true, "halberd": true, "halberd_throw": true, "sword_throw": true, "sword_take": true,
		"sunrays": true, "bambooleaves": true, "blaze": true, "embers": true}
	inkVerbs = map[string]bool{"open": true, "close": true, "marks": true, "wash": true, "stroke": true, "fade": true,
		"mark": true, "unmark": true, "clash": true, "unclash": true}
	inkOne = map[string]bool{"open": true, "close": true, "marks": true} // the verbs that name nothing
)

// Effects is every effect a step may name, sorted.
func Effects() []string {
	var out []string
	for e := range effects {
		if e != "" {
			out = append(out, e)
		}
	}
	sort.Strings(out)
	return out
}

// Check lists what is wrong with a scene: the same rules the scene tests hold every chapter to, for an editor to
// show before it saves.
func Check(def *Scene, env Env) []string {
	var errs []string
	fail := func(format string, args ...any) { errs = append(errs, fmt.Sprintf(format, args...)) }
	names := map[string]bool{}
	for _, c := range env.Data.Characters {
		if !c.Template {
			names[c.Name] = true
		}
	}
	if !times[def.Time] {
		fail("time %q", def.Time)
	}
	if !validWeatherSpec(def.Weather, false) {
		fail("weather %q", def.Weather)
	}
	if def.Glow != "" && def.Glow != "fire_nw" {
		fail("glow %q", def.Glow)
	}
	for _, key := range def.CastKeys() {
		a := def.Cast[key]
		if !a.Stay && (len(a.At) != 2 || !diagonal[a.Face]) {
			fail("%s: needs At [u, v] and a diagonal Face, has %v %q", key, a.At, a.Face)
		}
		if a.Faction != "" {
			if _, ok := env.Data.Factions[a.Faction]; !ok {
				fail("%s: unknown faction %q", key, a.Faction)
			}
		}
		if a.Sprite != "" && !env.Sprite(a.Sprite) {
			fail("%s: unknown sprite %q", key, a.Sprite)
		}
		if e, ok := env.Data.Equipment[a.Mount]; a.Mount != "" && (!ok || len(e.Palette) == 0) {
			fail("%s: mount %q is not a horse with its own colours", key, a.Mount)
		}
		if !names[Base(key)] && a.Sprite == "" && !a.Stay { // a walk's person brings its own
			fail("%s: not a character name and no sprite given", key)
		}
		if _, ok := def.Palettes[a.Palette]; a.Palette != "" && !ok {
			fail("%s: unknown palette %q", key, a.Palette)
		}
		if a.Bound && a.Pose != "" {
			fail("%s: a bound prisoner stands, no pose %q", key, a.Pose)
		}
		// "lie" needs no motion here: a sheet without one opens toppled over and grey (gui's castActor)
		if a.Pose != "" && a.Pose != "idle" && a.Pose != "lie" && !env.Motion(key, a.Sprite, a.Pose) {
			fail("%s: pose %q is not a motion of its sprite", key, a.Pose)
		}
		for _, c := range a.If {
			if _, err := content.ParseCond(c); err != nil {
				fail("cast %s: %v", key, err)
			}
		}
	}
	worn := map[string][]string{} // the sprites each actor is given in the scene (Sprite steps): a pose may be one of theirs
	for _, lines := range def.Beats {
		for _, groups := range lines {
			for _, g := range groups {
				for _, st := range g {
					if st.Sprite != "" {
						worn[st.Actor] = append(worn[st.Actor], st.Sprite)
					}
				}
			}
		}
	}
	posable := func(st Step, motion string) bool {
		if env.Motion(st.Actor, def.Cast[st.Actor].Sprite, motion) {
			return true
		}
		return slices.ContainsFunc(worn[st.Actor], func(sp string) bool { return env.Motion(st.Actor, sp, motion) })
	}
	step := func(where string, st Step) {
		if st.Pose != "" && st.Pose != "idle" && !posable(st, st.Pose) {
			fail("%s: %s: pose %q is not a motion of its sprite", where, st.Actor, st.Pose)
		}
		if st.Gait != "" && st.Gait != "-" && !posable(st, st.Gait) {
			fail("%s: %s: gait %q is not a motion of its sprite", where, st.Actor, st.Gait)
		}
		if st.Gate != "" && st.Gate != "open" && st.Gate != "closed" {
			fail("%s: gate %q is neither open nor closed", where, st.Gate)
		}
		if st.Fade != "" && st.Fade != "out" && st.Fade != "in" {
			fail("%s: fade %q is neither out nor in", where, st.Fade)
		}
		if st.Actor != "" {
			if _, ok := def.Cast[st.Actor]; !ok {
				fail("%s: step for %q, who is not in the cast", where, st.Actor)
			}
		}
		for _, dir := range []string{st.Face, st.Look, st.End} {
			if _, cast := def.Cast[dir]; dir != "" && !diagonal[dir] && (!cast || dir == st.Actor) {
				fail("%s: %s: %q is neither a diagonal nor another cast member to turn toward", where, st.Actor, dir)
			}
		}
		f := strings.Fields(st.Ink)
		if n := len(f); n > 2 && strings.HasPrefix(f[n-1], "+") {
			if _, err := strconv.ParseFloat(f[n-1][1:], 64); err != nil {
				fail("%s: ink cue %q: bad delay", where, st.Ink)
			}
			f = f[:n-1]
		}
		if st.Ink != "" && (len(f) < 2 || len(f) > 3 || !inkVerbs[f[1]] || inkOne[f[1]] != (len(f) == 2)) {
			fail("%s: ink cue %q is not \"<show> open|marks|close\" or \"<show> wash|fade|stroke|mark|unmark|clash|unclash <id>\"", where, st.Ink)
		}
		if strings.ContainsFunc(st.Emote, func(r rune) bool { return r < 128 && unicode.IsLetter(r) }) {
			fail("%s: %s: emote %q is shown as it is written: use ! ? … ♪ or Korean", where, st.Actor, st.Emote)
		}
		if !effects[st.Effect] || !times[st.Time] {
			fail("%s: %s: effect %q or time %q", where, st.Actor, st.Effect, st.Time)
		}
		if !validWeatherSpec(st.Weather, true) {
			fail("%s: weather %q", where, st.Weather)
		}
		if st.WeatherFade < 0 {
			fail("%s: weather fade %v < 0", where, st.WeatherFade)
		}
		if st.Sprite != "" && !env.Sprite(st.Sprite) {
			fail("%s: %s: unknown sprite %q", where, st.Actor, st.Sprite)
		}
		for _, c := range st.Via {
			if len(c) != 2 || len(st.Move) != 2 {
				fail("%s: %s: via %v is not [u, v] before a Move", where, st.Actor, st.Via)
			}
		}
		if len(st.Prop) > 0 {
			name, _ := st.Prop[0].(string)
			name, _, _ = strings.Cut(name, "#")
			if !env.Prop(name) || len(st.Prop) > 3 {
				fail("%s: prop %v: unknown name or not [name, u, v] / [name, actor] / [name]", where, st.Prop)
			}
			if actor, ok := st.Prop[len(st.Prop)-1].(string); len(st.Prop) == 2 {
				if _, cast := def.Cast[actor]; !ok || !cast {
					fail("%s: prop %v: follows no actor of the cast", where, st.Prop)
				}
			}
		}
	}
	for _, st := range def.Ambient {
		step("ambient", st)
		for _, c := range st.If {
			if _, err := content.ParseCond(c); err != nil {
				fail("ambient step: %v", err)
			}
		}
	}
	for _, node := range def.beatNodes() {
		if !slices.Contains(def.Nodes, node) {
			fail("beats for %s, which is not one of the scene's nodes", node)
		}
		for li, line := range def.Beats[node] {
			for _, group := range line {
				for _, st := range group {
					where := fmt.Sprintf("%s[%d]", node, li)
					step(where, st)
					if len(st.If) > 0 {
						fail("%s: If is for ambient steps only", where)
					}
				}
			}
		}
	}
	return errs
}

func validWeatherSpec(spec string, allowNone bool) bool {
	if spec == "" {
		return true
	}
	if allowNone && (spec == "none" || spec == "clear") {
		return true
	}
	kind, styleStr, hasStyle := strings.Cut(spec, ":")
	if !weathers[kind] {
		return false
	}
	if !hasStyle {
		return true
	}
	v, err := strconv.Atoi(styleStr)
	return err == nil && v >= 1 && v <= 3
}
