
package core

// 영역 B 테스트 2/3: 독려, 인덕, 패기, 대비·조준·기합·집중·속공, 진형(방진·장사진·금쇄진·학익진·언월진·추행진),
// 강화 연장, 아군지원, 감군, 문무겸비. 인덕·대비의 사례 1~3은 시범(v6_p_pilot_test.go)에서 옮겼다(같은 사례 id·기대값).

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6bStatOf is the battle stat that a stat status raises.
func v6bStatOf(s Stats, status string) int {
	switch status {
	case "attack":
		return s.Attack
	case "defense":
		return s.Defense
	case "mind":
		return s.Mind
	case "agility":
		return s.Agility
	case "morale":
		return s.Morale
	}
	panic("no stat " + status)
}

// v6bListed checks which skills a unit can pick now.
func v6bListed(t *testing.T, h *v6H, id string, listed, not []string) {
	t.Helper()
	skills := h.skillsOf(id)
	for _, s := range listed {
		assert.Contains(t, skills, s, "%s lists %s", id, s)
	}
	for _, s := range not {
		assert.NotContains(t, skills, s, "%s does not list %s", id, s)
	}
}

// --- 독려 ---

func TestV6B_Exhort(t *testing.T) {
	t.Run("B-exhort-1", func(t *testing.T) {
		x := v6Expect(t, "B-exhort-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.sure()
		h.setMP("c", 60)
		v6bListed(t, h, "c", x.Strs("listed"), x.Strs("not_listed"))
		h.skill("c", "rouse", "X")
		assert.Equal(t, x.Ints("attack"), v6bSt(h, "X", "attack"))
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("B-exhort-2", func(t *testing.T) {
		x := v6Expect(t, "B-exhort-2")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.sure()
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		assert.Equal(t, x.Ints("defense"), v6bSt(h, "X", "defense"))
		_, err := h.try(Command{Kind: "skill", Actor: "c", Skill: "uplift", Target: "X"})
		assert.Equal(t, x.Bool("second_refused"), err != nil, "한 행동에 책략 하나: %v", err)

		m := v6Arena(t)
		m.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort"}})
		m.place("X", v6Unit{X: 6, Y: 6})
		m.sure()
		m.setMP("c", 60)
		m.skill("c", "forced_march", "X")
		assert.Equal(t, x.Ints("speed"), v6bSt(m, "X", "speed"), "강행: 이동력 +2")
		_, err = m.try(Command{Kind: "move", Actor: "X", X: 6 + x.Int("move"), Y: 6})
		assert.NoError(t, err, "경보병 4 + 2칸")
	})

	t.Run("B-exhort-3", func(t *testing.T) {
		x := v6Expect(t, "B-exhort-3")
		v := x.Sub("stage2")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Equip: []string{"tactics_primer_2"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("N", v6Unit{X: 6, Y: 5})
		h.place("D", v6Unit{X: 7, Y: 7})
		h.sure()
		h.setMP("c", 60)
		v6bListed(t, h, "c", v.Strs("listed"), v.Strs("not_listed"))
		h.skill("c", "rally", "X")
		for _, id := range []string{"X", "N", "D"} {
			assert.Equal(t, v.Ints(id), v6bSt(h, id, "attack"), "분발 십자: %s", id)
		}
		assert.Equal(t, 60-v.Int("mp_cost"), h.unit("c").MP)
		w := x.Sub("stage3")
		g := v6Arena(t)
		g.place("c", v6Unit{X: 4, Y: 6, Equip: []string{"tactics_primer_3"}})
		v6bListed(t, g, "c", w.Strs("listed"), nil)
	})

	t.Run("B-exhort-4", func(t *testing.T) {
		x := v6Expect(t, "B-exhort-4")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "lasting_buffs", "ally_support"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "N": {6, 5}, "Y": {6, 7}, "D": {7, 7}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 8, Traits: []string{"spell_lower_defense"}})
		h.sure()
		h.endSide()
		h.attack("E", "Y")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		assert.Equal(t, x.Ints("y_before"), v6bSt(h, "Y", "defense"), "E의 방어력 저하")
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		for _, id := range []string{"X", "N", "Y", "D"} {
			assert.Equal(t, x.Ints(id), v6bSt(h, id, "defense"), "견고 5칸 + 연장 4턴: %s", id)
		}
	})
}

// --- 인덕 (B-virtue-1~3은 시범에서 옮김) ---

func TestV6B_VirtueSpread(t *testing.T) {
	t.Run("B-virtue-1", func(t *testing.T) {
		x := v6Expect(t, "B-virtue-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "Y": {7, 6}, "Z": {8, 6}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.sure()
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		for id, k := range map[string]string{"X": "x_defense", "Y": "y_defense", "Z": "z_defense", "c": "c_defense"} {
			st := h.statusOf(id, "defense")
			assert.Equal(t, x.Ints(k), []int{st.Turns, st.Value}, id)
		}
	})

	// virtueHeal casts 기민 on T and returns T's heals, its HP gained and its full strength.
	virtueHeal := func(t *testing.T, h *v6H) ([]int, int, int) {
		t.Helper()
		full := h.maxHP("T")
		h.setHP("T", full-full/2)
		h.setMP("c", 60)
		before := h.unit("T").HP
		r := h.skill("c", "swift_wit", "T")
		return h.heals(r, "T"), h.unit("T").HP - before, full
	}

	t.Run("B-virtue-2", func(t *testing.T) {
		x := v6Expect(t, "B-virtue-2")
		for name, s := range map[string][2]int{"overlap": {7, 6}, "single": {7, 7}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue", "virtue_2"}})
			h.place("T", v6Unit{X: 6, Y: 6})
			h.place("S", v6Unit{X: s[0], Y: s[1]})
			h.clearStatus("T")
			h.buff("T", "attack", "defense")
			h.sure()
			heals, gained, full := virtueHeal(t, h)
			var want []int
			sum := 0
			for i, k := range v.Floats("heal_ratios") {
				want = append(want, v6Floor(float64(full), k))
				sum += want[i]
				assert.Equal(t, v.Ints("at4000")[i], v6Floor(4000, k), "%s: the table at 4,000", name)
			}
			assert.Equal(t, want, heals, name)
			assert.Equal(t, sum, gained, name)
			// 검증 역할(P-341): 0.05×3의 이진 표현(0.15000000000000002)과 예상값 0.15를 같음으로 비교하던 것을 InDelta로.
			assert.InDelta(t, 0.05*float64(x.Int("kinds")), v.Floats("heal_ratios")[0], 1e-9, "5%% per kind")
		}
	})

	t.Run("B-virtue-3", func(t *testing.T) {
		x := v6Expect(t, "B-virtue-3")
		h := v6Arena(t)
		h.place("T", v6Unit{X: 6, Y: 6})
		h.place("S", v6Unit{X: 7, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 7, Traits: []string{"spell_lower_agility"}})
		h.sure()
		h.endSide()
		h.attack("E", "T")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		st := h.statusOf("T", "agility")
		require.Equal(t, x.Ints("agility_before"), []int{st.Turns, st.Value}, "E's hit left the debuff")
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue", "virtue_2"}})
		h.buff("T", "attack", "defense")
		heals, gained, full := virtueHeal(t, h)
		var want []int
		sum := 0
		for i, k := range x.Floats("heal_ratios") {
			want = append(want, v6Floor(float64(full), k))
			sum += want[i]
			assert.Equal(t, x.Ints("at4000")[i], v6Floor(4000, k))
		}
		assert.Equal(t, x.Int("total_at4000"), x.Ints("at4000")[0]+x.Ints("at4000")[1])
		assert.Equal(t, want, heals)
		assert.Equal(t, sum, gained)
		st = h.statusOf("T", "agility")
		assert.Equal(t, x.Ints("agility_after"), []int{st.Turns, st.Value})
	})

	t.Run("B-virtue-4", func(t *testing.T) {
		x := v6Expect(t, "B-virtue-4")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue"}})
		cells := map[string][2]int{"X": {6, 6}, "A": {7, 6}, "B": {7, 7}, "P1": {8, 6}, "P2": {8, 7}, "P3": {7, 8}}
		for id, p := range cells {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.sure()
		h.setMP("c", 60)
		h.skill("c", "swift_wit", "X")
		for id := range cells {
			assert.Equal(t, x.Ints(id), v6bSt(h, id, "agility"), "두 번째 중심은 새 수혜자가 많은 B: %s", id)
		}
	})

	t.Run("B-virtue-5", func(t *testing.T) {
		x := v6Expect(t, "B-virtue-5")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep", "brace_prep_2", "virtue", "virtue_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		assert.Equal(t, x.Ints("n_at_placement"), v6bSt(h, "N", "defense"), "배치 때 자동 강화는 전파하지 않는다")
		h.clearStatus("H")
		h.buff("N", "attack")
		hp := map[string]int{}
		for _, id := range []string{"H", "N"} {
			h.setHP(id, h.maxHP(id)/2)
			hp[id] = h.unit(id).HP
		}
		for i, k := range []float64{x.Sub("H").Float("heal_ratio"), x.Sub("N").Float("heal_ratio")} {
			assert.Equal(t, x.Ints("at4000")[i], v6Floor(4000, k))
		}
		h.nextOwnTurn()
		for _, id := range []string{"H", "N"} {
			v := x.Sub(id)
			for _, s := range []string{"defense", "mind"} {
				assert.Equal(t, v.Ints(s), v6bSt(h, id, s), "%s %s", id, s)
			}
			assert.Equal(t, v6Floor(float64(h.maxHP(id)), v.Float("heal_ratio")), h.unit(id).HP-hp[id], "%s: 강화 종류 × 5%%", id)
		}
		assert.Equal(t, x.Sub("N").Ints("attack"), v6bSt(h, "N", "attack"))
	})
}

// --- 패기 ---

func TestV6B_Ambition(t *testing.T) {
	t.Run("B-ambition-1", func(t *testing.T) {
		x := v6Expect(t, "B-ambition-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"ambition"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.setMP("a", 50)
		h.skill("a", "ambition", "a")
		for _, s := range x.Strs("statuses") {
			assert.Equal(t, x.Ints("status"), v6bSt(h, "a", s), s)
		}
		assert.Equal(t, 50-x.Int("mp_cost"), h.unit("a").MP)
		_, err := h.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		assert.Equal(t, x.Bool("attack_after"), err == nil, "패기는 행동을 끝낸다: %v", err)
	})

	t.Run("B-ambition-2", func(t *testing.T) {
		x := v6Expect(t, "B-ambition-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"ambition"}})
		h.setMP("a", 50)
		h.skill("a", "ambition", "a")
		_, err := h.try(Command{Kind: "move", Actor: "a", X: 5, Y: 7})
		assert.Equal(t, x.Bool("move_after"), err == nil, "이동도 끝난다: %v", err)
		h.nextOwnTurn()
		for _, s := range x.Strs("statuses") {
			assert.Equal(t, x.Ints("next_turn"), v6bSt(h, "a", s), "자동 발동 없음: %s", s)
		}
		assert.Equal(t, x.Bool("listed"), slices.Contains(h.skillsOf("a"), "ambition"))
	})

	t.Run("B-ambition-3", func(t *testing.T) {
		x := v6Expect(t, "B-ambition-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"ambition", "virtue", "virtue_2"}})
		h.place("N", v6Unit{X: 6, Y: 6, Traits: []string{"rejuvenate"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"spell_lower_attack"}})
		h.sure()
		h.endSide()
		h.attack("E", "N")
		h.endSide()
		assert.Equal(t, x.Ints("n_attack_before"), v6bSt(h, "N", "attack"))
		h.setHP("a", h.maxHP("a")/2)
		h.setHP("N", h.maxHP("N")/4)
		hpA, hpN := h.unit("a").HP, h.unit("N").HP
		h.setMP("a", 50)
		at := x.Sub("at4000")
		assert.Equal(t, at.Int("a"), v6Floor(4000, x.Float("a_heal_ratio")))
		assert.Equal(t, at.Int("n"), v6Floor(4000, x.Float("n_heal_ratio"))*x.Int("rejuvenate"))
		h.skill("a", "ambition", "a")
		assert.Equal(t, v6Floor(float64(h.maxHP("a")), x.Float("a_heal_ratio")), h.unit("a").HP-hpA, "5종 × 5%")
		assert.Equal(t, v6Floor(float64(h.maxHP("N")), x.Float("n_heal_ratio"))*x.Int("rejuvenate"), h.unit("N").HP-hpN, "상쇄 뒤 4종 × 5% × 회춘 2")
		assert.Equal(t, x.Ints("n_attack"), v6bSt(h, "N", "attack"))
		assert.Equal(t, x.Ints("n_defense"), v6bSt(h, "N", "defense"))
	})
}

// --- 대비 (B-brace_prep-1~3은 시범에서 옮김) ---

func TestV6B_BracePrepSelf(t *testing.T) {
	t.Run("B-brace_prep-1", func(t *testing.T) {
		x := v6Expect(t, "B-brace_prep-1")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep"}})
		h.place("F", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.setMP("H", 30)
		before := h.stats("H")
		h.skill("H", "brace", "H")
		for _, s := range []string{"defense", "mind"} {
			st := h.statusOf("H", s)
			assert.Equal(t, x.Ints(s), []int{st.Turns, st.Value}, s)
		}
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("H").MP)
		after := h.stats("H")
		assert.Equal(t, v6Floor(float64(before.Defense), x.Float("defense_coeff")), after.Defense)
		assert.Equal(t, v6Floor(float64(before.Mind), x.Float("mind_coeff")), after.Mind)
		_, err := h.try(Command{Kind: "attack", Actor: "H", Target: "F"})
		assert.Equal(t, x.Bool("attack_after"), err == nil, "a prep skill leaves the basic attack: %v", err)
	})

	t.Run("B-brace_prep-2", func(t *testing.T) {
		x := v6Expect(t, "B-brace_prep-2")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep", "brace_prep_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("H")
		h.clearStatus("N")
		h.nextOwnTurn()
		for k, at := range map[string][2]string{"defense": {"H", "defense"}, "mind": {"H", "mind"}, "neighbor_defense": {"N", "defense"}, "neighbor_mind": {"N", "mind"}} {
			st := h.statusOf(at[0], at[1])
			assert.Equal(t, x.Ints(k), []int{st.Turns, st.Value}, k)
		}
		assert.Equal(t, x.Bool("brace_listed"), slices.Contains(h.skillsOf("H"), "brace"))
	})

	t.Run("B-brace_prep-3", func(t *testing.T) {
		x := v6Expect(t, "B-brace_prep-3")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", Stats: [6]int{50, 50, 50, 100, 50, 50}, X: 7, Y: 6, Traits: []string{"spell_lower_defense", "status_double"}})
		h.sure()
		h.pin(rollDouble, 0)
		h.setMP("H", 30)
		h.skill("H", "brace", "H")
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		buffed := h.rawDamage("E", "H", "")
		plain := h.baseWithout("E", "H", "", func(f *v6H) { f.unstatus("H", "defense") })
		base := h.fork()
		base.clearStatus("H")
		baseDefense := base.stats("H").Defense
		bs := v6bLanded(t, h, h.attack("E", "H"), "E", "H")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(buffed, x.Float("first_k")), bs[0].Damage, "first strike against the buffed defense")
		assert.Equal(t, v6Floor(plain, x.Float("second_k")), bs[1].Damage, "second strike after the buff was cancelled")
		for k, s := range map[string]string{"defense_after": "defense", "mind_after": "mind"} {
			st := h.statusOf("H", s)
			assert.Equal(t, x.Ints(k), []int{st.Turns, st.Value}, k)
		}
		assert.Equal(t, v6Floor(float64(baseDefense), x.Float("defense_coeff_after")), h.stats("H").Defense)
	})

	t.Run("B-brace_prep-4", func(t *testing.T) {
		x := v6Expect(t, "B-brace_prep-4")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Equip: []string{"tangni_armor_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("D", v6Unit{X: 6, Y: 7})
		for _, id := range []string{"H", "N", "D"} {
			h.clearStatus(id)
		}
		h.nextOwnTurn()
		for _, id := range []string{"H", "N", "D"} {
			v := x.Sub(id)
			for _, s := range []string{"defense", "mind"} {
				assert.Equal(t, v.Ints(s), v6bSt(h, id, s), "당예개갑·강 사방: %s %s", id, s)
			}
		}
	})
}

// --- 조준 ---

func TestV6B_AimPrep(t *testing.T) {
	t.Run("B-aim_prep-1", func(t *testing.T) {
		x := v6Expect(t, "B-aim_prep-1")
		h := v6Arena(t)
		h.place("A", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"aim_prep"}})
		h.place("d", v6bFoe(5, 6))
		h.sure()
		h.setMP("A", 30)
		ag0 := h.stats("A").Agility
		h.skill("A", "aim", "A")
		assert.Equal(t, x.Ints("agility"), v6bSt(h, "A", "agility"))
		assert.Equal(t, x.Ints("morale"), v6bSt(h, "A", "morale"))
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("A").MP)
		assert.Equal(t, v6bScaled(ag0, x.Float("agility_k")), h.stats("A").Agility)
		_, err := h.try(Command{Kind: "attack", Actor: "A", Target: "d"})
		assert.Equal(t, x.Bool("attack_after"), err == nil, "%v", err)
	})

	t.Run("B-aim_prep-2", func(t *testing.T) {
		x := v6Expect(t, "B-aim_prep-2")
		h := v6Arena(t)
		h.place("A", v6Unit{Class: "archer", X: 5, Y: 6, Traits: []string{"aim_prep", "aim_prep_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("A")
		h.clearStatus("N")
		h.nextOwnTurn()
		for _, s := range []string{"agility", "morale"} {
			assert.Equal(t, x.Ints(s), v6bSt(h, "A", s), s)
			assert.Equal(t, x.Ints("neighbor"), v6bSt(h, "N", s), "사방 지원(3단계) 삭제")
		}
		assert.Equal(t, x.Bool("aim_listed"), slices.Contains(h.skillsOf("A"), "aim"))
	})

	t.Run("B-aim_prep-3", func(t *testing.T) {
		x := v6Expect(t, "B-aim_prep-3")
		h := v6Arena(t)
		h.place("A", v6Unit{Class: "archer", X: 5, Y: 6, Traits: []string{"aim_prep", "virtue"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"spell_lower_agility"}})
		h.sure()
		h.endSide()
		h.attack("E", "N")
		h.endSide()
		assert.Equal(t, x.Ints("n_agility_before"), v6bSt(h, "N", "agility"))
		h.setMP("A", 30)
		h.skill("A", "aim", "A")
		for _, s := range []string{"agility", "morale"} {
			assert.Equal(t, x.Sub("A").Ints(s), v6bSt(h, "A", s), "A %s", s)
			assert.Equal(t, x.Sub("N").Ints(s), v6bSt(h, "N", s), "N %s: 인덕 전파, 순발력은 약화와 상쇄", s)
		}
	})
}

// --- 기합 ---

func TestV6B_SpiritPrep(t *testing.T) {
	t.Run("B-spirit_prep-1", func(t *testing.T) {
		x := v6Expect(t, "B-spirit_prep-1")
		h := v6Arena(t)
		h.place("B", v6Unit{Class: "brawler", X: 5, Y: 6, Traits: []string{"spirit_prep"}})
		h.place("d", v6bFoe(6, 6))
		h.sure()
		h.setMP("B", 30)
		a0 := h.stats("B").Attack
		B := h.rawDamage("B", "d", "")
		h.skill("B", "spirit", "B")
		assert.Equal(t, x.Ints("attack"), v6bSt(h, "B", "attack"))
		assert.Equal(t, x.Ints("agility"), v6bSt(h, "B", "agility"))
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("B").MP)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("attack_k")))
		a1 := v6bScaled(a0, x.Float("attack_k"))
		bs := v6bLanded(t, h, h.attack("B", "d"), "B", "d")
		require.NotEmpty(t, bs, "준비병법 뒤 공격")
		assert.Equal(t, v6Floor(B+float64(a1-a0), 1), bs[0].Damage)
	})

	t.Run("B-spirit_prep-2", func(t *testing.T) {
		x := v6Expect(t, "B-spirit_prep-2")
		h := v6Arena(t)
		h.place("B", v6Unit{Class: "brawler", X: 5, Y: 6, Traits: []string{"spirit_prep", "spirit_prep_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("B")
		h.clearStatus("N")
		h.nextOwnTurn()
		for _, s := range []string{"attack", "agility"} {
			assert.Equal(t, x.Ints(s), v6bSt(h, "B", s), s)
			assert.Equal(t, x.Ints("neighbor"), v6bSt(h, "N", s), "3단계 삭제")
		}
		assert.Equal(t, x.Bool("spirit_listed"), slices.Contains(h.skillsOf("B"), "spirit"))
	})

	t.Run("B-spirit_prep-3", func(t *testing.T) {
		x := v6Expect(t, "B-spirit_prep-3")
		h := v6Arena(t)
		h.place("B", v6Unit{Class: "brawler", X: 5, Y: 6, Traits: []string{"spirit_prep", "spirit_prep_2", "swiftness", "momentum"}})
		h.place("d", v6bFoe(6, 6, "physical_ward"))
		h.sure()
		h.setMP("B", 40)
		h.skill("B", "swiftness_prep", "B")
		assert.Equal(t, x.Ints("speed"), v6bSt(h, "B", "speed"))
		strip := func(f *v6H) { f.clearStatus("B"); f.forget("B", "momentum"); f.forget("d", "physical_ward") }
		a0 := v6bControl(h, "B", strip).Attack
		B := h.baseWithout("B", "d", "", strip)
		k := 1 + x.Float("momentum")*float64(x.Int("kinds")) - x.Float("ward")
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		a1 := v6bScaled(a0, x.Float("attack_k"))
		bs := v6bLanded(t, h, h.attack("B", "d"), "B", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B+float64(a1-a0), k), bs[0].Damage, "기세 3종(공격력·순발력·이동력) +0.3 − 물리피해감소 0.1")
	})
}

// --- 집중 ---

func TestV6B_Focus(t *testing.T) {
	t.Run("B-focus-1", func(t *testing.T) {
		x := v6Expect(t, "B-focus-1")
		h := v6Arena(t)
		h.place("S", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"focus"}})
		h.setMP("S", 30)
		mi0 := h.stats("S").Mind
		h.skill("S", "focus", "S")
		assert.Equal(t, x.Ints("mind"), v6bSt(h, "S", "mind"))
		assert.Equal(t, x.Ints("morale"), v6bSt(h, "S", "morale"))
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("S").MP)
		assert.Equal(t, v6bScaled(mi0, x.Float("mind_k")), h.stats("S").Mind)
	})

	t.Run("B-focus-2", func(t *testing.T) {
		x := v6Expect(t, "B-focus-2")
		h := v6Arena(t)
		h.place("S", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"focus", "focus_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("S")
		h.clearStatus("N")
		h.nextOwnTurn()
		for _, s := range []string{"mind", "morale"} {
			assert.Equal(t, x.Ints(s), v6bSt(h, "S", s), s)
			assert.Equal(t, x.Ints("neighbor"), v6bSt(h, "N", s))
		}
		assert.Equal(t, x.Bool("focus_listed"), slices.Contains(h.skillsOf("S"), "focus"))
	})

	t.Run("B-focus-3", func(t *testing.T) {
		x := v6Expect(t, "B-focus-3")
		h := v6Arena(t)
		h.place("S", v6Unit{Class: "scholar", X: 5, Y: 6, Equip: []string{"crane_robe_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("D", v6Unit{X: 6, Y: 7})
		for _, id := range []string{"S", "N", "D"} {
			h.clearStatus(id)
		}
		h.nextOwnTurn()
		for _, id := range []string{"S", "N", "D"} {
			for _, s := range []string{"mind", "morale"} {
				assert.Equal(t, x.Ints(id), v6bSt(h, id, s), "학창의·강 사방: %s %s", id, s)
			}
		}
	})

	t.Run("B-focus-4", func(t *testing.T) {
		x := v6Expect(t, "B-focus-4")
		h := v6Arena(t)
		h.place("S", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 40, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"focus"}})
		h.place("E", v6Unit{Side: "enemy", Class: "scholar", X: 8, Y: 6, Traits: []string{"fire"}})
		h.sure()
		h.setMP("S", 30)
		h.skill("S", "focus", "S")
		h.endSide()
		h.setMP("E", 30)
		strip := func(f *v6H) { f.unstatus("S", "mind") }
		m0 := v6bControl(h, "S", strip).Mind
		B := h.baseWithout("E", "S", "scorch", strip)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("mind_k")))
		m1 := v6bScaled(m0, x.Float("mind_k"))
		require.Equal(t, m1, h.stats("S").Mind)
		bs := v6bLanded(t, h, h.skill("E", "scorch", "S"), "E", "S")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B-float64(m1-m0)*x.Float("magic_slope"), x.Float("spell_k")), bs[0].Damage, "초열: 정신력이 오른 만큼 × 1.5 덜 받는다")
	})
}

// --- 속공 ---

func TestV6B_Swiftness(t *testing.T) {
	t.Run("B-swiftness-1", func(t *testing.T) {
		x := v6Expect(t, "B-swiftness-1")
		h := v6Arena(t)
		h.place("R", v6Unit{X: 5, Y: 6, Traits: []string{"swiftness"}})
		h.setMP("R", 40)
		h.skill("R", "swiftness_prep", "R")
		assert.Equal(t, x.Ints("attack"), v6bSt(h, "R", "attack"))
		assert.Equal(t, x.Ints("speed"), v6bSt(h, "R", "speed"))
		assert.Equal(t, 40-x.Int("mp_cost"), h.unit("R").MP)
		_, err := h.try(Command{Kind: "move", Actor: "R", X: 5 + x.Int("move"), Y: 6})
		assert.NoError(t, err, "이동력 4 + 2")
	})

	t.Run("B-swiftness-2", func(t *testing.T) {
		x := v6Expect(t, "B-swiftness-2")
		h := v6Arena(t)
		h.place("R", v6Unit{X: 5, Y: 6, Traits: []string{"swiftness", "swiftness_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("R")
		h.clearStatus("N")
		h.nextOwnTurn()
		assert.Equal(t, x.Ints("attack"), v6bSt(h, "R", "attack"))
		assert.Equal(t, x.Ints("speed"), v6bSt(h, "R", "speed"))
		assert.Equal(t, x.Ints("neighbor_speed"), v6bSt(h, "N", "speed"), "3단계 삭제")
		assert.Equal(t, x.Bool("listed"), slices.Contains(h.skillsOf("R"), "swiftness_prep"))
	})

	t.Run("B-swiftness-3", func(t *testing.T) {
		x := v6Expect(t, "B-swiftness-3")
		h := v6Arena(t)
		h.place("R", v6Unit{X: 5, Y: 6, Traits: []string{"swiftness", "virtue"}})
		h.place("N", v6Unit{X: 6, Y: 6, Traits: []string{"momentum"}})
		h.place("d", v6bFoe(7, 6))
		h.sure()
		h.setMP("R", 40)
		h.skill("R", "swiftness_prep", "R")
		assert.Equal(t, x.Ints("n_attack"), v6bSt(h, "N", "attack"), "인덕 전파")
		assert.Equal(t, x.Ints("n_speed"), v6bSt(h, "N", "speed"), "인덕 전파, 같은 지속")
		strip := func(f *v6H) { f.clearStatus("N"); f.forget("N", "momentum") }
		a0 := v6bControl(h, "N", strip).Attack
		B := h.baseWithout("N", "d", "", strip)
		k := 1 + x.Float("momentum")*float64(x.Int("kinds"))
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		a1 := v6bScaled(a0, x.Float("attack_k"))
		bs := v6bLanded(t, h, h.attack("N", "d"), "N", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B+float64(a1-a0), k), bs[0].Damage, "기세 2종(공격력·이동력)")
	})
}

// --- 진형 ---

func TestV6B_Formations(t *testing.T) {
	// single: the holder L at (5,6), a diagonal ally N at (6,7) and a far ally F at (5,9); at the own turn's start
	// L and N carry the 1-turn buff and N's stat is floor(base × k).
	single := func(t *testing.T, id, trait, status string) {
		x := v6Expect(t, id)
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{trait}})
		h.place("N", v6Unit{X: 6, Y: 7})
		h.place("F", v6Unit{X: 5, Y: 9})
		for _, u := range []string{"L", "N", "F"} {
			h.clearStatus(u)
		}
		base := v6bStatOf(h.stats("N"), status)
		h.nextOwnTurn()
		for _, u := range []string{"L", "N", "F"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, status), "%s %s", u, status)
		}
		assert.Equal(t, v6bScaled(base, x.Float("k")), v6bStatOf(h.stats("N"), status))
	}
	t.Run("B-iron_lock-1", func(t *testing.T) { single(t, "B-iron_lock-1", "iron_lock", "defense") })
	t.Run("B-even_hand-1", func(t *testing.T) { single(t, "B-even_hand-1", "even_hand", "agility") })
	t.Run("B-cheer-1", func(t *testing.T) { single(t, "B-cheer-1", "cheer", "morale") })
	t.Run("B-mind_aura-1", func(t *testing.T) { single(t, "B-mind_aura-1", "mind_aura", "mind") })
	t.Run("B-crescent_formation-1", func(t *testing.T) { single(t, "B-crescent_formation-1", "crescent_formation", "attack") })

	t.Run("B-forced_march-1", func(t *testing.T) {
		x := v6Expect(t, "B-forced_march-1")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"forced_march"}})
		h.place("N", v6Unit{X: 6, Y: 7})
		h.place("F", v6Unit{X: 5, Y: 9})
		h.nextOwnTurn()
		for _, u := range []string{"L", "N", "F"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "speed"), u)
		}
		_, err := h.try(Command{Kind: "move", Actor: "L", X: 5 + x.Int("move"), Y: 6})
		assert.NoError(t, err, "이동력 4 + 2")
	})

	t.Run("B-iron_lock-2", func(t *testing.T) {
		x := v6Expect(t, "B-iron_lock-2")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Equip: []string{"formation_manual"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.nextOwnTurn()
		assert.Equal(t, x.Ints("during_own"), v6bSt(h, "L", "defense"), "진법서")
		assert.Equal(t, x.Ints("during_own"), v6bSt(h, "N", "defense"))
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		assert.Equal(t, x.Ints("during_enemy"), v6bSt(h, "N", "defense"), "1턴: 자기 차례가 끝나면 사라진다")
	})

	t.Run("B-even_hand-2", func(t *testing.T) {
		x := v6Expect(t, "B-even_hand-2")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"even_hand"}})
		h.place("diag", v6Unit{X: 6, Y: 7})
		h.place("far", v6Unit{X: 7, Y: 6})
		h.place("foe", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.nextOwnTurn()
		for _, u := range []string{"diag", "far", "foe"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "agility"), u)
		}
	})

	t.Run("B-cheer-2", func(t *testing.T) {
		x := v6Expect(t, "B-cheer-2")
		h := v6Arena(t)
		h.place("L1", v6Unit{X: 5, Y: 6, Traits: []string{"cheer"}})
		h.place("L2", v6Unit{X: 7, Y: 6, Traits: []string{"cheer"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.clearStatus("N")
		base := h.stats("N").Morale
		h.nextOwnTurn()
		assert.Equal(t, x.Ints("N"), v6bSt(h, "N", "morale"), "두 금쇄진, 같은 종류 하나")
		assert.Equal(t, v6bScaled(base, x.Float("k")), h.stats("N").Morale)
	})

	t.Run("B-mind_aura-2", func(t *testing.T) {
		x := v6Expect(t, "B-mind_aura-2")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"mind_aura"}})
		h.place("N", v6Unit{Class: "scholar", X: 6, Y: 6, Traits: []string{"focus"}})
		h.clearStatus("L")
		h.clearStatus("N")
		base := h.stats("N").Mind
		h.setMP("N", 30)
		h.skill("N", "focus", "N")
		h.nextOwnTurn()
		assert.Equal(t, x.Ints("L"), v6bSt(h, "L", "mind"))
		assert.Equal(t, x.Ints("N"), v6bSt(h, "N", "mind"), "긴 지속이 남고 값은 하나")
		assert.Equal(t, v6bScaled(base, x.Float("k")), h.stats("N").Mind)
	})

	t.Run("B-crescent_formation-2", func(t *testing.T) {
		x := v6Expect(t, "B-crescent_formation-2")
		h := v6Arena(t)
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("E1", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"crescent_formation"}})
		h.place("E2", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		v := x.Sub("enemy_turn")
		for _, u := range []string{"E1", "E2", "N"} {
			assert.Equal(t, v.Ints(u), v6bSt(h, u, "attack"), "적 차례 시작: %s", u)
		}
		h.endSide()
		w := x.Sub("ally_turn")
		for _, u := range []string{"E1", "N"} {
			assert.Equal(t, w.Ints(u), v6bSt(h, u, "attack"), "아군 차례: %s", u)
		}
	})

	t.Run("B-forced_march-2", func(t *testing.T) {
		x := v6Expect(t, "B-forced_march-2")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Equip: []string{"march_banner"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.status("N", "speed", 3, 2)
		h.nextOwnTurn()
		assert.Equal(t, x.Ints("L"), v6bSt(h, "L", "speed"), "행군기")
		assert.Equal(t, x.Ints("N"), v6bSt(h, "N", "speed"), "같은 이동력 강화: 긴 지속, 값 하나")
		_, err := h.try(Command{Kind: "move", Actor: "N", X: 6 + x.Int("refused"), Y: 6})
		assert.Error(t, err, "+4가 아니다")
		_, err = h.try(Command{Kind: "move", Actor: "N", X: 6 + x.Int("move"), Y: 6})
		assert.NoError(t, err)
	})

	t.Run("B-iron_lock-3", func(t *testing.T) {
		x := v6Expect(t, "B-iron_lock-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"iron_lock"}})
		h.place("E", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 100, 50, 120}, X: 6, Y: 6, Traits: []string{"spell_lower_defense"}})
		h.clearStatus("A")
		h.nextOwnTurn()
		require.Equal(t, x.Ints("buff"), v6bSt(h, "A", "defense"))
		h.sure()
		h.pin(rollDouble, 0)
		strip := func(f *v6H) { f.unstatus("A", "defense") }
		d0 := v6bControl(h, "A", strip).Defense
		B := h.baseWithout("E", "A", "", strip)
		d1 := v6bScaled(d0, x.Float("def_k"))
		cs := v6bLanded(t, h, h.attack("A", "E"), "E", "A")
		require.Len(t, cs, 2, "E strikes back twice")
		assert.Equal(t, v6Floor(B-float64(d1-d0), x.Float("first_k")), cs[0].Damage, "방진 강화가 든 반격 첫 타")
		assert.Equal(t, v6Floor(B, x.Float("second_k")), cs[1].Damage, "상쇄된 뒤 반격 둘째 타")
		assert.Equal(t, x.Ints("defense_after"), v6bSt(h, "A", "defense"))
	})

	t.Run("B-even_hand-3", func(t *testing.T) {
		x := v6Expect(t, "B-even_hand-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"even_hand", "momentum"}})
		h.place("E", v6bFoe(6, 6, "physical_ward", "physical_ward_2"))
		h.nextOwnTurn()
		require.Equal(t, x.Ints("agility_buff"), v6bSt(h, "A", "agility"))
		h.sure()
		B := h.baseWithout("A", "E", "", func(f *v6H) { f.forget("A", "momentum"); f.forget("E", "physical_ward", "physical_ward_2") })
		k := 1 + x.Float("momentum")*float64(x.Int("kinds")) - x.Float("ward")
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		bs := v6bLanded(t, h, h.attack("A", "E"), "A", "E")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B, k), bs[0].Damage, "장사진 순발력 강화는 기세 1종")
	})

	t.Run("B-cheer-3", func(t *testing.T) {
		x := v6Expect(t, "B-cheer-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"cheer", "crit_boost"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"morale_increase"}})
		h.clearStatus("A")
		moA := h.stats("A").Morale
		moE := v6bControl(h, "E", func(f *v6H) { f.forget("E", "morale_increase") }).Morale
		h.nextOwnTurn()
		a, e := v6bScaled(moA, x.Float("k")), v6bScaled(moE, x.Float("e_k"))
		assert.Equal(t, a, h.stats("A").Morale)
		assert.Equal(t, e, h.stats("E").Morale, "E의 사기 증가")
		assert.InDelta(t, v6bNatural(x.Floats("curve"), a, e)+x.Float("bonus"), h.critChance("A", "E", ""), 1e-9)
	})

	t.Run("B-mind_aura-3", func(t *testing.T) {
		x := v6Expect(t, "B-mind_aura-3")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"mind_aura", "virtue", "virtue_2"}})
		h.place("N", v6Unit{X: 6, Y: 6})
		h.place("M", v6Unit{X: 7, Y: 6})
		hp := map[string]int{}
		for _, u := range []string{"L", "N", "M"} {
			h.clearStatus(u)
			h.setHP(u, h.maxHP(u)/2)
			hp[u] = h.unit(u).HP
		}
		h.nextOwnTurn()
		for _, u := range []string{"L", "N", "M"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "mind"), "진형은 인덕이 퍼뜨리지 않는다: %s", u)
			assert.Equal(t, x.Int("heal"), h.unit(u).HP-hp[u], "진형은 인덕 회복 없음: %s", u)
		}
	})

	t.Run("B-crescent_formation-3", func(t *testing.T) {
		x := v6Expect(t, "B-crescent_formation-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"crescent_formation", "mp_attack"}})
		h.place("E", v6bFoe(6, 6))
		h.clearStatus("A")
		h.nextOwnTurn()
		require.Equal(t, x.Ints("attack_buff"), v6bSt(h, "A", "attack"))
		h.setMP("A", x.Int("mp"))
		h.status("E", "physical_guard", 3, 1)
		h.sure()
		strip := func(f *v6H) { f.unstatus("A", "attack"); f.forget("A", "mp_attack"); f.unstatus("E", "physical_guard") }
		a0 := v6bControl(h, "A", strip).Attack
		B := h.baseWithout("A", "E", "", strip)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("attack_k")))
		a1 := v6bScaled(a0, x.Float("attack_k"))
		bs := v6bLanded(t, h, h.attack("A", "E"), "A", "E")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B+float64(a1-a0), x.Float("guard_k")), bs[0].Damage, "공격 1 + 0.2 + 0.1 합산, 인내 −0.3")
	})

	t.Run("B-forced_march-3", func(t *testing.T) {
		x := v6Expect(t, "B-forced_march-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"forced_march", "swiftness", "momentum"}})
		h.place("E", v6bFoe(6, 6, "physical_ward"))
		h.clearStatus("A")
		h.nextOwnTurn()
		require.Equal(t, x.Ints("speed_buff"), v6bSt(h, "A", "speed"))
		h.setMP("A", 40)
		h.skill("A", "swiftness_prep", "A")
		h.sure()
		strip := func(f *v6H) { f.clearStatus("A"); f.forget("A", "momentum"); f.forget("E", "physical_ward") }
		a0 := v6bControl(h, "A", strip).Attack
		B := h.baseWithout("A", "E", "", strip)
		k := 1 + x.Float("momentum")*float64(x.Int("kinds")) - x.Float("ward")
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		a1 := v6bScaled(a0, x.Float("attack_k"))
		bs := v6bLanded(t, h, h.attack("A", "E"), "A", "E")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B+float64(a1-a0), k), bs[0].Damage, "이동력은 추행진·속공 합쳐 1종, 공격력 1종")
	})
}

// --- 강화 연장 ---

func TestV6B_LastingBuffs(t *testing.T) {
	t.Run("B-lasting_buffs-1", func(t *testing.T) {
		x := v6Expect(t, "B-lasting_buffs-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "lasting_buffs"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		assert.Equal(t, x.Ints("defense"), v6bSt(h, "X", "defense"), "3 + 4턴")
	})

	t.Run("B-lasting_buffs-2", func(t *testing.T) {
		x := v6Expect(t, "B-lasting_buffs-2")
		f := v6Arena(t)
		f.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"iron_lock", "lasting_buffs"}})
		f.place("N", v6Unit{X: 6, Y: 6})
		f.nextOwnTurn()
		assert.Equal(t, x.Ints("formation"), v6bSt(f, "L", "defense"), "1턴 진형 + 4")
		assert.Equal(t, x.Ints("formation"), v6bSt(f, "N", "defense"))

		p := v6Arena(t)
		p.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep", "lasting_buffs"}})
		p.setMP("H", 30)
		p.skill("H", "brace", "H")
		assert.Equal(t, x.Ints("prep"), v6bSt(p, "H", "defense"), "준비병법 자기 강화 3 + 4")
		assert.Equal(t, x.Ints("prep"), v6bSt(p, "H", "mind"))

		d := v6Arena(t)
		d.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"spell_lower_defense", "lasting_buffs"}})
		d.place("E", v6bFoe(6, 6))
		d.sure()
		v6bLanded(t, d, d.attack("H", "E"), "H", "E")
		assert.Equal(t, x.Ints("debuff"), v6bSt(d, "E", "defense"), "약화는 늘리지 않는다")
	})

	t.Run("B-lasting_buffs-3", func(t *testing.T) {
		x := v6Expect(t, "B-lasting_buffs-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue", "lasting_buffs"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("Y", v6Unit{X: 7, Y: 6})
		h.setMP("c", 60)
		h.skill("c", "rouse", "X")
		for _, u := range []string{"X", "Y"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "attack"), "인덕 전파분도 같은 지속: %s", u)
		}
	})
}

// --- 아군지원 ---

func TestV6B_AllySupport(t *testing.T) {
	t.Run("B-ally_support-1", func(t *testing.T) {
		x := v6Expect(t, "B-ally_support-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "ally_support"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "N": {6, 5}, "D": {7, 7}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		for _, u := range []string{"X", "N", "D"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "defense"), "단일 → 중심 + 사방: %s", u)
		}
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP, "병법치 그대로")
	})

	t.Run("B-ally_support-2", func(t *testing.T) {
		x := v6Expect(t, "B-ally_support-2")
		v := x.Sub("square")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "ally_support"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "D": {7, 7}, "F": {8, 6}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.setMP("c", 60)
		h.skill("c", "swift_wit", "X")
		for _, u := range []string{"X", "D", "F"} {
			assert.Equal(t, v.Ints(u), v6bSt(h, u, "agility"), "십자 → 3×3: %s", u)
		}
		w := x.Sub("relief")
		r := v6Arena(t)
		r.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"relief", "exhort", "ally_support"}})
		r.place("X", v6Unit{X: 6, Y: 6})
		r.place("N", v6Unit{X: 6, Y: 5})
		r.sure()
		for _, u := range []string{"X", "N"} {
			r.setHP(u, r.maxHP(u)/2)
		}
		hpN := r.unit("N").HP
		r.setMP("c", 60)
		res := r.skill("c", "minor_supply", "X")
		require.NotEmpty(t, r.heals(res, "X"))
		assert.Equal(t, w.Int("neighbor_heal"), r.unit("N").HP-hpN, "구휼에는 넓히지 않는다")
	})

	t.Run("B-ally_support-3", func(t *testing.T) {
		x := v6Expect(t, "B-ally_support-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"exhort", "virtue", "ally_support"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "A": {7, 6}, "P": {8, 6}, "Q": {7, 7}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 8, Traits: []string{"spell_lower_defense"}})
		h.sure()
		h.endSide()
		h.attack("E", "Q")
		h.endSide()
		assert.Equal(t, x.Ints("q_before"), v6bSt(h, "Q", "defense"))
		h.setMP("c", 60)
		h.skill("c", "harden", "X")
		for _, u := range []string{"X", "A", "P", "Q"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "defense"), "넓어진 두 범위: %s", u)
		}
	})
}

// --- 감군 ---

func TestV6B_GuardCommission(t *testing.T) {
	t.Run("B-guard_commission-1", func(t *testing.T) {
		x := v6Expect(t, "B-guard_commission-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"guard_commission"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		h.setMP("c", 60)
		h.skill("c", "commission_physical", "X")
		assert.Equal(t, x.Ints("guard"), v6bSt(h, "X", "physical_guard"))
		h.endSide()
		B := h.baseWithout("E", "X", "", func(f *v6H) { f.unstatus("X", "physical_guard") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		bs := v6bLanded(t, h, h.attack("E", "X"), "E", "X")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B, x.Float("k")), bs[0].Damage, "인내 일반 공격 1 − 0.3")
	})

	t.Run("B-guard_commission-2", func(t *testing.T) {
		x := v6Expect(t, "B-guard_commission-2")
		v := x.Sub("counter")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"guard_commission"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("E", v6bFoe(7, 6))
		h.sure()
		h.setMP("c", 60)
		h.skill("c", "commission_physical", "X")
		B := h.baseWithout("E", "X", "", func(f *v6H) { f.unstatus("X", "physical_guard") })
		assert.Equal(t, v.Int("at100"), v6Floor(100, v.Float("k")))
		cs := v6bLanded(t, h, h.attack("X", "E"), "E", "X")
		require.NotEmpty(t, cs)
		assert.Equal(t, v6Floor(B, v.Float("k")), cs[0].Damage, "인내 일반 반격 0.5 − 0.3")

		w := x.Sub("magic")
		m := v6Arena(t)
		m.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"guard_commission"}})
		m.place("X", v6Unit{X: 6, Y: 6})
		m.place("E", v6Unit{Side: "enemy", Class: "scholar", X: 9, Y: 6, Traits: []string{"fire"}})
		m.sure()
		m.setMP("c", 60)
		m.skill("c", "commission_magic", "X")
		assert.Equal(t, w.Ints("guard"), v6bSt(m, "X", "magic_guard"))
		m.endSide()
		m.setMP("E", 30)
		Bm := m.baseWithout("E", "X", "scorch", func(f *v6H) { f.unstatus("X", "magic_guard") })
		assert.Equal(t, w.Int("at100"), v6Floor(100, w.Float("k")))
		bs := v6bLanded(t, m, m.skill("E", "scorch", "X"), "E", "X")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(Bm, w.Float("k")), bs[0].Damage, "교변 일반 책략 1 − 0.3")
	})

	t.Run("B-guard_commission-3", func(t *testing.T) {
		x := v6Expect(t, "B-guard_commission-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"guard_commission", "guard_commission_2"}})
		for id, p := range map[string][2]int{"X": {6, 6}, "N": {6, 5}, "D": {7, 7}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.setMP("c", 60)
		h.skill("c", "commission_physical_cross", "X")
		for _, u := range []string{"X", "N", "D"} {
			assert.Equal(t, x.Ints(u), v6bSt(h, u, "physical_guard"), "인내 확산 십자: %s", u)
		}
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("B-guard_commission-4", func(t *testing.T) {
		x := v6Expect(t, "B-guard_commission-4")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"guard_commission"}})
		h.place("X", v6Unit{X: 6, Y: 6, Traits: []string{"physical_ward", "physical_ward_2"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"physical_power", "physical_power_2"}})
		h.sure()
		h.pin(rollDouble, 0)
		h.setMP("c", 60)
		h.skill("c", "commission_physical", "X")
		h.endSide()
		B := h.baseWithout("E", "X", "", func(f *v6H) {
			f.unstatus("X", "physical_guard")
			f.forget("X", "physical_ward", "physical_ward_2")
			f.forget("E", "physical_power", "physical_power_2")
		})
		at := x.Ints("at100")
		assert.Equal(t, at[0], v6Floor(100, x.Float("first_k")))
		assert.Equal(t, at[1], v6Floor(100, x.Float("second_k")))
		bs := v6bLanded(t, h, h.attack("E", "X"), "E", "X")
		require.Len(t, bs, 2)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage, "1 + 0.2 − 0.2 − 0.3")
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "0.5 + 0.2 − 0.2 − 0.3")
	})
}

// --- 문무겸비 ---

func TestV6B_CivilMartial(t *testing.T) {
	blend := func(lo, hi int, share float64) int { return lo + v6Floor(float64(hi-lo), share) }

	t.Run("B-civil_martial-1", func(t *testing.T) {
		x := v6Expect(t, "B-civil_martial-1")
		h := v6Arena(t)
		h.place("u", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"civil_martial"}})
		h.place("z", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 9, Y: 9})
		z := h.stats("z")
		require.Less(t, z.Attack, z.Mind)
		assert.Equal(t, blend(z.Attack, z.Mind, x.Float("share")), h.stats("u").Attack, "낮은 공격력을 평균까지")
		assert.Equal(t, z.Mind, h.stats("u").Mind)
	})

	t.Run("B-civil_martial-2", func(t *testing.T) {
		x := v6Expect(t, "B-civil_martial-2")
		v := x.Sub("mind_lower")
		h := v6Arena(t)
		h.place("u", v6Unit{Stats: [6]int{50, 90, 30, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"civil_martial"}})
		h.place("z", v6Unit{Stats: [6]int{50, 90, 30, 50, 50, 50}, X: 9, Y: 9})
		z := h.stats("z")
		require.Greater(t, z.Attack, z.Mind)
		assert.Equal(t, blend(z.Mind, z.Attack, v.Float("share")), h.stats("u").Mind, "낮은 정신력을 평균까지")
		assert.Equal(t, z.Attack, h.stats("u").Attack)

		w := x.Sub("buffed")
		b := v6Arena(t)
		b.place("u", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"civil_martial"}})
		b.place("z", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 9, Y: 9})
		bz := b.stats("z")
		require.Less(t, bz.Attack, bz.Mind)
		b.buff("u", "attack")
		assert.Equal(t, v6bScaled(blend(bz.Attack, bz.Mind, w.Float("share")), w.Float("k")), b.stats("u").Attack, "평균을 낸 뒤 계수")
	})

	t.Run("B-civil_martial-3", func(t *testing.T) {
		x := v6Expect(t, "B-civil_martial-3")
		h := v6Arena(t)
		h.place("u", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"civil_martial", "mp_mind"}})
		h.place("z", v6Unit{Class: "scholar", Stats: [6]int{50, 30, 90, 50, 50, 50}, X: 9, Y: 9})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_attack"}})
		h.sure()
		h.endSide()
		h.attack("E", "u")
		h.endSide()
		assert.Equal(t, x.Ints("attack_before"), v6bSt(h, "u", "attack"))
		h.setMP("u", x.Int("mp"))
		z := h.stats("z")
		assert.Equal(t, v6bScaled(blend(z.Attack, z.Mind, x.Float("share")), x.Float("attack_k")), h.stats("u").Attack, "평균 뒤 약화 −0.2")
		assert.Equal(t, v6bScaled(z.Mind, x.Float("mind_k")), h.stats("u").Mind, "책략전술은 계수에, 평균은 기본 수치로")
	})
}
