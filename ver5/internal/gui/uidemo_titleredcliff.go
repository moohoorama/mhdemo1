package gui

import "github.com/hajimehoshi/ebiten/v2"

func init() { demos["titleredcliff"] = demoRedCliff }

func demoRedCliff(d *Demo) error {
	d.g.reel = nil
	shot, err := d.g.openRedCliff()
	if err != nil {
		return err
	}
	d.replace = true
	d.overlay = func(dst *ebiten.Image) { shot.draw(d.g, dst, d.frame) }
	return nil
}
