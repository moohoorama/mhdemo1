package content_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

func TestGobRoundTripAndSpeed(t *testing.T) {
	t0 := time.Now()
	base, err := content.Load("../../assets/data")
	require.NoError(t, err)
	jsonDur := time.Since(t0)

	var buf bytes.Buffer
	require.NoError(t, base.EncodeGob(&buf))

	t1 := time.Now()
	dec, err := content.DecodeGobBytes(buf.Bytes())
	require.NoError(t, err)
	gobDur := time.Since(t1)

	t.Logf("JSON Load: %v | Gob Decode (%d bytes): %v (%.1fx faster)", jsonDur, buf.Len(), gobDur, float64(jsonDur)/float64(max(1, gobDur)))
	assert.Equal(t, base.Hash, dec.Hash)
	assert.Equal(t, len(base.Characters), len(dec.Characters))
	assert.Equal(t, len(base.Traits), len(dec.Traits))
	assert.Equal(t, len(base.Stages), len(dec.Stages))
	assert.Equal(t, len(base.Maps), len(dec.Maps))
	assert.Equal(t, len(base.Explores), len(dec.Explores))
	assert.Equal(t, len(base.Nodes), len(dec.Nodes))
}
