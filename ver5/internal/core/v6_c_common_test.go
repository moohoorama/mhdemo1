
package core

// 영역 C(반격·격퇴·연쇄·상태) 테스트의 도우미. 기대값은 testdata/v6/expected-C.json, 사례 표는
// docs/ver6/tests-C.md에 있다. 실행:
//   go test -tags v6c ./internal/core -run 'TestV6C_' -v

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6cSt is a status as the cases write it: [turns left, value], [0, 0] when the unit does not carry it.
func v6cSt(h *v6H, id, name string) []int {
	h.t.Helper()
	st := h.statusOf(id, name)
	return []int{st.Turns, st.Value}
}

// v6cStatuses compares every status the expect object names on the unit.
func v6cStatuses(t *testing.T, h *v6H, id string, want v6X) {
	t.Helper()
	for _, name := range want.Keys() {
		assert.Equal(t, want.Ints(name), v6cSt(h, id, name), "%s %s", id, name)
	}
}

// v6cLanded asserts that every blow landed and returns them.
func v6cLanded(t *testing.T, bs []v6Blow) []v6Blow {
	t.Helper()
	for _, b := range bs {
		require.True(t, b.Hit, "a pinned blow landed: %+v", b)
	}
	return bs
}

// v6cAt100 checks the table value a case writes next to a coefficient: floor(100 × k).
func v6cAt100(t *testing.T, k float64, at100 int) {
	t.Helper()
	assert.Equal(t, at100, v6Floor(100, k), "the table at base 100 for K %.2f", k)
}

// v6cKs checks the blows against the coefficients ks on base B, with their table values.
func v6cKs(t *testing.T, bs []v6Blow, B float64, ks []float64, at100 []int) {
	t.Helper()
	require.Len(t, at100, len(ks), "at100 matches the coefficients")
	require.Len(t, bs, len(ks), "blows %+v", bs)
	for i, k := range ks {
		v6cAt100(t, k, at100[i])
		assert.Equal(t, v6Floor(B, k), bs[i].Damage, "blow %d (K %.2f, B %.1f)", i+1, k, B)
	}
}

// v6cBulwark is the damage left of an unrounded blow d on a unit of full strength maxHP with 철갑 share k
// (0.2절: the part above the share is halved, the floor comes last).
func v6cBulwark(d float64, maxHP int, k float64) int {
	if limit := float64(maxHP) * k; d > limit {
		d = limit + (d-limit)/2
	}
	return int(math.Floor(d + 1e-9))
}

// v6cStruck are the units actor struck in r, each once, in the order first struck.
func v6cStruck(r Result, actor string) []string {
	var out []string
	seen := map[string]bool{}
	for _, b := range v6Blows(r) {
		if b.Actor == actor && !seen[b.Target] {
			seen[b.Target] = true
			out = append(out, b.Target)
		}
	}
	return out
}

// v6cKiller is the unit whose blow felled id in r: the actor of the last damage on it before its retreat.
func v6cKiller(r Result, id string) string {
	killer := ""
	for _, ev := range r.Events {
		switch {
		case ev.Kind == "damage" && ev.Target == id && ev.Actor != id:
			killer = ev.Actor
		case ev.Kind == "retreat" && ev.Actor == id:
			return killer
		}
	}
	return ""
}

// v6cSource sets who put an ailment on the unit (a burn that kills credits its source, as an attack would).
func v6cSource(h *v6H, id, name, source string) {
	h.t.Helper()
	u := h.unit(id)
	st := u.Status[name]
	st.Source = source
	u.Status[name] = st
}
