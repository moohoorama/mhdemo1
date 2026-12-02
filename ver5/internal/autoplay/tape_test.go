package autoplay

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
	"srpg/internal/core"
)

// replayed plays a tape back and tells how it ended: the battles lost and the officers' levels at the end.
func replayed(t *testing.T, d *content.Data, tape []byte) (losses int, levels map[string]int, marks []string) {
	var last *core.Engine
	_, err := Replay(d, bytes.NewReader(tape), func(w string) { t.Error(w) }, func(s ReplayStep) error {
		if s.Mark != "" {
			marks = append(marks, s.Mark)
		}
		if s.Before.Phase == "battle" && s.Engine.Observe().Phase == "result" && s.Engine.Observe().Result != "victory" {
			losses++
		}
		last = s.Engine
		return nil
	})
	require.NoError(t, err)
	return losses, Levels(d, last), marks
}

func TestTapeReplaysTheCampaign(t *testing.T) {
	t.Run("lost battles retried from the checkpoint or by resortie", func(t *testing.T) {
		for _, resortie := range []bool{false, true} {
			d, err := content.Load("../testdata/mini")
			require.NoError(t, err)
			d.Campaign.Start = "prep1"
			d.Stages[0].TurnLimit = 1
			var tape bytes.Buffer
			r, err := Run(d, waitingCampaignPlayer{Baseline(d)}, Options{Seed: 7, Tries: 3, Resortie: resortie, Tape: &tape})
			require.NoError(t, err)
			losses, levels, marks := replayed(t, d, tape.Bytes())
			assert.Equal(t, len(r.Stages[0].Losses), losses)
			assert.Equal(t, r.Levels, levels)
			want := []string{core.OpScale, core.OpScale, core.OpRetry, core.OpReseed, core.OpRetry, core.OpReseed}
			if resortie {
				want = []string{core.OpScale, core.OpScale, core.OpResortie, core.OpResortie}
			}
			assert.Equal(t, want, marks)
		}
	})
	t.Run("the game's own campaign with the rule player", func(t *testing.T) {
		d, err := content.Load("../../assets/data")
		require.NoError(t, err)
		var tape bytes.Buffer
		r, err := Run(d, &RulePlayer{Label: "rule", D: d, G: DefaultGenome()}, Options{Difficulty: "normal", Seed: 3, Stages: 2, Resortie: true, Tape: &tape})
		require.NoError(t, err)
		losses, levels, _ := replayed(t, d, tape.Bytes())
		lost := 0
		for _, s := range r.Stages {
			lost += len(s.Losses)
		}
		assert.Equal(t, lost, losses)
		assert.Equal(t, r.Levels, levels)
	})
	t.Run("an archive keeps the tapes it had", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "run.tapes.zip")
		for _, name := range []string{"a.jsonl", "b.jsonl", "a.jsonl"} {
			a, err := OpenTapeArchive(path)
			require.NoError(t, err)
			require.NoError(t, a.Add(name, []byte(name)))
			require.NoError(t, a.Close())
		}
		names, err := TapeNames(path)
		require.NoError(t, err)
		assert.Equal(t, []string{"a.jsonl", "a.jsonl~2", "b.jsonl"}, names)
		r, full, err := OpenTape(path, "b")
		require.NoError(t, err)
		defer r.Close()
		assert.Equal(t, "b.jsonl", full)
		_, _, err = OpenTape(path, "a")
		assert.Error(t, err, "a prefix two tapes share is ambiguous")
	})
}
