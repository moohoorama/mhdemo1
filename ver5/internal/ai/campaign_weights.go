package ai

import (
	"math"
	"strconv"
	"strings"

	"srpg/internal/core"
)

const (
	SubGoalFeatureDim  = 8
	CampaignFeatureDim = ContextFeatureDim + SubGoalFeatureDim // 32
	CampaignHiddenDim  = 8
	CampaignOutputDim  = ContextOutputDim + 6 // 30 (4 genome + 20 core weights + 6 subgoal weights)
	CampaignParamCount = CampaignFeatureDim*CampaignHiddenDim + CampaignHiddenDim + CampaignHiddenDim*CampaignOutputDim + CampaignOutputDim
)

// CampaignWeightNet is a compact MLP specialized for full-campaign play with secondary objectives (campaigndeep).
// It extends ContextWeightNet with 8 active subgoal category features and 6 subgoal heuristic weights.
type CampaignWeightNet struct {
	W1 []float64 `json:"w1"` // CampaignHiddenDim * CampaignFeatureDim
	B1 []float64 `json:"b1"` // CampaignHiddenDim
	W2 []float64 `json:"w2"` // CampaignOutputDim * CampaignHiddenDim
	B2 []float64 `json:"b2"` // CampaignOutputDim
}

// NewZeroCampaignWeightNet creates a zero-initialized network that outputs exact DefaultWeights().
func NewZeroCampaignWeightNet() *CampaignWeightNet {
	return &CampaignWeightNet{
		W1: make([]float64, CampaignHiddenDim*CampaignFeatureDim),
		B1: make([]float64, CampaignHiddenDim),
		W2: make([]float64, CampaignOutputDim*CampaignHiddenDim),
		B2: make([]float64, CampaignOutputDim),
	}
}

// ToParams flattens the network parameters into a slice of length CampaignParamCount.
func (n *CampaignWeightNet) ToParams() []float64 {
	out := make([]float64, 0, CampaignParamCount)
	out = append(out, n.W1...)
	out = append(out, n.B1...)
	out = append(out, n.W2...)
	out = append(out, n.B2...)
	return out
}

// CampaignWeightNetFromParams reconstructs a CampaignWeightNet from a flat parameter slice.
func CampaignWeightNetFromParams(p []float64) *CampaignWeightNet {
	n := NewZeroCampaignWeightNet()
	if len(p) < CampaignParamCount {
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

// Forward computes raw 30-dim residual logits with OOD shrinkage if features exceed [-3, 3].
func (n *CampaignWeightNet) Forward(feat [CampaignFeatureDim]float64) [CampaignOutputDim]float64 {
	var out [CampaignOutputDim]float64
	if n == nil || len(n.W1) < CampaignHiddenDim*CampaignFeatureDim || len(n.W2) < CampaignOutputDim*CampaignHiddenDim {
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

	var h [CampaignHiddenDim]float64
	for i := range CampaignHiddenDim {
		sum := n.B1[i]
		row := i * CampaignFeatureDim
		for j := range CampaignFeatureDim {
			sum += n.W1[row+j] * feat[j]
		}
		h[i] = math.Tanh(sum)
	}
	for i := range CampaignOutputDim {
		sum := n.B2[i]
		row := i * CampaignHiddenDim
		for j := range CampaignHiddenDim {
			sum += n.W2[row+j] * h[j]
		}
		out[i] = sum * oodScale
	}
	return out
}

// SafeCampaignWeightsFromResiduals converts raw 30-dim logits into safe clamped
// Genome battle scalars (n, m, w, xp) and full ai.Weights.
func SafeCampaignWeightsFromResiduals(z [CampaignOutputDim]float64) (n, m, w, xp float64, wt Weights) {
	var baseZ [ContextOutputDim]float64
	copy(baseZ[:], z[:ContextOutputDim])
	n, m, w, _, wt = SafeWeightsFromResiduals(baseZ)
	// SubPlayer defaults to xp=0.8 (GrowthPlayer base); allow residual adjustment around 0.8.
	xp = resScale(0.8, z[3], 0.50, 0.20, 1.20)

	d := DefaultWeights()
	wt.SubDuelPull = resScale(d.SubDuelPull, z[24], 0.55, 0.35, 2.00)
	wt.SubKillPull = resScale(d.SubKillPull, z[25], 0.65, 0.15, 1.20)
	wt.SubProtectPull = resScale(d.SubProtectPull, z[26], 0.65, 0.15, 1.20)
	wt.SubKillWorth = resScale(d.SubKillWorth, z[27], 0.55, 1.80, 9.00)
	wt.SubDefendNear = resScale(d.SubDefendNear, z[28], 0.50, 1.20, 5.00)
	wt.SubAvoidPen = resScale(d.SubAvoidPen, z[29], 0.45, 10.0, 40.0)
	return n, m, w, xp, wt
}

// SubGoalFeatures extracts 8 binary/normalized indicators describing which generic
// secondary-objective categories are currently active and unresolved:
//
//	[0] kill    (defeated / alldefeated / !fled / enemy-target !flag)
//	[1] protect (alive / fled / !defeated:ally)
//	[2] duel    (duel: or retreat-trigger duel)
//	[3] reach   (at:ally/unit or flag:at:ally)
//	[4] avoid   (!flag:at:ally, e.g. stealth)
//	[5] defend  (!flag:at:enemy)
//	[6] rush    (!round>=N or timed !flag)
//	[7] hold    (delayWin / prerequisite noKill or noHit)
func SubGoalFeatures(e *core.Engine, o core.Observation) [SubGoalFeatureDim]float64 {
	var f [SubGoalFeatureDim]float64
	subs := o.Map.Sub
	if len(subs) == 0 {
		return f
	}
	done := e.SubDone()
	allySet := map[string]bool{"ally": true}
	for _, u := range o.UnitViews {
		if u.HP > 0 && u.Faction != "enemy" {
			allySet[u.ID] = true
			if u.Group != "" {
				allySet[u.Group] = true
			}
		}
	}
	for i, sub := range subs {
		isDone := i < len(done) && done[i]
		for _, cond := range sub.If {
			switch {
			case strings.HasPrefix(cond, "defeated:"), strings.HasPrefix(cond, "alldefeated:"), strings.HasPrefix(cond, "!fled:"):
				if !isDone {
					f[0] = 1
					f[7] = 1
				}
			case strings.HasPrefix(cond, "alive:"):
				f[1] = 1
			case strings.HasPrefix(cond, "fled:"):
				if !isDone {
					f[1] = 1
					f[7] = 1
				}
			case strings.HasPrefix(cond, "!defeated:"):
				if isDone {
					f[1] = 1
				}
			case strings.HasPrefix(cond, "duel:"):
				if !isDone {
					f[2] = 1
					f[7] = 1
				}
			case strings.HasPrefix(cond, "at:"):
				if !isDone {
					f[3] = 1
					f[7] = 1
				}
			case strings.HasPrefix(cond, "!round>="):
				if isDone {
					f[6] = 1
				}
			case strings.HasPrefix(cond, "!flag:"):
				if !isDone {
					continue
				}
				fn := strings.TrimPrefix(cond, "!flag:")
				for _, ev := range o.Map.Events {
					if !eventSetsFlag(ev, fn) {
						continue
					}
					for _, ec := range ev.If {
						if strings.HasPrefix(ec, "at:") {
							parts := strings.Split(ec, ":")
							if len(parts) == 3 {
								if allySet[parts[1]] {
									f[4] = 1
								} else {
									f[5] = 1
									if parts[1] != "enemy" {
										f[0] = 1
									}
								}
							}
						} else if strings.HasPrefix(ec, "round>=") {
							if n, err := strconv.Atoi(strings.TrimPrefix(ec, "round>=")); err == nil && n > 1 {
								f[6] = 1
							}
						}
					}
				}
			case strings.HasPrefix(cond, "flag:"):
				if isDone {
					continue
				}
				fn := strings.TrimPrefix(cond, "flag:")
				if o.Flags[fn] != 0 || o.PendingFlags[fn] != 0 {
					continue
				}
				for _, ev := range o.Map.Events {
					if !eventSetsFlag(ev, fn) {
						continue
					}
					for _, ec := range ev.If {
						if strings.HasPrefix(ec, "defeated:") || strings.HasPrefix(ec, "alldefeated:") {
							f[0] = 1
							f[7] = 1
						} else if strings.HasPrefix(ec, "at:") {
							parts := strings.Split(ec, ":")
							if len(parts) == 3 {
								if allySet[parts[1]] {
									f[3] = 1
									f[7] = 1
								} else {
									f[7] = 1 // enemy retreat/lure prerequisite (noKill)
								}
							}
						}
					}
				}
			}
		}
	}
	return f
}

// CampaignFeatures builds the 32-dim input vector (24 context + 8 subgoal category indicators).
func CampaignFeatures(e *core.Engine, o core.Observation) [CampaignFeatureDim]float64 {
	var out [CampaignFeatureDim]float64
	base := ContextFeatures(e, o)
	sub := SubGoalFeatures(e, o)
	copy(out[:ContextFeatureDim], base[:])
	copy(out[ContextFeatureDim:], sub[:])
	return out
}
