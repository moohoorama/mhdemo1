package gui

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image/color"
	"io"
	"math"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// Baked loops index distinct 16x16 tiles in a single atlas.
type titleLoopSpec struct {
	name          string
	frames, ticks int     // source frames and 60 Hz ticks per frame
	focusX        float64 // keep the subject in the portrait crop
}

var (
	changbanSpec  = titleLoopSpec{"changban", 480, 1, 311}
	coalitionSpec = titleLoopSpec{"coalition", 360, 2, 492}
	xuzhouSpec    = titleLoopSpec{"xuzhou", 120, 5, 335}
	bakedSpecs    = map[titleMode]titleLoopSpec{
		titleCoalition: coalitionSpec,
		titleXuzhou:    xuzhouSpec,
		titleBaimen:    {"baimen", 36, 5, 350},
		titleLongzhong: {"longzhong", 80, 6, 322},
	}
)

const (
	bakedTile  = 16
	bakedW     = 816
	bakedH     = 544
	bakedCells = bakedW / bakedTile * (bakedH / bakedTile)
)

type bakedLoop struct {
	spec     titleLoopSpec
	atlas    *ebiten.Image
	frames   []byte
	vertices []ebiten.Vertex
	indices  []uint16
}

func loadBakedLoop(dir string, spec titleLoopSpec) (*bakedLoop, error) {
	base := filepath.Join(dir, "effects", spec.name)
	packed, err := readAssetFile(base + ".idx")
	if err != nil {
		return nil, err
	}
	zr, err := zlib.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	size := spec.frames * bakedCells * 2
	frames, err := io.ReadAll(io.LimitReader(zr, int64(size)+1))
	if err != nil || len(frames) != size {
		return nil, fmt.Errorf("invalid %s frame index", spec.name)
	}
	im, err := loadRGBA(base + ".png")
	if err != nil {
		return nil, err
	}
	count := im.Rect.Dx() / bakedTile * (im.Rect.Dy() / bakedTile)
	for i := 0; i < len(frames); i += 2 {
		if int(binary.LittleEndian.Uint16(frames[i:])) >= count {
			return nil, fmt.Errorf("invalid %s tile at %d", spec.name, i/2)
		}
	}
	loop := &bakedLoop{
		spec:  spec,
		atlas: ebiten.NewImageFromImage(im), frames: frames,
		vertices: make([]ebiten.Vertex, 4*bakedCells),
		indices:  make([]uint16, 0, 6*bakedCells),
	}
	for i := range bakedCells {
		j := uint16(4 * i)
		loop.indices = append(loop.indices, j, j+1, j+2, j+2, j+1, j+3)
	}
	return loop, nil
}

func (c *bakedLoop) frameAt(t float64) int {
	return int(math.Round(t*60)) / c.spec.ticks % c.spec.frames
}

func (c *bakedLoop) draw(dst *ebiten.Image, t float64) {
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	scale := max(w/bakedW, h/bakedH)
	x := min(0., max(w-scale*bakedW, w/2-scale*c.spec.focusX))
	y := min(0., max(h-scale*bakedH, h/2-scale*272))
	if c.spec.name == "baimen" && h > w {
		scale *= 1.32
		x = w/2 - scale*c.spec.focusX
		y = -0.28 * h
	} else if c.spec.name == "longzhong" && h > w {
		scale *= 1.49
		x = w/2 - scale*c.spec.focusX
		y = h - scale*bakedH
	}
	bridgePortrait := c.spec == changbanSpec && h > w
	if bridgePortrait {
		y = -.35 * h
		dst.Fill(color.Black)
	}
	frame := c.frameAt(t)
	tiles := c.frames[frame*bakedCells*2:]
	cols := c.atlas.Bounds().Dx() / bakedTile
	const across = bakedW / bakedTile
	for i := range bakedCells {
		tile := int(binary.LittleEndian.Uint16(tiles[i*2:]))
		for j := range 4 {
			dx, dy := j%2, j/2
			shade := float32(1)
			if bridgePortrait {
				shade = min(1, float32(bakedH-(i/across+dy)*bakedTile)/112)
			}
			c.vertices[4*i+j] = ebiten.Vertex{
				DstX: float32(x + float64((i%across+dx)*bakedTile)*scale),
				DstY: float32(y + float64((i/across+dy)*bakedTile)*scale),
				SrcX: float32((tile%cols + dx) * bakedTile), SrcY: float32((tile/cols + dy) * bakedTile),
				ColorR: shade, ColorG: shade, ColorB: shade, ColorA: 1,
			}
		}
	}
	dst.DrawTriangles(c.vertices, c.indices, c.atlas, nil)
}
