package gui

import (
	"fmt"
	"log"
	"strings"

	"srpg/internal/core"
)

// eventText is one log line; important events are retained even with detail disabled.
func (g *Game) eventText(e core.Event) (line string, important bool) {
	a, t := g.name(e.Actor), g.name(e.Target)
	switch e.Kind {
	case "autosave-failed", "chronicle-failed":
		return e.Text, true
	case "speech":
		lines := []string{}
		for _, line := range e.Speech {
			lines = append(lines, g.name(line.Actor)+": "+line.Text)
		}
		return strings.Join(lines, " / "), false
	case "unit-arrival":
		if e.Unit != nil && e.Unit.Faction != "ally" {
			return a + " 등장", false
		}
		return a + " 동맹군 합류", false
	case "retreat-sweep":
		return a + " 요극 발동", false
	case "followup-start":
		return fmt.Sprintf("%s → %s: 요극 추가 공격", a, t), false
	case "followup-end", "next-strike", "cutscene", "terrain", "mark", "status":
		return "", false
	case "turn-limit":
		return fmt.Sprintf("%d턴 제한 초과: 패배", e.Amount), true
	case "damage":
		if e.Actor == "" {
			return fmt.Sprintf("%s: 지속 피해 %d", t, e.Amount), false
		}
		return fmt.Sprintf("%s → %s: 피해 %d", a, t, e.Amount), false
	case "miss":
		return fmt.Sprintf("%s의 공격이 %s에게 빗나감", a, t), false
	case "critical":
		return fmt.Sprintf("%s의 치명타!", a), false
	case "double":
		return fmt.Sprintf("%s의 2회 공격!", a), false
	case "heal":
		if e.Text != "" { // shown by the event it rides with (recover-hp, item, pouch-heal)
			return "", false
		}
		return fmt.Sprintf("%s → %s: 병력 +%d", a, t, e.Amount), false
	case "effect":
		return fmt.Sprintf("%s → %s  효과 적용", a, t), false
	case "item":
		return fmt.Sprintf("%s → %s  도구 사용 +%d", a, t, e.Amount), false
	case "retreat":
		return a + " 퇴각", true
	case "death":
		return a + " 전사", true
	case "level":
		return fmt.Sprintf("%s 레벨 업! Lv%d", a, e.Amount), true
	case "experience":
		return fmt.Sprintf("%s: 경험치 +%s", a, xpText(e.Amount)), false
	case "cost":
		return fmt.Sprintf("%s: 병법치 -%d", a, e.Amount), false
	case "recover-hp":
		return fmt.Sprintf("%s: 병력 +%d", a, e.Amount), false
	case "pouch-heal":
		if e.Target != "" {
			return fmt.Sprintf("%s: %s의 콩을 나눠 받음 병력 +%d", a, t, e.Amount), false
		}
		return fmt.Sprintf("%s: 주머니의 콩을 먹음 병력 +%d", a, e.Amount), false
	case "knockback":
		return fmt.Sprintf("%s: %s을(를) 밀어냄", a, t), false
	case "recover-mp":
		return fmt.Sprintf("%s: 병법치 +%d", a, e.Amount), false
	case "move", "place":
		if len(e.Path) > 0 {
			p := e.Path[len(e.Path)-1]
			return fmt.Sprintf("%s: (%d,%d) 이동", a, p.X, p.Y), false
		}
		return "", false
	case "learn":
		return fmt.Sprintf("%s 특성 습득: %s", a, g.traitName(e.Target)), true
	case "promotion":
		return fmt.Sprintf("%s 승급: %s", a, g.className(e.Target)), true
	case "duel":
		if e.Fighter != "" {
			a = g.name(e.Fighter)
		}
		return fmt.Sprintf("일기토  %s VS %s", a, t), true
	case "victory":
		return "승리!", true
	case "objective":
		return "부목표 달성: " + e.Text, true
	case "turn":
		return fmt.Sprintf("%d턴 · %s 차례", e.Amount, g.armyName(e.Target, e.Text)), false
	case "join":
		return g.name(e.Target) + " 합류", true
	case "leave":
		return g.name(e.Target) + " 떠남", true
	case "grant":
		return fmt.Sprintf("%s ×%d 획득", g.itemName(e.Target), e.Amount), true
	case "buy":
		return fmt.Sprintf("%s ×%d 구매", g.itemName(e.Target), e.Amount), true
	case "deputy":
		return fmt.Sprintf("%s 부관: %s", a, t), false
	case "undeputy":
		return fmt.Sprintf("%s, %s의 부관에서 풀려 출전", t, a), true
	case "attack-hit", "spell-hit", "deployment_finish", "return":
		return "", false
	}
	return e.Text, false
}

// itemName is the shown name of an item or piece of equipment.
func (g *Game) itemName(id string) string {
	if eq, ok := g.S.Data.Equipment[id]; ok {
		return eq.Name
	}
	if it, ok := g.S.Data.Items[id]; ok {
		return it.Name
	}
	return id
}

// itemIconOf is the icon of an equipment or an item, "" for anything else.
func (g *Game) itemIconOf(id string) string {
	if eq, ok := g.S.Data.Equipment[id]; ok {
		return eq.Icon
	}
	return g.S.Data.Items[id].Icon
}

func (g *Game) className(id string) string {
	if c, ok := g.S.Data.Classes[id]; ok {
		return c.Name
	}
	return id
}

func (g *Game) traitName(id string) string {
	if t, ok := g.S.Data.Traits[id]; ok {
		return t.Name
	}
	return id
}

func (g *Game) skillName(id string) string {
	if s, ok := g.S.Data.Skills[id]; ok {
		return s.Name
	}
	return id
}

func factionName(f string) string {
	return map[string]string{"ally": "아군", "enemy": "적군", "third": "제3군", "support": "동맹군"}[f]
}

// statusLabels are the engine's status ids as the screen names them.
var statusLabels = map[string]string{"speed": "신속", "range": "사거리", "counter": "반격", "sure_crit": "필치", "sure_double": "연전",
	"stance_pierce": "찔러", "stance_cross": "사방", "stance_cross_30": "사방", "stance_square": "팔방",
	"prep_pierce": "찔러공격", "prep_cross_shot": "사방격", "prep_sure_crit": "필살", "prep_sure_double": "연전", "invuln": "무적",
	"mind": "정신", "morale": "사기", "attack": "공격", "defense": "방어", "agility": "순발", "poison": "중독", "burn": "화상",
	"confusion": "혼란", "seal": "봉책", "root": "속박", "disarm": "봉격", "weak": "약화",
	"guard": "경계", "hold_ground": "고수", "physical_guard": "물리 피해 감소", "magic_guard": "책략 피해 감소",
	"ward_physical": "물리 방어막", "ward_magic": "책략 방어막", "reprisal": "보복",
	"prep_square_shot": "팔방격", "encourage": "격려", "reversal": "반전", "erosion": "침식"}

// percentStatus lists the statuses whose value is a signed percent.
var percentStatus = map[string]bool{"attack": true, "defense": true, "mind": true, "morale": true, "agility": true}

// statusText is a status with its size or remaining turns: stat changes show their percent,
// the battle-long "-down" ones their cut, the rest their turns.
func statusText(id string, s core.Status) string {
	switch {
	case id == "reprisal":
		return fmt.Sprintf("보복 %d (+%d%%)", s.Turns, s.Turns*5)
	case id == "encourage": // held until its next ordered attack, so it shows its share and no turns
		return fmt.Sprintf("%s +%d%%", statusLabels[id], s.Value)
	case id == "speed" && s.Value < 0:
		return fmt.Sprintf("이동력 %+d %d", s.Value, s.Turns)
	case percentStatus[id]:
		return fmt.Sprintf("%s %+d%% %d", statusLabels[id], s.Value, s.Turns)
	case strings.HasSuffix(id, "-down"):
		return fmt.Sprintf("%s %d%%", statusLabels[id], s.Value)
	}
	return fmt.Sprintf("%s %d", statusLabels[id], s.Turns)
}

// comebackText is the 재기 a unit holds (Unit.Comeback, not a status), shown beside its statuses like 격려.
func comebackText(percent int) string { return fmt.Sprintf("재기 +%d%%", percent) }

// statusChange is what a battle event's buff shows over a unit: a stat's percent, cells of speed or range, or
// the ailment alone.
func statusChange(id string, value int) string {
	switch {
	case id == "speed" && value < 0:
		return fmt.Sprintf("이동력 %+d", value)
	case percentStatus[id]:
		return fmt.Sprintf("%s %+d%%", statusLabels[id], value)
	case value != 0:
		return fmt.Sprintf("%s %+d", statusLabels[id], value)
	}
	return statusLabels[id]
}

var errorNames = map[string]string{
	"StaleRevision": "화면이 최신 상태가 아닙니다", "NotYourTurn": "지금은 행동할 수 없습니다",
	"OutOfRange": "범위 밖입니다", "InvalidTarget": "대상이 올바르지 않습니다", "ActionSpent": "이미 행동했습니다",
	"InsufficientMP": "병법치가 부족합니다", "InsufficientHP": "병력이 부족합니다", "MoveSpent": "이미 이동했습니다", "WrongPhase": "지금은 할 수 없습니다", "PromoteAway": insuWhere,
	"DeploymentIncomplete": "출전 장수를 모두 배치해 주세요", "InvalidPlacement": "이 칸에는 배치할 수 없습니다",
	"AlreadyPlaced": "이미 배치된 장수입니다", "NoDeploymentSpace": "모든 장수를 배치할 수 있는 빈칸이 없습니다",
	"InvalidSlot": "슬롯이 올바르지 않습니다", "NoGame": "진행 중인 게임이 없습니다",
	"IncompatibleSave": "호환되지 않는 저장입니다", "CorruptSave": "저장 파일이 손상되었습니다",
	"IncompatibleEquipment": "이 병종은 쓸 수 없는 장비입니다", "MissingEquipment": "창고에 없는 장비입니다",
	"InvalidActor": "장비를 바꿀 수 없는 장수입니다", "ChangedContent": "게임 데이터가 바뀌기 전의 저장입니다",
	"DeputyUnavailable": "부관을 둘 수 없는 장수입니다", "InvalidDeputy": "부관이 될 수 없는 장수입니다",
	"LordDeputy": "군주는 부관이 될 수 없습니다", "RequiredDeputy": "이번 전투에 반드시 출전해야 하는 장수입니다",
	"DuplicateAccessory": "같은 장신구를 중복 장착할 수 없습니다", "ClassTierRequired": "병종 등급이 부족합니다",
	"PrepUsed": "이번 턴에는 이미 병법을 사용했습니다", "NotUpgradeable": "강화할 수 없는 장비입니다",
	"InsufficientGold": "금이 부족합니다",
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// koreanError names an engine error for the player. An error may carry what broke after its code
// ("CorruptSave: unit … status …"): the screen shows only the code's name, the log keeps the whole.
func koreanError(msg string) string {
	code, detail, _ := strings.Cut(msg, ": ")
	if detail != "" {
		log.Printf("error: %s", msg)
	}
	if s, ok := errorNames[code]; ok {
		return s
	}
	return msg
}

type statRow struct {
	name string
	get  func(core.Stats) int
}

var statRows = []statRow{
	{"병력", func(s core.Stats) int { return s.MaxHP }}, {"병법치", func(s core.Stats) int { return s.MaxMP }},
	{"공격", func(s core.Stats) int { return s.Attack }}, {"방어", func(s core.Stats) int { return s.Defense }},
	{"정신", func(s core.Stats) int { return s.Mind }}, {"순발", func(s core.Stats) int { return s.Agility }},
	{"사기", func(s core.Stats) int { return s.Morale }},
}

// xpText shows raw experience as percent of a level bar, without a trailing ".0".
func xpText(raw int) string {
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(raw)*100/core.XPPerLevel), ".0")
}
