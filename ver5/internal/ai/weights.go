package ai

// Weights holds tunable evaluation parameters for the rule-based battle AI.
// Zero-valued or nil Weights fall back to DefaultWeights() so callers remain compatible.
type Weights struct {
	LordWeight         float64 `json:"lord_weight"`          // default 5.0
	WaveWeight         float64 `json:"wave_weight"`          // default 0.35
	ScreenRisk         float64 `json:"screen_risk"`          // default 0.15
	VitalMargin        float64 `json:"vital_margin"`         // default 0.30
	VitalGoalRisk      float64 `json:"vital_goal_risk"`      // default 2.5
	SurvivableRisk     float64 `json:"survivable_risk"`      // default 0.10
	MoveAttackDiscount float64 `json:"move_attack_discount"` // default 0.90
	MoveTurnDecay      float64 `json:"move_turn_decay"`      // default 0.50
	CounterWeight      float64 `json:"counter_weight"`       // default 0.35
	GoalPullMax        float64 `json:"goal_pull_max"`        // default 0.30
	GoalPullMinRatio   float64 `json:"goal_pull_min_ratio"`  // default 0.20
	GoalExitBonus      float64 `json:"goal_exit_bonus"`      // default 10.0
	GoalDelaySubPen    float64 `json:"goal_delay_sub_pen"`   // default 2.5
	GoalDelayFarmPen   float64 `json:"goal_delay_farm_pen"`  // default 2.0
	GoalFarmPull       float64 `json:"goal_farm_pull"`       // default 0.05
	EscortPull         float64 `json:"escort_pull"`          // default 0.20
	KeptCell           float64 `json:"kept_cell"`            // default 2.0
	SubGoalAreaCap     float64 `json:"sub_goal_area_cap"`    // default 1.10
	SubGoalVitalCap    float64 `json:"sub_goal_vital_cap"`   // default 1.05
	HealerVitalPull    float64 `json:"healer_vital_pull"`    // default 0.12
	SubDuelPull        float64 `json:"sub_duel_pull"`        // default 0.85
	SubKillPull        float64 `json:"sub_kill_pull"`        // default 0.35
	SubProtectPull     float64 `json:"sub_protect_pull"`     // default 0.30
	SubKillWorth       float64 `json:"sub_kill_worth"`       // default 3.50
	SubDefendNear       float64 `json:"sub_defend_near"`       // default 2.50
	SubAvoidPen         float64 `json:"sub_avoid_pen"`         // default 20.0
	VictoryTargetWeight float64 `json:"victory_target_weight"` // default 3.0
	ClearTargetWeight   float64 `json:"clear_target_weight"`   // default 2.0
	AggroScale          float64 `json:"aggro_scale"`           // default 1.0
	VictoryWalkPull     float64 `json:"victory_walk_pull"`     // default 0.0
	RoutWalkPull        float64 `json:"rout_walk_pull"`        // default 0.0
	VitalKeepBackScale  float64 `json:"vital_keep_back_scale"` // default 0.35
}

var defaultWeights = Weights{
	LordWeight:         5.0,
	WaveWeight:         0.35,
	ScreenRisk:         0.15,
	VitalMargin:        0.30,
	VitalGoalRisk:      2.5,
	SurvivableRisk:     0.10,
	MoveAttackDiscount: 0.90,
	MoveTurnDecay:      0.50,
	CounterWeight:      0.35,
	GoalPullMax:        0.30,
	GoalPullMinRatio:   0.20,
	GoalExitBonus:      10.0,
	GoalDelaySubPen:    2.5,
	GoalDelayFarmPen:   2.0,
	GoalFarmPull:       0.05,
	EscortPull:         0.20,
	KeptCell:           2.0,
	SubGoalAreaCap:     1.10,
	SubGoalVitalCap:    1.05,
	HealerVitalPull:    0.12,
	SubDuelPull:        0.85,
	SubKillPull:        0.35,
	SubProtectPull:     0.30,
	SubKillWorth:       3.50,
	SubDefendNear:       2.50,
	SubAvoidPen:         20.0,
	VictoryTargetWeight: 3.0,
	ClearTargetWeight:   2.0,
	AggroScale:          1.0,
	VictoryWalkPull:     0.0,
	RoutWalkPull:        0.0,
	VitalKeepBackScale:  0.35,
}

// DefaultWeights returns a copy of the baseline AI weights.
func DefaultWeights() Weights {
	return defaultWeights
}

func (x *Eval) weights() Weights {
	if x != nil && x.Weights != nil {
		return *x.Weights
	}
	return defaultWeights
}

// ToSlice returns the 20 weights as a fixed-order float64 slice.
func (w Weights) ToSlice() []float64 {
	return []float64{
		w.LordWeight,
		w.WaveWeight,
		w.ScreenRisk,
		w.VitalMargin,
		w.VitalGoalRisk,
		w.SurvivableRisk,
		w.MoveAttackDiscount,
		w.MoveTurnDecay,
		w.CounterWeight,
		w.GoalPullMax,
		w.GoalPullMinRatio,
		w.GoalExitBonus,
		w.GoalDelaySubPen,
		w.GoalDelayFarmPen,
		w.GoalFarmPull,
		w.EscortPull,
		w.KeptCell,
		w.SubGoalAreaCap,
		w.SubGoalVitalCap,
		w.HealerVitalPull,
		w.SubDuelPull,
		w.SubKillPull,
		w.SubProtectPull,
		w.SubKillWorth,
		w.SubDefendNear,
		w.SubAvoidPen,
		w.VictoryTargetWeight,
		w.ClearTargetWeight,
		w.AggroScale,
		w.VictoryWalkPull,
		w.RoutWalkPull,
		w.VitalKeepBackScale,
	}
}

// WeightsFromSlice builds a clamped Weights from a 20-element slice.
func WeightsFromSlice(s []float64) Weights {
	w := defaultWeights
	if len(s) < 20 {
		return w
	}
	clamp := func(v, lo, hi float64) float64 {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	w.LordWeight = clamp(s[0], 1.0, 15.0)
	w.WaveWeight = clamp(s[1], 0.05, 1.0)
	w.ScreenRisk = clamp(s[2], 0.01, 0.5)
	w.VitalMargin = clamp(s[3], 0.05, 0.7)
	w.VitalGoalRisk = clamp(s[4], 0.2, 8.0)
	w.SurvivableRisk = clamp(s[5], 0.01, 0.5)
	w.MoveAttackDiscount = clamp(s[6], 0.3, 1.5)
	w.MoveTurnDecay = clamp(s[7], 0.2, 0.9)
	w.CounterWeight = clamp(s[8], 0.05, 1.0)
	w.GoalPullMax = clamp(s[9], 0.1, 3.0)
	w.GoalPullMinRatio = clamp(s[10], 0.05, 1.0)
	w.GoalExitBonus = clamp(s[11], 2.0, 30.0)
	w.GoalDelaySubPen = clamp(s[12], 0.5, 8.0)
	w.GoalDelayFarmPen = clamp(s[13], 0.5, 8.0)
	w.GoalFarmPull = clamp(s[14], 0.01, 0.5)
	w.EscortPull = clamp(s[15], 0.05, 1.0)
	w.KeptCell = clamp(s[16], 0.5, 6.0)
	w.SubGoalAreaCap = clamp(s[17], 0.3, 3.0)
	w.SubGoalVitalCap = clamp(s[18], 0.3, 3.0)
	w.HealerVitalPull = clamp(s[19], 0.02, 0.5)
	if len(s) >= 26 {
		w.SubDuelPull = clamp(s[20], 0.2, 2.5)
		w.SubKillPull = clamp(s[21], 0.1, 1.5)
		w.SubProtectPull = clamp(s[22], 0.1, 1.5)
		w.SubKillWorth = clamp(s[23], 1.5, 10.0)
		w.SubDefendNear = clamp(s[24], 1.0, 6.0)
		w.SubAvoidPen = clamp(s[25], 5.0, 50.0)
	}
	if len(s) >= 32 {
		w.VictoryTargetWeight = clamp(s[26], 1.5, 15.0)
		w.ClearTargetWeight = clamp(s[27], 1.0, 8.0)
		w.AggroScale = clamp(s[28], 0.5, 3.0)
		w.VictoryWalkPull = clamp(s[29], 0.0, 1.5)
		w.RoutWalkPull = clamp(s[30], 0.0, 1.2)
		w.VitalKeepBackScale = clamp(s[31], 0.1, 1.2)
	}
	return w
}
