package gui

import (
	"fmt"

	"srpg/internal/core"
	"srpg/internal/session"
)

func init() { demos["sortie"] = demoSortie }

// demoSortie jumps to the -node battle node with every officer's level-up learning closed, pairs a deputy
// onto the first non-lord officer, and walks the full morphing sortie flow for cmd/_uidemo-vm:
//   - Page 0 (편성: top deployed grid + bottom waiting grid + peeking detail drawer)
//   - Card click deploy <-> wait toggle + locked-officer refusal shake/toast
//   - Peeking drawer open morph via math.Sin(0..90°) -> Page 1 (관리: 1-column roster / portrait paired strip)
//   - Detail tabs (장비 -> 부관 -> 특성) -> tuck drawer back to Page 0.
func demoSortie(d *Demo) error {
	g := d.g
	if d.node == "" {
		return fmt.Errorf("sortie: pass the battle node to open with -node")
	}
	g.request(session.Request{Op: "jump", Seed: 1, Node: d.node})
	for l := g.S.View().Learners; len(l) > 0; l = g.S.View().Learners {
		g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn_close", Actor: l[0].ID}})
	}
	var lord string
	var others []string
	for _, id := range g.S.View().Deployment {
		if g.S.Data.Characters[id].Lord {
			lord = id
		} else {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		return fmt.Errorf("sortie: %s has fewer than two officers besides the lord", d.node)
	}
	head := others[0]
	toggleTarget := others[len(others)-1]
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn", Actor: head, Trait: "deputy_appoint"}})
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "deputy", Actor: head, Target: others[1]}})
	cursorPos = func() (int, int) { return -1000, -1000 }
	d.step = func(f int) {
		switch f {
		case 25:
			// Call a non-locked officer back to the waiting grid
			g.togglePrep(toggleTarget)
		case 48:
			// Attempt to remove locked lord -> ui-denied + shake + toast
			if lord != "" {
				g.togglePrep(lord)
			}
		case 68:
			// Deploy the waiting officer back up into the sortie grid
			g.togglePrep(toggleTarget)
		case 86:
			// Open peeking detail drawer (math.Sin 0..90° morph into Page 1)
			g.openSortieManage(head, 0)
		case 125:
			g.party.sortieManageTab = 2 // 부관
		case 150:
			g.party.sortieManageTab = 1 // 특성
		case 172:
			// Tuck drawer back to Page 0 (reverse morph)
			g.setSortiePage(0)
		}
	}
	return nil
}
