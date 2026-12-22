package gui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

func init() { demos["bamboo"] = demoBamboo }

// demoBamboo holds one line of the Longzhong yard (-stage c24-c02) and pans the camera from side to side,
// as a player dragging the map does, to see whether the leaves keep to the ground.
func demoBamboo(d *Demo) error {
	if err := demoSceneNode(d); err != nil {
		return err
	}
	d.step = nil
	draw, base := d.overlay, math.NaN()
	d.overlay = func(dst *ebiten.Image) {
		g := d.g
		if g.scene != nil {
			if math.IsNaN(base) {
				base = g.camX
			}
			g.camX = base + 90*math.Sin(float64(d.frame)/60*math.Pi/2)
		}
		draw(dst)
	}
	return nil
}
