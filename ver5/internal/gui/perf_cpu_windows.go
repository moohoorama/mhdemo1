//go:build windows

package gui

import "syscall"

// processCPUSeconds returns cumulative user+kernel CPU seconds consumed by this process.
func processCPUSeconds() (float64, bool) {
	h, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, false
	}
	var c, e, k, u syscall.Filetime
	if err := syscall.GetProcessTimes(h, &c, &e, &k, &u); err != nil {
		return 0, false
	}
	toSec := func(ft syscall.Filetime) float64 {
		v := (uint64(ft.HighDateTime) << 32) | uint64(ft.LowDateTime)
		return float64(v) / 1e7 // 100ns ticks
	}
	return toSec(u) + toSec(k), true
}
