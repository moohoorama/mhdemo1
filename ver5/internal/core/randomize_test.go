package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGameWithRandomAndRestore(t *testing.T) {
	base, err := content.Load("../../assets/data")
	require.NoError(t, err)

	opt := content.RandomOptions{Seed: "천하 최강 제갈량", Enemies: true}
	e, err := NewGameWithRandom(base, 1, "normal", opt)
	require.NoError(t, err)

	snap := e.Snapshot()
	assert.Equal(t, opt, snap.Random)

	restored, err := Restore(base, snap)
	require.NoError(t, err)

	assert.Equal(t, e.Data().Equipment["qinglong_blade"].Traits, restored.Data().Equipment["qinglong_blade"].Traits)
	assert.Equal(t, e.Data().Characters["guanyu"].Learn, restored.Data().Characters["guanyu"].Learn)
	assert.Equal(t, e.Data().Characters["caocao"].Traits, restored.Data().Characters["caocao"].Traits)
}
