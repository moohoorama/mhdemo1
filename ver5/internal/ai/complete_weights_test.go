package ai

import (
	"math"
	"testing"
)

func TestNewZeroCompleteWeightNetMatchesDefaultWeights(t *testing.T) {
	net := NewZeroCompleteWeightNet()
	if got := len(net.ToParams()); got != CompleteParamCount {
		t.Fatalf("ToParams length = %d, want %d", got, CompleteParamCount)
	}
	var feat [CompleteFeatureDim]float64
	feat[0] = 1.0
	feat[24] = 1.0
	feat[28] = 1.0
	z := net.Forward(feat)
	n, m, w, xp, wt := SafeCompleteWeightsFromResiduals(z)
	if math.Abs(n-0.5) > 1e-9 || math.Abs(m-1.0) > 1e-9 || math.Abs(w-1.0) > 1e-9 || math.Abs(xp-0.8) > 1e-9 {
		t.Fatalf("zero-init scalars = (%v,%v,%v,%v), want (0.5,1.0,1.0,0.8)", n, m, w, xp)
	}
	def := DefaultWeights()
	if wt != def {
		t.Fatalf("zero-init weights = %+v, want DefaultWeights %+v", wt, def)
	}
}

func TestCompleteWeightNetRoundTripAndGuardrails(t *testing.T) {
	p := make([]float64, CompleteParamCount)
	for i := range p {
		if i%2 == 0 {
			p[i] = 2.0
		} else {
			p[i] = -2.0
		}
	}
	net := CompleteWeightNetFromParams(p)
	var feat [CompleteFeatureDim]float64
	for i := range feat {
		feat[i] = 1.0
	}
	z := net.Forward(feat)
	_, _, _, xp, wt := SafeCompleteWeightsFromResiduals(z)
	if xp < 0.20 || xp > 1.20 {
		t.Fatalf("xp out of guardrail: %v", xp)
	}
	if wt.SubDuelPull < 0.35 || wt.SubDuelPull > 2.00 {
		t.Fatalf("SubDuelPull out of guardrail: %v", wt.SubDuelPull)
	}
	if wt.SubAvoidPen < 10.0 || wt.SubAvoidPen > 40.0 {
		t.Fatalf("SubAvoidPen out of guardrail: %v", wt.SubAvoidPen)
	}
	if wt.ScreenRisk > 0.8*wt.WaveWeight+1e-9 {
		t.Fatalf("ScreenRisk invariant violated: %v > 0.8*%v", wt.ScreenRisk, wt.WaveWeight)
	}
}
