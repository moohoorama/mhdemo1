package ai

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"sync"

	"srpg/internal/content"
	"srpg/internal/core"
)

//go:embed enemy_deep_weights.json
var embeddedEnemyWeightsJSON []byte

var (
	defaultEnemyNetOnce sync.Once
	defaultEnemyNet     *EnemyWeightNet
)

// DefaultEnemyWeightNet returns the embedded trained EnemyWeightNet used by the "extreme" difficulty.
func DefaultEnemyWeightNet() *EnemyWeightNet {
	defaultEnemyNetOnce.Do(func() {
		var net EnemyWeightNet
		if err := json.Unmarshal(embeddedEnemyWeightsJSON, &net); err == nil &&
			len(net.W1) == EnemyHiddenDim*EnemyFeatureDim &&
			len(net.B1) == EnemyHiddenDim &&
			len(net.W2) == EnemyOutputDim*EnemyHiddenDim &&
			len(net.B2) == EnemyOutputDim {
			defaultEnemyNet = &net
			return
		}
		defaultEnemyNet = NewZeroEnemyWeightNet()
	})
	return defaultEnemyNet
}

// EnemyWeights holds the 25 tactical heuristic weights for smart enemy AI ("extreme" difficulty).
type EnemyWeights struct {
	KillBonus          float64
	FocusFireBonus     float64
	LordHuntWeight     float64
	HealerHuntWeight   float64
	CounterWeight      float64
	LethalRiskWeight   float64
	SurvRiskWeight     float64
	BossRiskMult       float64
	BossHealMult       float64
	HealWeight         float64
	StatusWeight       float64
	BuffWeight         float64
	AOEBonus           float64
	MoveAttackDiscount float64
	ApproachWeight     float64
	CohesionWeight     float64
	TerrainDefWeight   float64
	RangeKeepWeight    float64
	GoalBlockWeight    float64
	ItemHealWeight     float64
	BuffMPBase         float64 // buff scale with no spell points left
	BuffMPAbundance    float64 // buff scale added in proportion to the spell points left
	BuffMPReserveMult  float64 // spell points a buff must leave, in casts of the cheapest primary spell
	BuffThreatBonus    float64
	MPCostPenalty      float64
}

// DefaultEnemyWeights returns strong hand-crafted tactical baseline weights for enemy AI.
func DefaultEnemyWeights() EnemyWeights {
	return EnemyWeights{
		KillBonus:          2.00,
		FocusFireBonus:     0.60,
		LordHuntWeight:     2.50,
		HealerHuntWeight:   1.35,
		CounterWeight:      0.20,
		LethalRiskWeight:   0.12,
		SurvRiskWeight:     0.03,
		BossRiskMult:       3.00,
		BossHealMult:       2.40,
		HealWeight:         1.10,
		StatusWeight:       1.30,
		BuffWeight:         0.65,
		AOEBonus:           0.35,
		MoveAttackDiscount: 0.90,
		ApproachWeight:     1.20,
		CohesionWeight:     0.25,
		TerrainDefWeight:   0.20,
		RangeKeepWeight:    0.35,
		GoalBlockWeight:    1.80,
		ItemHealWeight:     1.00,
		BuffMPBase:         0.45,
		BuffMPAbundance:    0.85,
		BuffMPReserveMult:  1.00,
		BuffThreatBonus:    1.25,
		MPCostPenalty:      0.30,
	}
}

const (
	EnemyFeatureDim = 20
	EnemyHiddenDim  = 20
	EnemyOutputDim  = 25
	EnemyParamCount = EnemyFeatureDim*EnemyHiddenDim + EnemyHiddenDim + EnemyHiddenDim*EnemyOutputDim + EnemyOutputDim
)

// EnemyWeightNet is a compact pure-Go MLP (20 -> 20 Tanh -> 25, 945 params) that maps
// enemy-perspective battle context features to bounded log-scale residuals over DefaultEnemyWeights().
// Runs in microseconds with zero external dependencies on both desktop and Android.
type EnemyWeightNet struct {
	W1 []float64 `json:"w1"` // EnemyHiddenDim * EnemyFeatureDim
	B1 []float64 `json:"b1"` // EnemyHiddenDim
	W2 []float64 `json:"w2"` // EnemyOutputDim * EnemyHiddenDim
	B2 []float64 `json:"b2"` // EnemyOutputDim
}

// NewZeroEnemyWeightNet creates a zero-initialized network that outputs exact DefaultEnemyWeights().
func NewZeroEnemyWeightNet() *EnemyWeightNet {
	return &EnemyWeightNet{
		W1: make([]float64, EnemyHiddenDim*EnemyFeatureDim),
		B1: make([]float64, EnemyHiddenDim),
		W2: make([]float64, EnemyOutputDim*EnemyHiddenDim),
		B2: make([]float64, EnemyOutputDim),
	}
}

// ToParams flattens the network parameters into a slice of length EnemyParamCount.
func (n *EnemyWeightNet) ToParams() []float64 {
	out := make([]float64, 0, EnemyParamCount)
	out = append(out, n.W1...)
	out = append(out, n.B1...)
	out = append(out, n.W2...)
	out = append(out, n.B2...)
	return out
}

// EnemyWeightNetFromParams reconstructs an EnemyWeightNet from a flat parameter slice.
func EnemyWeightNetFromParams(p []float64) *EnemyWeightNet {
	n := NewZeroEnemyWeightNet()
	if len(p) < EnemyParamCount {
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

// Forward computes raw EnemyOutputDim residual logits with OOD shrinkage when |feat| > 3.
func (n *EnemyWeightNet) Forward(feat [EnemyFeatureDim]float64) [EnemyOutputDim]float64 {
	var out [EnemyOutputDim]float64
	if n == nil || len(n.W1) < EnemyHiddenDim*EnemyFeatureDim || len(n.W2) < EnemyOutputDim*EnemyHiddenDim {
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

	var h [EnemyHiddenDim]float64
	for i := range EnemyHiddenDim {
		sum := n.B1[i]
		row := i * EnemyFeatureDim
		for j := range EnemyFeatureDim {
			sum += n.W1[row+j] * feat[j]
		}
		h[i] = math.Tanh(sum)
	}
	for i := range EnemyOutputDim {
		sum := n.B2[i]
		row := i * EnemyHiddenDim
		for j := range EnemyHiddenDim {
			sum += n.W2[row+j] * h[j]
		}
		out[i] = sum * oodScale
	}
	return out
}

// SafeEnemyWeightsFromResiduals converts raw network logits into safely clamped EnemyWeights.
func SafeEnemyWeightsFromResiduals(z [EnemyOutputDim]float64) EnemyWeights {
	d := DefaultEnemyWeights()
	return EnemyWeights{
		KillBonus:          resScale(d.KillBonus, z[0], 0.75, 0.80, 5.00),
		FocusFireBonus:     resScale(d.FocusFireBonus, z[1], 0.85, 0.05, 2.20),
		LordHuntWeight:     resScale(d.LordHuntWeight, z[2], 0.70, 1.00, 6.00),
		HealerHuntWeight:   resScale(d.HealerHuntWeight, z[3], 0.60, 0.80, 3.00),
		CounterWeight:      resScale(d.CounterWeight, z[4], 0.80, 0.02, 0.80),
		LethalRiskWeight:   resScale(d.LethalRiskWeight, z[5], 0.90, 0.01, 0.80),
		SurvRiskWeight:     resScale(d.SurvRiskWeight, z[6], 0.90, 0.005, 0.25),
		BossRiskMult:       resScale(d.BossRiskMult, z[7], 0.75, 1.00, 8.00),
		BossHealMult:       resScale(d.BossHealMult, z[8], 0.65, 1.00, 5.00),
		HealWeight:         resScale(d.HealWeight, z[9], 0.65, 0.35, 2.80),
		StatusWeight:       resScale(d.StatusWeight, z[10], 0.70, 0.30, 3.50),
		BuffWeight:         resScale(d.BuffWeight, z[11], 0.75, 0.10, 2.00),
		AOEBonus:           resScale(d.AOEBonus, z[12], 0.80, 0.05, 1.20),
		MoveAttackDiscount: resScale(d.MoveAttackDiscount, z[13], 0.25, 0.55, 1.00),
		ApproachWeight:     resScale(d.ApproachWeight, z[14], 0.65, 0.40, 2.80),
		CohesionWeight:     resScale(d.CohesionWeight, z[15], 0.80, 0.02, 1.00),
		TerrainDefWeight:   resScale(d.TerrainDefWeight, z[16], 0.80, 0.02, 1.00),
		RangeKeepWeight:    resScale(d.RangeKeepWeight, z[17], 0.80, 0.05, 1.20),
		GoalBlockWeight:    resScale(d.GoalBlockWeight, z[18], 0.70, 0.30, 4.50),
		ItemHealWeight:     resScale(d.ItemHealWeight, z[19], 0.65, 0.30, 2.20),
		BuffMPBase:         resScale(d.BuffMPBase, z[20], 0.70, 0.05, 1.00),
		BuffMPAbundance:    resScale(d.BuffMPAbundance, z[21], 0.80, 0.05, 2.50),
		BuffMPReserveMult:  resScale(d.BuffMPReserveMult, z[22], 0.70, 0.25, 2.50),
		BuffThreatBonus:    resScale(d.BuffThreatBonus, z[23], 0.65, 1.00, 2.50),
		MPCostPenalty:      resScale(d.MPCostPenalty, z[24], 0.75, 0.05, 1.20),
	}
}

// WeightsFor computes context-adapted EnemyWeights for the current battle state.
func (n *EnemyWeightNet) WeightsFor(e *core.Engine, o core.Observation) EnemyWeights {
	if n == nil {
		return DefaultEnemyWeights()
	}
	feat := ExtractEnemyContextFeatures(e, o)
	return SafeEnemyWeightsFromResiduals(n.Forward(feat))
}

// ExtractEnemyContextFeatures computes 20 normalized features from the enemy side's perspective.
func ExtractEnemyContextFeatures(e *core.Engine, o core.Observation) [EnemyFeatureDim]float64 {
	var f [EnemyFeatureDim]float64
	if o.Map == nil {
		return f
	}

	marks := e.GoalMarks()
	for _, m := range marks {
		if m.Win && len(m.Cells) > 0 {
			f[0] = 1 // ally reach-goal
		}
		if !m.Win && len(m.Cells) > 0 {
			f[3] = 1 // enemy invade-area win condition
		}
	}
	victoryTargets := o.Map.VictoryTargets()
	if len(victoryTargets) > 0 {
		f[1] = 1 // ally boss-kill (enemy must protect victory targets)
	}
	if f[0] == 0 && f[1] == 0 {
		f[2] = 1 // ally rout
	}
	if o.Map.TurnLimit > 0 {
		f[4] = 1
	}

	vitalAllies := content.DefeatTargets(o.Map.Defeat)
	var allies, enemies []core.UnitView
	var allyPow, enemyPow float64
	var allyLordHP, enemyBossHP = 1.0, 1.0
	var hasLord, hasBoss bool
	var allyLow, enemyLow, allyHealers, enemyHealers int
	var enemyMP, enemyMaxMP int

	for _, u := range o.UnitViews {
		if u.HP <= 0 {
			continue
		}
		hpR := float64(u.HP) / float64(max(1, u.Stats.MaxHP))
		pw := float64(max(u.Stats.Attack, u.Stats.Mind)) * hpR
		isHealer := false
		for _, sk := range u.Skills {
			if sd, ok := e.Data().Skills[sk]; ok && sd.Kind == content.KindHeal {
				isHealer = true
				break
			}
		}
		if u.Faction == "enemy" {
			enemies = append(enemies, u)
			enemyPow += pw
			enemyMP += u.MP
			enemyMaxMP += u.Stats.MaxMP
			if hpR < 0.50 {
				enemyLow++
			}
			if isHealer {
				enemyHealers++
			}
			if slices.Contains(victoryTargets, u.ID) {
				hasBoss = true
				if hpR < enemyBossHP {
					enemyBossHP = hpR
				}
			}
		} else {
			allies = append(allies, u)
			allyPow += pw
			if hpR < 0.45 {
				allyLow++
			}
			if isHealer {
				allyHealers++
			}
			if lord(e, u) || slices.Contains(vitalAllies, u.ID) {
				hasLord = true
				if hpR < allyLordHP {
					allyLordHP = hpR
				}
			}
		}
	}

	if allyPow > 0 && enemyPow > 0 {
		f[5] = clampF(math.Log(enemyPow/allyPow), -2.5, 2.5)
	}
	if len(allies) > 0 && len(enemies) > 0 {
		f[6] = clampF(math.Log(float64(len(enemies))/float64(len(allies))), -2.5, 2.5)
	}
	if hasLord {
		f[7] = allyLordHP
	} else {
		f[7] = 1.0
	}
	if hasBoss {
		f[9] = enemyBossHP
	} else {
		f[9] = 1.0
	}

	// Threat & proximity features (fast manhattan distance approximation to keep per-call cost tiny)
	lordNear, bossNear := 0, 0
	totalDist, pairs := 0, 0
	frontlineAllies := 0
	for _, en := range enemies {
		minD := 999
		for _, al := range allies {
			d := distance(en.X, en.Y, al.X, al.Y)
			if d < minD {
				minD = d
			}
			if (lord(e, al) || slices.Contains(vitalAllies, al.ID)) && d <= 5 {
				lordNear++
			}
			if slices.Contains(victoryTargets, en.ID) && d <= 5 {
				bossNear++
			}
		}
		if minD < 999 {
			totalDist += minD
			pairs++
		}
	}
	for _, al := range allies {
		for _, en := range enemies {
			if distance(al.X, al.Y, en.X, en.Y) <= 3 {
				frontlineAllies++
				break
			}
		}
	}

	if len(enemies) > 0 {
		f[8] = clampF(float64(lordNear)/float64(len(enemies)), 0, 2.0)
		f[12] = float64(enemyLow) / float64(len(enemies))
		f[13] = float64(enemyHealers) / float64(len(enemies))
	}
	if len(allies) > 0 {
		f[10] = clampF(float64(bossNear)/float64(len(allies)), 0, 2.0)
		f[11] = float64(allyLow) / float64(len(allies))
		f[14] = float64(allyHealers) / float64(len(allies))
		f[19] = float64(frontlineAllies) / float64(len(allies))
	}
	turnDenom := 12.0
	if o.Map.TurnLimit > 0 {
		turnDenom = float64(o.Map.TurnLimit)
		f[16] = clampF(float64(o.Map.TurnLimit-o.Round)/turnDenom, 0, 1)
	}
	f[15] = clampF(float64(o.Round)/turnDenom, 0, 2.0)
	if pairs > 0 {
		f[17] = clampF(float64(totalDist)/float64(pairs)/10.0, 0, 2.5)
	}
	if enemyMaxMP > 0 {
		f[18] = float64(enemyMP) / float64(enemyMaxMP)
	}

	// Keep unused strings import check clean if needed
	_ = strings.CutPrefix
	return f
}
