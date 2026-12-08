package content

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"testing"

	"srpg/internal/sprite"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOfficerPaletteDistinction guards officer-vs-troop and same-class-ally visual separation
// on SW idle frames so newly added classes and officers stay readable on the battlefield.
//
// Rules enforced:
//  1. Every class sprite exposes enough recolorable pixels in SW idle (faction >= 7%,
//     recolorable total >= 30% of opaque pixels) so officers can be distinguished by palette.
//  2. No officer without a unique sprite sets a Look.Palette that changes 0 pixels on its own class.
//  3. Playable ally officers sharing the same class without unique sprites stand apart from each other
//     by at least minAllyPairDeltaE (25.0).
//  4. Battle officers without unique sprites stand apart from generic troops of the same class/faction
//     by at least minTroopDiffDeltaE (30.0). Unmigrated legacy entries are tracked in
//     lowDistinctionOfficerBaseline which may only shrink.
func TestOfficerPaletteDistinction(t *testing.T) {
	const (
		minClassFactionPct    = 7.0
		minClassRecolorPct    = 30.0
		minAllyPairDeltaE     = 25.0
		minTroopDiffDeltaE    = 30.0
	)

	d, err := Load("../../assets/data")
	require.NoError(t, err)
	sheets, err := sprite.LoadDir("../../assets/sprites")
	require.NoError(t, err)

	colorsOf := func(c []string) []color.RGBA {
		b, _ := json.Marshal(c)
		out, _ := sprite.ParseColors(b)
		return out
	}

	buildPal := func(faction string, officer bool, look Look) sprite.Palette {
		p := sprite.Palette{}
		if f, ok := d.Factions[faction]; ok {
			if len(f.Colors) > 0 {
				cols := f.Colors
				if officer && len(f.OfficerColors) > 0 {
					cols = f.OfficerColors
				}
				p["faction"] = colorsOf(cols)
			}
			if officer {
				for g, c := range f.OfficerPalette {
					p[g] = colorsOf(c)
				}
			}
		}
		own := sprite.Palette{}
		for g, c := range look.Palette {
			own[g] = colorsOf(c)
		}
		return p.Merge(own)
	}

	swIdle := func(s *sprite.Sheet, p sprite.Palette) *image.RGBA {
		full := s.Render(p)
		row := 0
		for i, r := range s.Rows {
			if r == "SW" {
				row = i
				break
			}
		}
		col := 0
		if a, ok := s.Animations["idle"]; ok {
			col = a.FirstColumn
		}
		w, h := s.Cell[0], s.Cell[1]
		out := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.SetRGBA(x, y, full.RGBAAt(col*w+x, row*h+y))
			}
		}
		return out
	}

	meanDeltaE := func(a, b *image.RGBA) float64 {
		w, h := a.Bounds().Dx(), a.Bounds().Dy()
		var union int
		var sum float64
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				ca, cb := a.RGBAAt(x, y), b.RGBAAt(x, y)
				if ca.A == 0 && cb.A == 0 {
					continue
				}
				union++
				dr := float64(ca.R) - float64(cb.R)
				dg := float64(ca.G) - float64(cb.G)
				db := float64(ca.B) - float64(cb.B)
				rmean := (float64(ca.R) + float64(cb.R)) / 2.0
				sum += math.Sqrt((2+rmean/256)*dr*dr + 4*dg*dg + (2+(255-rmean)/256)*db*db)
			}
		}
		if union == 0 {
			return 0
		}
		return sum / float64(union)
	}

	hasUniqueSprite := func(c Character, class string) bool {
		weapon := ""
		for _, id := range c.Equipment {
			if e := d.Equipment[id]; e.Slot == "weapon" {
				weapon = e.Type
				break
			}
		}
		ids := []string{c.Look.Sprites[class]}
		if line := d.ClassLine(c.Class); len(line) > 0 && class == line[0] {
			ids = append(ids, c.Look.Sprite)
		}
		if weapon != "" {
			ids = append([]string{c.Look.Sprites[class+":"+weapon]}, ids...)
		}
		for _, id := range ids {
			if id != "" && sheets[id] != nil {
				return true
			}
		}
		return false
	}

	// 1. Class sprite recolorable coverage in SW idle
	recolorGroups := []string{"faction", "themeA", "themeB", "themeC", "iron", "horseSkin", "saddle"}
	checkedSpr := map[string]bool{}
	for _, cl := range d.Classes {
		if cl.Sprite == "" || checkedSpr[cl.Sprite] {
			continue
		}
		checkedSpr[cl.Sprite] = true
		s := sheets[cl.Sprite]
		if s == nil {
			continue
		}
		base := swIdle(s, sprite.Palette{})
		opaque := 0
		for y := 0; y < base.Bounds().Dy(); y++ {
			for x := 0; x < base.Bounds().Dx(); x++ {
				if base.RGBAAt(x, y).A > 0 {
					opaque++
				}
			}
		}
		probePct := func(groups []string) float64 {
			p1, p2 := sprite.Palette{}, sprite.Palette{}
			for _, g := range groups {
				p1[g] = []color.RGBA{{255, 0, 255, 255}, {0, 255, 255, 255}, {255, 255, 0, 255}}
				p2[g] = []color.RGBA{{1, 254, 1, 255}, {254, 1, 2, 255}, {2, 1, 254, 255}}
			}
			im1, im2 := swIdle(s, p1), swIdle(s, p2)
			cnt := 0
			for y := 0; y < im1.Bounds().Dy(); y++ {
				for x := 0; x < im1.Bounds().Dx(); x++ {
					if im1.RGBAAt(x, y) != im2.RGBAAt(x, y) {
						cnt++
					}
				}
			}
			return 100.0 * float64(cnt) / float64(max(1, opaque))
		}
		facPct := probePct([]string{"faction"})
		totPct := probePct(recolorGroups)
		assert.GreaterOrEqual(t, facPct, minClassFactionPct, "class sprite %s faction coverage too small", cl.Sprite)
		assert.GreaterOrEqual(t, totPct, minClassRecolorPct, "class sprite %s total recolorable coverage too small", cl.Sprite)
	}

	// 2. Dead Look.Palette check: an officer's Look.Palette must actually change pixels on its own class
	deadPaletteBaseline := map[string]bool{
		"caoren": true, // guards with horseSkin+saddle (inherited from mounted concept)
	}
	for id, c := range d.Characters {
		if c.Template || len(c.Look.Palette) == 0 || hasUniqueSprite(c, c.Class) {
			continue
		}
		cl := d.Classes[c.Class]
		s := sheets[cl.Sprite]
		if s == nil {
			continue
		}
		fac := c.Look.Faction
		if fac == "" {
			fac = "shu"
		}
		base := swIdle(s, buildPal(fac, true, Look{}))
		withPal := swIdle(s, buildPal(fac, true, c.Look))
		if meanDeltaE(base, withPal) == 0 {
			if !deadPaletteBaseline[id] {
				t.Errorf("officer %s (%s, class %s) has Look.Palette %v that changes 0 pixels in SW idle", id, c.Name, c.Class, c.Look.Palette)
			}
		} else if deadPaletteBaseline[id] {
			t.Errorf("officer %s is now fixed; remove from deadPaletteBaseline", id)
		}
	}

	// 3. Playable Shu officers sharing a class without unique sprites must stand apart from each other
	byClass := map[string][]string{}
	for id, c := range d.Characters {
		if c.Template || !c.Playable || hasUniqueSprite(c, c.Class) {
			continue
		}
		byClass[c.Class] = append(byClass[c.Class], id)
	}
	for cls, ids := range byClass {
		sort.Strings(ids)
		s := sheets[d.Classes[cls].Sprite]
		if s == nil || len(ids) < 2 {
			continue
		}
		imgs := make([]*image.RGBA, len(ids))
		for i, id := range ids {
			imgs[i] = swIdle(s, buildPal("shu", true, d.Characters[id].Look))
		}
		for i := 0; i < len(ids); i++ {
			for j := i + 1; j < len(ids); j++ {
				de := meanDeltaE(imgs[i], imgs[j])
				assert.GreaterOrEqual(t, de, minAllyPairDeltaE,
					"playable %s officers %s and %s are too similar (Mean dE=%.1f < %.1f)",
					cls, ids[i], ids[j], de, minAllyPairDeltaE)
			}
		}
	}

	// 4. Battle officers without unique sprites must stand apart from generic troops (OnlyShrink baseline)
	type battleApp struct {
		cid, fac, cls string
	}
	seen := map[battleApp]bool{}
	for _, st := range d.Stages {
		add := func(sp Spawn) {
			c, ok := d.Characters[sp.Character]
			if !ok || c.Template {
				return
			}
			f := sp.Faction
			if f == "" {
				f = st.Faction
			}
			if f == "" {
				f = c.Look.Faction
			}
			cls := sp.Class
			if cls == "" {
				cls = c.Class
			}
			if f == "" || d.Classes[cls].Sprite == "" {
				return
			}
			seen[battleApp{sp.Character, f, cls}] = true
		}
		for _, sp := range st.Party {
			add(sp)
		}
		for _, sp := range st.Enemies {
			add(sp)
		}
		for _, ev := range st.Events {
			for _, a := range ev.Do {
				for _, sp := range a.Spawns {
					add(sp)
				}
			}
		}
	}

	var lowKeys []string
	for app := range seen {
		c := d.Characters[app.cid]
		if hasUniqueSprite(c, app.cls) {
			continue
		}
		s := sheets[d.Classes[app.cls].Sprite]
		if s == nil {
			continue
		}
		troopImg := swIdle(s, buildPal(app.fac, false, Look{}))
		offImg := swIdle(s, buildPal(app.fac, true, c.Look))
		de := meanDeltaE(troopImg, offImg)
		if de < minTroopDiffDeltaE {
			lowKeys = append(lowKeys, fmt.Sprintf("%s|%s|%s", app.cid, app.fac, app.cls))
		}
	}
	sort.Strings(lowKeys)

	var unexpected []string
	lowSet := map[string]bool{}
	for _, k := range lowKeys {
		lowSet[k] = true
		if !lowDistinctionOfficerBaseline[k] {
			unexpected = append(unexpected, k)
		}
	}
	var stale []string
	for k := range lowDistinctionOfficerBaseline {
		if !lowSet[k] {
			stale = append(stale, k)
		}
	}
	sort.Strings(stale)
	assert.Empty(t, unexpected, "new battle officers below Mean dE %.0f vs generic troop (give them Look.Palette or faction OfficerColors)", minTroopDiffDeltaE)
	assert.Empty(t, stale, "legacy officers now pass Mean dE %.0f; remove them from lowDistinctionOfficerBaseline", minTroopDiffDeltaE)
}

// Legacy battle officer appearances still below Mean dE 30 vs generic troop.
// This list may only shrink; newly added officers must pass without being added here.
var lowDistinctionOfficerBaseline = map[string]bool{
	"caihe|jing|guards":                 true,
	"caihe|masked|guards":               true,
	"caimao|jing|guards":                true,
	"caizhong|jing|repeating_crossbow":  true,
	"caizhong|masked|repeating_crossbow": true,
	"chendao|han|guards":                true,
	"chengpu|wu|royal_guard":            true,
	"chensun|jing|repeating_crossbow":   true,
	"fangong|gongsun|fist_saint":        true,
	"fangyue|yuan|royal_guard":          true,
	"gaoshun|han|chariot":               true,
	"kongrong|han|diplomat":             true,
	"kuaiqi|wei|strategist":             true,
	"leiting|barbarian|horse_archer":    true,
	"liuqi|liuqi|guards":                true,
	"taoqian|han|guards":                true,
	"yuanshu|yuan|guards":               true,
	"zhangwu|jing|royal_guard":          true,
	"zhangyun|jing|guards":              true,
	"zhugexuan|han|minister":            true,
	"zhujun|han|guards":                 true,
	"zoujing|han|guards":                true,
	"zumao|wu|royal_guard":              true,
}
