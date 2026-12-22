package gui

import "time"

func init() {
	demos["title"] = demoTitle
	demos["titledangyang"] = func(d *Demo) error {
		if d.g.reel != nil {
			d.g.reel.previewDangyang = true
		}
		return demoTitle(d)
	}
	demos["titleintro"] = func(d *Demo) error {
		if err := seedTitleProgress(d); err != nil {
			return err
		}
		d.g.openOverlay("title_intro")
		return nil
	}
	demos["titleperf"] = func(d *Demo) error {
		if err := seedTitleProgress(d); err != nil {
			return err
		}
		d.g.perf.enabled = true
		d.g.perf.sampleNow(time.Now())
		d.g.perf.fps = 60.0
		d.g.perf.cpuPct = 14.8
		d.g.perf.cpuValid = true
		return nil
	}
}

// demoTitle stays on the normal start screen with its configured backdrop.
func demoTitle(d *Demo) error { return seedTitleProgress(d) }
