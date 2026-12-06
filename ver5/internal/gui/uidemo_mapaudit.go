package gui

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenes"
)

func init() { demos["mapaudit"] = demoMapAudit }

// demoMapAudit renders every explore area (with Hero + all NPCs) and every scenario scene (with all Cast + Extras)
// matching the comma-separated chapter prefixes in -stage (e.g. "28v,29v,30v,31v,32v,33v,34v") at exact 1x full-map
// scale on frame 1, writing one PNG per map into -out.
func demoMapAudit(d *Demo) error {
	g := d.g
	prefixes := strings.Split(d.stage, ",")
	for i := range prefixes {
		prefixes[i] = strings.TrimSpace(prefixes[i])
	}
	matchesExplore := func(id string) bool {
		for _, p := range prefixes {
			if p != "" && strings.HasPrefix(id, "explore"+p) {
				return true
			}
		}
		return false
	}
	matchesScene := func(id string) bool {
		for _, p := range prefixes {
			if p != "" && strings.HasPrefix(id, "c"+p+"-") {
				return true
			}
		}
		return false
	}

	type auditJob struct {
		file string
		def  *scenes.Scene
	}
	var jobs []auditJob

	// 1. Explore areas
	expIDs := make([]string, 0, len(g.S.Data.Explores))
	for id := range g.S.Data.Explores {
		if matchesExplore(id) {
			expIDs = append(expIDs, id)
		}
	}
	sort.Strings(expIDs)
	atCell := func(t [2]int) []float64 { u, v := smallTile(t).cell(); return []float64{u, v} }
	for _, eid := range expIDs {
		ef := g.S.Data.Explores[eid]
		heroID := ef.Hero
		if heroID == "" {
			heroID = "liubei"
		}
		heroName := heroID
		if ch, ok := g.S.Data.Characters[heroID]; ok {
			heroName = ch.Name
		}
		areaIDs := make([]string, 0, len(ef.Areas))
		for aid := range ef.Areas {
			areaIDs = append(areaIDs, aid)
		}
		sort.Strings(areaIDs)
		for _, aid := range areaIDs {
			a := ef.Areas[aid]
			if g.mapArt(a.Map) == nil {
				continue
			}
			def := &scenes.Scene{
				ID:    "audit-explore:" + eid + ":" + aid,
				Map:   a.Map,
				Grass: a.Grass,
				Snow:  a.Snow,
				Cast:  map[string]scenes.Actor{},
			}
			heroAt := a.At
			heroFace := "SE"
			if aid == ef.Start.Area {
				heroAt = ef.Start.At
				if ef.Start.Face != "" {
					heroFace = ef.Start.Face
				}
			}
			def.Cast[heroName] = scenes.Actor{At: atCell(heroAt), Face: heroFace}
			pkeys := make([]string, 0, len(a.People))
			for pk := range a.People {
				pkeys = append(pkeys, pk)
			}
			sort.Strings(pkeys)
			for _, pk := range pkeys {
				if strings.Contains(pk, "@post") {
					continue
				}
				p := a.People[pk]
				key := content.PersonName(pk)
				if strings.Contains(pk, "#") {
					key = pk
				}
				def.Cast[key] = scenes.Actor{
					At:      atCell(p.At),
					Face:    p.Face,
					Faction: p.Faction,
					Sprite:  p.Sprite,
					Pose:    p.Pose,
				}
			}
			jobs = append(jobs, auditJob{
				file: fmt.Sprintf("explore_%s_%s.png", eid, aid),
				def:  def,
			})
		}
	}

	// 2. Scenario scenes (frame 1)
	sceneIDs := make([]string, 0, len(g.scenes.Scenes))
	for sid := range g.scenes.Scenes {
		if matchesScene(sid) {
			sceneIDs = append(sceneIDs, sid)
		}
	}
	sort.Strings(sceneIDs)
	for _, sid := range sceneIDs {
		sc := g.scenes.Scenes[sid]
		if sc == nil || g.mapArt(sc.Map) == nil {
			continue
		}
		jobs = append(jobs, auditJob{
			file: fmt.Sprintf("scene_%s.png", sid),
			def:  sc,
		})
	}

	outDir := d.out
	if outDir == "" {
		outDir = filepath.Join("reports", "uidemo", "mapaudit")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	g.S.Screen = "mapaudit"
	next := 0
	d.replace = true
	d.overlay = func(dst *ebiten.Image) {
		dst.Fill(color.Black)
		if next >= len(jobs) {
			d.err = ebiten.Termination
			return
		}
		if d.err != nil {
			return
		}
		j := jobs[next]
		g.openScene(j.def)
		g.scene.fade = 0
		s, f := g.scene, g.field
		actors := make([]*unitVis, 0, len(s.actors))
		for _, v := range s.actors {
			actors = append(actors, v)
		}
		f.setGoals(nil)
		f.Draw(g.clockMS, actors, nil)
		b := f.Canvas.Bounds()
		img := ebiten.NewImage(b.Dx(), b.Dy())
		img.Fill(color.NRGBA{24, 22, 20, 255})
		img.DrawImage(f.Canvas, nil)
		for _, p := range s.props {
			pr, ok := g.assets.Props[p.art()]
			u, v, shown := p.at(s)
			if !ok || !shown {
				continue
			}
			x, y := f.Center(u, v)
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(math.Round(x-pr.PivotX), math.Round(y-pr.PivotY))
			img.DrawImage(pr.Image, op)
		}
		if err := writeImagePNG(img, filepath.Join(outDir, j.file)); err != nil {
			d.err = err
			return
		}
		next++
	}
	return nil
}
