package core

// 보충 영역 X2: 재기·격려가 닿는 "주 대상 첫 타". 재기 누적과 화면의 "재기 +N%" 값은 엔진 관찰(Observe의 UnitView,
// ComebackPercent — cli·gui가 함께 쓴다)에 실린다(P-430 — 글자 자체는 gui·cli 안쪽이라 core에서 보지 못한다, D-533),
// 칸에 쓴 지형 책략(방화·수몰)의 예측은 그 칸에 선 유닛의 재기·격려 몫을 넣어 실제 첫 타와 같다(P-431, D-523·D-643).
// 기대값은 expected-X.json에서만 읽는다.

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6x2View is the unit as the screens read it: its entry in the engine's Observation.
func v6x2View(h *v6H, id string) UnitView {
	h.t.Helper()
	for _, v := range h.e.Observe().UnitViews {
		if v.ID == id {
			return v
		}
	}
	h.t.Fatalf("no unit view %s", id)
	return UnitView{}
}

// v6x2Preview is the forecast the screen shows before the command.
func v6x2Preview(h *v6H, c Command) Preview {
	h.t.Helper()
	p, err := h.e.Preview(c)
	if err != nil {
		h.t.Fatalf("preview %+v: %v", c, err)
	}
	return p
}

// v6x2Stock puts n of an item in the party's stock; v6x2Item has a use it on v.
func v6x2Stock(h *v6H, item string, n int) {
	if h.e.state.Inventory == nil {
		h.e.state.Inventory = map[string]int{}
	}
	h.e.state.Inventory[item] = n
}
func v6x2Item(h *v6H, a, v, item string) Result {
	h.t.Helper()
	return h.do(Command{Kind: "item", Actor: a, Target: v, Item: item})
}

// v6x2Struck is the one landed blow of a spell's caster on v.
func v6x2Struck(t *testing.T, h *v6H, r Result, a, v string) v6Blow {
	t.Helper()
	bs := h.blows(r, a, v)
	require.Len(t, bs, 1, "%s → %s: %+v", a, v, bs)
	require.True(t, bs[0].Hit, "%+v", bs[0])
	return bs[0]
}

func TestV6X_ComebackView(t *testing.T) {
	t.Run("X-comeback-1", func(t *testing.T) {
		x := v6Expect(t, "X-comeback-1")
		bean, capped, after := x.Sub("bean"), x.Sub("cap"), x.Sub("after_attack")
		assert.Equal(t, bean.Int("pct_at4000"), v6Floor(100, math.Min(1, float64(bean.Int("comeback"))/4000)), "표 값: 4,000 중 800")

		h := v6Arena(t)
		h.place("T", v6Unit{Class: "bandit", Stats: [6]int{50, 50, 50, 50, 50, 100}, X: 5, Y: 6, Traits: []string{"comeback"}})
		h.place("S", v6Unit{X: 4, Y: 6})
		h.place("S2", v6Unit{X: 5, Y: 5})
		h.place("d", v6x2Foe(6, 6))
		h.sure()
		v6x2Stock(h, "bean", 1)
		v6x2Stock(h, "rice", 1)
		full := h.maxHP("T")
		require.Greater(t, full, bean.Int("lost"))
		require.Equal(t, 0, v6x2View(h, "T").Comeback, "준비: 누적 없음")

		h.setHP("T", full-bean.Int("lost"))
		v6x2Item(h, "S", "T", "bean")
		v := v6x2View(h, "T")
		assert.Equal(t, full, v.Stats.MaxHP, "보기의 최대 병력")
		assert.Equal(t, bean.Int("comeback"), v.Comeback, "보기의 재기 누적 = 실제 회복")
		assert.Equal(t, v6Floor(100, math.Min(1, float64(bean.Int("comeback"))/float64(full))), v.ComebackPercent(),
			"화면의 재기 +N%: floor(100 × min(1, 누적/최대))")

		h.setHP("T", 1)
		v6x2Item(h, "S2", "T", "rice")
		v = v6x2View(h, "T")
		assert.Equal(t, capped.Bool("at_max"), v.Comeback == v.Stats.MaxHP, "누적 %d / 최대 %d: 최대 병력에서 멈춘다", v.Comeback, v.Stats.MaxHP)
		assert.Equal(t, capped.Int("pct"), v.ComebackPercent(), "화면의 재기 +100%(상한)")

		h.attack("T", "d")
		v = v6x2View(h, "T")
		assert.Equal(t, after.Int("comeback"), v.Comeback, "명령한 공격이 시작되면 전부 꺼내 0")
		assert.Equal(t, after.Int("pct"), v.ComebackPercent(), "표시 없음")
	})
}

func TestV6X_CellAim(t *testing.T) {
	t.Run("X-encourage-1", func(t *testing.T) {
		x := v6Expect(t, "X-encourage-1")
		v6x2At100(t, x.Float("d_k"), x.Int("d_at100"))
		v6x2At100(t, x.Float("d2_k"), x.Int("d2_at100"))
		assert.InDelta(t, x.Float("d_k"), 1+x.Float("share"), 1e-9)
		strip := func(f *v6H) { f.unstatus("s", "encourage") }
		for _, how := range []string{"cell", "unit"} {
			h := v6Arena(t)
			h.place("s", v6Unit{Class: "scholar", X: 2, Y: 6, Traits: []string{"fire", "spread", "spread_2"}})
			h.place("d", v6x2Foe(4, 6))
			h.place("d2", v6x2Foe(5, 6))
			h.setMP("s", 80)
			h.sure()
			h.status("s", "encourage", 1, 20) // 격려 상태: 값 = round(0.2 × 100) (D-642)
			Bd := h.baseWithout("s", "d", "terrain_fire", strip)
			Bd2 := h.baseWithout("s", "d2", "terrain_fire", strip)
			c := Command{Kind: "skill", Actor: "s", Skill: "terrain_fire", X: 4, Y: 6}
			if how == "unit" {
				c = Command{Kind: "skill", Actor: "s", Skill: "terrain_fire", Target: "d"}
			}
			wd, wd2 := v6Floor(Bd, x.Float("d_k")), v6Floor(Bd2, x.Float("d2_k"))
			p := v6x2Preview(h, c)
			assert.Equal(t, wd, p.Damage["d"], "%s: 예측 d(주 대상, 격려 +0.2)", how)
			assert.Equal(t, wd2, p.Damage["d2"], "%s: 예측 d2(주 대상 아님)", how)
			r := h.do(c)
			bd, bd2 := v6x2Struck(t, h, r, "s", "d"), v6x2Struck(t, h, r, "s", "d2")
			assert.Equal(t, wd, bd.Damage, "%s: 실제 d 첫 타", how)
			assert.Equal(t, wd2, bd2.Damage, "%s: 실제 d2", how)
			assert.Equal(t, p.Damage["d"], bd.Damage, "%s: 예측 = 실제(d)", how)
			assert.Equal(t, x.Ints("after_cast"), v6x2St(h, "s", "encourage"), "%s: 시전 시작에 격려 소모", how)
		}
	})

	t.Run("X-comeback-2", func(t *testing.T) {
		x := v6Expect(t, "X-comeback-2")
		v6x2At100(t, x.Float("d2_k"), x.Int("d2_at100"))
		assert.Equal(t, x.Int("d_at4000"), v6Floor(100, 1+float64(x.Int("heal"))/4000-x.Float("ward")), "표 값: 최대 4,000")

		h := v6Arena(t)
		h.place("s", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 50, 50, 50, 120}, X: 2, Y: 6,
			Traits: []string{"water", "spread", "spread_2", "comeback", "rejuvenate"}})
		h.place("S", v6Unit{X: 2, Y: 5})
		h.place("d", v6x2Foe(4, 6))
		h.place("d2", v6x2Foe(4, 7))
		h.setMP("s", 80)
		h.sure()
		h.status("d", "magic_guard", 3, 0)
		v6x2Stock(h, "bean", 1)
		Bd := h.baseWithout("s", "d", "terrain_water", func(f *v6H) { f.unstatus("d", "magic_guard") })
		Bd2 := h.rawDamage("s", "d2", "terrain_water")

		full := h.maxHP("s")
		require.Greater(t, full, x.Int("lost"))
		h.setHP("s", full-x.Int("lost"))
		hp := h.unit("s").HP
		v6x2Item(h, "S", "s", "bean")
		require.Equal(t, x.Int("heal"), h.unit("s").HP-hp, "준비: 콩 800 × 회춘 2")
		require.Equal(t, x.Int("heal"), v6x2View(h, "s").Comeback, "준비: 재기 누적")

		kd := 1 + math.Min(1, float64(x.Int("heal"))/float64(full)) - x.Float("ward")
		wd, wd2 := v6Floor(Bd, kd), v6Floor(Bd2, x.Float("d2_k"))
		c := Command{Kind: "skill", Actor: "s", Skill: "terrain_water", X: 4, Y: 6}
		p := v6x2Preview(h, c)
		assert.Equal(t, wd, p.Damage["d"], "예측 d: 1 + 재기 − 교변 (K %.4f)", kd)
		assert.Equal(t, wd2, p.Damage["d2"], "예측 d2")
		r := h.do(c)
		bd, bd2 := v6x2Struck(t, h, r, "s", "d"), v6x2Struck(t, h, r, "s", "d2")
		assert.Equal(t, wd, bd.Damage, "실제 d 첫 타")
		assert.Equal(t, wd2, bd2.Damage, "실제 d2")
		assert.Equal(t, p.Damage["d"], bd.Damage, "예측 = 실제(d)")
		assert.Equal(t, x.Int("comeback_after"), v6x2View(h, "s").Comeback, "시전 시작에 재기 전부 소모")
	})
}
