package scenes

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dir = "../../assets/scenes"

// Every field a scene file writes is one the game reads: a misspelt key would vanish on the next save.
func TestSceneFilesHaveNoUnknownFields(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	require.NoError(t, err)
	for _, p := range paths {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, err := os.ReadFile(p)
			require.NoError(t, err)
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			var f file
			assert.NoError(t, dec.Decode(&f))
		})
	}
}

func TestFormatKeepsEveryScene(t *testing.T) {
	book, err := Load(dir)
	require.NoError(t, err)
	for _, p := range book.Files() {
		t.Run(filepath.Base(p), func(t *testing.T) {
			list := book.File(p)
			again := NewBook()
			require.NoError(t, again.AddBytes(p, Format(list)))
			for _, s := range list {
				got := again.Scenes[s.ID]
				require.NotNil(t, got, s.ID)
				assert.Equal(t, normal(s), normal(got), s.ID)
			}
			assert.Equal(t, book.files[p], again.files[p], "scene order")
		})
	}
}

func TestFormatIsStable(t *testing.T) {
	book, err := Load(dir)
	require.NoError(t, err)
	for _, p := range book.Files() {
		once := Format(book.File(p))
		again := NewBook()
		require.NoError(t, again.AddBytes(p, once))
		assert.Equal(t, string(once), string(Format(again.File(p))), p)
	}
}

func TestClone(t *testing.T) {
	book, err := Load(dir)
	require.NoError(t, err)
	for _, s := range book.Scenes {
		c := s.Clone()
		assert.Equal(t, normal(s), normal(c), s.ID)
		assert.Equal(t, s.CastOrder, c.CastOrder)
		for n, lines := range c.Beats {
			if len(lines) > 0 && len(lines[0]) > 0 && len(lines[0][0]) > 0 {
				lines[0][0][0].Actor = "바뀐 사람"
				assert.NotEqual(t, "바뀐 사람", s.Beats[n][0][0][0].Actor, "a clone shares no steps")
				break
			}
		}
	}
}

// normal is the scene as JSON with empty and absent fields alike, for comparing what a file means.
func normal(s *Scene) any {
	b, _ := json.Marshal(s)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return prune(m)
}

func prune(x any) any {
	switch v := x.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range v {
			if e = prune(e); e != nil && !reflect.ValueOf(e).IsZero() {
				out[k] = e
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = prune(e)
			if out[i] == nil {
				out[i] = map[string]any{}
			}
		}
		return out
	}
	return x
}

func TestCheckReports(t *testing.T) {
	d := &content.Data{Characters: map[string]content.Character{"liubei": {Name: "유비"}}}
	env := Env{Data: d, Sprite: func(string) bool { return false }, Prop: func(string) bool { return false },
		Motion: func(_, _, m string) bool { return m == "sit" }}
	s := &Scene{ID: "x", Nodes: []string{"a"}, Cast: map[string]Actor{"유비": {At: []float64{1, 2}, Face: "SE", Pose: "sit"}},
		Beats: map[string][][][]Step{"a": {{{{Actor: "유비", Face: "N"}, {Actor: "장비"}}}}, "b": {}}}
	errs := Check(s, env)
	assert.Len(t, errs, 3, errs)
	s.Beats = map[string][][][]Step{"a": {{{{Actor: "유비", Face: "NW", Pose: "sit"}}}}}
	assert.Empty(t, Check(s, env))
}
