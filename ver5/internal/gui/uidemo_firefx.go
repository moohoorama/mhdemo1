package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/core"
)

func init() { demos["firefx"] = demoFireFX }

var fireFXLabels = [5][2]string{
	{"기본 (현재)", "기존 불꽃 도트(flame_t_small / flame_t) + 연기"},
	{"A안 · 은은한 초열 보강", "기존 불꽃 + 중앙 초열 1중 (불씨 0.42x / 화염 0.68x · 0.45배속)"},
	{"B안 · 2중 초열 느린 이글거림", "기존 불꽃 + 다중 초열 (불씨 2개 / 화염 3개 · 0.32배속)"},
	{"C안 · 초열 + 바닥 열광 글로우", "바닥 열광 + 선명한 초열 (불씨 0.46x / 화염 0.78x · 0.40배속)"},
	{"D안 · 초열 + 떠오르는 불티", "은은한 열광 + 초열 + 상승 불티 입자 (0.38배속)"},
}

// demoFireFX compares the baseline ember/flame tiles against four scorch-enhanced preview styles.
// Use -stage all (default, 180 frames per style = 900 frames) or -stage 0..4 / base / a..d.
func demoFireFX(d *Demo) error {
	if err := d.battle(d.g.S.Data.Stages[0].ID); err != nil {
		return err
	}
	g := d.g
	ally := d.firstAlly()
	snap := g.S.Engine.Snapshot()
	var ax, ay int
	for _, u := range snap.Units {
		if u.ID == ally {
			ax, ay = u.X, u.Y
		}
	}
	stage := g.S.Engine.Data().Stages[snap.Stage]
	light := func(x, y int, st string) {
		if x >= 0 && y >= 0 && x < stage.Width && y < stage.Height {
			snap.TileStates = append(snap.TileStates, core.TileState{X: x, Y: y, State: st})
		}
	}
	// Place 2x2 ember (불씨) on the left and 2x2 flame (화염) on the right, on open grass
	emberCells := [][2]int{{ax + 3, ay + 2}, {ax + 4, ay + 2}, {ax + 3, ay + 3}, {ax + 4, ay + 3}}
	flameCells := [][2]int{{ax + 6, ay + 1}, {ax + 7, ay + 1}, {ax + 6, ay + 2}, {ax + 7, ay + 2}}
	for _, c := range emberCells {
		light(c[0], c[1], "e")
	}
	for _, c := range flameCells {
		light(c[0], c[1], "F")
	}

	e, err := core.Restore(g.S.Engine.Data(), snap)
	if err != nil {
		return err
	}
	g.S.Engine = e
	obs := e.Observe()
	g.ensureField(obs)
	g.sync(obs)

	// Center camera between the ember and flame patches
	cx, cy := g.field.Center(float64(ax)+5.0, float64(ay)+2.0)
	g.camX, g.camY = cx, cy
	g.zoom = 2.0

	fixed := -1
	windDemo := false
	fourWinds := false
	switch d.stage {
	case "0", "base":
		fixed = 0
	case "1", "a", "A":
		fixed = 1
	case "2", "b", "B":
		fixed = 2
	case "b_wind":
		fixed = 2
		windDemo = true
	case "4winds":
		fixed = 2
		fourWinds = true
	case "3", "c", "C":
		fixed = 3
	case "4", "d", "D":
		fixed = 4
	}

	curStyle := 0
	if fixed >= 0 {
		curStyle = fixed
	}
	applyStyle := func(st int) {
		if st == 0 {
			g.field.fireStyle = -1 // disable scorch overlay to show old baseline
		} else {
			g.field.fireStyle = st
		}
	}
	applyStyle(curStyle)

	windDirs := [4]string{"E", "S", "W", "N"}
	windLabels := [4][2]string{
		{"동풍 (우하 → 좌상)", "풍하 불씨 확산: (x-1, y) · 불길 좌측 기울임"},
		{"남풍 (좌하 → 우상)", "풍하 불씨 확산: (x, y-1) · 불길 우측 기울임"},
		{"서풍 (좌상 → 우하)", "풍하 불씨 확산: (x+1, y) · 불길 우측 기울임"},
		{"북풍 (우상 → 좌하)", "풍하 불씨 확산: (x, y+1) · 불길 좌측 기울임"},
	}
	curWindIdx := 0

	d.step = func(frame int) {
		if fourWinds {
			idx := (frame / 120) % 4
			if frame == 0 || idx != curWindIdx {
				curWindIdx = idx
				snap.Weather = "wind"
				snap.WindDir = windDirs[idx]
				if e2, err := core.Restore(g.S.Engine.Data(), snap); err == nil {
					g.S.Engine = e2
					g.sync(e2.Observe())
				}
			}
			// Hover an open grass tile so the terrain brief card shows weather modifiers too
			g.hover.ok, g.hover.x, g.hover.y = true, ax+4, ay+4
			curStyle = 2
		} else if windDemo {
			if frame == 150 {
				snap.Weather = "wind"
				snap.WindDir = "E"
				if e2, err := core.Restore(g.S.Engine.Data(), snap); err == nil {
					g.S.Engine = e2
					g.sync(e2.Observe())
				}
			}
			curStyle = 2
		} else if fixed >= 0 {
			curStyle = fixed
		} else {
			curStyle = (frame / 180) % len(fireFXLabels)
		}
		applyStyle(curStyle)
	}

	d.overlay = func(dst *ebiten.Image) {
		uiW := float64(dst.Bounds().Dx()) / drawPx
		bw, bh := 480.0, 52.0
		bx := (uiW - bw) / 2
		by := 12.0
		dp := float32(drawPx)
		vector.DrawFilledRect(dst, float32(bx)*dp, float32(by)*dp, float32(bw)*dp, float32(bh)*dp, color.NRGBA{R: 18, G: 15, B: 12, A: 215}, false)
		vector.StrokeRect(dst, float32(bx)*dp, float32(by)*dp, float32(bw)*dp, float32(bh)*dp, 1.5*dp, color.NRGBA{R: 225, G: 175, B: 95, A: 230}, false)
		title, desc := fireFXLabels[curStyle][0], fireFXLabels[curStyle][1]
		if fourWinds {
			title = "4방위 바람 · " + windLabels[curWindIdx][0]
			desc = windLabels[curWindIdx][1]
		} else if windDemo {
			if g.field.weather.kind == "wind" {
				title = "B안 · 강풍 반응 (동풍: 우하 → 좌상)"
				desc = "초열·불꽃 좌측 기울어짐(Skew) + 연기 급속 비산 + 바람 줄기·낙엽"
			} else {
				title = "B안 · 무풍 상태 (비교용)"
				desc = "잠시 후 강풍이 불며 불길과 연기가 기울어집니다"
			}
		}
		g.centered(dst, title, uiW/2, by+22, 18, color.NRGBA{R: 255, G: 226, B: 145, A: 255})
		g.centered(dst, desc, uiW/2, by+42, 11.5, color.NRGBA{R: 235, G: 228, B: 215, A: 245})

		// Patch labels floating cleanly above the two fire groups
		drawTag := func(u, v float64, text string) {
			wx, wy := g.field.Center(u, v)
			sx, sy := g.toScreen(wx, wy-52)
			g.outlined(dst, text, sx-g.width(text, 14)/2, sy, 14)
		}
		drawTag(float64(ax)+3.5, float64(ay)+2.2, "불씨 (e)")
		drawTag(float64(ax)+6.5, float64(ay)+1.2, "화염 (F)")
	}
	return nil
}
