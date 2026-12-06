package gui

import (
	"srpg/internal/content"
	"srpg/internal/mapedit"
)

func init() { demos["marks"] = demoMarks }

// demoMarks lays embers (e), big flames (F), wet puddles (w) and rubble (r) across six ground terrains
// (초원 g, 황무지 d, 평지 l, 성내 i, 구릉 u, 황무지 구릉 U) in 3x2 patches so pattern variety and terrain
// contrast can be checked up close.
func demoMarks(d *Demo) error {
	stage, data := d.stage, d.g.S.Data
	if i := data.StageIndex(stage); i < 0 || data.Stages[i].Width < 20 || data.Stages[i].Height < 22 {
		for _, st := range data.Stages {
			if j := data.StageIndex(stage); j < 0 || st.Width*st.Height > data.Stages[j].Width*data.Stages[j].Height {
				stage = st.ID
			}
		}
	}
	grounds := []byte{'g', 'd', 'l', 'i', 'u', 'U'}
	states := []byte{'e', 'F', 'w', 'r'}
	err := d.battleWith(stage, func(doc *mapedit.Document) {
		data := d.g.S.Data
		for row, ground := range grounds {
			y0 := 2 + row*3
			// Paint a clean band of this terrain across all 4 state blocks
			for dy := -1; dy <= 2; dy++ {
				for x := 1; x <= 18; x++ {
					y := y0 + dy
					if x >= 0 && y >= 0 && x < doc.Play.W && y < doc.Play.H {
						doc.Paint(data, x, y, content.LayerStructure, content.NoLayer)
						doc.Paint(data, x, y, content.LayerState, content.NoLayer)
						doc.Paint(data, x, y, content.LayerGround, ground)
					}
				}
			}
			// Paint a 3x2 patch of each state (e, F, w, r)
			for col, st := range states {
				x0 := 2 + col*4
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 3; dx++ {
						x, y := x0+dx, y0+dy
						if x >= 0 && y >= 0 && x < doc.Play.W && y < doc.Play.H {
							doc.Paint(data, x, y, content.LayerState, st)
						}
					}
				}
			}
		}
	})
	if err != nil {
		return err
	}
	g := d.g
	sights := [][3]float64{{9.5, 10.0, 1.35}}
	for row := range grounds {
		sights = append(sights, [3]float64{9.5, float64(2+row*3) + 0.5, 2.5})
	}
	d.step = func(frame int) {
		at := sights[min(frame/35, len(sights)-1)]
		g.zoom = at[2]
		g.camX, g.camY = g.field.Center(at[0], at[1])
	}
	return nil
}
