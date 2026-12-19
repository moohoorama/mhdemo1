
package core

// 영역 D(책략·사거리·지형·이동) 도우미. 기대값은 testdata/v6/expected-D.json, 사례 표는 docs/ver6/tests-D.md.
// 하네스(v6harness_test.go)의 명령·래퍼만 쓰고, 이동 비용·지형 배율은 엔진이 화면에 내보내는 공개 API
// (StepCost·Terrain)로만 읽는다. 사거리·이동 범위는 fork에서 명령을 시도해 거부 여부로 잰다.

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// v6dElementSpells are the attack spells of the three element rows of the spell table (ver6_concept.md §6):
// basic, spread (cross), spread 2 (terrain), scheme, and the two top spells.
var v6dElementSpells = []string{
	"scorch", "fire_array", "terrain_fire", "blaze", "inferno", "fire_dragon",
	"torrent", "water_array", "terrain_water", "rapids", "tsunami", "water_dragon",
	"rockfall", "earthquake", "terrain_earth", "landslide", "boulder", "earth_dragon",
}

// v6dSkillsAmong is the skills of among the unit can pick now, in among's order.
func v6dSkillsAmong(h *v6H, id string, among []string) []string {
	have := h.skillsOf(id)
	var out []string
	for _, s := range among {
		if slices.Contains(have, s) {
			out = append(out, s)
		}
	}
	return out
}

// v6dCan tells whether a command would be accepted now, trying it on a fork.
func v6dCan(h *v6H, c Command) bool {
	f := h.fork()
	_, err := f.try(c)
	return err == nil
}
func v6dCanAttack(h *v6H, a, v string) bool {
	return v6dCan(h, Command{Kind: "attack", Actor: a, Target: v})
}
func v6dCanCast(h *v6H, a, skill, v string) bool {
	h.needSkill(skill)
	return v6dCan(h, Command{Kind: "skill", Actor: a, Skill: skill, Target: v})
}
func v6dCanMove(h *v6H, id string, x, y int) bool {
	return v6dCan(h, Command{Kind: "move", Actor: id, X: x, Y: y})
}

// v6dFarthest is how many cells along (dx, dy) the unit can walk to and stop now: the largest k whose cell
// (x+k·dx, y+k·dy) a move command accepts. On open plain it is the unit's movement points.
func v6dFarthest(h *v6H, id string, dx, dy int) int {
	u := h.unit(id)
	best := 0
	for k := 1; k < v6Width+v6Height; k++ {
		x, y := u.X+dx*k, u.Y+dy*k
		if x < 0 || y < 0 || x >= v6Width || y >= v6Height {
			break
		}
		if v6dCanMove(h, id, x, y) {
			best = k
		}
	}
	return best
}

// v6dStatus is a status as [turns, value], [0, 0] when the unit has none.
func v6dStatus(h *v6H, id, name string) []int {
	st := h.statusOf(id, name)
	return []int{st.Turns, st.Value}
}

// v6dFill sets every cell of the rectangle (x0, y0)–(x1, y1) to cell.
func v6dFill(h *v6H, x0, y0, x1, y1 int, cell string) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			h.ground(x, y, cell)
		}
	}
}

// v6dFactor is the terrain factor of the cell to the unit with its own traits (engine API Terrain, the value
// the battle screen shows); v6dStepCost the steps that cell costs it (engine API StepCost).
func v6dFactor(h *v6H, id string, x, y int) float64 {
	h.t.Helper()
	t, ok := h.e.Terrain(id, x, y)
	if !ok {
		h.t.Fatalf("no unit %s", id)
	}
	return t.Factor
}
func v6dStepCost(h *v6H, id string, x, y int) int {
	h.t.Helper()
	return h.e.StepCost(id, x, y)
}

// v6dOne is the one blow a struck v with in r, which must have landed.
func v6dOne(t *testing.T, h *v6H, r Result, a, v string) v6Blow {
	t.Helper()
	bs := h.blows(r, a, v)
	require.Len(t, bs, 1, "%s strikes %s once: %+v", a, v, bs)
	return bs[0]
}

// v6dSum is the damage of the blows.
func v6dSum(bs []v6Blow) int {
	n := 0
	for _, b := range bs {
		n += b.Damage
	}
	return n
}
