# 장비와 아이템

범위: 장비(`equipment.json`)와 아이템(`items.json`)의 필드, 장착 규칙, 장비가 주는 특성·기술, 장비 전용 효과, 대장간 강화, 소모품·인수(승급 아이템)·병법서의 사용 규칙, 보상·인벤토리·창고에서의 취급.
기준은 `assets/data/equipment.json`·`items.json`·`shops.json`·`traits.json`과 `internal/content/vocab.go`, `internal/core/`이며, 값이 다르면 이 파일들을 따른다. 개별 장비·아이템 목록은 옮기지 않는다.

주머니·보상 흐름은 [logic-campaign.md](logic-campaign.md), 필드 검증 위치는 `internal/content/validate.go`, 특성 전반은 [logic-traits.md](logic-traits.md), 능력치 계산은 [logic-combat.md](logic-combat.md), 승급·성장은 [logic-growth.md](logic-growth.md)를 본다.

## 1. 장비(`Equipment`)

| 필드 | 뜻 |
|---|---|
| `Name`, `Desc` | 표시 이름과 설명. `Name`은 비어 있을 수 없다. |
| `Slot` | `weapon`, `armor`, `accessory` 중 하나. 보조칸 추가 특성이 있으면 장신구를 둘째 칸(`accessory2`)에도 찬다. |
| `Icon` | UI 그림 `item_<Icon>`(`tools/spritetool/assets/ver5-ui`). 같은 그림을 여러 장비가 나눠 써도 된다. 게임 데이터의 모든 장비가 시트에 그림을 갖는지는 GUI 시험(`TestEveryEquipmentIconIsOnTheUISheet`)이 본다. |
| `Type` | 장착 형식. 무기는 `sword spear bow fan fist`, 방어구는 `armor robe`, 장신구는 `any`. |
| `Price` | 상점이 받는 값. 되팔면 절반을 준다. |
| `Line`, `Tier` | 단계가 있는 일반 장비의 계열(`sword spear bow fist armor robe`)과 그 계열의 단계(1 D·2 C·3 B). 둘 다 있거나 둘 다 없다. 같은 계열은 칸·종류가 같고 단계마다 하나뿐이며, `Rules.GearTiers`의 모든 단계에 장비가 있어야 한다. 고유 장비·장신구·부채는 단계가 없다. 아래 장비 단계 절. |
| `Bonus` | 병종 보너스에 더하는 6개 값. 순서는 병종 `Bonus`와 같아서 공격, 방어, 정신, 민첩, 사기, 병력이다. |
| `Traits` | 착용하는 동안 갖는 특성. 모두 `traits.json`에 있어야 한다. 단계 특성이면 그 단계를 준다. |
| `Learn` | 착용하는 동안 학습 풀에 더해지는 특성. 모두 배울 수 있는 특성(`Cost >= 1`)이어야 한다. 지금 데이터는 쓰지 않는다. |
| `Palette` | 고유한 색을 가진 말: 도트 태그 묶음(`horseSkin`·`horseMane`·`saddle` 등) → 색. 기마 병종이 이 장신구를 차면 전투 도트(배치·전투·일기토)의 말이 이 색으로 칠해진다(장수 `Look.Palette` 위에 덮음). 도보 병종은 그대로다. 예: 백마는 흰 털·흰 갈기, 절영은 검은 말, 적토마는 붉은 말. |
| `Skills` | 착용하는 동안 쓸 수 있는 기술. 모두 `skills.json`에 있어야 한다. |
| `Owner` | 추천 주인. `Playable` 인물이고 그 시작 병종이 들 수 있어야 한다. 이야기로 받은 장비는 창고로 가고 저절로 차지 않는다(`grant` 노드에 `Character`를 적은 것만 그 인물이 곧바로 찬다). 게임 AI(자동 진행·검증 실행·`_campaign`·`_balance`)만 출전 전에 창고에서 꺼내 이 인물에게 채우고(`Engine.OwnerPiece`; 플레이어의 `Space`는 채우지 않는다), 장면 이동 게임은 그 지점까지 이야기가 준 것만 채운다. 그 칸에 이미 자기 주인 장비를 찬 인물에게는 채우지 않는다. 탐험 이벤트가 준 주인 장비는 초록 안내가 장착까지 이끈다([presentation-explore.md](presentation-explore.md)). |
| `UpgradeTo`, `UpgradeCost` | 대장간에서 강화하면 바뀌는 장비와 그 값(돈). 3절. |

```json
"fangtian_halberd": {"Name": "방천화극", "Slot": "weapon", "Type": "spear", "Bonus": [4, 0, 0, 0, 0, 0], "Traits": ["halberd_sweep"]}
```

NPC 장수는 `characters*.json`의 `EquipmentAt`으로 정해 둔 장부터 장비를 더 입는다.

### 장비 단계와 등급 글자

보너스 숫자를 사용자에게는 글자로 보인다. D = 1, C = 2, B = 3, A = 4(내부 값은 숫자 그대로). 일반 장비는 장(章)에 따라 한 단계씩 오른다.

| 단계 | 장 | 검 | 창 | 활 | 무도가 장갑 | 갑옷(무장) | 옷(문관·산적·무도가) |
|---|---|---|---|---|---|---|---|
| 1 (D) | 1장 | 구리검 `copper_sword` | 구리창 `copper_spear` | 단궁 `short_bow` | 천장갑 `cloth_gloves` | 가죽갑옷 `leather_armor` | 무명옷 `cotton_clothes` |
| 2 (C) | 2장(17장 광릉부터) | 철검 `iron_sword` | 철창 `iron_spear` | 대궁 `long_bow` | 가죽장갑 `leather_gloves` | 구리갑옷 `bronze_armor` | 가죽옷 `leather_clothes` |
| 3 (B) | 3장(28장부터, 아직 판 없음) | 강검 `steel_sword` | 강창 `steel_spear` | 강궁 `steel_bow` | 철장갑 `iron_gloves` | 철갑옷 `iron_armor` | 호피복 `tiger_skin` |

무기는 주 능력치(공격) 하나가 등급 숫자이고, 갑옷은 방어와 병력이, 옷은 방어만 그 숫자다. 값은 무기 1200·2400·4800, 갑옷 1000·2000·4000, 옷 600·1200·2400이다. 어느 병종이 어느 계열을 입는지는 병종의 `Weapon`·`Armor`와 장비의 `Type`이 정한다(무장 병종은 `armor`, 문관 병종(서생·책사·세객·종사·방술사 계열)과 적병·황건적·흉적·의적·무도가·권사·권성은 `robe`, 무도가 계열 무기는 `fist`).

`Rules.GearTiers`(`game.json`)는 `{Chapter, Tier}`의 오름차순 표로, 장 번호가 `Chapter` 이상이면 그 `Tier`다. 로드할 때 전투 노드가 든 장 번호로 `Stage.GearTier`를 정한다. 전투에서 적·AI 병력(`Temp`)은 `Equipment`를 덮어쓰지 않은 스폰이라면 일반 장비를 그 스테이지의 단계로 바꿔 입는다(`Data.GearAt`, 같은 `Line`의 그 단계 장비). 스폰이 `Equipment`를 적으면 그대로 입는다. 단계가 없는 고유 장비는 그대로다. 새로 합류하는 장수도 합류하는 전투의 단계로 바꿔 입는다. 시작 장비는 모두 1단계로 적고, 병종이 못 드는 장비는 `refitGear`가 값이 가까운 같은 칸의 상점 장비로 바꾼다(단계마다 값이 같아 같은 단계끼리 맞는다).

상점 `weapons`는 1단계, `weapons_iron`은 2단계, `weapons_steel`은 3단계 장비를 판다. 19장 업의 대장간이 `weapons_iron`이라, 철 계열은 업부터 살 수 있다. 그 탐험에서 처음 팔리는 물건이 있는 상점(`Data.NewStock`, [presentation-explore.md](presentation-explore.md) "새 상품 안내")은 탐험 안내 판(대장장이와 그 가게로 드는 문)이 빨강이고(`plateHot`), 아니면 노랑이다. 업은 처음이라 빨강이고, 다음 탐험에서는 다시 노랑이다.

### 장착 규칙

- 한 사람은 `Slot`마다 하나씩 장비를 가진다. 보조칸 추가 특성이 있으면 장신구를 하나 더 찬다(`accessory2`). 같은 장신구를 두 칸에 함께 찰 수는 없다(`DuplicateAccessory`).
- 무기는 병종의 `Weapon`, 방어구는 병종의 `Armor`와 `Type`이 같아야 한다(`Data.Carries`). 특성의 `wield:<무기 종류>` 효과가 있으면 그 종류의 무기도 장착한다(다재다능은 검과 창). 장신구는 형식 제한이 없다. 시작 장비, 스폰의 `Equipment`, 저장 복원, 맵 편집기의 장비 목록이 모두 같은 규칙으로 검사한다.
- 장착과 해제(`equip`, `unequip`)는 탐험 걷기와 출전 준비에서 되고, 플레이어블 인물이며 전사하지 않았고 부관이 아닌 인물에게만 된다. 장착은 창고(`Warehouse`)의 장비를 쓰고, 같은 칸에 있던 장비는 창고로 돌아간다. 해제한 장비도 창고로 간다.
- 부관으로 임명되면 그 인물의 장비는 창고로 가고, 일기토에서 전사한 플레이어블 인물의 장비도 창고로 돌아간다.
- 장비의 보너스·특성·기술은 착용하는 동안만 적용된다. 장비 특성은 학습 풀을 넓히지 않고, 부관의 장비 특성은 주장에게 건너오지 않는다. 같은 무리의 특성을 배운 것·장비·부관이 함께 주면 가장 높은 단계 하나만 적용된다([logic-traits.md](logic-traits.md) 2.2절).
- 승급해 새 병종이 들 수 없게 된 장비는 창고로 간다([logic-growth.md](logic-growth.md) 4절).

## 2. 장비 특수 효과

장비의 `Traits`가 가리키는 특성이 효과 키를 가진다. 키는 `internal/content/vocab.go`의 어휘다. 고유 장비 대부분은 배울 수 있는 특성(또는 그 위 단계)을 주고, 그 효과는 [logic-traits.md](logic-traits.md)와 `traits.json`이 맡는다. 아래는 장비로만 붙는 효과다. 효과는 착용자의 진영(아군·적군)을 따른다.

### retreat_sweep (요극, 방천화극)

착용자의 행동 도중 적 하나가 퇴각하면, 착용자의 일반 공격 사거리 안에 있는 살아 있는 적 1기에게 일반 공격을 한다. 대상은 체력이 가장 낮은 적이고, 같으면 유닛 ID 순으로 앞선 적이다. 그 대상도 퇴각하면 같은 규칙으로 다음 1기를 공격하고, 대상이 버티거나 사거리 안에 적이 없거나 착용자가 퇴각하면 멈춘다.

- 일반 공격이므로 명중, 치명, 2회 공격, 반격이 보통 공방과 같이 적용된다. 추가 공격의 기본 공격 계수는 효과 값(0.5)만큼, 곧 피해 50%다.
- 연쇄는 추가 공격의 대상이 퇴각할 때만 이어진다. 범위 공격으로 주변 적만 퇴각한 경우는 이어지지 않는다.
- 일기토 결과로 적이 퇴각한 경우에도 승자(착용자)에게 일어난다([logic-duel.md](logic-duel.md)).
- 지속 피해(독, 화상)로 퇴각한 경우는 일어나지 않는다.
- 추가 공격마다 `followup-start`, `followup-end` 이벤트가 나간다. 퇴각이 일어나면 시작에 `retreat-sweep` 이벤트가 하나 나가고, 연쇄 중에는 다시 나가지 않는다.

### sweep (횡베기, 청홍검)

효과 값이 피해 비율이다. 착용자가 근접으로 칠 때 대상과 함께, 공격자 주변 8칸 가운데 대상 쪽(정면에서 좌우 90° 안) 네 칸의 적도 그 비율로 피해를 받는다. 바로 앞 칸은 빼서 장창 2칸 공격도 같은 네 칸이다. 방향은 긴 축, 같으면 대각선이다(`blowDir`). 대상 밖 피해 비율의 상한(`SideShareMax`)을 따른다.

### `hit_status:` + 상태이상 (봉격 공격·봉책 공격·부동 공격)

효과 값이 턴 수다. 착용자의 물리 타격이 명중해 피해를 주면 대상에게 그 상태이상을 반드시 건다(명중 판정 없음). 유성추는 봉격(`disarm`, 물리 병법 불가), 이광의 활은 봉책(`seal`, 책략 불가), 적궁백시는 부동(`root`, 이동 불가)을 2턴 건다. 상태이상 면역(엄명)은 막는다. 반격·협공의 타격에도 걸린다.

### 그 밖의 장비 전용 효과

| 특성(장비) | 효과 키 | 뜻 |
|---|---|---|
| 회심(헌원검) | `crit_always`·`spell_crit` | 일반 공격과 공격 책략이 반드시 치명타 |
| 천명(옥새) | `aura_buff:` | 매 차례 인접 아군의 공격·방어·사기 강화 |
| 제황(제황갑) | `hp_scale` | 최대 병력 2배 |
| 콩주머니(콩주머니) | `pouch_heal`·`pouch_bonus` | 피격 뒤 잃은 병력이 기준 이상이면 콩(`Rules.PouchItem`) 1개를 먹어 회복. 2단계는 회복량이 늘고 물심양면과 더한다 |
| 명상(삼략) | — | 명상 책략을 연다(병력을 깎아 병법치를 채움) |
| 풍채(비단 도포) | `charm` | 매력을 높게 센다(최대 병력과 부관 보정률, [logic-growth.md](logic-growth.md) 3절) |
| 윤건(제갈건) | `mana_max` | 최대 병법치에 더한다([logic-combat.md](logic-combat.md) 2.1절) |

값은 `traits.json`이 기준이다.

## 3. 대장간 강화

- 대장간 상점(`shops.json`의 `Smith: true`)에서 `UpgradeTo`가 있는 장비를 `UpgradeCost`만큼 돈을 내고 `UpgradeTo` 장비로 바꾼다(`upgrade_equip`). 플레이어 장수가 찬 장비(그 칸 그대로)나 창고의 장비를 바꿀 수 있다. 돈이 모자라면 `InsufficientMoney`다.
- 강화한 장비는 같은 보너스에 그 특성의 다음 단계를 준다(청룡언월도 관통 → 청룡언월도·강 관통 2단계, 병법입문 독려 → 병법입문·강 독려 2단계 → 병법입문·극 독려 3단계). 이름은 `·강`·`·극`을 붙인다.
- 지금 데이터의 값은 다음 단계 특성 비용의 5배다.

## 4. 아이템(`Items`)

| 필드 | 뜻 |
|---|---|
| `Name`, `Desc` | 표시 이름과 설명. 병법서는 비우면 특성에서 채운다. |
| `Icon` | UI 그림 `item_<Icon>`. 병법서는 비우면 `primer`. |
| `Effect` | `hp`, `mp`, `hp_mp`, `cure`, `promote`, `learn_trait` 중 하나. 다른 값은 로드 오류. |
| `Amount` | `hp`·`hp_mp`의 병력 회복량, `mp`의 병법치 회복량. 1 이상. |
| `MPAmount` | `hp_mp`의 병법치 회복량. 1 이상. |
| `Tier` | `promote`가 만드는 병종의 등급: 1 중급, 2 상급. 1 이상 `Rules.PromoteLevels` 길이 이하. 병종은 쓸 때 고른다. |
| `Trait` | `learn_trait`가 가르치는 특성. `traits.json`에 있어야 한다. |
| `Owner` | `learn_trait`가 묶인 장수. 무작위 모드에서 그 장수가 아직 `Trait`를 가졌으면 그대로, 아니면 그 장수의 특성 가운데 선행 없는 가장 비싼 것을 가르친다([logic-traits.md](logic-traits.md) 3.4절). |
| `Price` | 상점이 받는 값. 되팔면 절반을 준다. |

```json
"bean": {"Name": "콩", "Effect": "hp", "Amount": 800, "Price": 200}
"insu_mid": {"Name": "중급 인수", "Icon": "insu", "Effect": "promote", "Tier": 1, "Price": 2000}
"manual_pursuit": {"Effect": "learn_trait", "Trait": "pursuit", "Price": 10000}
```

인수는 `insu_mid`(중급)와 `insu_high`(상급) 둘이다(`assets/data/README.md`).

### 사용

회복·해제 아이템은 전투 중 `item` 명령으로 쓴다. 성공하면 쓴 유닛의 이동과 행동이 모두 끝난다. 플레이어 아군은 공용 `Inventory`에서, 적과 동맹군(`AI` 아군)은 자기 `Items`에서 소모한다. 시작 재고는 적이 `Rules.EnemyStock`, 동맹군이 `Rules.AllyStock`이다.

- `hp`, `mp`, `hp_mp`, `cure`: 쓰는 유닛과 같은 진영이고 거리가 1 이하(자기 자신 포함)인 살아 있는 대상 하나에게 쓴다. `hp`는 병력을 최대치까지 채운다. `mp`와 `hp_mp`의 병법치는 최대치를 넘어서도 오르고, 넘친 병법치는 차례 시작 회복에서 깎이지 않는다. `cure`는 해로운 상태를 모두 푼다. 쓴 유닛에게 `item_power`(물심양면)가 있으면 회복량이 그만큼 늘어난다. 의술(`heal_bonus`)은 회복 책략에만 붙고 아이템에는 붙지 않는다. 특성 `item_share`(보급)가 있으면 대상 주변의 같은 진영 유닛 가운데 병력이 가장 적은 한 명에게도 같은 효과가 간다. 이미 행동했으면 `ActionSpent`. 준비병법을 쓴 차례에도 쓸 수 있다.
- `promote`(인수): 전투 밖에서만 쓴다 — 탐험에서 걸을 때, 전투 노드의 출전 준비, 배치 중(`CanLearn`과 같은 때, 이벤트 대사 중은 아님). 전투 중에는 `PromoteAway`로 거부되고 전투의 합법 명령에도 없다. 명령은 `{Kind: "item", Target: 장수, Item, Option}`이고 `Target`이 승급할 장수(부관이어도 됨), `Option`이 고른 병종이다. 현재 병종의 `Promotes`에 있어야 하고(갈래가 하나면 비워도 그 병종) 인수의 `Tier`가 현재 병종 `Tier` + 1이어야 하며(`InvalidPromotion`), 인물 레벨이 `Rules.PromoteLevels[현재 병종 Tier]`(20·40) 이상이어야 하며(`InsufficientLevel`), 인수가 인벤토리에 있어야 한다(`MissingItem`). 쓰면 인수 하나가 줄고 병종이 바뀌며, 배치 중이면 그 유닛의 병력·병법이 찬다. `promotion` 이벤트(`Actor`·`Text` 모두 그 장수)가 나가고, 새 병종이 들 수 없는 장비는 창고로 돌아가며 장비마다 `unequip` 이벤트(`Actor` 장수, `Target` 장비)가 나간다. 다른 아이템은 전투 밖에서 `WrongPhase`. `Engine.PromotionsAway(item, 장수)`가 지금 쓸 수 있는 병종(또는 이유)을 준다.
- `learn_trait`(병법서): 인수와 같은 때·같은 명령으로 플레이어 장수에게 쓴다. 그 특성을 영구히 배운다. 쓸 수 있는 조건은 [logic-traits.md](logic-traits.md) 3.4절.

## 5. 얻는 길

- 시작 인벤토리: `game.json`의 `Campaign.Inventory`(아이템).
- 승리 보상: 스테이지의 `Reward`(아이템, `Inventory`로).
- 노드 부여: `grant` 노드는 `Item`이 장비면 `Warehouse`로, 아이템이면 `Inventory`로 넣는다.
- 상점: `shops.json`의 상점이 `Items`를 `Price`에 판다. 대장간(`Smith`)은 강화도 한다(3절).
- 장비는 일기토 전사나 부관 임명으로 창고에 돌아오는 경우 외에 소모되지 않는다. 아이템 주머니와 창고의 키는 각각 `Items`, `Equipment`에 있어야 하며 아니면 불러오기가 `CorruptSave`로 거부한다. 데이터가 바뀐 뒤 불러오는 세이브(`RestoreChanged`)는 데이터에서 빠진 아이템·장비를 버리고, 장수가 더는 들 수 없는 장착 장비를 창고로 돌린다.
