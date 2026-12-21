package gui

import "github.com/hajimehoshi/ebiten/v2"

func init() { demos["titleyiling"] = demoYiling }

func demoYiling(d *Demo) error {
	d.g.reel = nil
	var s yilingShot
	if err := s.load(d.g); err != nil {
		return err
	}
	d.replace = true
	d.overlay = func(dst *ebiten.Image) { s.draw(d.g, dst, d.frame%yilingFrames) }
	return nil
}
