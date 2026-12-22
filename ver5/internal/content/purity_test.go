package content

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestEngineSourceNamesNoGameContent keeps the engine and its screens free of the game's own names: no string literal in
// non-test Go code under internal/ or cmd/ may equal an id or display name from the real data bundle.
func TestEngineSourceNamesNoGameContent(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	engine := map[string]bool{"ally": true, "enemy": true, "fire": true, "water": true, "earth": true, "weapon": true, "armor": true, "accessory": true,
		"say": true, "narrate": true, "scene": true, "branch": true, "set": true, "end": true, "choice": true, "battle": true, "join": true, "grant": true}
	for k := range Statuses {
		engine[k] = true
	}
	for k := range SkillEffects {
		engine[k] = true
	}
	for k := range TraitEffects {
		engine[strings.TrimSuffix(k, ":")] = true
	}
	engine["flood"] = true   // a scene map's draw kind (scenemap.DrawFlood), also a trait id
	engine["boulder"] = true // the sound cue of the flood show's rumble, also a skill id
	engine["brace"] = true   // a scene beat's React motion (a block held overhead), also a skill id
	// Korean words the screens use as labels of engine vocabulary (statuses, the equipment tab) may coincide with data names.
	for _, w := range []string{"장비", "장소", "신속", "원시", "반격", "혼란", "봉책", "봉격", "약화", "경계", "조준", "저격", "도발", "교란", "보복", "관리", "이전"} {
		engine[w] = true
	}
	engine["계략"] = true // the command menu's tab of status skills, also a trait name
	// labels of prepared-stance statuses (events.go statusLabels) named after the trait or skill that gives them,
	// and screen headings that happen to match a name (the map panel 지도, the info tab 정보)
	for _, w := range []string{"연전", "찔러공격", "필살", "사방격", "팔방격", "격려", "반전", "침식", "지도", "정보"} {
		engine[w] = true
	}
	engine["???"] = true // the label of a title backdrop still locked, also the name shown for a masked officer
	banned := map[string]string{}
	add := func(kind, s string) {
		if s != "" && !engine[s] && len(s) > 1 {
			banned[s] = kind
		}
	}
	for id, c := range d.Characters {
		add("character", id)
		add("character name", c.Name)
	}
	for id, c := range d.Classes {
		if c.Deprecated {
			continue
		}
		add("class", id)
		add("class name", c.Name)
	}
	for id, c := range d.Equipment {
		add("equipment", id)
		add("equipment name", c.Name)
	}
	for id, c := range d.Items {
		add("item", id)
		add("item name", c.Name)
	}
	for id, c := range d.Skills {
		add("skill", id)
		add("skill name", c.Name)
	}
	for id, c := range d.Traits {
		add("trait", id)
		add("trait name", c.Name)
	}
	for id, f := range d.Factions {
		add("faction", id)
		add("faction name", f.Name)
	}
	for _, s := range d.Stages {
		add("stage", s.ID)
	}
	for _, n := range d.Nodes {
		add("node", n.ID)
	}
	for id := range d.Terrain {
		add("terrain group", id)
	}
	for _, root := range []string{"../../internal", "../../cmd"} {
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			// temporary tools and UI demo harnesses (cmd/_name, uidemo_*.go) may name the content they showcase
			if info.IsDir() && strings.HasPrefix(info.Name(), "_") {
				return filepath.SkipDir
			}
			if info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") ||
				strings.HasPrefix(info.Name(), "uidemo_") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
					if s, err := strconv.Unquote(l.Value); err == nil {
						if kind, bad := banned[s]; bad {
							t.Errorf("%s: %q is a %s of the data bundle", p, s, kind)
						}
					}
				}
				return true
			})
			return nil
		})
	}
}
