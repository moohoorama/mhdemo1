package core

// 보충 영역 X(D-310): 변형 시험이 잡지 못한 공백(P-405). 기대값은 testdata/v6/expected-X.json에서만 읽고,
// 사례 표는 docs/ver6/tests-X.md에 있다. 이 파일은 도우미와 발휘 조건 게이트(D-301)·기술 게이트(D-308)다.
// 하네스(v6harness_test.go)의 명령·래퍼와 엔진이 화면에 내보내는 공개 API(TraitIdle·Preview·CounterDamage·
// CounterOdds)만 쓴다. 실행:
//   go test -tags v6x ./internal/core -run 'TestV6X_' -v

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6xIdle is the engine's TraitIdle for the unit's own officer (the deputy it rides with kept): the grey chip
// the screens show, which D-301 makes the same judgement as the effect.
func v6xIdle(h *v6H, id, trait string) bool {
	h.t.Helper()
	h.needTraits(trait)
	return h.e.TraitIdle(id, "", trait)
}

// v6xIdles compares TraitIdle of every trait the expect object names.
func v6xIdles(t *testing.T, h *v6H, id string, want v6X) {
	t.Helper()
	for _, tr := range want.Keys() {
		assert.Equal(t, want.Bool(tr), v6xIdle(h, id, tr), "TraitIdle(%s, %s)", id, tr)
	}
}

// v6xCan tells whether a command would be accepted now, trying it on a fork.
func v6xCan(h *v6H, c Command) bool {
	f := h.fork()
	_, err := f.try(c)
	return err == nil
}
func v6xCanAttack(h *v6H, a, v string) bool {
	return v6xCan(h, Command{Kind: "attack", Actor: a, Target: v})
}
func v6xCanSkill(h *v6H, a, skill, v string) bool {
	h.needSkill(skill)
	return v6xCan(h, Command{Kind: "skill", Actor: a, Skill: skill, Target: v})
}

// v6xSkillsAmong is the skills of among the unit can pick now, in among's order (nil when none, as an empty
// expect list reads).
func v6xSkillsAmong(h *v6H, id string, among []string) []string {
	have := h.skillsOf(id)
	var out []string
	for _, s := range among {
		if slices.Contains(have, s) {
			out = append(out, s)
		}
	}
	return out
}

// v6xSt is a status as the cases write it: [turns left, value], [0, 0] when the unit has none.
func v6xSt(h *v6H, id, name string) []int {
	h.t.Helper()
	st := h.statusOf(id, name)
	return []int{st.Turns, st.Value}
}

// v6xAt100 checks the table value a case writes next to a coefficient: floor(100 × k).
func v6xAt100(t *testing.T, k float64, at100 int) {
	t.Helper()
	assert.Equal(t, at100, v6Floor(100, k), "the table at base 100 for K %.2f", k)
}

// v6xKs checks blows against coefficients on base B (B×K, the floor last).
func v6xKs(t *testing.T, bs []v6Blow, B float64, ks []float64) {
	t.Helper()
	require.Len(t, bs, len(ks), "blows %+v", bs)
	for i, k := range ks {
		assert.True(t, bs[i].Hit, "blow %d landed: %+v", i+1, bs[i])
		assert.Equal(t, v6Floor(B, k), bs[i].Damage, "blow %d (K %.2f, B %.1f)", i+1, k, B)
	}
}

// v6xDeputy is a deputy of the class with every attribute 10 (no attribute blends into its leader) holding traits.
func v6xDeputy(class string, traits ...string) *v6Unit {
	return &v6Unit{Class: class, Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: traits}
}

func TestV6X_NeedsGate(t *testing.T) {
	t.Run("X-horse_archery-1", func(t *testing.T) {
		x := v6Expect(t, "X-horse_archery-1")
		h := v6Arena(t)
		h.place("r", v6Unit{Class: "light_cavalry", X: 3, Y: 2, Traits: []string{"horse_archery", "suppressing_shot_xhy"}})
		h.place("E1", v6Unit{Side: "enemy", X: 5, Y: 2})
		h.place("f", v6Unit{X: 3, Y: 8, Traits: []string{"horse_archery", "suppressing_shot_xhy"}})
		h.place("E2", v6Unit{Side: "enemy", X: 4, Y: 8})
		h.place("E3", v6Unit{Side: "enemy", X: 5, Y: 8})
		h.sure()
		rider, foot := x.Sub("rider"), x.Sub("foot")
		v6xIdles(t, h, "r", rider.Sub("idle"))
		v6xIdles(t, h, "f", foot.Sub("idle"))
		assert.Equal(t, rider.Bool("reach2"), v6xCanAttack(h, "r", "E1"), "경기병 + 기사: 거리 2 사격")
		assert.Equal(t, foot.Bool("reach2"), v6xCanAttack(h, "f", "E3"), "경보병 + 기사: 거리 2")
		h.attack("r", "E1")
		h.attack("f", "E2")
		assert.Equal(t, rider.Ints("speed"), v6xSt(h, "E1", "speed"), "기병 사격의 저지")
		assert.Equal(t, foot.Ints("speed"), v6xSt(h, "E2", "speed"), "발휘되지 않는 저지")
	})

	t.Run("X-cunning-1", func(t *testing.T) {
		x := v6Expect(t, "X-cunning-1")
		h := v6Arena(t)
		h.place("M", v6Unit{X: 5, Y: 2, Traits: []string{"spell_mimic", "cunning"}})
		h.setMP("M", 60)
		h.place("S", v6Unit{X: 5, Y: 1, Traits: []string{"fire"}})
		h.place("F4", v6Unit{Side: "enemy", X: 9, Y: 2})
		h.place("F6", v6Unit{Side: "enemy", X: 11, Y: 2})
		h.place("C", v6Unit{X: 5, Y: 8, Traits: []string{"fire", "cunning"}})
		h.setMP("C", 60)
		h.place("G6", v6Unit{Side: "enemy", X: 11, Y: 8})
		h.sure()
		assert.Equal(t, x.Bool("m_has_scorch"), slices.Contains(h.skillsOf("M"), "scorch"), "책략모방으로 빌린 초열")
		assert.Equal(t, x.Bool("m_idle"), v6xIdle(h, "M", "cunning"))
		assert.Equal(t, x.Bool("m_reach4"), v6xCanSkill(h, "M", "scorch", "F4"))
		assert.Equal(t, x.Bool("m_reach6"), v6xCanSkill(h, "M", "scorch", "F6"), "발휘되지 않는 귀모는 빌린 책략 사거리를 늘리지 않는다")
		assert.Equal(t, x.Bool("c_idle"), v6xIdle(h, "C", "cunning"))
		assert.Equal(t, x.Bool("c_reach6"), v6xCanSkill(h, "C", "scorch", "G6"))
	})

	t.Run("X-long_spear-1", func(t *testing.T) {
		x := v6Expect(t, "X-long_spear-1")
		h := v6Arena(t)
		h.place("m", v6Unit{X: 5, Y: 2, Traits: []string{"long_spear"}})
		h.place("E2", v6Unit{Side: "enemy", X: 5, Y: 4})
		h.place("q", v6Unit{Class: "archer", X: 5, Y: 8, Traits: []string{"long_spear"}})
		h.place("A1", v6Unit{Side: "enemy", X: 6, Y: 8})
		assert.Equal(t, x.Bool("melee_idle"), v6xIdle(h, "m", "long_spear"))
		assert.Equal(t, x.Bool("melee_reach2"), v6xCanAttack(h, "m", "E2"))
		assert.Equal(t, x.Bool("archer_idle"), v6xIdle(h, "q", "long_spear"))
		assert.Equal(t, x.Bool("archer_reach1"), v6xCanAttack(h, "q", "A1"))
	})

	t.Run("X-long_spear-2", func(t *testing.T) {
		x := v6Expect(t, "X-long_spear-2")
		h := v6Arena(t)
		h.place("m", v6Unit{X: 2, Y: 2, Deputy: v6xDeputy("archer", "long_spear", "close_shot")})
		h.place("M2", v6Unit{Side: "enemy", X: 2, Y: 4})
		h.place("r", v6Unit{Class: "archer", X: 10, Y: 8, Deputy: v6xDeputy("light_infantry", "long_spear", "close_shot")})
		h.place("R1", v6Unit{Side: "enemy", X: 11, Y: 8})
		require.Subset(t, h.traitsOf("m"), []string{"long_spear", "close_shot"}, "부관이 나눈다")
		require.Subset(t, h.traitsOf("r"), []string{"long_spear", "close_shot"}, "부관이 나눈다")
		m, r := x.Sub("m"), x.Sub("r")
		v6xIdles(t, h, "m", m.Sub("idle"))
		v6xIdles(t, h, "r", r.Sub("idle"))
		assert.Equal(t, m.Bool("reach2"), v6xCanAttack(h, "m", "M2"), "근접 주장: 부관의 장창")
		assert.Equal(t, r.Bool("reach1"), v6xCanAttack(h, "r", "R1"), "궁병 주장: 부관의 근접사격")
	})

	t.Run("X-suppressing_shot_xhy-1", func(t *testing.T) {
		x := v6Expect(t, "X-suppressing_shot_xhy-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 2})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 2, Traits: []string{"suppressing_shot_xhy", "horse_archery"}})
		h.place("c", v6Unit{X: 5, Y: 8})
		h.place("F", v6Unit{Side: "enemy", Class: "archer", X: 5, Y: 10, Traits: []string{"suppressing_shot_xhy"}})
		h.sure()
		idle := x.Sub("idle")
		v6xIdles(t, h, "E", idle.Sub("E"))
		v6xIdles(t, h, "F", idle.Sub("F"))
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn, "적 차례")
		h.attack("E", "a")
		h.attack("F", "c")
		assert.Equal(t, x.Ints("a_speed"), v6xSt(h, "a", "speed"), "적의 발휘되지 않는 저지")
		assert.Equal(t, x.Ints("c_speed"), v6xSt(h, "c", "speed"), "적 궁병의 저지")
	})
}

func TestV6X_SkillGate(t *testing.T) {
	t.Run("X-snipe_prep-1", func(t *testing.T) {
		x := v6Expect(t, "X-snipe_prep-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 2, Y: 2, Traits: []string{"snipe_prep"}})
		h.setMP("a", 100)
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 2})
		h.place("b", v6Unit{Class: "archer", X: 2, Y: 8, Traits: []string{"snipe_prep"}})
		h.setMP("b", 30)
		h.sure()
		melee, archer := x.Sub("melee"), x.Sub("archer")
		assert.Equal(t, melee.Bool("idle"), v6xIdle(h, "a", "snipe_prep"))
		assert.Equal(t, melee.Bool("has_snipe"), slices.Contains(h.skillsOf("a"), "snipe"))
		assert.Equal(t, archer.Bool("idle"), v6xIdle(h, "b", "snipe_prep"))
		assert.Equal(t, archer.Bool("has_snipe"), slices.Contains(h.skillsOf("b"), "snipe"))
		_, err := h.try(Command{Kind: "skill", Actor: "a", Skill: "snipe", Target: "a"})
		assert.Equal(t, melee.Bool("snipe_refused"), err != nil, "근접 병종의 저격: %v", err)
		assert.Equal(t, melee.Int("mp_after"), h.unit("a").MP)
		assert.Equal(t, melee.Bool("attack_at_3"), v6xCanAttack(h, "a", "d"), "3칸 앞 근접 공격")
	})

	t.Run("X-range_shot-1", func(t *testing.T) {
		x := v6Expect(t, "X-range_shot-1")
		traits := []string{"range_shot", "range_shot_2", "volley", "fire_arrow_art"}
		among := []string{"cross_shot", "square_shot", "barrage", "fire_arrow"}
		h := v6Arena(t)
		h.place("m", v6Unit{X: 2, Y: 2, Traits: traits})
		h.setMP("m", 100)
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 2})
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 8, Traits: traits})
		h.setMP("a", 100)
		h.sure()
		melee, archer := x.Sub("melee"), x.Sub("archer")
		v6xIdles(t, h, "m", melee.Sub("idle"))
		v6xIdles(t, h, "a", archer.Sub("idle"))
		assert.Equal(t, melee.Strs("skills"), v6xSkillsAmong(h, "m", among), "근접 병종의 기술 목록")
		assert.Equal(t, archer.Strs("skills"), v6xSkillsAmong(h, "a", among), "궁병의 기술 목록")
		refused := melee.Sub("refused")
		target := map[string]string{"cross_shot": "m", "square_shot": "m", "barrage": "E", "fire_arrow": "E"}
		for _, s := range refused.Keys() {
			assert.Equal(t, refused.Bool(s), !v6xCanSkill(h, "m", s, target[s]), "근접 병종이 %s", s)
		}
	})

	t.Run("X-sweep_art-1", func(t *testing.T) {
		x := v6Expect(t, "X-sweep_art-1")
		h := v6Arena(t)
		h.place("q", v6Unit{Class: "archer", X: 2, Y: 2, Traits: []string{"sweep_art"}})
		h.setMP("q", 50)
		h.place("Q1", v6Unit{Side: "enemy", X: 3, Y: 2})
		h.place("m", v6Unit{Class: "archer", X: 2, Y: 6, Deputy: v6xDeputy("light_infantry", "sweep_art")})
		h.setMP("m", 50)
		h.place("M1", v6Unit{Side: "enemy", X: 3, Y: 6})
		h.place("n", v6Unit{X: 8, Y: 9, Deputy: v6xDeputy("archer", "sweep_art")})
		h.setMP("n", 50)
		h.place("E", v6Unit{Side: "enemy", X: 9, Y: 9})
		h.sure()
		for _, c := range []struct{ id, foe, key string }{{"q", "Q1", "archer"}, {"m", "M1", "archer_with_deputy"}} {
			w := x.Sub(c.key)
			assert.Equal(t, w.Bool("idle"), v6xIdle(h, c.id, "sweep_art"), c.id)
			assert.Equal(t, w.Bool("has_sweep"), slices.Contains(h.skillsOf(c.id), "sweep"), c.id)
			assert.Equal(t, w.Bool("refused"), !v6xCanSkill(h, c.id, "sweep", c.foe), c.id)
		}
		n := x.Sub("melee_with_deputy")
		v6xAt100(t, n.Float("k"), n.Int("at100"))
		assert.Equal(t, n.Bool("idle"), v6xIdle(h, "n", "sweep_art"))
		require.Equal(t, n.Bool("has_sweep"), slices.Contains(h.skillsOf("n"), "sweep"), "부관의 무쌍술이 근접 주장에게 무쌍을 연다")
		B := h.rawDamage("n", "E", "sweep")
		bs := h.blows(h.skill("n", "sweep", "E"), "n", "E")
		v6xKs(t, bs, B, []float64{n.Float("k")})
		assert.Equal(t, n.Int("mp_after"), h.unit("n").MP)
	})

	t.Run("X-snipe_prep-2", func(t *testing.T) {
		x := v6Expect(t, "X-snipe_prep-2")
		among := []string{"snipe", "cross_shot"}
		h := v6Arena(t)
		h.place("r", v6Unit{Class: "archer", X: 2, Y: 2, Deputy: v6xDeputy("light_infantry", "snipe_prep", "range_shot")})
		h.setMP("r", 30)
		h.place("F", v6Unit{Side: "enemy", X: 7, Y: 2})
		h.place("m", v6Unit{X: 2, Y: 8, Deputy: v6xDeputy("archer", "snipe_prep", "range_shot")})
		h.setMP("m", 30)
		h.sure()
		ar, ml := x.Sub("archer_leader"), x.Sub("melee_leader")
		v6xIdles(t, h, "r", ar.Sub("idle"))
		v6xIdles(t, h, "m", ml.Sub("idle"))
		assert.Equal(t, ar.Strs("skills"), v6xSkillsAmong(h, "r", among))
		assert.Equal(t, ml.Strs("skills"), v6xSkillsAmong(h, "m", among))
		_, err := h.try(Command{Kind: "skill", Actor: "m", Skill: "snipe", Target: "m"})
		assert.Equal(t, ml.Bool("snipe_refused"), err != nil, "근접 주장이 부관의 저격: %v", err)

		v6xAt100(t, ar.Float("k"), ar.Int("at100"))
		assert.Equal(t, ar.Bool("reach5_before"), v6xCanAttack(h, "r", "F"))
		B := h.baseWithout("r", "F", "", nil)
		h.skill("r", "snipe", "r")
		assert.Equal(t, ar.Int("mp_after"), h.unit("r").MP)
		assert.Equal(t, ar.Bool("reach5_after"), v6xCanAttack(h, "r", "F"))
		v6xKs(t, h.blows(h.attack("r", "F"), "r", "F"), B, []float64{ar.Float("k")})
	})
}
