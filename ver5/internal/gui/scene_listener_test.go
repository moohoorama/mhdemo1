package gui

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/scenes"
	"srpg/internal/session"
)

// TestSceneListeners plays every story scene line by line as the story screen does and holds each line against whom
// it is said to (the node's Listener): the speaker and the listener both stand on the stage, the speaker looks at the
// listener, the listener does not have their back to the speaker, they stand within hearing, and the beats before the
// line did not walk the speaker away from the one they then speak to. SRPG_LISTEN_REPORT=<path> writes every finding
// as tab-separated rows (kind, scene, node, speaker, listener, detail, line); SRPG_SCENE_VIEW=c22,c23 limits it to
// those chapters' scenes. The findings are logged, not failed: a voice from off the stage or a turned back can be
// what the scene means.
func TestSceneListeners(t *testing.T) {
	if testing.Short() {
		t.Skip("plays every scene")
	}
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	g, err := New(s, "../../assets/fonts/NotoSansKR.ttf", 1, "")
	require.NoError(t, err)
	defer g.Close()
	g.S.Settings.InstantText = true
	r := g.send(session.Request{Op: "new", Seed: 1})
	require.True(t, r.OK, r.Error)
	base := g.S.Engine.Snapshot()
	var only []string
	if v := os.Getenv("SRPG_SCENE_VIEW"); v != "" {
		only = strings.Split(v, ",")
	}
	var rows []string
	count := map[string]int{}
	for _, id := range sorted(g.scenes.Scenes) {
		def := g.scenes.Scenes[id]
		if len(def.Nodes) == 0 || len(only) > 0 && !slices.ContainsFunc(only, func(p string) bool { return strings.HasPrefix(id, p) }) {
			continue
		}
		for _, f := range listenerFindings(t, g, base, def) {
			count[f.kind]++
			rows = append(rows, strings.Join([]string{f.kind, id, f.node, f.who, f.to, f.detail, f.text}, "\t"))
		}
	}
	t.Logf("findings: %v", count)
	if path := os.Getenv("SRPG_LISTEN_REPORT"); path != "" {
		require.NoError(t, os.WriteFile(path, []byte(strings.Join(rows, "\n")+"\n"), 0o644))
	}
}

type listenFinding struct {
	kind, node, who, to, detail, text string
}

// The kinds of finding.
const (
	listenNoSpeaker = "speaker-off"  // the speaker is not on the stage and the node is not a voice from off it
	listenAbsent    = "listener-off" // the one spoken to is not on the stage
	listenBack      = "speaker-back" // the speaker has their back to the one spoken to
	listenSide      = "speaker-side" // the speaker looks past the one spoken to
	listenDeaf      = "listener-back"
	listenFar       = "far"       // further apart than a voice carries in a scene
	listenAway      = "walk-away" // the beats before the line walked the speaker away from the one spoken to
	listenUnseen    = "unchecked" // someone the test cannot stage: cast only under a story condition, or a walk's own person
)

// looks says how a person at (u, v) facing dir stands to the point (tu, tv), by the eight ways the screen draws:
// "" toward it or one way off, "side" a quarter turn off, "back" further round.
func looks(u, v float64, dir string, tu, tv float64) string {
	if tu == u && tv == v {
		return ""
	}
	off := (slices.Index(directions[:], facing(tu-u, tv-v)) - slices.Index(directions[:], dir) + 8) % 8
	switch min(off, 8-off) {
	case 0, 1:
		return ""
	case 2:
		return "side"
	}
	return "back"
}

// listenerFindings plays the scene from its first node and lists what is odd about whom each line is said to.
func listenerFindings(t *testing.T, g *Game, base core.State, def *scenes.Scene) (out []listenFinding) {
	t.Helper()
	g.scene, g.field = nil, nil
	e, err := core.Restore(g.S.Data, base)
	require.NoError(t, err)
	g.S.Engine = e
	if err := storySoFar(g, def.Nodes[0]); err != nil {
		t.Logf("%s: %v", def.ID, err)
		return nil
	}
	type spot struct{ u, v float64 }
	for _, node := range def.Nodes {
		n := g.S.Data.Node(node)
		o := g.S.View()
		o.Node, o.Dialogue = node, n
		if g.scene != nil {
			g.scene.node = ""
		}
		if !g.enterScene(o) {
			return out
		}
		lines := g.nodeLines(n)
		for i := 0; i <= len(lines); i++ {
			if i == len(lines) && len(def.Line(node, i)) == 0 {
				break
			}
			before := map[string]spot{}
			for key, v := range g.scene.actors {
				if !v.gone {
					before[key] = spot{v.u, v.v}
				}
			}
			g.lineIndex = i
			g.startLine(i)
			var speakers []string
			if i < len(lines) {
				speakers = lines[i].speakers
			}
			settleScene(g, speakers)
			if i == len(lines) || n.Kind != "say" {
				break
			}
			add := func(kind, who, to, detail string) {
				out = append(out, listenFinding{kind, node, who, to, detail, n.Text})
			}
			muted := slices.Contains(def.Mute, node)
			missing := func(key string) string { // why a person who is not on the stage may yet be there in the game
				a, cast := def.Cast[key]
				onWalk := slices.ContainsFunc(def.CastKeys(), func(k string) bool { return def.Cast[k].Stay })
				switch {
				case cast && len(a.If) > 0:
					return "조건부 배역 " + strings.Join(a.If, ",")
				case !cast && onWalk:
					return "배역에 없음: 탐험 무대의 사람일 수 있음"
				}
				return ""
			}
			for _, who := range speakers {
				sp := g.scene.actors[who]
				if sp == nil || sp.gone {
					if why := missing(who); why != "" {
						add(listenUnseen, who, n.Listener, why)
					} else if !muted {
						add(listenNoSpeaker, who, n.Listener, "")
					}
					continue
				}
				faced := false // a speaker who speaks to several looks at one of them
				for _, id := range content.Listeners(n.Listener) {
					if lv := g.scene.actors[g.S.Data.Characters[id].Name]; lv != nil && !lv.gone && looks(sp.u, sp.v, sp.dir, lv.u, lv.v) == "" {
						faced = true
					}
				}
				for _, id := range content.Listeners(n.Listener) {
					to := g.S.Data.Characters[id].Name
					lv := g.scene.actors[to]
					if lv == nil || lv.gone {
						if why := missing(to); why != "" {
							add(listenUnseen, who, to, why)
						} else {
							add(listenAbsent, who, to, "")
						}
						continue
					}
					dist := math.Hypot(lv.u-sp.u, lv.v-sp.v)
					at := fmt.Sprintf("%s (%.4g,%.4g) %s → %s (%.4g,%.4g) %s, %.1f칸", who, sp.u, sp.v, sp.dir, to, lv.u, lv.v, lv.dir, dist)
					switch way := looks(sp.u, sp.v, sp.dir, lv.u, lv.v); {
					case faced:
					case way == "back":
						add(listenBack, who, to, at)
					case way == "side":
						add(listenSide, who, to, at)
					}
					if looks(lv.u, lv.v, lv.dir, sp.u, sp.v) == "back" {
						add(listenDeaf, who, to, at)
					}
					if dist > 8 {
						add(listenFar, who, to, at)
					}
					was, wasTo := before[who], before[to]
					if _, ok := before[who]; ok && math.Hypot(sp.u-was.u, sp.v-was.v) > .5 {
						if _, ok := before[to]; ok && dist > math.Hypot(wasTo.u-was.u, wasTo.v-was.v)+1.5 {
							add(listenAway, who, to, at)
						}
					}
				}
			}
		}
	}
	return out
}
