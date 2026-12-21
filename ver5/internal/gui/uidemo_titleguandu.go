package gui

import "github.com/hajimehoshi/ebiten/v2"

func init() { demos["titleguandu"] = demoGuandu }

func demoGuandu(d *Demo) error {
	d.g.reel = nil
	shot, err := d.g.openGuandu()
	if err != nil {
		return err
	}
	d.replace = true
	d.overlay = func(dst *ebiten.Image) { shot.draw(d.g, dst, d.frame) }
	return nil
}
