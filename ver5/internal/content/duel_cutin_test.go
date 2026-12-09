package content

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDuelCutInPortraitsExist ensures every officer (and every Later portrait / class fallback
// portrait they can use) appearing in any stage's Duels has a dedicated widescreen cut-in JPEG
// at assets/graphics/portraits/cutin/<key>.jpg. When adding a new duel, generate cut-in art only
// for keys this test reports missing.
func TestDuelCutInPortraitsExist(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)

	cutinDir := filepath.Join("..", "..", "assets", "graphics", "portraits", "cutin")
	needed := map[string][]string{} // portrait key -> stages/officers referencing it

	add := func(portrait, ref string) {
		if portrait == "" {
			return
		}
		needed[portrait] = append(needed[portrait], ref)
	}

	for _, st := range d.Stages {
		for _, duel := range st.Duels {
			for _, id := range []string{duel.Ally, duel.Enemy} {
				if id == "" {
					continue
				}
				c, ok := d.Characters[id]
				if !ok || c.Look.NoPortrait {
					continue
				}
				ref := fmt.Sprintf("%s:%s(%s)", st.ID, id, c.Name)
				if c.Look.Portrait != "" {
					add(c.Look.Portrait, ref)
				} else if cls, ok := d.Classes[c.Class]; ok && cls.Portrait != "" {
					add(cls.Portrait, ref)
				}
				for _, later := range c.Look.Later {
					if later.Portrait != "" {
						add(later.Portrait, ref)
					}
				}
			}
		}
	}

	keys := make([]string, 0, len(needed))
	for k := range needed {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var missing []string
	for _, k := range keys {
		path := filepath.Join(cutinDir, k+".jpg")
		if _, err := os.Stat(path); err != nil {
			missing = append(missing, fmt.Sprintf("%s (e.g. %s)", k, needed[k][0]))
		}
	}
	if len(missing) > 0 {
		t.Errorf("missing duel cut-in JPEG(s) under assets/graphics/portraits/cutin/ (%d):\n  %s",
			len(missing), joinLines(missing))
	}
}

func joinLines(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += "\n  "
		}
		out += s
	}
	return out
}
