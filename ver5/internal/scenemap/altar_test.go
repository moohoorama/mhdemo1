package scenemap

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStepAlphanumeric(t *testing.T) {
	m := &Map{
		Ground: []string{"...................................."},
		Height: []string{"0123456789abcdefghijklmnopqrstuvwxyz"},
	}
	for i := 0; i < 36; i++ {
		assert.Equal(t, i, m.Step(i, 0), "column %d", i)
		assert.Equal(t, string(m.Height[0][i]), StepKey(i))
	}
	assert.Equal(t, 0, m.Step(-1, 0), "off grid returns 0")
	assert.Equal(t, 0, m.Step(36, 0), "off grid returns 0")
}

func TestNewCatalogAliasesLetterHeightKeys(t *testing.T) {
	index, err := os.ReadFile(filepath.Join(gfx, "index.json"))
	require.NoError(t, err)
	rulesRaw, err := os.ReadFile(filepath.Join(gfx, "scene.json"))
	require.NoError(t, err)
	var rules map[string]any
	require.NoError(t, json.Unmarshal(rulesRaw, &rules))
	heights := rules["heights"].(map[string]any)
	heights["a"] = map[string]any{"lift": 24, "faces": "altar_t3", "foot": "cfoot", "rim": "altar_rail"}
	heights["b"] = map[string]any{"lift": 32, "faces": "altar_t4", "foot": "cfoot", "rim": "altar_rail"}
	merged, err := json.Marshal(rules)
	require.NoError(t, err)

	c, err := NewCatalog(index, merged, nil)
	require.NoError(t, err)
	assert.Equal(t, 24, c.Rules.Heights["a"].Lift)
	assert.Equal(t, 24, c.Rules.Heights["10"].Lift, "numeric alias for gui callers")
	assert.Equal(t, 32, c.Rules.Heights["b"].Lift)
	assert.Equal(t, 32, c.Rules.Heights["11"].Lift, "numeric alias for gui callers")
	h, ok := c.Rules.Height(10)
	require.True(t, ok)
	assert.Equal(t, 24, h.Lift)
}

func TestConcentricFourTierAltar(t *testing.T) {
	c, err := LoadCatalog(gfx)
	require.NoError(t, err)

	// Load the generated altar manifest so real sprite sizes, pivots, and height rules are tested end-to-end.
	manifestPath := filepath.Join("..", "..", "..", "assets_candidate", "tiles", "altar_manifest.json")
	raw, err := os.ReadFile(manifestPath)
	require.NoError(t, err)
	var manifest struct {
		Sprites map[string]struct {
			Size  [2]int `json:"size"`
			Pivot [2]int `json:"pivot"`
			Layer string `json:"layer"`
		} `json:"sprites"`
		Heights map[string]HeightRule `json:"heights"`
	}
	require.NoError(t, json.Unmarshal(raw, &manifest))
	for name, sp := range manifest.Sprites {
		c.Sprites[name] = Sprite{
			Sheet:    "extra",
			Rect:     [4]int{0, 0, sp.Size[0], sp.Size[1]},
			Pivot:    sp.Pivot,
			Ground:   sp.Layer == "ground",
			NoShadow: true,
		}
	}
	for k, h := range manifest.Heights {
		c.Rules.Heights[k] = h
		if len(k) == 1 && k[0] >= 'a' && k[0] <= 'z' {
			c.Rules.Heights[strconv.Itoa(10+int(k[0]-'a'))] = h
		}
	}

	// Build an 18x18 4-tier concentric altar (0 -> 8 -> 16 -> 24 -> 32) with 2-tile-wide terraces
	// and a 2-tile-wide central imperial staircase on SW (+v) and SE (+u).
	const n = 18
	grid := make([][]byte, n)
	ground := make([]string, n)
	for v := range n {
		grid[v] = []byte(strings.Repeat("0", n))
		ground[v] = strings.Repeat("i", n)
	}
	fill := func(u0, u1, v0, v1 int, ch byte) {
		for v := v0; v <= v1; v++ {
			for u := u0; u <= u1; u++ {
				grid[v][u] = ch
			}
		}
	}
	fill(1, 16, 1, 16, '1') // Tier 1: lift 8
	fill(3, 14, 3, 14, '9') // Tier 2: lift 16 + altar_rail
	fill(5, 12, 5, 12, 'a') // Tier 3: lift 24 + altar_rail
	fill(7, 10, 7, 10, 'b') // Tier 4: lift 32 + altar_rail
	// Central SW staircase (u = 8, 9) and SE staircase (v = 8, 9)
	for _, u := range []int{8, 9} {
		grid[16][u] = 'c' // 0 -> 8
		grid[14][u] = 'd' // 8 -> 16 (opens Tier 2 rail)
		grid[12][u] = 'e' // 16 -> 24 (opens Tier 3 rail)
		grid[10][u] = 'f' // 24 -> 32 (opens Tier 4 rail)
	}
	for _, v := range []int{8, 9} {
		grid[v][16] = 'c'
		grid[v][14] = 'd'
		grid[v][12] = 'e'
		grid[v][10] = 'f'
	}
	height := make([]string, n)
	for v := range n {
		height[v] = string(grid[v])
	}

	m := &Map{
		ID:     "S_hanzhong_altar_test",
		Name:   "한중왕 등단 제단",
		Format: Format,
		Size:   [2]int{n / 2, n / 2},
		Origin: [2]int{0, 0},
		Ground: ground,
		Height: height,
	}

	assert.Empty(t, Check(m, c), "4-tier altar passes scenemap.Check")

	for turn := range 4 {
		p, err := Build(m, c, Options{Turn: turn, Decor: true})
		require.NoError(t, err, "turn %d", turn)
		require.Len(t, p.Levels, 4, "4 raised levels (8, 16, 24, 32)")
		assert.Equal(t, []int{8, 16, 24, 32}, []int{p.Levels[0].Lift, p.Levels[1].Lift, p.Levels[2].Lift, p.Levels[3].Lift})

		// Verify no standing piece on a lower tier overlaps an upper tier's top behind it.
		w := newView(m, c, turn)
		for v := w.v0; v < w.v1; v++ {
			for u := w.u0; u < w.u1; u++ {
				lift, _, _, err := w.height(w.step(u, v))
				require.NoError(t, err)
				if lift == 0 {
					continue
				}
				x, y := center(u, v)
				top := Key{
					Box:  [4]float64{float64(u), float64(v), float64(u + 1), float64(v + 1)},
					Lift: lift,
					Rect: image.Rect(x-16, y-8-lift, x+16, y+8-lift),
				}
				for _, q := range p.Pieces() {
					if q.Lift < lift && q.Rank != RankFace && q.Rect.Overlaps(top.Rect) && top.behind(q.Key) {
						t.Errorf("turn %d: %s at %v (lift %d) reaches into top of (%d,%d) (lift %d)",
							turn, q.Name, q.At, q.Lift, u, v, lift)
					}
				}
			}
		}
	}

	// Detailed geometry verification on turn 0
	p, err := Build(m, c, Options{Turn: 0})
	require.NoError(t, err)

	facesByAt := map[[2]int]Piece{}
	rimsByAt := map[[2]int][]string{}
	for _, piece := range p.Pieces() {
		switch piece.Rank {
		case RankFace:
			facesByAt[piece.At] = piece
		case RankRim:
			rimsByAt[piece.At] = append(rimsByAt[piece.At], piece.Name)
		}
	}

	// Each tier's face stands at its exact footLift and Y = y - footLift - sp.Pivot[1]
	for _, tc := range []struct {
		at       [2]int
		prefix   string
		footLift int
	}{
		{[2]int{5, 16}, "altar_t1_08_", 0},
		{[2]int{5, 14}, "altar_t2_08_", 8},
		{[2]int{5, 12}, "altar_t3_08_", 16},
		{[2]int{7, 10}, "altar_t4_08_", 24},
		{[2]int{8, 16}, "altar_step_08_", 0},
		{[2]int{8, 14}, "altar_step_08_", 8},
		{[2]int{8, 12}, "altar_step_08_", 16},
		{[2]int{8, 10}, "altar_step_08_", 24},
		{[2]int{10, 8}, "altar_step_04_", 24},
	} {
		piece, ok := facesByAt[tc.at]
		require.True(t, ok, "expected face at %v", tc.at)
		assert.True(t, strings.HasPrefix(piece.Name, tc.prefix), "at %v: got %s, want prefix %s", tc.at, piece.Name, tc.prefix)
		assert.Equal(t, tc.footLift, piece.Lift, "at %v: face stands on footLift", tc.at)
		_, y := center(tc.at[0], tc.at[1])
		sp := c.Sprites[piece.Name]
		assert.Equal(t, y-tc.footLift-sp.Pivot[1], piece.Draws[0].Y, "at %v: face Y aligned to footLift", tc.at)
	}

	// Stair tiles carry no rim, and adjacent terrace tiles flanking a stair carry only their outer rail (not toward the stair).
	for _, stair := range [][2]int{{8, 14}, {9, 14}, {8, 12}, {9, 12}, {8, 10}, {9, 10}} {
		assert.Empty(t, rimsByAt[stair], "stair tile %v has no rim", stair)
	}
	assert.NotEmpty(t, rimsByAt[[2]int{7, 10}], "Tier 4 tile flanking SW stair keeps its sw rim")
	for _, rname := range rimsByAt[[2]int{7, 10}] {
		assert.False(t, strings.Contains(rname, "_se_"), "Tier 4 tile (7,10) omits se rim toward flush stair (8,10)")
	}
}

func TestPondDeckUnchanged(t *testing.T) {
	m, c := load(t, "S_pond_deck")
	p, err := Build(m, c, Options{Turn: 0})
	require.NoError(t, err)
	require.Len(t, p.Levels, 2, "steps at 8 and deck at 16")
	assert.Equal(t, 8, p.Levels[0].Lift)
	assert.Equal(t, 16, p.Levels[1].Lift)

	// Deck tiles directly behind the two step tiles (u=6,7, v=7) must omit both pdeck face and sw prail toward step '6'.
	for _, u := range []int{6, 7} {
		for _, piece := range p.Pieces() {
			if piece.At == [2]int{u, 7} {
				assert.False(t, strings.HasPrefix(piece.Name, "pdeck_"), "deck tile (%d,7) omits face toward step", u)
				assert.False(t, strings.HasPrefix(piece.Name, "prail_sw_"), "deck tile (%d,7) omits sw rail toward step", u)
			}
		}
	}
	// Step tiles at (u=6,7, v=8) stand at Lift 0 with pstep face.
	foundSteps := 0
	for _, piece := range p.Solid {
		if piece.Rank == RankFace && strings.HasPrefix(piece.Name, "pstep_") {
			foundSteps++
		}
	}
	assert.Equal(t, 2, foundSteps)
}
