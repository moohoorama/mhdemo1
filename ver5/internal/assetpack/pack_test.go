package assetpack

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackRoundTripAndConcurrentRead(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "assets.dat")
	items := []Item{
		{Path: "gob/data.gob", Data: []byte("hello-data-gob")},
		{Path: "sprites/liubei.spr", Data: []byte{1, 2, 3, 4, 5, 6, 7}},
		{Path: "graphics/ui/empty.bin", Data: nil},
	}
	require.NoError(t, Write(out, items))

	p, err := Open(out)
	require.NoError(t, err)
	defer p.Close()

	assert.Equal(t, 3, p.Count())
	assert.Equal(t, []string{"sprites/liubei.spr"}, p.List("sprites/"))

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, it := range items {
				got, err := p.Read(it.Path)
				assert.NoError(t, err)
				assert.Equal(t, len(it.Data), len(got))
				if len(it.Data) > 0 {
					assert.Equal(t, it.Data, got)
				}
			}
		}()
	}
	wg.Wait()

	// Test Mount + ReadFile fallback
	assetsDir := filepath.Join(dir, "assets")
	_, err = Mount(out, assetsDir)
	require.NoError(t, err)
	defer Unmount()

	got, err := ReadFile(filepath.Join(assetsDir, "gob", "data.gob"))
	require.NoError(t, err)
	assert.Equal(t, []byte("hello-data-gob"), got)
}
