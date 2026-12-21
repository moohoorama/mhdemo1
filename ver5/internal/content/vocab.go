package content

// The engine's vocabulary. A data bundle names things freely (characters, classes, items,
// skills, traits); it can only combine these identifiers, and new ones need engine code.

// Trait effects. A trait's Effects maps one of these keys to a number; a flag is 1.
// Effects of the same key from several traits (own, deputy, equipment) add up. Keys ending in ':' take
// a status (or an element, or a weapon type) after them.
const (
	FxDiagonal           = "diagonal"             // the melee reach also takes the four diagonal cells
	FxLongReach          = "long_reach"           // the melee reach runs two cells along the four straight lines
	FxRetreatSweep       = "retreat_sweep"        // defeats trigger one extra strike on surrounding foes, its normal-attack coefficient being the value
	FxCritAlways         = "crit_always"          // physical attacks always crit
	FxCritBoost          = "crit_boost"           // added to the critical multiplier of its blows
	FxSpellCrit          = "spell_crit"           // landed attack spells always crit
	FxCritAmbush         = "crit_ambush"          // physical attacks always crit from an ambush tile (woods, mountains)
	FxCritScholar        = "crit_vs_scholar"      // physical attacks on a scholar class always crit
	FxCritMounted        = "crit_vs_mounted"      // physical attacks on a mounted class always crit
	FxCritWounded        = "crit_vs_wounded"      // attacks on a target at half HP or less always crit
	FxDoubleAlways       = "double_always"        // second strike chance is 100%
	FxDoubleVsAiling     = "double_vs_ailing"     // second strike chance is 100% against a foe whose stats are lowered
	FxAssist             = "assist"               // follows an ally's physical attack on a foe in reach; value is the damage share
	FxRetaliate          = "retaliate"            // counters every physical attack, from any distance
	FxGuardian           = "guardian"             // counters at this share a melee attacker of an adjacent ally that it can reach
	FxSplashCross        = "splash_cross"         // physical attack also hits the cross; value is the damage share
	FxSplashCrossRanged  = "splash_cross_ranged"  // ranged physical attack also hits the cross; value is the damage share
	FxSplashSquare       = "splash_square"        // physical attack also hits the 3x3; value is the damage share
	FxSplashSquareRanged = "splash_square_ranged" // ranged physical attack also hits the 3x3; value is the damage share
	FxPierce             = "pierce"               // the enemy behind the target takes this share
	FxFlank              = "flank"                // a physical strike, melee or ranged, also hits the two cells beside the target; value is the damage share
	FxSweep              = "sweep"                // a melee strike also hits the four cells around the striker on the target's side; value is the damage share
	FxHeavy              = "heavy"                // added to the share of its counters, second strikes and side blows
	FxCounterBoost       = "counter_boost"        // added to the share of its counters
	FxKnockback          = "knockback"            // a landed first blow pushes the target one cell back; where it cannot go, the blow deals this share more
	FxTerrainCap         = "terrain_cap"          // the target's terrain factor counts at most 1
	FxTerrainFloor       = "terrain_floor"        // its own terrain factor counts at least 1
	FxGrassFactor        = "grass_factor"         // its own terrain factor grows by this much on bare grassland
	FxTerrainFactor      = "terrain_factor"       // its own terrain factor grows by this much on any ground
	FxWetFactor          = "wet_factor"           // its own terrain factor grows by this much in water, a ford, under a bridge or on a wet patch
	FxSwimFactor         = "swim_factor"          // its own terrain factor grows by this much in open water (no bridge, no ford)
	FxCastleFactor       = "castle_factor"        // its own terrain factor grows by this much on castle cells (castle, inside, pass, open gate)
	FxAmbushFactor       = "ambush_factor"        // terrain factor grows on ambush cells or highlands
	FxWard               = "ward:"                // + element: spells of the element on it deal this share less
	FxDeputyPlus         = "deputy_plus"          // its deputy's attributes count this much higher when they are blended in
	FxPoison             = "poison_on_hit"        // landed attacks and hostile spells poison
	FxPoisonBoost        = "poison_boost"         // the poison it puts on deals this many times more
	FxLifeSteal          = "life_steal"           // heals this share of damage dealt
	FxPlunder            = "plunder"              // each landed physical blow of a player's unit brings the party this much money
	FxMissHalf           = "miss_half"            // a missed physical blow still deals this share
	FxOutnumbered        = "outnumbered"          // attack and defense grow by this share for each foe in the eight cells around
	FxCompanions         = "companions"           // attack and defense grow by this share for each ally in the eight cells around
	FxFormationDefense   = "formation_defense"    // defense grows by this share per adjacent ally
	FxRangedDefense      = "ranged_defense"       // defense counts this share higher against ranged physical blows
	FxMeleeWard          = "melee_ward"           // melee physical blows on it deal this share less
	FxMobileAttack       = "mobile_attack"        // after walking, its physical blows deal this share more until its next turn
	FxMobileGuard        = "mobile_guard"         // after walking, physical blows on it deal this share less until its next turn
	FxRangePower         = "range_power"          // its ranged physical blows deal this share more for each cell of distance beyond two, up to four cells
	FxDenseFire          = "dense_fire"           // its ranged physical blows deal this share more for each adjacent ally
	FxCastleDefenseMind  = "castle_defense_mind"  // defense is at least mind on castle terrain
	FxReprisal           = "reprisal"             // positive damage accumulates a damage bonus
	FxStatIncrease       = "stat_increase:"       // stackable officer and deputy battle-stat increase
	FxLone               = "lone"                 // attack and defense grow by this share with no ally in the eight cells around
	FxChargePower        = "charge_power"         // attack grows by this share for each cell walked, until its next turn
	FxChargeShock        = "charge_shock"         // a melee attack after walking this many cells lowers the target's defense
	FxChargeAccuracy     = "charge_accuracy"      // physical hit chance grows by this many percentage points for each cell walked this turn
	FxMountedShot        = "mounted_shot"         // direct ranged accuracy after moving at least three cells
	FxOpening            = "opening"              // its blows deal this share more of the target's HP share above half
	FxDesperate          = "desperate"            // at half HP or less its blows deal this share more
	FxGrit               = "grit"                 // at half HP or less blows on it deal this share less
	FxHoldGround         = "hold_ground"          // ending its own turn without walking, defense grows by this share until its next turn
	FxRangedSure         = "ranged_sure"          // its ranged attacks always hit
	FxRout               = "rout:"                // + status: defeating a foe lowers that stat of the foes around it
	FxHitDebuff          = "hit_debuff:"          // + status: a landed physical hit lowers that stat of the target
	FxTurnBuff           = "turn_buff:"           // + status: a buff (Rules.BuffPercent) on itself each own turn
	FxCrush              = "crush"                // felling a foe lowers every stat of the foes around it
	FxScorn              = "scorn"                // physical blows from a foe at least 10 below its 무력 deal this share less
	FxImmune             = "immune:"              // + element: spells of the element deal it no damage, no critical, no mark
	FxAuraBuff           = "aura_buff:"           // + status: a buff (Rules.BuffPercent) on the allies around it each own turn
	FxBulwark            = "bulwark"              // blows above this share of max HP deal half above it
	FxCritImmune         = "crit_immune"          // a blow that would crit is blocked
	FxRangedImmune       = "ranged_immune"        // ranged attackers always miss
	FxRangedWard         = "ranged_ward"          // ranged physical blows on it deal this share less
	FxMagicWard          = "magic_ward"           // enemy attack spells on it deal this share less
	FxCounterWard        = "counter_ward"         // counters struck back at it lose this much of their share
	FxStartMana          = "start_mana"           // starts a battle with this share of its max spell points
	FxReflect            = "reflect"              // returns an attack spell to its caster
	FxReflectStatus      = "reflect_status"       // returns a harmful status spell to its caster
	FxMove               = "move"                 // movement points
	FxMountMove          = "mount_move"           // movement points while the unit is mounted
	FxIgnoreMoveCost     = "ignore_move_cost"     // terrain never slows
	FxIgnoreTileState    = "ignore_tile_state"    // ignores harmful tile state penalties (embers, puddles, rubble)
	FxIgnoreZOC          = "ignore_zoc"           // zone of control never stops
	FxHaste              = "haste"                // each turn, a movement buff of this many points
	FxAuraHaste          = "aura_haste"           // each turn, a movement buff of this many points on the allies around it
	FxRangedReach        = "ranged_reach"         // ranged attacks reach this many cells farther
	FxMountedRange       = "mounted_range"        // mounted classes may shoot at this distance
	FxPalmRange          = "palm_range"           // melee classes may launch ranged physical strikes at this distance (장풍)
	FxHighlandReach      = "highland_reach"       // ranged attacks shot from high ground reach this many cells farther
	FxCloseShot          = "close_shot"           // ranged basic attacks may also shoot at distance 1
	FxSpellRange         = "spell_range"          // spell reach
	FxSpellSure          = "spell_sure"           // its damaging spells always hit
	FxConfusionSure      = "confusion_sure"       // its single-target confusion spell always hits
	FxSpellStat          = "spell_stat:"          // + stat: a damaging spell that hurts lowers that stat (Rules.BuffPercent)
	FxDebuffTurns        = "debuff_turns"         // extra turns on the stat debuffs, confusion and ailments this unit casts
	FxCritConfusion      = "crit_confusion"       // a physical critical applies confusion
	FxRangedSlow         = "ranged_slow"          // move reduction from its first direct hit, melee or ranged
	FxManaDrain          = "mana_drain"           // share of target's max MP drained by its first direct hit
	FxStillRecovery      = "still_recovery"       // extra natural recovery as a share after a turn without movement
	FxAuraCleanStats     = "aura_clean_stats"     // clears ailments and debuffs on self and nearby allies at their turn start
	FxHPScale            = "hp_scale"             // fraction added to maximum HP
	FxMPScale            = "mp_scale"             // fraction added to maximum MP
	FxPhysicalWard       = "physical_ward"        // physical damage this unit ignores
	FxLowHPStats         = "low_hp_stats"         // attack and defense bonus at one percent HP
	FxSpellSlow          = "spell_slow"           // movement points lost next turn by enemies damaged by its spells
	FxSpellRoot          = "spell_root"           // turns of root applied to enemies hit by its hostile spells
	FxSpellWard          = "spell_ward"           // enemy spells on it succeed this many percentage points less often
	FxChain              = "chain"                // single-target spells also reach the weakest of the target's side in the eight cells around it
	FxSure               = "sure:"                // + element: spells of the element never fail
	FxCritElement        = "crit:"                // + element: spells of the element always crit
	FxPower              = "power:"               // + element: spells of the element deal this share more
	FxPatience           = "patience"             // spells deal (spell points − 50)% more above 50 spell points
	FxFinisher           = "finisher"             // spells deal this share of the target's missing HP fraction more
	FxDispelBuffs        = "dispel_buffs"         // its attack and status spells strip the target's buffs
	FxSpellLeech         = "spell_leech"          // casting an attack spell restores this share of its max HP
	FxDispel             = "dispel"               // enemy attack and status spells never land on it
	FxStatusImmune       = "status_immune"        // harmful statuses never land
	FxStatusWard         = "status_ward"          // harmful statuses never land on the allies next to it
	FxHealBonus          = "heal_bonus"           // heal spells it casts grow by this share
	FxAura               = "aura_heal"            // adjacent allies recover this share at turn start
	FxAuraMana           = "aura_mana"            // adjacent allies recover this share of their max spell points at turn start
	FxItemShare          = "item_share"           // items also affect the weakest ally in the eight cells around the target
	FxItemPower          = "item_power"           // items it uses restore this share more
	FxManaRegen          = "mana_regen"           // spell points regenerate this many times faster
	FxBloodCost          = "blood_cost"           // missing spell points are paid in HP at this ratio
	FxRegen              = "regen"                // recovers this share of max HP at turn start
	FxWoundRegen         = "wound_regen"          // recovers this share of its missing HP at turn start
	FxBuffExtend         = "buff_extend"          // buffs it casts last this many turns longer
	FxDefenseMindBalance = "defense_mind_balance" // the lower of equipped defense and mind rises to their average
	FxLastStand          = "last_stand"           // survives its first fall with 1 HP
	FxCostHalf           = "cost_half"            // skill costs are halved
	FxCleanse            = "cleanse"              // harmful statuses end at turn start
	FxSpellCure          = "spell_cure"           // its spells on its own side (heal, buff, ...) also end the target's harmful statuses
	FxAbsorbMana         = "absorb_mana"          // defeating a foe takes the spell points the foe had left
	FxCritAiling         = "crit_vs_ailing"       // attacks and spells on a foe with an ailment always crit
	FxPassAilments       = "pass_ailments"        // at turn start its harmful statuses pass to an adjacent enemy
	FxBlendBonus         = "blend_bonus"          // the lower of equipped attack and mind rises to their average
	FxDeputyAppoint      = "deputy_appoint"       // may name a deputy
	FxWield              = "wield:"               // + weapon type: may also equip weapons of that type
	FxEvade              = "evade"                // physical attacks on it hit this many percentage points less often
	FxAccuracy           = "accuracy"             // its physical attacks hit this many percentage points more often
	FxPouchHeal          = "pouch_heal"           // after an attack hurts it and leaves it standing, it recovers this many HP
	FxHitStatus          = "hit_status:"          // + harmful status: a landed physical hit puts that status on the target for this many turns
	FxDoubleWard         = "double_ward"          // the second strike of an attack on it is blocked
	FxCharm              = "charm"                // its 매력 counts this much higher (max HP, deputy blend)
	FxManaMax            = "mana_max"             // its max spell points grow by this many
	FxManaPlus           = "mana_plus"            // it recovers this many more spell points each turn
	FxSpellMimic         = "spell_mimic"          // may use every stratagem of living units orthogonally adjacent (allies and foes)
	FxStoneMark          = "stone_mark"           // ranged physical hits leave earth rubble ('r') marks on struck cells
	FxEmplacedReach      = "emplaced_reach"       // extra ranged reach when the unit has not moved this turn
	FxTrample            = "trample"              // melee blows also strike the two cells at exact ±90° around the attacker
	FxDoublePower        = "double_power"         // extra damage share on the second strike of a double attack
	FxSpellInvert        = "spell_invert"         // hostile stratagem hits invert all positive stat buffs on the target into debuffs
	FxArmorPierce        = "armor_pierce"         // physical attacks (including counters) ignore this share of target defense
	FxSurroundedDefense  = "surrounded_defense"   // defense bonus per adjacent enemy in the 8 surrounding cells
	// Reform trait effects
	FxExtraSubSlot     = "extra_sub_slot"     // adds an extra accessory slot (duplicate accessory still disallowed)
	FxDmgAmbush        = "dmg_ambush"         // extra damage share on ambush tiles (woods, mountains)
	FxDmgScholar       = "dmg_vs_scholar"     // extra damage share against scholar classes
	FxDmgMounted       = "dmg_vs_mounted"     // extra damage share against mounted classes
	FxDmgWounded       = "dmg_vs_wounded"     // extra damage share against foes at half HP or less
	FxHighlandPower    = "highland_power"     // extra ranged physical damage share when shooting from highlands
	FxSpellLeechDamage = "spell_leech_damage" // heals this share of actual attack spell damage dealt
	FxAuraWoundHeal    = "aura_wound_heal"    // adjacent allies recover this share of their missing HP at turn start
	FxLastStandInvuln  = "last_stand_invuln"  // survives first fall with 1 HP and takes no damage until next own turn
	FxHitManaSteal     = "hit_mana_steal"     // steals up to this flat MP per landed physical blow
	FxOpeningThreshold = "opening_threshold"  // HP share above which FxOpening starts (0 = legacy 0.5; 0.75 = reform stage 1)
	FxLowHPAttack      = "low_hp_attack"      // attack grows by missing HP ratio below 50% (value 1 = +1% per 1% below 50%)
	FxLowHPDefense     = "low_hp_defense"     // defense grows by missing HP ratio below 50%
	FxCrossAuraBuff    = "cross_aura_buff:"   // + status: own turn auto-buffs self and 4 orthogonal cells for 3 turns
	FxCrossAuraHaste   = "cross_aura_haste"   // own turn auto-haste on self and 4 orthogonal cells for 3 turns
	FxRangePowerStep   = "range_power_step"   // ranged physical damage per cell from distance 1, capped at +20%
	FxPalmMelee        = "palm_melee"         // grants diagonal + straight 2-cell melee reach (all melee judgment)
	FxCastleBalanceAvg = "castle_balance_avg" // on castle cells, raises lower of defense/mind to their average
	FxScornGap         = "scorn_gap"          // minimum strength gap for FxScorn (0 = legacy >=10; 20 = >20)
	FxDebuffTurnsOnly  = "debuff_turns_only"  // extra turns on stat debuffs only (excludes ailments)
	FxBuffExtendAll    = "buff_extend_all"    // extra turns on all buffs cast/applied by this unit including 1-turn auras
	FxCostReduce       = "cost_reduce"        // fractional MP cost reduction (e.g. 0.25 or 0.50)
	FxMagicWardPassive = "magic_ward_passive" // permanent passive magic damage reduction share (not a turn buff)
	FxAuraBuffSelf     = "aura_buff_self:"    // + status: 1-turn aura buff on self and 8 surrounding allies
	FxAuraHasteSelf    = "aura_haste_self"    // 1-turn movement +2 aura on self and 8 surrounding allies
	FxPouchBonus       = "pouch_bonus"        // extra healing share for ration pouch (additive with item_power)

	FxCritChance       = "crit_chance"        // percentage points added to its critical chance (physical blows and attack spells)
	FxDoubleChance     = "double_chance"      // percentage points added to its second strike chance
	FxCritWeaker       = "crit_vs_weaker"     // a landed physical blow on a foe of lower 무력 always crits
	FxSchemeVsDull     = "scheme_vs_dull"     // on a foe of lower 지력: hostile spells always land, attack spells always crit
	FxPhysicalPower    = "physical_power"     // coefficient added to every physical blow it deals
	FxMomentum         = "momentum"           // coefficient added to its blows and spells for each kind of buff on it (five at most)
	FxWeakPoint        = "weak_point"         // coefficient added to its blows and spells for each kind of debuff on the target (five at most)
	FxOpeningFlat      = "opening_flat"       // coefficient added while the target's HP share is at least FxOpeningThreshold
	FxGallopPierce     = "gallop_pierce"      // the first blow of an ordered physical attack ignores this share of defense per cell walked this turn
	FxGallopAccuracy   = "gallop_accuracy"    // that first blow hits this many percentage points more often per cell walked
	FxMPStat           = "mp_stat:"           // + stat: the stat grows by this share for each spell point it holds
	FxKillManaPct      = "kill_mana_pct"      // felling a foe restores this share of its max spell points
	FxHurtMana         = "hurt_mana"          // each attack that hurts it restores this many spell points
	FxBuffSpread       = "buff_spread"        // a buff it puts on is put once more around an ally next to the first target
	FxSpreadHeal       = "spread_heal"        // a spread buff heals this share of max HP for each kind of buff the target holds
	FxHealTaken        = "heal_taken"         // every heal it receives grows by this share
	FxComeback         = "comeback"           // the share of max HP it recovers is added to the first blow of its next direct attack
	FxEncourage        = "encourage"          // an ally it heals deals this much more with the first blow of its next direct attack
	FxWidenSupport     = "widen_support"      // its 독려 and 상태이상치료 spells cover one shape wider
	FxErosion          = "erosion"            // its attack spells leave erosion: terrain marks hurt the target this many times over
	FxStealBuffs       = "steal_buffs"        // at its turn start it takes a foe's buffs in the eight cells around for itself
	FxReprisalAlly     = "reprisal_ally"      // blows on allies in the eight cells around also count for FxReprisal
	FxSuppressCross    = "suppress_cross"     // a landed direct shot slows the target and the foes beside it by this many movement points
	FxMarkPower        = "mark_power"         // coefficient added to direct blows on a foe standing on an ember, puddle or rubble mark
	FxRainBuff         = "rain_buff:"         // + status: in rain, a buff on itself at each own turn start
	FxEmberImmune      = "ember_immune"       // embers take nothing from it at its turn start
	FxGuerrillaMana    = "guerrilla_mana"     // spell points more at its turn start on ambush cells
	FxGuerrillaPower   = "guerrilla_power"    // coefficient added to its physical blows on ambush cells
	FxGuerrillaRegen   = "guerrilla_regen"    // share of max HP it recovers at its turn start on ambush cells
	FxMarch            = "march"              // one movement point more for each this many spell points it holds
	FxCritHeal         = "crit_heal"          // a landed critical of its direct attack heals this share of max HP, once an action
	FxEvadeCounterCrit = "evade_counter_crit" // dodging a physical blow makes the first blow of its next counter a critical
	FxAllyRoutBuff     = "ally_rout_buff:"    // + status: another ally felling a foe in the eight cells around buffs it for a turn
	FxMissDebuff       = "miss_debuff:"       // + status: a missed blow of its direct physical attack lowers that stat of the target
	FxPushSlow         = "push_slow"          // pushing a foe slows it and the foes beside where it lands by this many movement points
	FxShotSlow         = "shot_slow"          // a landed first direct shot slows its target this many movement points more (added to FxRangedSlow)
)

// TraitEffects lists every trait effect key; keys ending in ':' take a status, element or weapon type after it.
var TraitEffects = map[string]bool{}

func init() {
	for _, k := range []string{FxDiagonal, FxLongReach, FxRetreatSweep, FxCritAlways, FxCritBoost, FxSpellCrit, FxCritAmbush, FxCritScholar,
		FxCritMounted, FxCritWounded, FxDoubleAlways, FxDoubleVsAiling, FxAssist, FxRetaliate, FxGuardian, FxSplashCross, FxSplashCrossRanged, FxSplashSquare, FxSplashSquareRanged,
		FxPierce, FxFlank, FxSweep, FxHeavy, FxCounterBoost, FxKnockback, FxTerrainCap, FxTerrainFloor, FxGrassFactor, FxTerrainFactor, FxWetFactor, FxSwimFactor, FxCastleFactor, FxAmbushFactor, FxWard, FxDeputyPlus, FxPoison, FxPoisonBoost, FxLifeSteal, FxPlunder,
		FxMissHalf, FxOutnumbered, FxCompanions, FxFormationDefense, FxRangedDefense, FxMeleeWard, FxMobileAttack, FxMobileGuard, FxRangePower, FxDenseFire, FxCastleDefenseMind, FxReprisal, FxStatIncrease, FxLone, FxChargePower, FxChargeShock, FxChargeAccuracy, FxMountedShot, FxOpening,
		FxDesperate, FxGrit, FxHoldGround, FxRangedSure, FxRout,
		FxHitDebuff, FxTurnBuff, FxCrush, FxScorn, FxImmune, FxAuraBuff, FxBulwark, FxCritImmune, FxRangedImmune, FxRangedWard, FxMagicWard, FxCounterWard, FxStartMana, FxReflect, FxReflectStatus,
		FxMove, FxMountMove, FxIgnoreMoveCost, FxIgnoreTileState, FxIgnoreZOC, FxHaste, FxAuraHaste, FxRangedReach, FxHighlandReach, FxMountedRange, FxPalmRange, FxCloseShot, FxSpellRange,
		FxSpellSure, FxConfusionSure, FxSpellSlow, FxSpellRoot, FxSpellStat, FxDebuffTurns, FxCritConfusion, FxRangedSlow, FxManaDrain, FxStillRecovery, FxAuraCleanStats, FxHPScale, FxMPScale, FxPhysicalWard, FxLowHPStats, FxSpellWard, FxChain, FxSure, FxCritElement, FxPower, FxPatience, FxFinisher, FxDispelBuffs, FxSpellLeech, FxDispel,
		FxStatusImmune, FxStatusWard, FxHealBonus, FxAura, FxAuraMana, FxItemShare, FxItemPower, FxManaRegen,
		FxBloodCost, FxRegen, FxWoundRegen, FxBuffExtend, FxDefenseMindBalance, FxLastStand, FxCostHalf, FxCleanse, FxSpellCure, FxAbsorbMana, FxCritAiling, FxPassAilments,
		FxBlendBonus, FxDeputyAppoint, FxWield, FxEvade, FxAccuracy, FxPouchHeal,
		FxHitStatus, FxDoubleWard, FxCharm, FxManaMax, FxManaPlus, FxSpellMimic,
		FxStoneMark, FxEmplacedReach, FxTrample, FxDoublePower, FxSpellInvert, FxArmorPierce, FxSurroundedDefense,
		FxExtraSubSlot, FxDmgAmbush, FxDmgScholar, FxDmgMounted, FxDmgWounded, FxHighlandPower,
		FxSpellLeechDamage, FxAuraWoundHeal, FxLastStandInvuln, FxHitManaSteal, FxOpeningThreshold,
		FxLowHPAttack, FxLowHPDefense, FxCrossAuraBuff, FxCrossAuraHaste, FxRangePowerStep, FxPalmMelee,
		FxCastleBalanceAvg, FxScornGap, FxDebuffTurnsOnly, FxBuffExtendAll, FxCostReduce, FxMagicWardPassive,
		FxAuraBuffSelf, FxAuraHasteSelf, FxPouchBonus,
		FxCritChance, FxDoubleChance, FxCritWeaker, FxSchemeVsDull, FxPhysicalPower, FxMomentum, FxWeakPoint, FxOpeningFlat,
		FxGallopPierce, FxGallopAccuracy, FxMPStat, FxKillManaPct, FxHurtMana, FxBuffSpread, FxSpreadHeal, FxHealTaken,
		FxComeback, FxEncourage, FxWidenSupport, FxErosion, FxStealBuffs, FxReprisalAlly, FxSuppressCross, FxMarkPower,
		FxRainBuff, FxEmberImmune, FxGuerrillaMana, FxGuerrillaPower, FxGuerrillaRegen, FxMarch, FxCritHeal,
		FxEvadeCounterCrit, FxAllyRoutBuff, FxMissDebuff, FxPushSlow, FxShotSlow} {
		TraitEffects[k] = true
	}
}

// StatusEffects are the trait effects a unit holds while it carries the status: the stances a buff puts on it.
var StatusEffects = map[string]map[string]float64{
	"stance_pierce":    {FxPierce: .5},
	"physical_guard":   {FxPhysicalWard: .3},
	"magic_guard":      {FxMagicWard: .3},
	"stance_cross":     {FxSplashCross: .5},
	"stance_cross_30":  {FxSplashCross: .3},
	"stance_square":    {FxSplashSquare: .5},
	"prep_pierce":      {FxPierce: .35},
	"prep_cross_shot":  {FxSplashCrossRanged: .4},
	"prep_square_shot": {FxSplashCrossRanged: .4, FxSplashSquareRanged: .3},
	"prep_sure_crit":   {FxCritAlways: 1},
	"prep_sure_double": {FxDoubleAlways: 1},
}

// Skill kinds, modes, shapes and effects.
const (
	KindPhysical = "physical"
	KindMagic    = "magic"
	KindStatus   = "status"
	KindBuff     = "buff"
	KindHeal     = "heal"
	KindMixed    = "mixed" // helps the caster's side and harms the other in the same area

	TabMartial = "martial" // a Skill.Tab: listed with the physical skills in the command menu

	ModeMelee  = "melee"
	ModeRanged = "ranged"
	ModeSelf   = "self"
	ModeAny    = "any"

	ShapeSingle = "single"
	ShapeCross  = "cross"
	ShapeSquare = "square"
	ShapeLine   = "line"
	ShapeAll    = "all"

	AttackMelee  = "melee"
	AttackRanged = "ranged"

	ItemHP         = "hp"
	ItemMP         = "mp"
	ItemHPMP       = "hp_mp" // restores both HP (Amount) and MP (MPAmount)
	ItemPromote    = "promote"
	ItemLearnTrait = "learn_trait"
	ItemCure       = "cure" // lifts every harmful status
)

// What a trait may need of its holder's unit (Trait.Needs).
const (
	NeedMounted     = "mounted"      // a mounted class
	NeedMelee       = "melee"        // a class that strikes in melee
	NeedNoMelee     = "no_melee"     // a class that cannot
	NeedRanged      = "ranged"       // a class that shoots, or a rider with FxMountedRange
	NeedSpell       = "spell"        // a spell cast on another unit
	NeedSingleSpell = "single_spell" // a spell cast on one other unit
	NeedDebuff      = "debuff"       // a way to lower a foe's stats or confuse it
	NeedSpellOf     = "spell:"       // + a SpellAttack, SpellScheme, SpellHeal or SpellBuff spell
	NeedKnockback   = "knockback"    // a way to push a foe back (FxKnockback)
)

// The spell categories a trait can name: damage, harm without damage, recovery, and help.
const (
	SpellAttack = "attack"
	SpellScheme = "scheme"
	SpellHeal   = "heal"
	SpellBuff   = "buff"
	// SpellSupport is no category of its own: a spell 아군지원 widens (Skill.Support) meets it.
	SpellSupport = "support"
)

// Needs is every token a trait's Needs may hold.
var Needs = map[string]bool{NeedMounted: true, NeedMelee: true, NeedNoMelee: true, NeedRanged: true, NeedSpell: true, NeedSingleSpell: true,
	NeedDebuff: true, NeedKnockback: true, NeedSpellOf + SpellAttack: true, NeedSpellOf + SpellScheme: true, NeedSpellOf + SpellHeal: true, NeedSpellOf + SpellBuff: true,
	NeedSpellOf + SpellSupport: true}

// Categories are the spell categories s falls in: a mixed spell is a scheme on foes and a buff on allies, a
// physical skill none.
func (s Skill) Categories() []string {
	switch s.Kind {
	case KindMagic:
		return []string{SpellAttack}
	case KindStatus:
		return []string{SpellScheme}
	case KindHeal:
		return []string{SpellHeal}
	case KindBuff:
		return []string{SpellBuff}
	case KindMixed:
		return []string{SpellScheme, SpellBuff}
	}
	return nil
}

// Skill effects: a heal's kind, the status a buff or status skill applies, or what a physical skill adds to its blow.
// A buff, status or mixed skill may join several stat statuses with '+' ("attack+defense").
var SkillEffects = map[string]bool{
	"heal": true, "cure": true, "dispel": true, "counter": true,
	"mind": true, "attack": true, "defense": true, "morale": true, "agility": true, "speed": true, "range": true,
	"poison": true, "burn": true, "confusion": true, "seal": true, "root": true, "disarm": true, "refill": true,
	"guard": true, "invert": true, "sure_crit": true, "meditate": true, "heal_missing": true, "swift": true,
	"stance_pierce": true, "stance_cross": true, "stance_cross_30": true, "stance_square": true, "clear_marks": true, "physical_guard": true, "magic_guard": true,
	"ward_physical": true, "ward_magic": true,
	"prep_pierce": true, "prep_cross_shot": true, "prep_square_shot": true, "prep_sure_crit": true, "prep_sure_double": true,
}

// StatStatuses are the statuses that raise or lower a battle stat by a percentage.
var StatStatuses = map[string]bool{"attack": true, "defense": true, "mind": true, "morale": true, "agility": true}

// Harmful statuses (ailments: action restrictions and damage over time).
var Harmful = map[string]bool{"poison": true, "burn": true, "confusion": true, "seal": true, "root": true, "disarm": true, "weak": true, "erosion": true}

// IsAilment reports whether status id is a harmful ailment (action restriction or damage over time).
func IsAilment(id string) bool {
	return Harmful[id]
}

// IsDebuff reports whether status id with value is a stat, movement or range debuff.
func IsDebuff(id string, value int) bool {
	return (StatStatuses[id] || id == "speed" || id == "range") && value < 0
}

// IsHarmful reports whether status id with value is an ailment or a debuff.
func IsHarmful(id string, value int) bool {
	return IsAilment(id) || IsDebuff(id, value)
}

// Statuses lists every status id a unit can carry.
var Statuses = map[string]bool{
	"poison": true, "burn": true, "confusion": true, "seal": true, "root": true, "disarm": true, "weak": true,
	"speed": true, "range": true, "counter": true, "sure_crit": true,
	"stance_pierce": true, "stance_cross": true, "stance_cross_30": true, "stance_square": true,
	"attack": true, "defense": true, "mind": true, "morale": true, "agility": true,
	"guard": true, "hold_ground": true, "physical_guard": true, "magic_guard": true, "ward_physical": true, "ward_magic": true, "reprisal": true,
	"prep_pierce": true, "prep_cross_shot": true, "prep_square_shot": true, "prep_sure_crit": true, "prep_sure_double": true,
	"erosion": true, "encourage": true, "reversal": true,
}

// Class tags the engine reads.
const (
	TagMounted = "mounted" // rides: gains ranged attacks from FxMountedRange, and 대기병 전술 crits it
	TagSiege   = "siege"   // a siege engine: the screens show its attacks as stones lobbed along an arc
	TagCivil   = "civil"   // a civil officer's class: 낙봉 crits it
)
