//go:build !unix && !windows

package gui

import "runtime/metrics"

func processCPUSeconds() (float64, bool) {
	samples := []metrics.Sample{
		{Name: "/cpu/classes/total:cpu-seconds"},
		{Name: "/cpu/classes/idle:cpu-seconds"},
	}
	metrics.Read(samples)
	if samples[0].Value.Kind() != metrics.KindFloat64 || samples[1].Value.Kind() != metrics.KindFloat64 {
		return 0, false
	}
	v := samples[0].Value.Float64() - samples[1].Value.Float64()
	if v < 0 {
		v = 0
	}
	return v, true
}
