
package core

// 영역 A(확률·피해 계수) 테스트의 공용 도우미. 기대 수치는 testdata/v6/expected-A.json에만 있다.
// 실행: go test -tags v6a ./internal/core -run 'TestV6A_' -v

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6aDuel places a (its side as given, ally by default) and the enemy d, and pins the clean exchange
// (every blow lands, no critical or double but a certain one).
func v6aDuel(t *testing.T, a, d v6Unit) *v6H {
	t.Helper()
	h := v6Arena(t)
	h.place("a", a)
	d.Side = "enemy"
	h.place("d", d)
	h.sure()
	return h
}

// v6aLanded are actor's blows at target in r; every one of them landed (the hit roll is pinned).
func v6aLanded(t *testing.T, h *v6H, r Result, actor, target string) []v6Blow {
	t.Helper()
	bs := h.blows(r, actor, target)
	for _, b := range bs {
		require.True(t, b.Hit, "a pinned hit landed: %+v", b)
	}
	return bs
}

// v6aK checks one damage coefficient of the case: name_k against its table value name_at100 (floor(100×K),
// the file's own arithmetic) and the blow's damage against floor(B×K).
func v6aK(t *testing.T, x v6X, name string, B float64, got int) {
	t.Helper()
	k := x.Float(name + "_k")
	assert.Equal(t, x.Int(name+"_at100"), v6Floor(100, k), "%s.%s: the table at base 100", x.path, name)
	assert.Equal(t, v6Floor(B, k), got, "%s.%s: floor(B %.3f × K %v)", x.path, name, B, k)
}

// v6aCoeff checks a battle stat: name_coeff against its table value name_at100 and the stat against
// floor(base × coefficient) (rules-traits.md 0.8).
func v6aCoeff(t *testing.T, x v6X, name string, base, got int) {
	t.Helper()
	k := x.Float(name + "_coeff")
	assert.Equal(t, x.Int(name+"_at100"), v6Floor(100, k), "%s.%s: the table at base 100", x.path, name)
	assert.Equal(t, v6Floor(float64(base), k), got, "%s.%s: floor(%d × %v)", x.path, name, base, k)
}

// v6aResult casts skill from a at target with spell points to spare.
func v6aResult(t *testing.T, h *v6H, a, skill, target string) Result {
	t.Helper()
	h.setMP(a, 200)
	return h.skill(a, skill, target)
}

// v6aCast casts skill from a at target with spell points to spare and returns a's blows at target.
func v6aCast(t *testing.T, h *v6H, a, skill, target string) []v6Blow {
	t.Helper()
	return h.blows(v6aResult(t, h, a, skill, target), a, target)
}

// v6aOne is the single blow in bs.
func v6aOne(t *testing.T, bs []v6Blow) v6Blow {
	t.Helper()
	require.Len(t, bs, 1, "one blow: %+v", bs)
	return bs[0]
}

// v6aStats are the battle stats of id measured on a fork that strip changed (the base a coefficient
// multiplies when strip takes the traits and statuses under test away).
func v6aStats(h *v6H, id string, strip func(f *v6H)) Stats {
	f := h.fork()
	if strip != nil {
		strip(f)
	}
	return f.stats(id)
}
