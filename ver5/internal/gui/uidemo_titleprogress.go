package gui

import (
	"fmt"
	"os"
	"time"

	"srpg/internal/core"
	"srpg/internal/storage"
)

func init() { demos["titleprogress"] = demoTitleProgress }

// demoTitleProgress keeps a chronicle point at the -node waypoint (none: a new player) and shows the title: every
// 120 frames the reel is touched, so the shot fades and the next shown one opens. Each shot that opens is written to
// stderr, so the reel's growth with the story can be read off.
func demoTitleProgress(d *Demo) error {
	g := d.g
	if g.reel != nil {
		g.reel.reel.Loop = ""
	}
	if err := seedTitleProgress(d); err != nil {
		return err
	}
	last := ""
	d.step = func(f int) {
		r := g.reel
		if r == nil || !g.reelPlaying() {
			return
		}
		if id := r.reel.Shots[r.i].ID; id != last {
			last = id
			fmt.Fprintln(os.Stderr, "SHOT", f, id)
		}
		if f%120 == 100 {
			r.skip = true
		}
	}
	return nil
}

func seedTitleProgress(d *Demo) error {
	g := d.g
	if d.node != "" {
		e, err := core.NewAt(g.S.Data, 1, d.node, "")
		if err != nil {
			return err
		}
		if err := g.S.Store.ChroniclePut(storage.ChronicleMeta{Node: d.node, Route: e.Route(d.node), At: time.Now(), Level: 5}, e.Snapshot()); err != nil {
			return err
		}
	}
	return nil
}
