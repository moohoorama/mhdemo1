package gui

func init() { demos["title"] = demoTitle }

// demoTitle stays on the normal start screen with its configured backdrop.
func demoTitle(d *Demo) error { return nil }
