package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
)

func init() { demos["mapcanvas"] = demoMapCanvas }

// demoMapCanvas writes the whole canvas of one scene map (-stage S_zhuo) or standalone battle map JSON file
// (-stage assets/scenario/hero/maps/map32v.json) as <out>/<id>.png, the way the field draws it with no people on it.
func demoMapCanvas(d *Demo) error {
	id := d.stage
	outName := id
	art := d.g.mapArt(id)
	if art == nil && strings.HasSuffix(id, ".json") {
		b, err := os.ReadFile(id)
		if err != nil {
			return fmt.Errorf("read map %q: %w", id, err)
		}
		doc, err := content.DecodeMapFile(b)
		if err != nil {
			return fmt.Errorf("decode map %q: %w", id, err)
		}
		art = artFromDocument(doc, d.g.S.Data)
		outName = strings.TrimSuffix(filepath.Base(id), ".json")
	}
	if art == nil {
		return fmt.Errorf("no scene map %q (pass one with -stage)", id)
	}
	f := NewField(d.g.assets, art)
	laid := false
	d.replace = true
	d.overlay = func(dst *ebiten.Image) {
		if laid || d.err != nil {
			return
		}
		f.Draw(0, nil, nil)
		dir := d.out
		if dir == "" {
			dir = filepath.Join("reports", "uidemo", "mapcanvas")
		}
		if d.err = os.MkdirAll(dir, 0o755); d.err == nil {
			d.err = writeImagePNG(f.Canvas, filepath.Join(dir, outName+".png"))
		}
		laid = true
	}
	return nil
}
