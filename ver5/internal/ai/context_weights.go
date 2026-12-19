package ai

import (
	"math"
	"slices"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

const (
	ContextFeatureDim = 24
	ContextHiddenDim  = 12
	ContextOutputDim  = 24
	ContextParamCount = ContextFeatureDim*ContextHiddenDim + ContextHiddenDim + ContextHiddenDim*ContextOutputDim + ContextOutputDim
)

// ContextWeightNet is a compact MLP that maps normalized battle context features
// to bounded residual adjustments over DefaultWeights() and Genome battle scalars.
// All weights are clamped within safe bounds and smoothed across rounds via EMA.
type ContextWeightNet struct {
	W1 []float64 `json:"w1"` // ContextHiddenDim * ContextFeatureDim
	B1 []float64 `json:"b1"` // ContextHiddenDim
	W2 []float64 `json:"w2"` // ContextOutputDim * ContextHiddenDim
	B2 []float64 `json:"b2"` // ContextOutputDim
}

// NewZeroContextWeightNet creates a zero-initialized network that outputs exact DefaultWeights().
func NewZeroContextWeightNet() *ContextWeightNet {
	return &ContextWeightNet{
		W1: make([]float64, ContextHiddenDim*ContextFeatureDim),
		B1: make([]float64, ContextHiddenDim),
		W2: make([]float64, ContextOutputDim*ContextHiddenDim),
		B2: make([]float64, ContextOutputDim),
	}
}

// ToParams flattens the network parameters into a slice of length ContextParamCount.
func (n *ContextWeightNet) ToParams() []float64 {
	out := make([]float64, 0, ContextParamCount)
	out = append(out, n.W1...)
	out = append(out, n.B1...)
	out = append(out, n.W2...)
	out = append(out, n.B2...)
	return out
}

// ContextWeightNetFromParams reconstructs a ContextWeightNet from a flat parameter slice.
func ContextWeightNetFromParams(p []float64) *ContextWeightNet {
	n := NewZeroContextWeightNet()
	if len(p) < ContextParamCount {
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
func (n *ContextWeightNet) Forward(feat [ContextFeatureDim]float64) [ContextOutputDim]float64 {
	var out [ContextOutputDim]float64
	if n == nil || len(n.W1) < ContextHiddenDim*ContextFeatureDim || len(n.W2) < ContextOutputDim*ContextHiddenDim {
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

	var h [ContextHiddenDim]float64
	for i := range ContextHiddenDim {
		sum := n.B1[i]
		row := i * ContextFeatureDim
		for j := range ContextFeatureDim {
			sum += n.W1[row+j] * feat[j]
		}
		h[i] = math.Tanh(sum)
	}
	for i := range ContextOutputDim {
		sum := n.B2[i]
		row := i * ContextHiddenDim
		for j := range ContextHiddenDim {
			sum += n.W2[row+j] * h[j]
		}
		out[i] = sum * oodScale
	}
	return out
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func resScale(def, z, deltaMax, lo, hi float64) float64 {
	return clampF(def*math.Exp(deltaMax*math.Tanh(z)), lo, hi)
}

// SafeWeightsFromResiduals converts raw network logits into safe clamped
// Genome battle scalars (n, m, w, xp) and ai.Weights enforcing structural invariants.
func SafeWeightsFromResiduals(z [ContextOutputDim]float64) (n, m, w, xp float64, wt Weights) {
	n = resScale(0.5, z[0], 0.50, 0.25, 0.90)
	m = resScale(1.0, z[1], 0.60, 0.50, 2.00)
	w = resScale(1.0, z[2], 0.50, 0.50, 1.80)
	if z[3] <= 0 {
		xp = 0
	} else {
		xp = clampF(0.8*math.Tanh(z[3]), 0, 0.80)
	}

	d := DefaultWeights()
	wt = Weights{
		LordWeight:         resScale(d.LordWeight, z[4], 0.35, 4.0, 7.5),
		WaveWeight:         resScale(d.WaveWeight, z[5], 0.50, 0.15, 0.60),
		ScreenRisk:         resScale(d.ScreenRisk, z[6], 0.50, 0.05, 0.30),
		VitalMargin:        resScale(d.VitalMargin, z[7], 0.35, 0.20, 0.45),
		VitalGoalRisk:      resScale(d.VitalGoalRisk, z[8], 0.40, 1.80, 4.00),
		SurvivableRisk:     resScale(d.SurvivableRisk, z[9], 0.60, 0.03, 0.25),
		MoveAttackDiscount: resScale(d.MoveAttackDiscount, z[10], 0.30, 0.65, 1.00),
		MoveTurnDecay:      resScale(d.MoveTurnDecay, z[11], 0.35, 0.35, 0.70),
		CounterWeight:      resScale(d.CounterWeight, z[12], 0.45, 0.20, 0.60),
		GoalPullMax:        resScale(d.GoalPullMax, z[13], 0.80, 0.15, 0.80),
		GoalPullMinRatio:   resScale(d.GoalPullMinRatio, z[14], 0.70, 0.10, 0.50),
		GoalExitBonus:      resScale(d.GoalExitBonus, z[15], 0.50, 6.0, 18.0),
		GoalDelaySubPen:    resScale(d.GoalDelaySubPen, z[16], 0.40, 1.5, 4.0),
		GoalDelayFarmPen:   resScale(d.GoalDelayFarmPen, z[17], 0.45, 1.0, 3.5),
		GoalFarmPull:       resScale(d.GoalFarmPull, z[18], 0.70, 0.02, 0.15),
		EscortPull:         resScale(d.EscortPull, z[19], 0.60, 0.10, 0.45),
		KeptCell:           resScale(d.KeptCell, z[20], 0.45, 1.2, 3.5),
		SubGoalAreaCap:     resScale(d.SubGoalAreaCap, z[21], 0.45, 0.60, 2.00),
		SubGoalVitalCap:    resScale(d.SubGoalVitalCap, z[22], 0.35, 0.60, 1.25),
		HealerVitalPull:    resScale(d.HealerVitalPull, z[23], 0.50, 0.05, 0.25),
		SubDuelPull:        d.SubDuelPull,
		SubKillPull:        d.SubKillPull,
		SubProtectPull:     d.SubProtectPull,
		SubKillWorth:       d.SubKillWorth,
		SubDefendNear:       d.SubDefendNear,
		SubAvoidPen:         d.SubAvoidPen,
		VictoryTargetWeight: d.VictoryTargetWeight,
		ClearTargetWeight:   d.ClearTargetWeight,
		AggroScale:          d.AggroScale,
		VictoryWalkPull:     d.VictoryWalkPull,
		RoutWalkPull:        d.RoutWalkPull,
		VitalKeepBackScale:  d.VitalKeepBackScale,
	}

	// Enforce structural invariants across weights.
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

// BlendWeightsEMA applies exponential moving average smoothing between prev and cur.
func BlendWeightsEMA(prev, cur Weights, alpha float64) Weights {
	a := clampF(alpha, 0.05, 1.0)
	b := 1.0 - a
	p := prev.ToSlice()
	c := cur.ToSlice()
	out := make([]float64, len(p))
	for i := range p {
		out[i] = b*p[i] + a*c[i]
	}
	return WeightsFromSlice(out)
}

// ContextFeatures extracts 24 dimensionless, bounded features describing the battle state,
// victory objective type, goal geometry/slack, lord threat, and engagement density.
func ContextFeatures(e *core.Engine, o core.Observation) [ContextFeatureDim]float64 {
	var f [ContextFeatureDim]float64
	if o.Map == nil {
		return f
	}
	diag := float64(max(1, o.Map.Width+o.Map.Height))

	// 1. Victory / defeat objective types (0..4)
	marks := e.GoalMarks()
	var goalCells []content.Point
	var goalUnits []string
	goalPending := false
	for _, m := range marks {
		if !m.Win {
			continue
		}
		goalCells = append(goalCells, m.Cells...)
		if m.Unit != "" {
			goalUnits = append(goalUnits, m.Unit)
		}
		if m.Pending {
			goalPending = true
		}
	}
	if len(goalCells) > 0 {
		f[0] = 1 // is_reach_goal
	}
	for _, g := range o.Map.Victory {
		for _, cond := range g.If {
			if strings.HasPrefix(cond, "defeated:") {
				f[1] = 1 // is_boss_kill
				break
			}
		}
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

	// Unit inventories & power
	var players, allies, enemies []core.UnitView
	var myPow, enPow float64
	var mpSum, mpMax, healers, lowHP int
	var lordThreatRatio float64
	enemyThreat := map[content.Point]bool{}

	for _, u := range o.UnitViews {
		if u.HP <= 0 {
			continue
		}
		pw := float64(max(u.Stats.Attack, u.Stats.Mind)) * float64(u.HP) / float64(max(1, u.Stats.MaxHP))
		if u.Faction == "enemy" {
			enemies = append(enemies, u)
			enPow += pw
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

	// 2. Goal geometry & slack (5..9)
	if len(goalCells) > 0 {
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
			f[7] = clampF((left-estTurns)/10.0, -1, 1) // goal_turns_slack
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
		if goalPending {
			f[9] = 1
		}
	}

	// 3. Force balance & survival crisis (10..17)
	limit := float64(max(20, o.Map.TurnLimit))
	f[10] = clampF(float64(o.Round)/limit, 0, 1.5)
	if o.Map.TurnLimit > 0 {
		f[11] = clampF(float64(max(0, o.Map.TurnLimit-o.Round+1))/limit, 0, 1)
	} else {
		f[11] = 0.5
	}
	f[12] = clampF(float64(len(players))/10.0, 0, 1)
	f[13] = clampF(float64(len(enemies))/20.0, 0, 1)
	f[14] = clampF(float64(len(allies))/8.0, 0, 1)
	f[15] = clampF(math.Log((myPow+1)/(enPow+1))/2.0, -1.5, 1.5)

	// Threat on lord / vital units
	vitalIDs := content.DefeatTargets(o.Map.Defeat)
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
	f[16] = clampF(lordThreatRatio, 0, 1.5)
	if len(players) > 0 {
		f[17] = float64(lowHP) / float64(len(players))
	}

	// 4. Resources, sub-goals, duel & engagement distance (18..23)
	if mpMax > 0 {
		f[18] = float64(mpSum) / float64(mpMax)
	}
	if len(players) > 0 {
		f[19] = float64(healers) / float64(len(players))
	}
	items := 0
	for _, cnt := range o.Inventory {
		items += cnt
	}
	f[20] = clampF(float64(items)/10.0, 0, 1)
	subRemaining := 0
	doneSubs := e.SubDone()
	for i := range o.Map.Sub {
		if i >= len(doneSubs) || !doneSubs[i] {
			subRemaining++
		}
	}
	f[21] = clampF(float64(subRemaining)/4.0, 0, 1)

	hasDuel := 0.0
	for _, p := range players {
		for _, en := range enemies {
			if e.DuelPending(p.ID, en.ID) {
				hasDuel = 1.0
				break
			}
		}
		if hasDuel > 0 {
			break
		}
	}
	f[22] = hasDuel

	if len(players) > 0 && len(enemies) > 0 {
		sumNear := 0
		for _, p := range players {
			bestD := 9999
			for _, en := range enemies {
				if d := distance(p.X, p.Y, en.X, en.Y); d < bestD {
					bestD = d
				}
			}
			sumNear += bestD
		}
		f[23] = clampF(float64(sumNear)/float64(len(players))/diag, 0, 1)
	}
	return f
}
