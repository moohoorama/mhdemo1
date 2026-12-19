package ai

import (
	"math"
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
)

const (
	RushFeatureDim = 24
	RushHiddenDim  = 8
	RushOutputDim  = 24
	RushParamCount = RushFeatureDim*RushHiddenDim + RushHiddenDim + RushHiddenDim*RushOutputDim + RushOutputDim
)

// RushWeightNet is a compact MLP specialized for fastest-clear victory (rushdeep).
// It maps 24 normalized battle tempo & objective features to bounded residual adjustments
// over DefaultWeights() and Genome battle scalars (n, m, w) with aggressive rush bounds.
type RushWeightNet struct {
	W1 []float64 `json:"w1"` // RushHiddenDim * RushFeatureDim
	B1 []float64 `json:"b1"` // RushHiddenDim
	W2 []float64 `json:"w2"` // RushOutputDim * RushHiddenDim
	B2 []float64 `json:"b2"` // RushOutputDim
}

// NewZeroRushWeightNet creates a zero-initialized network that outputs exact DefaultWeights().
func NewZeroRushWeightNet() *RushWeightNet {
	return &RushWeightNet{
		W1: make([]float64, RushHiddenDim*RushFeatureDim),
		B1: make([]float64, RushHiddenDim),
		W2: make([]float64, RushOutputDim*RushHiddenDim),
		B2: make([]float64, RushOutputDim),
	}
}

// ToParams flattens the network parameters into a slice of length RushParamCount.
func (n *RushWeightNet) ToParams() []float64 {
	out := make([]float64, 0, RushParamCount)
	out = append(out, n.W1...)
	out = append(out, n.B1...)
	out = append(out, n.W2...)
	out = append(out, n.B2...)
	return out
}

// RushWeightNetFromParams reconstructs a RushWeightNet from a flat parameter slice.
func RushWeightNetFromParams(p []float64) *RushWeightNet {
	n := NewZeroRushWeightNet()
	if len(p) < RushParamCount {
		return n
	}
	off := 0
	copy(n.W1, p[off:off+len(n.W1)])
	off += len(n.W1)
	copy(n.B1, p[off:off+len(n.B1)])
	off += len(n.B1)
	copy(n.W2, p[off:off+len(n.W2)])
	off += len(n.W2)
	copy(n.B2, p[off:off+len(n.B2)])
	return n
}

// Forward computes raw 24-dim residual logits with OOD shrinkage if features exceed [-3, 3].
func (n *RushWeightNet) Forward(feat [RushFeatureDim]float64) [RushOutputDim]float64 {
	var out [RushOutputDim]float64
	if n == nil || len(n.W1) < RushHiddenDim*RushFeatureDim || len(n.W2) < RushOutputDim*RushHiddenDim {
		return out
	}
	maxAbs := 0.0
	for _, v := range feat {
		if a := math.Abs(v); a > maxAbs {
			maxAbs = a
		}
	}
	oodScale := 1.0
	if maxAbs > 3.0 {
		oodScale = 3.0 / maxAbs
	}

	var h [RushHiddenDim]float64
	for i := range RushHiddenDim {
		sum := n.B1[i]
		row := i * RushFeatureDim
		for j := range RushFeatureDim {
			sum += n.W1[row+j] * feat[j]
		}
		h[i] = math.Tanh(sum)
	}
	for i := range RushOutputDim {
		sum := n.B2[i]
		row := i * RushHiddenDim
		for j := range RushHiddenDim {
			sum += n.W2[row+j] * h[j]
		}
		out[i] = sum * oodScale
	}
	return out
}

// SafeRushWeightsFromResiduals converts raw 24-dim logits into clamped rush-oriented
// battle scalars (n, m, w, xp=0) and ai.Weights enforcing structural invariants.
func SafeRushWeightsFromResiduals(z [RushOutputDim]float64) (n, m, w, xp float64, wt Weights) {
	n = resScale(0.5, z[0], 0.55, 0.25, 0.90)
	m = resScale(1.0, z[1], 0.80, 0.50, 2.20)
	w = resScale(1.0, z[2], 1.10, 0.35, 1.40)
	xp = 0

	d := DefaultWeights()
	victoryWalk := 0.0
	if z[21] > 0 {
		victoryWalk = clampF(1.00*math.Tanh(z[21]), 0.0, 1.00)
	}
	routWalk := 0.0
	if z[22] > 0 {
		routWalk = clampF(0.65*math.Tanh(z[22]), 0.0, 0.65)
	}

	wt = Weights{
		LordWeight:          resScale(d.LordWeight, z[3], 0.40, 3.8, 7.5),
		WaveWeight:          resScale(d.WaveWeight, z[4], 1.10, 0.12, 0.55),
		ScreenRisk:          resScale(d.ScreenRisk, z[5], 1.10, 0.04, 0.30),
		VitalMargin:         resScale(d.VitalMargin, z[6], 0.45, 0.20, 0.45),
		VitalGoalRisk:       resScale(d.VitalGoalRisk, z[7], 0.55, 1.50, 4.00),
		SurvivableRisk:      resScale(d.SurvivableRisk, z[8], 1.80, 0.015, 0.22),
		MoveAttackDiscount:  resScale(d.MoveAttackDiscount, z[9], 0.45, 0.70, 1.30),
		MoveTurnDecay:       resScale(d.MoveTurnDecay, z[10], 0.55, 0.35, 0.85),
		CounterWeight:       resScale(d.CounterWeight, z[11], 1.20, 0.08, 0.55),
		GoalPullMax:         resScale(d.GoalPullMax, z[12], 2.00, 0.20, 2.00),
		GoalPullMinRatio:    resScale(d.GoalPullMinRatio, z[13], 1.60, 0.15, 0.90),
		GoalExitBonus:       resScale(d.GoalExitBonus, z[14], 1.00, 8.0, 24.0),
		GoalDelaySubPen:     d.GoalDelaySubPen,
		GoalDelayFarmPen:    d.GoalDelayFarmPen,
		GoalFarmPull:        d.GoalFarmPull,
		EscortPull:          resScale(d.EscortPull, z[15], 1.40, 0.10, 0.85),
		KeptCell:            resScale(d.KeptCell, z[16], 0.70, 1.0, 4.0),
		SubGoalAreaCap:      d.SubGoalAreaCap,
		SubGoalVitalCap:     d.SubGoalVitalCap,
		HealerVitalPull:     resScale(d.HealerVitalPull, z[17], 0.90, 0.04, 0.28),
		SubDuelPull:         d.SubDuelPull,
		SubKillPull:         d.SubKillPull,
		SubProtectPull:      d.SubProtectPull,
		SubKillWorth:        d.SubKillWorth,
		SubDefendNear:       d.SubDefendNear,
		SubAvoidPen:         d.SubAvoidPen,
		VictoryTargetWeight: resScale(d.VictoryTargetWeight, z[18], 1.25, 2.5, 10.0),
		ClearTargetWeight:   resScale(d.ClearTargetWeight, z[19], 1.00, 1.5, 5.5),
		AggroScale:          resScale(d.AggroScale, z[20], 0.85, 0.85, 2.20),
		VictoryWalkPull:     victoryWalk,
		RoutWalkPull:        routWalk,
		VitalKeepBackScale:  resScale(d.VitalKeepBackScale, z[23], 0.90, 0.25, 0.85),
	}

	if wt.ScreenRisk > 0.8*wt.WaveWeight {
		wt.ScreenRisk = 0.8 * wt.WaveWeight
	}
	if wt.GoalDelaySubPen >= wt.LordWeight {
		wt.GoalDelaySubPen = wt.LordWeight - 0.5
	}
	if wt.SubGoalVitalCap >= wt.VitalGoalRisk {
		wt.SubGoalVitalCap = wt.VitalGoalRisk - 0.1
	}
	return n, m, w, xp, wt
}

// RushFeatures extracts 24 dimensionless, bounded features describing battle objective type,
// goal/boss distance & HP, force balance, lord threat, and engagement tempo.
func RushFeatures(e *core.Engine, o core.Observation) [RushFeatureDim]float64 {
	var f [RushFeatureDim]float64
	if o.Map == nil {
		return f
	}
	diag := float64(max(1, o.Map.Width+o.Map.Height))

	// 1. Objective type (0..4)
	marks := e.GoalMarks()
	var goalCells []content.Point
	var goalUnits []string
	for _, m := range marks {
		if !m.Win {
			continue
		}
		goalCells = append(goalCells, m.Cells...)
		if m.Unit != "" {
			goalUnits = append(goalUnits, m.Unit)
		}
	}
	if len(goalCells) > 0 {
		f[0] = 1 // is_reach_goal
	}
	victoryTargets := o.Map.VictoryTargets()
	if len(victoryTargets) > 0 {
		f[1] = 1 // is_boss_kill
	}
	if f[0] == 0 && f[1] == 0 {
		f[2] = 1 // is_rout
	}
	for _, m := range marks {
		if !m.Win && len(m.Cells) > 0 {
			f[3] = 1 // has_defend_area
			break
		}
	}
	if o.Map.TurnLimit > 0 {
		f[4] = 1 // has_turn_limit
	}

	// Unit inventories & power (properly separating player units, AI allies, enemies)
	var players, allies, enemies, bosses []core.UnitView
	var myPow, enPow float64
	var mpSum, mpMax, healers, lowHP int
	var enemyHPRatioSum float64
	enemyThreat := map[content.Point]bool{}

	for _, u := range o.UnitViews {
		if u.HP <= 0 {
			continue
		}
		hpRatio := float64(u.HP) / float64(max(1, u.Stats.MaxHP))
		pw := float64(max(u.Stats.Attack, u.Stats.Mind)) * hpRatio
		if u.Faction == "enemy" {
			enemies = append(enemies, u)
			enPow += pw
			enemyHPRatioSum += hpRatio
			if slices.Contains(victoryTargets, u.ID) {
				bosses = append(bosses, u)
			}
			for _, pt := range e.Threat(u.ID) {
				enemyThreat[pt] = true
			}
		} else {
			if !u.AI {
				players = append(players, u)
				mpSum += u.MP
				mpMax += u.Stats.MaxMP
				if u.HP*100 < u.Stats.MaxHP*35 {
					lowHP++
				}
				for _, sk := range u.Skills {
					if skDef, ok := e.Data().Skills[sk]; ok && skDef.Kind == content.KindHeal {
						healers++
						break
					}
				}
			} else {
				allies = append(allies, u)
			}
			myPow += pw
		}
	}

	// 2. Goal & boss geometry (5..10)
	if len(goalCells) > 0 && len(players) > 0 {
		minD := 9999
		sumD := 0
		cnt := 0
		minX, minY, maxX, maxY := 9999, 9999, -9999, -9999
		for _, p := range goalCells {
			minX = min(minX, p.X)
			minY = min(minY, p.Y)
			maxX = max(maxX, p.X)
			maxY = max(maxY, p.Y)
		}
		for _, u := range players {
			if len(goalUnits) > 0 && !slices.Contains(goalUnits, u.ID) {
				continue
			}
			uMin := 9999
			for _, p := range goalCells {
				if d := distance(u.X, u.Y, p.X, p.Y); d < uMin {
					uMin = d
				}
			}
			if uMin < 9999 {
				minD = min(minD, uMin)
				sumD += uMin
				cnt++
				minX = min(minX, u.X)
				minY = min(minY, u.Y)
				maxX = max(maxX, u.X)
				maxY = max(maxY, u.Y)
			}
		}
		if cnt > 0 {
			f[5] = clampF(float64(minD)/diag, 0, 1)
			f[6] = clampF(float64(sumD)/float64(cnt)/diag, 0, 1)
			estTurns := float64(sumD) / float64(cnt) / 5.0
			left := 8.0
			if o.Map.TurnLimit > 0 {
				left = float64(max(1, o.Map.TurnLimit-o.Round+1))
			}
			f[7] = clampF((left-estTurns)/10.0, -1, 1)
			if len(enemies) > 0 {
				inBox := 0
				for _, en := range enemies {
					if en.X >= minX-2 && en.X <= maxX+2 && en.Y >= minY-2 && en.Y <= maxY+2 {
						inBox++
					}
				}
				f[8] = float64(inBox) / float64(len(enemies))
			}
		}
	}
	if len(bosses) > 0 && len(players) > 0 {
		bossMinD := 9999
		bossHPSum := 0.0
		for _, b := range bosses {
			bossHPSum += float64(b.HP) / float64(max(1, b.Stats.MaxHP))
			for _, p := range players {
				if d := distance(p.X, p.Y, b.X, b.Y); d < bossMinD {
					bossMinD = d
				}
			}
		}
		if bossMinD < 9999 {
			f[9] = clampF(float64(bossMinD)/diag, 0, 1)
		}
		f[10] = clampF(bossHPSum/float64(len(bosses)), 0, 1)
	}

	// 3. Force balance & survival (11..18)
	limit := float64(max(20, o.Map.TurnLimit))
	f[11] = clampF(float64(o.Round)/limit, 0, 1.5)
	if o.Map.TurnLimit > 0 {
		f[12] = clampF(float64(max(0, o.Map.TurnLimit-o.Round+1))/limit, 0, 1)
	} else {
		f[12] = 0.5
	}
	f[13] = clampF(float64(len(players))/10.0, 0, 1)
	f[14] = clampF(float64(len(enemies))/20.0, 0, 1)
	f[15] = clampF(float64(len(allies))/8.0, 0, 1)
	f[16] = clampF(math.Log((myPow+1)/(enPow+1))/2.0, -1.5, 1.5)

	vitalIDs := content.DefeatTargets(o.Map.Defeat)
	lordThreatRatio := 0.0
	for _, u := range players {
		if lord(e, u) || slices.Contains(vitalIDs, u.ID) || slices.Contains(goalUnits, u.ID) {
			pt := content.Point{X: u.X, Y: u.Y}
			if enemyThreat[pt] {
				lordThreatRatio = max(lordThreatRatio, 1.0-float64(u.HP)/float64(max(1, u.Stats.MaxHP))+0.3)
			} else if u.HP*10 < u.Stats.MaxHP*5 {
				lordThreatRatio = max(lordThreatRatio, 0.3)
			}
		}
	}
	f[17] = clampF(lordThreatRatio, 0, 1.5)
	if len(players) > 0 {
		f[18] = float64(lowHP) / float64(len(players))
	}

	// 4. Resources & engagement tempo (19..23)
	if mpMax > 0 {
		f[19] = float64(mpSum) / float64(mpMax)
	}
	if len(players) > 0 {
		f[20] = float64(healers) / float64(len(players))
	}
	if len(enemies) > 0 {
		f[21] = clampF(enemyHPRatioSum/float64(len(enemies)), 0, 1)
	}
	if len(players) > 0 && len(enemies) > 0 {
		minNear := 9999
		sumNear := 0
		for _, p := range players {
			bestD := 9999
			for _, en := range enemies {
				if d := distance(p.X, p.Y, en.X, en.Y); d < bestD {
					bestD = d
				}
			}
			if bestD < minNear {
				minNear = bestD
			}
			sumNear += bestD
		}
		f[22] = clampF(float64(minNear)/diag, 0, 1)
		f[23] = clampF(float64(sumNear)/float64(len(players))/diag, 0, 1)
	}

	return f
}
