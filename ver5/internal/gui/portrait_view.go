package gui

import "image"

// storyStripBottom is the bottom of the upper strip of a portrait story screen: its head and one row of buttons.
func storyStripBottom() int { return hudTop() + cornerHeadH + cornerRowH }

// mapView is the part of the UI canvas where the map or the scene shows between the layers over it, in UI px. On a
// landscape screen, and wherever the whole screen is the map, it is the canvas. A portrait story screen has the strip
// of the corner panel above and the dialogue box (or the walk's bottom bar) below.
func (g *Game) mapView() image.Rectangle {
	full := image.Rect(0, 0, uiW, uiH)
	if !portrait || g.S == nil || g.reelPlaying() {
		return full
	}
	switch {
	case g.exploring():
		return image.Rect(0, storyStripBottom(), uiW, exploreBarTop())
	case g.scene != nil && len(g.scene.def.Nodes) > 0:
		return image.Rect(0, storyStripBottom(), uiW, int(dialogueBox().top))
	case g.deploying():
		return image.Rect(0, g.deploymentBar().Max.Y, uiW, g.deploymentListRect(g.S.View()).Min.Y)
	case g.battleLayered():
		return image.Rect(0, g.layers.top, uiW, g.layers.bottom)
	}
	return full
}

// mapBias is how far, in canvas px, the camera stands below the point it frames so that the point shows in the middle
// of mapView and not of the whole screen; 0 when the map has the whole screen.
func (g *Game) mapBias() float64 {
	if g.zoom <= 0 {
		return 0
	}
	v := g.mapView()
	return (float64(uiH)/2 - float64(v.Min.Y+v.Max.Y)/2) * uiPx / worldPx / g.zoom
}
