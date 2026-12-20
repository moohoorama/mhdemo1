package gui

func init() {
	demos["title"] = demoTitle
	demos["titledangyang"] = func(d *Demo) error {
		if d.g.reel != nil {
			d.g.reel.previewDangyang = true
		}
		return demoTitle(d)
	}
}

// demoTitle stays on the normal start screen with its configured backdrop.
func demoTitle(d *Demo) error { return seedTitleProgress(d) }
