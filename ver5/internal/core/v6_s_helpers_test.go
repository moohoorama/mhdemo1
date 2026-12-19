
package core

// 영역 S(시스템 규칙, docs/ver6/rules-systems.md) 공용 도우미. 하네스(v6harness_test.go)에 없는 시스템 쪽
// 동작(합류·복귀·레벨업·학습 창·저장 열기)을 부르는 곳은 이 파일에만 둔다: 구현이 엔진 내부 이름을 바꾸면
// 여기만 고친다. 새 데이터 필드(Class.Free, Character.PlanSkip)는 구조체가 아직 없으므로 원본 JSON으로 읽는다.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

const v6sDataDir = "../../assets/data"

// v6sRaw reads one section of a data file (classes.json "Classes", characters*.json "Characters") as generic JSON.
func v6sRaw(t testing.TB, file, section string) map[string]map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(v6sDataDir, file))
	require.NoError(t, err)
	var top map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(b, &top))
	out := map[string]map[string]any{}
	if raw, ok := top[section]; ok {
		require.NoError(t, json.Unmarshal(raw, &out))
	}
	return out
}

// v6sRawCharacters merges the Characters sections of every characters*.json.
func v6sRawCharacters(t testing.TB) map[string]map[string]any {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(v6sDataDir, "characters*.json"))
	out := map[string]map[string]any{}
	for _, f := range files {
		for k, v := range v6sRaw(t, filepath.Base(f), "Characters") {
			out[k] = v
		}
	}
	return out
}

// v6sFree is each class's Free trait as classes.json writes it (empty when none).
func v6sFree(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for id, c := range v6sRaw(t, "classes.json", "Classes") {
		if s, ok := c["Free"].(string); ok && s != "" {
			out[id] = s
		}
	}
	return out
}

func v6sStrings(v any) []string {
	l, _ := v.([]any)
	out := []string{}
	for _, x := range l {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// v6sGame is a new campaign on the story data (normal).
func v6sGame(t testing.TB, d *content.Data) *Engine {
	t.Helper()
	e, err := NewGame(d, 1, "normal")
	require.NoError(t, err)
	return e
}

// v6sOnce plays a story node's one-time effect (a join).
func v6sOnce(e *Engine, node string) { e.once(e.data.Node(node)) }

// v6sNewOfficer brings a character into the party for the first time at a level, as a join does.
func v6sNewOfficer(e *Engine, id string, level int) *Character {
	return e.addCharacterAt(id, id, level)
}

// v6sWelcome brings an officer in before the order-th battle (newcomer or one coming back from Away).
func v6sWelcome(e *Engine, id string, order int) *Character { return e.welcome(id, order) }

// v6sJoinAt raises an officer already in the party to a join level.
func v6sJoinAt(e *Engine, id string, level int) { e.joinAt(e.char(id), level) }

// v6sGainXP gives an officer experience directly (levels it up).
func v6sGainXP(e *Engine, id string, n int) { e.gainXP(id, n) }

// v6sAffords reports whether the officer can afford something it may learn (the learning window's test).
func v6sAffords(e *Engine, id string) bool { return e.canLearn(e.char(id)) }

// v6sOpenWindow opens the learning window of a unit in the arena and leaves it to the test.
func v6sOpenWindow(h *v6H, id string) {
	h.KeepLearning = true
	if !slices.Contains(h.e.state.Learning, id) {
		h.e.state.Learning = append(h.e.state.Learning, id)
	}
}
func v6sWindowOpen(h *v6H, id string) bool { return slices.Contains(h.e.state.Learning, id) }
func v6sLearn(h *v6H, id, trait string) error {
	_, err := h.try(Command{Kind: "learn", Actor: id, Trait: trait})
	return err
}

// v6sXP is the experience the events of r gave the officer.
func v6sXP(r Result, id string) int {
	n := 0
	for _, ev := range r.Events {
		if ev.Kind == "experience" && ev.Actor == id {
			n += ev.Amount
		}
	}
	return n
}

// v6sOpenSave opens a saved state as the game does: a ChangedContent refusal is answered with RestoreChanged.
func v6sOpenSave(d *content.Data, s State) (*Engine, error) {
	e, err := Restore(d, s)
	if err != nil && strings.HasPrefix(err.Error(), "ChangedContent") {
		return RestoreChanged(d, s)
	}
	return e, err
}

// v6sLineFamilies are the trait groups an officer of def meets on its own line: every class reachable from the
// first class of its line (Promotes for that officer), their Pool and Plan, and the first class's Free.
func v6sLineFamilies(d *content.Data, free map[string]string, def string) map[string]bool {
	out := map[string]bool{}
	cls := d.Characters[def].Class
	if _, ok := d.Classes[cls]; !ok {
		return out
	}
	first := d.ClassLine(cls)[0]
	if f := free[first]; f != "" {
		out[d.TraitGroup(f)] = true
	}
	seen := map[string]bool{}
	queue := []string{first}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if seen[c] {
			continue
		}
		seen[c] = true
		cl := d.Classes[c]
		for _, t := range cl.Pool {
			out[d.TraitGroup(t)] = true
		}
		for _, lt := range cl.Plan {
			out[d.TraitGroup(lt.Trait)] = true
		}
		queue = append(queue, d.Promotes(def, c)...)
	}
	return out
}

// v6sNoSwimWard takes the water ward off 수영 in this arena's data (the B of a water spell on a swimmer).
func v6sNoSwimWard(h *v6H) {
	tr := h.e.data.Traits["swim"]
	eff := map[string]float64{}
	for k, v := range tr.Effects {
		if k != "ward:water" {
			eff[k] = v
		}
	}
	tr.Effects = eff
	h.e.data.Traits["swim"] = tr
}

// v6sTorrent places a 30th-level scholar with 수계 at (5,6) and the target at (6,6), and returns the damage of
// its 탁류 on the target and the raw damage before the blow (rawDamage). mod changes the arena's data first.
func v6sTorrent(t *testing.T, mod func(h *v6H), target v6Unit) (int, float64) {
	t.Helper()
	h := v6Arena(t)
	if mod != nil {
		mod(h)
	}
	h.place("a", v6Unit{Class: "scholar", Level: 30, X: 5, Y: 6, Traits: []string{"water"}})
	target.Side, target.X, target.Y = "enemy", 6, 6
	h.place("m", target)
	h.setMP("a", h.stats("a").MaxMP)
	h.sure()
	raw := h.rawDamage("a", "m", "torrent")
	bs := h.blows(h.skill("a", "torrent", "m"), "a", "m")
	require.Len(t, bs, 1, "one blow of 탁류")
	require.True(t, bs[0].Hit)
	return bs[0].Damage, raw
}

// v6sList is an expected list, never nil (an empty JSON list compares equal to an empty slice).
func v6sList(x v6X, k string) []string {
	x.t.Helper()
	return append([]string{}, x.Strs(k)...)
}

// v6sSorted is a sorted copy (nil-safe, never nil).
func v6sSorted(s []string) []string {
	out := append([]string{}, s...)
	slices.Sort(out)
	return out
}

// v6sBools reads a list of booleans from an expect object.
func v6sBools(x v6X, k string) []bool {
	x.t.Helper()
	var out []bool
	for i, v := range x.list(k) {
		b, ok := v.(bool)
		if !ok {
			x.t.Fatalf("%s.%s[%d]: %v is not a bool", x.path, k, i, v)
		}
		out = append(out, b)
	}
	return out
}

// v6sCatalogFile is the part of docs/ver6/catalog.json the system tests read.
type v6sCatalogFile struct {
	Traits []struct {
		ID     string
		Stages []struct {
			ID        string
			Stage     int
			Cost      int
			MinTier   int `json:"minTier"`
			Learnable bool
		}
	}
	Removed []struct {
		ID string
		To *string
	} `json:"removed"`
}

func v6sCatalog(t testing.TB) v6sCatalogFile {
	t.Helper()
	var c v6sCatalogFile
	b, err := os.ReadFile(v6CatalogPath)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &c))
	return c
}
