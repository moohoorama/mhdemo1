package gui

import (
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const millLoop = 15 // wheel steps in an eighth of a turn, after which the plain wheel looks the same

func millFrames() []*image.RGBA {
	s := &titleXuzhouState{loop: true,
		baseBuf: make([]byte, millW*millH*4), baseDepth: make([]float32, millW*millH),
		workBuf: make([]byte, millW*millH*4), workDepth: make([]float32, millW*millH), outBuf: make([]byte, millW*millH*4)}
	s.buildMillBase()
	var out []*image.RGBA
	for i := range millLoop + 1 {
		s.renderMillFrame(i)
		img := image.NewRGBA(image.Rect(0, 0, millW, millH))
		copy(img.Pix, s.outBuf)
		out = append(out, img)
	}
	return out
}

// TestMillLoops: the scene's watermill comes round to its first frame.
func TestMillLoops(t *testing.T) {
	f := millFrames()
	diff := 0
	for i := range f[0].Pix {
		if f[0].Pix[i] != f[millLoop].Pix[i] {
			diff++
		}
	}
	require.Less(t, diff, 40, "bytes apart between the first frame and the one after the last")
}

// TestWriteXuzhouProps writes the watermill's frames, the overturned cart and the spilled grain of the Xuzhou title as
// pictures for the scene props (tools/scene_maps/xuzhou_ruin.py): SRPG_PROPS=<folder> go test -run TestWriteXuzhouProps ./internal/gui
func TestWriteXuzhouProps(t *testing.T) {
	dir := os.Getenv("SRPG_PROPS")
	if dir == "" {
		t.Skip("SRPG_PROPS not set")
	}
	save := func(name string, img image.Image) {
		f, err := os.Create(filepath.Join(dir, name))
		require.NoError(t, err)
		defer f.Close()
		require.NoError(t, png.Encode(f, img))
	}
	strip := image.NewRGBA(image.Rect(0, 0, millW*millLoop, millH))
	for i, img := range millFrames()[:millLoop] {
		draw.Draw(strip, image.Rect(i*millW, 0, (i+1)*millW, millH), img, image.Point{}, draw.Src)
	}
	save("watermill.png", strip)

	img := image.NewRGBA(image.Rect(0, 0, 300, 400)) // the title's own coordinates
	cc := &coalCanvas{img}
	paintXuzhouCart(cc)
	rng := newCoalRNG(12)
	for range 80 {
		col := hexColor("#94623d")
		if rng.next(2) == 1 {
			col = hexColor("#e6c683")
		}
		cc.pix(math.Round(float64(222+rng.next(42))), float64(374+rng.next(15)), col, 1)
	}
	save("cart.png", img)
}
