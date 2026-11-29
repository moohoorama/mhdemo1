package gui

import (
	"srpg/internal/content"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

// sceneEnv is what scenes.Check needs of the game: the sheets by id, the props by name, and the sheet each cast
// member stands in (the pick, then its look's and class's scene sheets, then its battle sheets).
func sceneEnv(d *content.Data, sheet func(id string) *sprite.Sheet, prop func(name string) bool) scenes.Env {
	names := nameIndex(d)
	return scenes.Env{
		Data:   d,
		Sprite: func(id string) bool { return sheet(id) != nil },
		Prop:   prop,
		Motion: func(key, pick, motion string) bool {
			c := d.Characters[names[scenes.Base(key)]]
			class := d.Classes[c.Class]
			for _, id := range []string{pick, c.Look.Scene, class.Scene, c.Look.Sprites[c.Class], c.Look.Sprite, class.Sprite} {
				if sh := sheet(id); id != "" && sh != nil {
					return sh.Animations[motion].Frames > 0
				}
			}
			return false
		},
	}
}

// checkScene is what is wrong with a scene, by the game's own data and pictures.
func (g *Game) checkScene(def *scenes.Scene) []string {
	return scenes.Check(def, sceneEnv(g.S.Data, g.assets.Lib.Sheet, func(name string) bool {
		_, ok := g.assets.Props[name]
		return ok
	}))
}
