package gui

import (
	"fmt"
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

// TestSceneSpeakersInView plays every story scene line by line as the story screen does (the beats before a line,
// then the camera settling) and fails for each line whose speaker stands on the stage but off the screen: above it,
// beside it or under the dialogue scroll. A Mute node's speaker is a voice from off the stage. SRPG_SCENE_VIEW=c22,c23 limits it to those chapters' scenes.
func TestSceneSpeakersInView(t *testing.T) {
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
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range g.scenes.Scenes {
			if !yield(id) {
				return
			}
		}
	}) {
		def := g.scenes.Scenes[id]
		if len(def.Nodes) == 0 || len(only) > 0 && !slices.ContainsFunc(only, func(p string) bool { return strings.HasPrefix(id, p) }) {
			continue
		}
		misses, checked := speakersOutOfView(t, g, base, def)
		t.Logf("%s: %d nodes, %d speakers checked, %d off", id, len(def.Nodes), checked, len(misses))
		for _, miss := range misses {
			t.Errorf("%s %s line %d: %s off screen (%s)", id, miss.node, miss.line, miss.who, miss.where)
		}
	}
}

type outOfView struct {
	node       string
	line       int
	who, where string
}

// speakersOutOfView plays the scene from its first node and lists the lines whose speakers are off screen.
func speakersOutOfView(t *testing.T, g *Game, base core.State, def *scenes.Scene) (out []outOfView, checked int) {
	t.Helper()
	g.scene, g.field, g.show = nil, nil, nil // a flood show left by an earlier scene would hold the camera
	e, err := core.Restore(g.S.Data, base)
	require.NoError(t, err)
	g.S.Engine = e
	if err := storySoFar(g, def.Nodes[0]); err != nil {
		t.Logf("%s: %v", def.ID, err)
		return nil, 0
	}
	for _, node := range def.Nodes {
		n := g.S.Data.Node(node)
		o := g.S.View()
		o.Node, o.Dialogue = node, n
		if g.scene != nil {
			g.scene.node = ""
		}
		if !g.enterScene(o) {
			return out, checked
		}
		lines := g.nodeLines(n)
		for i := 0; i <= len(lines); i++ {
			if i == len(lines) && len(def.Line(node, i)) == 0 {
				break
			}
			g.lineIndex = i
			g.startLine(i)
			var speakers []string
			if i < len(lines) {
				speakers = lines[i].speakers
			}
			settleScene(g, speakers)
			if i == len(lines) || slices.Contains(def.Mute, node) { // a muted node is a voice from off the stage
				break
			}
			for _, who := range lines[i].speakers {
				checked++
				if where := g.offScreen(who); where != "" {
					out = append(out, outOfView{node: node, line: i, who: who, where: where})
				}
			}
		}
	}
	return out, checked
}

// offScreen says where a speaker standing on the stage is off the screen, "" when they are in view or not on the
// stage at all (a voice from off stage).
func (g *Game) offScreen(who string) string { return g.offScreenFrom(who, g.camX, g.camY) }

// offScreenFrom is offScreen with the camera at (camX, camY).
func (g *Game) offScreenFrom(who string, camX, camY float64) string {
	v := g.scene.actors[who]
	if v == nil || v.gone {
		return ""
	}
	return g.offShot(v, camX, camY)
}

// shownSpeakers is the line on screen in a story scene or a walk's talk, as a key, with its speakers; "" when none.
func (g *Game) shownSpeakers() (string, []string) {
	o := g.S.View()
	if g.scene == nil || g.field == nil || o.Phase != "scenario" {
		return "", nil
	}
	if w := g.explore; w != nil && w.talk != nil && w.talkI < len(w.talk) {
		return fmt.Sprintf("%s talk:%s#%d", o.Node, w.talkTo, w.talkI), w.talk[w.talkI].speakers
	}
	if !isTalk(o.Dialogue.Kind) || g.sceneBusy() {
		return "", nil
	}
	lines := g.nodeLines(o.Dialogue)
	i := min(g.lineIndex, len(lines)-1)
	return fmt.Sprintf("%s#%d", o.Node, i), lines[i].speakers
}
