package ai

import "testing"

func TestNewZeroContextWeightNetMatchesDefaultWeights(t *testing.T) {
	net := NewZeroContextWeightNet()
	var feat [ContextFeatureDim]float64
	feat[0] = 1
	feat[5] = 0.4
	feat[16] = 0.8
	z := net.Forward(feat)
	n, m, w, xp, wt := SafeWeightsFromResiduals(z)
	def := DefaultWeights()
	if n != 0.5 || m != 1.0 || w != 1.0 || xp != 0 {
		t.Fatalf("expected default genome scalars, got n=%v m=%v w=%v xp=%v", n, m, w, xp)
	}
	if wt != def {
		t.Fatalf("expected exact DefaultWeights, got %+v vs %+v", wt, def)
	}
}

func TestSafeWeightsEnforcesGuardrailsUnderExtremeLogits(t *testing.T) {
	for _, sign := range []float64{-100, 100} {
		var z [ContextOutputDim]float64
		for i := range z {
			z[i] = sign
		}
		n, m, w, xp, wt := SafeWeightsFromResiduals(z)
		if n < 0.25 || n > 0.90 || m < 0.50 || m > 2.00 || w < 0.50 || w > 1.80 || xp < 0 || xp > 0.80 {
			t.Fatalf("genome scalar out of bounds: %v %v %v %v", n, m, w, xp)
		}
		if wt.MoveAttackDiscount > 1.0 {
			t.Fatalf("MoveAttackDiscount exceeded 1.0: %v", wt.MoveAttackDiscount)
		}
		if wt.LordWeight < 4.0 || wt.LordWeight > 7.5 {
			t.Fatalf("LordWeight out of safe tier1 bounds: %v", wt.LordWeight)
		}
		if wt.VitalGoalRisk < 1.80 {
			t.Fatalf("VitalGoalRisk fell below 1.80: %v", wt.VitalGoalRisk)
		}
		if wt.ScreenRisk > 0.8*wt.WaveWeight+1e-9 {
			t.Fatalf("ScreenRisk %v > 0.8*WaveWeight %v", wt.ScreenRisk, wt.WaveWeight)
		}
		if wt.GoalDelaySubPen >= wt.LordWeight {
			t.Fatalf("GoalDelaySubPen %v >= LordWeight %v", wt.GoalDelaySubPen, wt.LordWeight)
		}
		if wt.SubGoalVitalCap >= wt.VitalGoalRisk {
			t.Fatalf("SubGoalVitalCap %v >= VitalGoalRisk %v", wt.SubGoalVitalCap, wt.VitalGoalRisk)
		}
	}
}
