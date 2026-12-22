package gui

import "github.com/hajimehoshi/ebiten/v2"

func init() { demos["titlehanzhong"] = demoHanzhong }

func demoHanzhong(d *Demo) error {
	cast := d.g.reel.reel.Hanzhong
	d.g.reel = nil
	shot, err := d.g.openHanzhong(cast)
	if err != nil {
		return err
	}
	d.replace = true
	d.overlay = func(dst *ebiten.Image) { shot.draw(d.g, dst, d.frame) }
	return nil
}
