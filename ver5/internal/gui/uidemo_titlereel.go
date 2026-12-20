package gui

import "fmt"

func init() { demos["titlereel"] = demoTitleReel }

// demoTitleReel is the title screen with its reel starting at the shot -node names (the first without one).
func demoTitleReel(d *Demo) error {
	r := d.g.reel
	if r == nil {
		return fmt.Errorf("no title reel")
	}
	r.reel.Loop = "" // the original reel, including its unlock rules when no shot is specified
	if d.node == "" {
		return nil
	}
	r.unlock = nil // previewing a specific shot plays its follow-up shots sequentially without unlock gating
	for i, s := range r.reel.Shots {
		if s.ID == d.node {
			d.g.openShot(i)
			return nil
		}
	}
	return fmt.Errorf("no shot %q in the title reel", d.node)
}
