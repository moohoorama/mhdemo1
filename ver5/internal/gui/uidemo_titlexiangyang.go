package gui

import "github.com/hajimehoshi/ebiten/v2"

func init() { demos["titlexiangyang"] = demoXiangyang }

func demoXiangyang(d *Demo) error {
	d.g.reel = nil
	var s xiangyangShot
	if err := s.load(d.g); err != nil {
		return err
	}
	d.replace = true
	d.overlay = func(dst *ebiten.Image) { s.draw(d.g, dst, d.frame%xiangyangFrames) }
	return nil
}
