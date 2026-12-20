package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestCapturePresetsHaveExactIntegerUIPx(t *testing.T) {
	const designW, designH = 1280.0, 850.0
	for name, p := range capturePresets {
		var w, h int
		if _, err := fmt.Sscanf(p.size, "%dx%d", &w, &h); err != nil {
			t.Fatalf("%s: bad size %q: %v", name, p.size, err)
		}
		long, short := float64(max(w, h)), float64(min(w, h))
		uiPx := min(long/designW, short/designH) * (float64(p.uiScale) / 100.0)
		want := 2.0
		if strings.HasSuffix(name, "1x") {
			want = 1.0
		}
		if math.Abs(uiPx-want) > 1e-9 {
			t.Errorf("%s (%s @ %d%%): uiPx = %.12f, want exact %.1f", name, p.size, p.uiScale, uiPx, want)
		}
	}
}
