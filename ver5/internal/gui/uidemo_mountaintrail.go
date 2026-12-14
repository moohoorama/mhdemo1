package gui

import (
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/mapedit"
)

func init() { demos["mountaintrail"] = demoMountainTrail }

// demoMountainTrail builds a small mountain-pass showcase map (18×16) with mountains (n), rolling hills (u, U),
// trees (gt-), grass (g), plain roads (l), and the mountain trail tile (r) winding over the ridge, turning,
// forking, and descending onto both plain roads and open grass. An ally stands on the ridge trail so both
// knollLift elevation and move-range marks can be inspected.
//
//	go run ./cmd/_uidemo-vm -ui mountaintrail -stage B01 -frames 70 -at 30,60 -size 1920x1200
func demoMountainTrail(d *Demo) error {
	layout := []string{
		"n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n-- n--",
		"n-- n-- n-- u-- u-- n-- n-- n-- n-- u-- U-- u-- n-- n-- n-- n-- n-- n--",
		"n-- n-- u-- u-- r-- u-- n-- n-- u-- u-- r-- u-- gt- n-- n-- n-- n-- n--",
		"n-- u-- gt- u-- r-- u-- u-- u-- u-- r-- r-- u-- u-- gt- n-- n-- n-- n--",
		"n-- u-- u-- r-- r-- u-- gt- u-- r-- r-- u-- U-- u-- g-- g-- n-- n-- n--",
		"n-- n-- u-- r-- u-- u-- u-- r-- r-- u-- u-- u-- g-- g-- gt- g-- n-- n--",
		"n-- n-- u-- r-- r-- r-- r-- r-- u-- gt- g-- g-- g-- g-- g-- g-- g-- n--",
		"n-- u-- gt- u-- u-- r-- u-- u-- u-- g-- g-- l-- l-- l-- g-- g-- g-- g--",
		"n-- u-- u-- u-- r-- r-- u-- U-- g-- g-- l-- l-- g-- g-- g-- gt- g-- g--",
		"n-- n-- u-- gt- r-- u-- u-- r-- r-- r-- l-- g-- g-- g-- g-- g-- g-- g--",
		"n-- n-- u-- u-- r-- u-- g-- u-- u-- g-- l-- g-- g-- u-- u-- g-- g-- g--",
		"n-- n-- n-- gt- r-- g-- g-- g-- g-- g-- l-- g-- g-- u-- r-- u-- g-- g--",
		"n-- n-- n-- g-- g-- g-- g-- gt- g-- g-- l-- g-- g-- g-- u-- g-- g-- g--",
		"n-- n-- g-- g-- g-- g-- g-- g-- g-- l-- l-- g-- g-- g-- g-- g-- g-- g--",
		"n-- g-- g-- g-- g-- g-- g-- g-- g-- l-- g-- g-- g-- g-- g-- g-- g-- g--",
		"g-- g-- g-- g-- g-- g-- g-- g-- g-- l-- g-- g-- g-- g-- g-- g-- g-- g--",
	}
	err := d.battleWith(d.stage, func(doc *mapedit.Document) {
		data := d.g.S.Data
		w, h := 18, len(layout)
		if err := doc.Resize(mapedit.Rect{X: 0, Y: 0, W: w, H: h}); err != nil {
			panic(err)
		}
		doc.Stage.Events = nil
		G, S, T := byte(content.LayerGround), byte(content.LayerStructure), byte(content.LayerState)
		for y, row := range layout {
			for x := 0; x < w; x++ {
				tok := row[x*4 : x*4+3]
				doc.Paint(data, x, y, S, '-')
				doc.Paint(data, x, y, T, '-')
				doc.Paint(data, x, y, G, tok[0])
				if tok[1] != '-' {
					doc.Paint(data, x, y, S, tok[1])
				}
				if tok[2] != '-' {
					doc.Paint(data, x, y, T, tok[2])
				}
			}
		}
		doc.Stage.Allies = []content.Point{{X: 1, Y: 15}, {X: 2, Y: 15}, {X: 3, Y: 15}}
		for i := range doc.Stage.Party {
			doc.Stage.Party[i].X, doc.Stage.Party[i].Y = 4+i, 15
		}
		for i := range doc.Stage.Enemies {
			doc.Stage.Enemies[i].X, doc.Stage.Enemies[i].Y = 17-i%5, 15-i/5
		}
	})
	if err != nil {
		return err
	}
	g := d.g
	id := d.firstAlly()
	for _, u := range g.S.View().UnitViews {
		if u.Faction == "ally" && !u.AI {
			id = u.ID
			break
		}
	}
	// Place the lead ally on the elevated ridge trail fork (5,6) to check knollLift + move range.
	d.edit(func(s *core.State) {
		for i := range s.Units {
			if s.Units[i].ID == id {
				s.Units[i].X, s.Units[i].Y = 5, 6
			}
		}
	})
	d.step = func(f int) {
		if f == 20 {
			if u := g.unitView(g.S.View(), id); u != nil {
				g.begin(*u)
			}
		}
		if f < 45 {
			g.zoom = 2.4
			g.camX, g.camY = g.field.Center(6.5, 6.8)
		} else {
			g.zoom = 1.35
			g.camX, g.camY = g.field.Center(7.5, 7.5)
		}
	}
	return nil
}
