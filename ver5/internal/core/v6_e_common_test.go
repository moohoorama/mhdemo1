
package core

// 영역 E(부관·장비·학습 경로 특성) 공통 도우미. 기대값은 testdata/v6/expected-E.json, 사례 표는
// docs/ver6/tests-E.md에 있다. 실행:
//   go test -tags v6e ./internal/core -run 'TestV6E_' -v

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6eTen are attributes low enough that a deputy blends nothing in.
var v6eTen = [6]int{10, 10, 10, 10, 10, 10}

// v6ePrep runs commands the way the preparation screen does (equip, unequip, deputy): the arena's battle is
// paused for them (phase "scenario" on the arena's battle node, as before a sortie) and resumed after. It
// returns each command's refusal, nil where it went through.
func v6ePrep(h *v6H, cs ...Command) []error {
	h.t.Helper()
	h.e.state.Phase = "scenario"
	defer func() { h.e.state.Phase = "battle" }()
	out := make([]error, len(cs))
	for i, c := range cs {
		_, out[i] = h.try(c)
	}
	return out
}

// v6eStock puts pieces of equipment into the party's warehouse for v6ePrep's equip commands.
func v6eStock(h *v6H, items ...string) {
	h.t.Helper()
	if h.e.state.Warehouse == nil {
		h.e.state.Warehouse = map[string]int{}
	}
	for _, id := range items {
		h.needEquip(id)
		h.e.state.Warehouse[id]++
	}
}

// v6eBeans sets how many of the party's pouch item (콩) the player's units can eat.
func v6eBeans(h *v6H, n int) {
	if h.e.state.Inventory == nil {
		h.e.state.Inventory = map[string]int{}
	}
	h.e.state.Inventory[h.e.data.Rules.PouchItem] = n
}

// v6eBare makes this arena's pieces give no traits (their bonuses stay): the control on which a K term or a
// stat scale from an equipment trait is measured. Each test has its own data, so nothing leaks.
func v6eBare(h *v6H, ids ...string) {
	h.t.Helper()
	for _, id := range ids {
		eq := h.needEquip(id)
		eq.Traits = nil
		h.e.data.Equipment[id] = eq
	}
}

// v6eAttrs are the six attributes the unit's officer fights with, its deputy blended in, as the formation
// screen shows them (Engine.DeputyStats, whole numbers).
func v6eAttrs(h *v6H, id string) [6]int {
	h.t.Helper()
	_, a, err := h.e.DeputyStats(id, h.char(id).Deputy)
	require.NoError(h.t, err)
	return a
}

// v6eSix turns an expected list of six into an attribute array.
func v6eSix(t testing.TB, xs []int) [6]int {
	t.Helper()
	require.Len(t, xs, 6)
	return [6]int(xs)
}

// v6eSt is a status as [turns, value] ([0, 0] when absent), the form expected files use.
func v6eSt(h *v6H, id, name string) []int {
	h.t.Helper()
	s := h.statusOf(id, name)
	return []int{s.Turns, s.Value}
}

// v6eStatuses checks every status the expected object lists for each unit: {"<unit>": {"<status>": [t, v]}}.
func v6eStatuses(t *testing.T, h *v6H, x v6X, msg string) {
	t.Helper()
	for _, id := range x.Keys() {
		u := x.Sub(id)
		for _, name := range u.Keys() {
			assert.Equal(t, u.Ints(name), v6eSt(h, id, name), "%s: %s %s", msg, id, name)
		}
	}
}

// v6eHasNone fails for each id of none the list holds.
func v6eHasNone(t *testing.T, got, none []string, msg string) {
	t.Helper()
	for _, id := range none {
		assert.NotContains(t, got, id, msg)
	}
}

// v6eRefused checks that err is a refusal carrying the code.
func v6eRefused(t *testing.T, err error, code, msg string) {
	t.Helper()
	if assert.Error(t, err, msg) {
		assert.Contains(t, err.Error(), code, msg)
	}
}

// v6eOne is the only blow actor struck at target in r.
func v6eOne(t *testing.T, h *v6H, r Result, actor, target string) v6Blow {
	t.Helper()
	bs := h.blows(r, actor, target)
	require.Len(t, bs, 1, "%s → %s: %+v", actor, target, bs)
	return bs[0]
}

// v6eHealed is the HP the target got back in r by "heal" events.
func v6eHealed(h *v6H, r Result, target string) int {
	n := 0
	for _, v := range h.heals(r, target) {
		n += v
	}
	return n
}

// v6eCeil and v6eFloorPct are a share of n rounded up (병력 비용) or down (회복).
func v6eCeil(n int, k float64) int     { return int(math.Ceil(float64(n)*k - 1e-9)) }
func v6eFloorPct(n int, k float64) int { return v6Floor(float64(n), k) }

// v6eSubset checks that every id of want is in got.
func v6eSubset(t *testing.T, got, want []string, msg string) {
	t.Helper()
	for _, id := range want {
		assert.True(t, slices.Contains(got, id), "%s: %s missing from %v", msg, id, got)
	}
}
