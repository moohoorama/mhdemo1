package ai

import (
	"math"
	"testing"
)

func TestZeroRushWeightNetMatchesDefaults(t *testing.T) {
	net := NewZeroRushWeightNet()
	if len(net.ToParams()) != RushParamCount {
		t.Fatalf("param count = %d, want %d", len(net.ToParams()), RushParamCount)
	}
	var feat [RushFeatureDim]float64
	feat[0] = 1
	feat[16] = 0.5
	z := net.Forward(feat)
	n, m, w, xp, wt := SafeRushWeightsFromResiduals(z)
	if math.Abs(n-0.5) > 1e-9 || math.Abs(m-1.0) > 1e-9 || math.Abs(w-1.0) > 1e-9 || xp != 0 {
		t.Fatalf("scalars = (%v,%v,%v,%v), want (0.5,1,1,0)", n, m, w, xp)
	}
	def := DefaultWeights()
	if wt != def {
		t.Fatalf("zero net weights = %+v, want DefaultWeights() %+v", wt, def)
	}
}

func TestSafeRushWeightsInvariantsAndRoundtrip(t *testing.T) {
	p := make([]float64, RushParamCount)
	for i := range p {
		if i%2 == 0 {
			p[i] = 3.0
		} else {
			p[i] = -3.0
		}
	}
	net := RushWeightNetFromParams(p)
	got := net.ToParams()
	for i := range p {
		if got[i] != p[i] {
			t.Fatalf("roundtrip mismatch at %d: %v != %v", i, got[i], p[i])
		}
	}

	for _, sign := range []float64{-10, -1, 0, 1, 10} {
		var z [RushOutputDim]float64
		for i := range z {
			z[i] = sign
		}
		n, m, w, xp, wt := SafeRushWeightsFromResiduals(z)
		if n < 0.25 || n > 0.90 || m < 0.50 || m > 2.20 || w < 0.35 || w > 1.40 || xp != 0 {
			t.Fatalf("scalars out of bounds for sign=%v: (%v,%v,%v,%v)", sign, n, m, w, xp)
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
		if wt.VictoryTargetWeight < 2.5 || wt.VictoryTargetWeight > 10.0 {
			t.Fatalf("VictoryTargetWeight out of bounds: %v", wt.VictoryTargetWeight)
		}
		if wt.VictoryWalkPull < 0 || wt.VictoryWalkPull > 1.00 {
			t.Fatalf("VictoryWalkPull out of bounds: %v", wt.VictoryWalkPull)
		}
		if wt.RoutWalkPull < 0 || wt.RoutWalkPull > 0.65 {
			t.Fatalf("RoutWalkPull out of bounds: %v", wt.RoutWalkPull)
		}
	}
}
