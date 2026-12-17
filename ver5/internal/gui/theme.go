package gui

import "image/color"

// guiTheme holds every surface, button, card, selection, and pattern color for a UI tone.
// Switching between "ink" (수묵) and "lacquer" (갈색) re-themes both landscape and portrait screens uniformly.
type guiTheme struct {
	Name string

	// Core surfaces
	WindowBg  color.NRGBA // window() & fixed dock ruyiPanel base
	CardBg    color.NRGBA // card() & square stat card base
	WellBg    color.NRGBA // recessed description box / dimmed trait cell
	WellHover color.NRGBA // hovered dimmed trait cell
	WellRim   color.NRGBA // dimmed cell / subtle inner border

	// Interactive controls
	BtnBg       color.NRGBA // raised button, guideRow, arrow, waypoint row
	BtnHover    color.NRGBA // hovered raised button
	BtnDisabled color.NRGBA // disabled button
	BtnDisFg    color.NRGBA // disabled button label
	BtnActiveBg color.NRGBA // pressed choiceBtn / active stage pill
	BtnRim      color.NRGBA // default button border
	ArrowDisBg  color.NRGBA // disabled scroll arrow background
	ArrowDisRim color.NRGBA // disabled scroll arrow border
	ArrowDisFg  color.NRGBA // disabled scroll arrow mark

	// Lists, pills, and central window pattern
	SelBg     color.NRGBA // selected list/table row
	PillBg    color.NRGBA // neutral metadata pill (trait kind, cost)
	StageBg   color.NRGBA // inactive multi-stage tab
	StageCur  color.NRGBA // current-stage tab (unhovered)
	ShouTint  [3]float32  // titledPattern Shou overlay tint
	ShouAlpha float32     // titledPattern Shou overlay opacity

	// Tactile wood-tile command pad & stat card accents
	StatCardBg  color.NRGBA
	StatCardRim color.NRGBA
	TileBg      color.NRGBA // default command tile (도구/대기/정보/기록/일람)
	TileRim     color.NRGBA
	TileTitle   color.NRGBA
	TileNote    color.NRGBA
	AtkBg       color.NRGBA // 공격 / 실행
	AtkRim      color.NRGBA
	AtkTitle    color.NRGBA
	GoldBg      color.NRGBA // 병법 / 다음 아군
	GoldRim     color.NRGBA
	GoldTitle   color.NRGBA
	GoldNote    color.NRGBA
	EndBg       color.NRGBA // 진영 종료
	EndRim      color.NRGBA
	EndTitle    color.NRGBA
	CancelBg    color.NRGBA // 취소
	CancelRim   color.NRGBA
	CancelTitle color.NRGBA
}

var (
	// themeInk is the dark ink-wash charcoal palette (수묵).
	themeInk = guiTheme{
		Name:        "ink",
		WindowBg:    color.NRGBA{R: 25, G: 28, B: 31, A: 255},
		CardBg:      color.NRGBA{R: 30, G: 33, B: 37, A: 255},
		WellBg:      color.NRGBA{R: 22, G: 25, B: 28, A: 235},
		WellHover:   color.NRGBA{R: 36, G: 40, B: 46, A: 215},
		WellRim:     color.NRGBA{R: 56, G: 62, B: 68, A: 160},
		BtnBg:       color.NRGBA{R: 34, G: 37, B: 41, A: 255},
		BtnHover:    color.NRGBA{R: 46, G: 51, B: 56, A: 255},
		BtnDisabled: color.NRGBA{R: 25, G: 28, B: 31, A: 235},
		BtnDisFg:    color.NRGBA{R: 126, G: 124, B: 118, A: 255},
		BtnActiveBg: color.NRGBA{R: 46, G: 44, B: 36, A: 255},
		BtnRim:      color.NRGBA{R: 116, G: 108, B: 92, A: 255},
		ArrowDisBg:  color.NRGBA{R: 25, G: 28, B: 31, A: 235},
		ArrowDisRim: color.NRGBA{R: 54, G: 58, B: 64, A: 255},
		ArrowDisFg:  color.NRGBA{R: 84, G: 88, B: 94, A: 255},
		SelBg:       color.NRGBA{R: 44, G: 48, B: 54, A: 255},
		PillBg:      color.NRGBA{R: 34, G: 37, B: 41, A: 255},
		StageBg:     color.NRGBA{R: 28, G: 31, B: 35, A: 255},
		StageCur:    color.NRGBA{R: 42, G: 45, B: 50, A: 255},
		ShouTint:    [3]float32{.24, .26, .28},
		ShouAlpha:   .36,
		StatCardBg:  color.NRGBA{R: 32, G: 35, B: 39, A: 245},
		StatCardRim: color.NRGBA{R: 138, G: 124, B: 96, A: 217},
		TileBg:      color.NRGBA{R: 34, G: 37, B: 41, A: 255},
		TileRim:     color.NRGBA{R: 122, G: 114, B: 96, A: 255},
		TileTitle:   color.NRGBA{R: 239, G: 236, B: 228, A: 255},
		TileNote:    color.NRGBA{R: 182, G: 177, B: 166, A: 255},
		AtkBg:       color.NRGBA{R: 106, G: 44, B: 39, A: 255},
		AtkRim:      color.NRGBA{R: 176, G: 98, B: 89, A: 255},
		AtkTitle:    color.NRGBA{R: 246, G: 240, B: 232, A: 255},
		GoldBg:      color.NRGBA{R: 37, G: 54, B: 72, A: 255},
		GoldRim:     color.NRGBA{R: 106, G: 138, B: 170, A: 255},
		GoldTitle:   color.NRGBA{R: 239, G: 244, B: 249, A: 255},
		GoldNote:    color.NRGBA{R: 196, G: 214, B: 232, A: 255},
		EndBg:       color.NRGBA{R: 46, G: 36, B: 32, A: 255},
		EndRim:      color.NRGBA{R: 148, G: 114, B: 82, A: 255},
		EndTitle:    color.NRGBA{R: 235, G: 224, B: 208, A: 255},
		CancelBg:    color.NRGBA{R: 26, G: 29, B: 32, A: 255},
		CancelRim:   color.NRGBA{R: 90, G: 86, B: 78, A: 255},
		CancelTitle: color.NRGBA{R: 194, G: 189, B: 179, A: 255},
	}

	// themeLacquer is the traditional warm walnut/lacquer brown palette (갈색).
	themeLacquer = guiTheme{
		Name:        "lacquer",
		WindowBg:    color.NRGBA{R: 44, G: 30, B: 24, A: 240},
		CardBg:      color.NRGBA{R: 60, G: 36, B: 28, A: 255},
		WellBg:      color.NRGBA{R: 22, G: 15, B: 12, A: 220},
		WellHover:   color.NRGBA{R: 38, G: 28, B: 22, A: 215},
		WellRim:     color.NRGBA{R: 62, G: 48, B: 38, A: 160},
		BtnBg:       color.NRGBA{R: 62, G: 42, B: 30, A: 240},
		BtnHover:    color.NRGBA{R: 96, G: 64, B: 38, A: 255},
		BtnDisabled: color.NRGBA{R: 40, G: 34, B: 30, A: 235},
		BtnDisFg:    color.NRGBA{R: 138, G: 130, B: 118, A: 255},
		BtnActiveBg: color.NRGBA{R: 26, G: 19, B: 15, A: 255},
		BtnRim:      color.NRGBA{R: 132, G: 104, B: 52, A: 255},
		ArrowDisBg:  color.NRGBA{R: 30, G: 24, B: 20, A: 235},
		ArrowDisRim: color.NRGBA{R: 58, G: 48, B: 40, A: 255},
		ArrowDisFg:  color.NRGBA{R: 74, G: 66, B: 58, A: 255},
		SelBg:       color.NRGBA{R: 58, G: 42, B: 30, A: 255},
		PillBg:      color.NRGBA{R: 38, G: 28, B: 22, A: 255},
		StageBg:     color.NRGBA{R: 28, G: 20, B: 16, A: 255},
		StageCur:    color.NRGBA{R: 46, G: 33, B: 22, A: 255},
		ShouTint:    [3]float32{.52, .35, .25},
		ShouAlpha:   .62,
		StatCardBg:  color.NRGBA{R: 56, G: 38, B: 28, A: 245},
		StatCardRim: color.NRGBA{R: 156, G: 122, B: 66, A: 220},
		TileBg:      color.NRGBA{R: 62, G: 42, B: 30, A: 255},
		TileRim:     color.NRGBA{R: 142, G: 110, B: 62, A: 255},
		TileTitle:   color.NRGBA{R: 242, G: 232, B: 212, A: 255},
		TileNote:    color.NRGBA{R: 198, G: 184, B: 158, A: 255},
		AtkBg:       color.NRGBA{R: 122, G: 42, B: 34, A: 255},
		AtkRim:      color.NRGBA{R: 194, G: 108, B: 88, A: 255},
		AtkTitle:    color.NRGBA{R: 248, G: 238, B: 222, A: 255},
		GoldBg:      color.NRGBA{R: 108, G: 76, B: 34, A: 255},
		GoldRim:     color.NRGBA{R: 204, G: 164, B: 84, A: 255},
		GoldTitle:   color.NRGBA{R: 252, G: 242, B: 214, A: 255},
		GoldNote:    color.NRGBA{R: 228, G: 204, B: 146, A: 255},
		EndBg:       color.NRGBA{R: 72, G: 46, B: 32, A: 255},
		EndRim:      color.NRGBA{R: 166, G: 124, B: 74, A: 255},
		EndTitle:    color.NRGBA{R: 240, G: 226, B: 202, A: 255},
		CancelBg:    color.NRGBA{R: 42, G: 32, B: 26, A: 255},
		CancelRim:   color.NRGBA{R: 108, G: 88, B: 66, A: 255},
		CancelTitle: color.NRGBA{R: 202, G: 188, B: 168, A: 255},
	}

	// uiTheme is the active palette synced at the start of every frame.
	uiTheme = themeLacquer
)

// activeThemeName returns "ink" or "lacquer" from Settings.Theme, defaulting to "ink" in portrait and "lacquer" in landscape.
func (g *Game) activeThemeName() string {
	if g != nil && g.S != nil {
		switch g.S.Settings.Theme {
		case "ink", "lacquer":
			return g.S.Settings.Theme
		}
	}
	if portrait {
		return "ink"
	}
	return "lacquer"
}

// syncTheme sets uiTheme to match the active setting (ink or lacquer) for both landscape and portrait.
func (g *Game) syncTheme() {
	if g.activeThemeName() == "ink" {
		uiTheme = themeInk
	} else {
		uiTheme = themeLacquer
	}
}
