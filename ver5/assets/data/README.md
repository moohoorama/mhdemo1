# assets/data — ver5 game data bundle

`content.Load("assets/data")` reads every `.json` here. Top-level files hold sections of `content.Data`
(split freely); `maps/<ID>.json` holds one shared map document each, ordered by file name (B01, B02, B03).
Stage grids and graphics are derived in memory. Simple `stages/*.json` definitions remain supported for test/custom bundles.
Scenes live in `assets/scenes.json`, not here.

| File | Section |
|---|---|
| `game.json` | Title, Version, Rules, Campaign, Factions (3 shades: light, mid, dark; optional `OfficerColors`, the same three shades for named officers and commander/boss/officer-rank troops), `Grounds` / `Structures` / `States` legends (one glyph each; `Glyph` is the map-art character) |
| `terrain.json` | Terrain rules per movement group (`cavalry infantry archer machine scholar bandit`; `machine` = catapult), per layer: `Ground`, `Structure`, `State`. A layer lists `Factor`/`Cost` only where it says one; the topmost layer that does wins |
| `classes.json` | Classes (Tier/Promotes chain; `Free` = the trait every class of the line holds for free, on the line's first class only; `Pool` = learnable traits of that tier only, inherited upward; `Plan` = NPC trait plan by level; `Skills` = given skills) |
| `characters.json`, `characters_story.json` | Officers and `Template: true` soldier templates (`troop_*`). `Learn` = an officer's four own candidates (plus a weapon-granting trait), `Traits`/`TraitAt` = NPC plan, `PlanSkip` = class-plan traits an NPC leaves out |
| `traits.json`, `skills.json` | Trait effects (vocab.go keys) and skills; spells and special moves open through `Requires` traits |
| `equipment.json`, `items.json` | Equipment (slots weapon/armor/accessory) and items (`hp`/`mp`/`hp_mp`/`cure`/`promote`/`learn_trait`) |
| `shops.json` | Shops (items sold, `Smith` for upgrades) |
| `migration.json` | `Migration`: how a save from before the ver6 growth reform (`rules-15`) is carried over — `Removed` (trait dropped → trait it merged into, `""` for none) and `OldCost` (ver5 cost of a trait a save loses, refunded as the larger of it and `Rules.LearnCost`). Kept as written when traits change again (docs/system-save.md) |
| `random_seeds.json` | `RandomSeeds`: word lists for seed phrases and `ExcludedUniques` (trait groups never drawn as an officer's own candidates in random mode: 연전·필살) |
| `script.json` | Scenario nodes |
| `maps/*.json` | Shared editor/game map: cells of three layers (ground, structure, state), exterior, spawns, rewards, duels, `Next` node |

## Id conventions

- Every map key and reference is an English snake_case id; Korean appears only in `Name`, `Desc`, `Text`, `Biography` (and choice labels).
- Characters use pinyin matching portrait/sprite stems (`liubei`, `lubu`, ...). Soldier templates: `troop_turban`, `troop_footman`, `troop_archer`.
- Classes: English names (`light_infantry`, `scholar`, `staff_officer`, `sorcerer`, ...). Equipment types: `sword spear bow fan` / `armor robe` / `any`.
- Skill `Tab` is empty (the command menu tab follows `Kind`) or `martial` (listed with the physical skills).
- Skills: English (`scorch`, `minor_supply`, `sweep`); traits: English (`charge_aim`, `scheme_support`); the second and third stages of a group add `_2`/`_3` (`brace_prep_2`). Spell family roots (`fire water earth relief exhort stratagem spell_seal`) are learnable traits like any other; a class line may hold one for free (`Class.Free`).
- Promotion items: `insu_mid` (tier 1) and `insu_high` (tier 2); the class is picked when one is used. Scenario events: `join-<id>`, `grant-<id>`.

## Officer biographies

`Character.Biography` is optional display text for the battle detail panel’s fourth tab. Named officers use the biographies in `docs/data-character.md`; coalition officers added for the scenario describe their in-game story. Soldier templates can omit it.

## Trait rules

- With `Rules.LearnCost` set (1000), every trait stage costs either `LearnCost` (learnable: bought with trait points; a first stage may also come from a manual) or 0 (equipment-only or plan-only: never learnable). `Class.Pool`, `Class.Free`, `Character.Learn`, `Equipment.Learn` and `learn_trait` items name learnable traits only, manuals a first stage. `MinClassTier` follows one formula (docs/logic-traits.md 2.3).
- Player characters join holding no trait but their class line's free one; they buy from `Learn` and the class pools. `Traits`/`TraitAt` are what an NPC appearance holds by level, on top of its class `Plan`.
- An `Owner` on a trait binds it to that officer's plan and `Learn` only; manuals ignore it.
- Spell families: an element root (`fire`/`water`/`earth`) + `scheme_support` (비책) for the strong single spells, + `spread` (확산) for the cross spells, + `spread_2` for the 3×3 mark spells, root + `scheme_support` + `spread_2` for the top spells.
- Rules live in docs/logic-traits.md; numbers stay in the data.

`tools/migrate/gen_data.py` regenerated this bundle from ver4 once; after that, edit the JSON directly.

## Map editor overrides

`mapeditor.json` defines terrain brush order, class families (including disabled choices),
army tabs and officer-to-army membership. These labels remain content data, separate from faction colors.
`Grounds.Surface` selects the ground atlas surface (0 water, 1 grass, 2 wasteland). Ground `U` (wasteland hill) behaves like `u` (rolling hill, grass) but stands on the wasteland surface and draws `bt_knoll_d_*`.
`Class.Family`, when present, overrides the movement group used for editor family selection.

Stage spawns can override `Class`, `Level`, `Facing` (`NE SE SW NW`),
current `HP`/`MP`, `Traits` and `Equipment`. Omitted HP starts at the derived maximum and omitted MP keeps the existing initial value (0);
explicit MP 0 is supported. Maxima are calculated by the engine, not stored overrides.
An omitted trait/equipment list uses the character definition; an explicit empty list removes those choices.
Class and equipment grants still apply. Officers must be unique; soldier templates create independent instances.
Class changes must remain in the same family, and equipment must fit the resulting class and slots.

The GUI saves exactly one map document. The game reads that same file; see
[the map format](../../docs/data-map.md). Defense XP is controlled by `Rules.ExpDefenseShare`.

## Battle events and allied AI

`Spawn.Guard` holds a unit at its spawn cell. `Spawn.AI` makes an allied spawn act in the automatic `support` phase between player and enemy phases. Such reinforcements are temporary and cannot be commanded by the player.

`Stage.Events` defines one-shot events with a stage-local `ID`. `Trigger: "boss-alone"` fires while the boss survives and all other enemies are gone. `Trigger: "duel"` fires after any ID listed in `Duels` resolves. `Spawns` contains allied AI spawns; occupied entry cells use the closest usable free cell. `Dialogue` is an ordered array of groups of `{Actor, Text}` lines. Lines in the same group appear simultaneously in battlefield speech bubbles. Executed events and spawned units survive save/load.

Equipment grants traits, some of them equipment-only (Cost 0): `retreat_sweep` (요극: after the wearer fells a foe, a half-strength normal attack on the weakest foe in its basic attack range, again while each such target falls), `sweep` (횡베기), `hit_status:` (sure ailments on a damaging physical blow) and others; see docs/data-item.md 2. The effects follow the wearer’s faction.

`Stage.Reserve` lists playable officers who sortie on top of `Max` but stand on no deployment cell; a `join` event of the stage calls each in with the level, class and gear of the sortie preparation. Event `Targets` may also name `area:N` or `<target>@area:N`, the units standing in area N when the event runs. See `docs/data-scenario-node.md` 6.2 and `docs/logic-battle-event.md` 5.2.

`Stage.TurnLimit` sets the battle round deadline. Zero or omitted means unlimited. A positive value allows the entire final round (including the enemy phase); entering the next allied round loses the battle. B01–B03 currently use 30 rounds.
