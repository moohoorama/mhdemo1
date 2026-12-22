package scenes

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStepBoundFalseSurvivesGob(t *testing.T) {
	f := false
	tr := true
	in := &Book{
		Scenes: map[string]*Scene{
			"test": {
				ID:    "test",
				Nodes: []string{"n1"},
				Beats: map[string][][][]Step{
					"n1": {
						{
							{
								{Actor: "a", Bound: &f},
								{Actor: "b", Bound: &tr},
								{Actor: "c", Bound: nil},
							},
						},
					},
				},
			},
		},
	}
	var buf bytes.Buffer
	require.NoError(t, in.EncodeGob(&buf))
	out, err := DecodeGobBytes(buf.Bytes())
	require.NoError(t, err)

	steps := out.Scenes["test"].Beats["n1"][0][0]
	require.Len(t, steps, 3)
	require.NotNil(t, steps[0].Bound, "Bound=&false must not become nil")
	assert.False(t, *steps[0].Bound)
	require.NotNil(t, steps[1].Bound)
	assert.True(t, *steps[1].Bound)
	assert.Nil(t, steps[2].Bound)
}

func TestTitleCastSurvivesGob(t *testing.T) {
	reel, err := LoadReel("../../assets/scenes/title/reel.json")
	require.NoError(t, err)
	require.NotEmpty(t, reel.Coalition.Leader.ID)
	require.NotEmpty(t, reel.Baimen.Mount)
	require.NotEmpty(t, reel.Changban.Rider)
	require.NotEmpty(t, reel.Longzhong[0])
	require.NotEmpty(t, reel.Hanzhong.Cheers)
	var buf bytes.Buffer
	require.NoError(t, reel.EncodeGob(&buf))
	packed, err := DecodeReelGobBytes(buf.Bytes())
	require.NoError(t, err)
	assert.Equal(t, reel.Coalition, packed.Coalition)
	assert.Equal(t, reel.Baimen, packed.Baimen)
	assert.Equal(t, reel.Changban, packed.Changban)
	assert.Equal(t, reel.Longzhong, packed.Longzhong)
	assert.Equal(t, reel.Hanzhong, packed.Hanzhong)
}
