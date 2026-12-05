package gui

import (
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

func init() { demos["battleplay"] = demoBattlePlay }

// demoBattlePlay starts the named stage at its stage level and lets the in-game battle AI play out
// both sides at 2x speed until the battle finishes (or -frames elapses), for MP4 video capture.
func demoBattlePlay(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	g.autoplay = true
	g.speed = 2
	g.S.Settings.Replay = "one"
	held, finished := 0, 0
	d.step = func(frame int) {
		if len(g.modals) > 0 && (!g.busy() || g.briefed()) {
			held++
			if held >= 45 {
				g.closeModal()
				held = 0
			}
			return
		}
		if g.busy() {
			return
		}
		o := g.S.View()
		if o.Phase == "result" || o.Phase != "battle" {
			finished++
			if finished >= 120 {
				fmt.Fprintf(os.Stderr, "battleplay finished: %s %s round %d, %d frames\n", d.stage, o.Result, o.Round, frame)
				d.err = ebiten.Termination
			}
			return
		}
		g.resolvePhase()
	}
	return nil
}
