package sprite

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRetiredSpritesStayGone keeps rejected dots from coming back: neither the sheet nor what it could be built
// from may be in the tree. A rider thrown from the saddle goes down in a foot soldier's sheet instead.
func TestRetiredSpritesStayGone(t *testing.T) {
	for _, id := range []string{"fallen_royal_guard"} {
		for _, p := range []string{filepath.Join(sprites, id+".spr"), filepath.Join("../../tools/doteditor/units", id+".yaml"),
			filepath.Join("../../tools/doteditor/heroes", id), filepath.Join("testdata/units", id+".png")} {
			if _, err := os.Stat(p); err == nil {
				t.Errorf("%s: %s was rejected and removed", p, id)
			}
		}
	}
}
