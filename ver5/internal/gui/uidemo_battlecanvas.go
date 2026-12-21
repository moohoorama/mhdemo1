package gui

import (
	"image"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
)

func init() { demos["battlecanvas"] = demoBattleCanvas }

// demoBattleCanvas starts the stage with its story party and writes the full battle map with all units at
// exact 1x scale (1:1 unit pixels) to <out>/<stage>.png.
func demoBattleCanvas(d *Demo) error {
	g := d.g
	data := *g.S.Data
	found := false
	for _, n := range data.Nodes {
		if n.Kind == "battle" && n.Stage == d.stage {
			data.Campaign.Start = n.ID
			found = true
			break
		}
	}
	if !found {
		if err := d.battle(d.stage); err != nil {
			return err
		}
	} else {
		e := core.New(&data, 1)
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			return err
		}
		if e.Deploying() {
			plan, err := e.DeploymentPlan()
			if err != nil {
				return err
			}
			for _, c := range plan {
				if _, err = e.Apply(c); err != nil {
					return err
				}
			}
		}
		g.S.Engine = e
		g.S.Screen = "playing"
		g.ensureField(e.Observe())
		g.sync(e.Observe())
		g.modals = nil
	}
	wrote := false
	d.replace = true
	d.overlay = func(dst *ebiten.Image) {
		o := g.S.View()
		g.ensureField(o)
		units := make([]*unitVis, 0, len(g.vis))
		for _, u := range o.UnitViews {
			if v, ok := g.vis[u.ID]; ok {
				units = append(units, v)
			}
		}
		size := g.field.Size()
		g.field.prepareRender(1.0, 0, 0, size.X, size.Y)
		g.field.DrawBounds = image.Rectangle{}
		g.field.setDeployment(false, nil)
		g.field.SetLooks(LooksOf(g.S.Data, o))
		g.field.setBattleTime(o.Map.Night, o.Map.Time, lightCells(o.Map.Lights))
		g.field.setGoals(g.goalShapes(o))
		g.field.RangeBorder = nil
		g.field.SetWeatherClock(g.uiSeconds)
		g.field.Draw(g.clockMS, units, g.marks(o))
		if !wrote && d.err == nil {
			dir := d.out
			if dir == "" {
				dir = filepath.Join("reports", "uidemo", "battlecanvas")
			}
			if d.err = os.MkdirAll(dir, 0o755); d.err == nil {
				d.err = writeImagePNG(g.field.Canvas, filepath.Join(dir, d.stage+".png"))
			}
			wrote = true
		}
		// Fit a preview into dst for vmhost output.
		b := dst.Bounds()
		scale := min(float64(b.Dx())/float64(size.X), float64(b.Dy())/float64(size.Y))
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate((float64(b.Dx())-float64(size.X)*scale)/2, (float64(b.Dy())-float64(size.Y)*scale)/2)
		dst.Fill(fieldGround)
		dst.DrawImage(g.field.Canvas, op)
	}
	return nil
}
