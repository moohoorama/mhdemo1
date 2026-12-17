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
	AtkBg        color.NRGBA // 공격 / 실행 (붉은색)
	AtkRim       color.NRGBA
	AtkTitle     color.NRGBA
	GoldBg       color.NRGBA // 병법 / 다음 아군 (남청색)
	GoldRim      color.NRGBA
	GoldTitle    color.NRGBA
	GoldNote     color.NRGBA
	ItemBg       color.NRGBA // 도구 (초록색)
	ItemRim      color.NRGBA
	ItemTitle    color.NRGBA
	WaitBg       color.NRGBA // 대기 (노란색)
	WaitRim      color.NRGBA
	WaitTitle    color.NRGBA
	InfoBg       color.NRGBA // 정보 / 상세 정보 (흰색 바탕 + 검정 글씨)
	InfoRim      color.NRGBA
	InfoTitle    color.NRGBA
	InfoNote     color.NRGBA
	EndBg        color.NRGBA // 진영 종료
	EndRim       color.NRGBA
	EndTitle     color.NRGBA
	CancelBg     color.NRGBA // 취소 (검은색에 가까운 어두운 회색)
	CancelRim    color.NRGBA
	CancelTitle  color.NRGBA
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
		TileBg:      color.NRGBA{R: 44, G: 41, B: 38, A: 255},
		TileRim:     color.NRGBA{R: 124, G: 114, B: 94, A: 255},
		TileTitle:   color.NRGBA{R: 236, G: 230, B: 218, A: 255},
		TileNote:    color.NRGBA{R: 178, G: 172, B: 160, A: 255},
		AtkBg:       color.NRGBA{R: 96, G: 40, B: 34, A: 255},
		AtkRim:      color.NRGBA{R: 166, G: 132, B: 98, A: 255},
		AtkTitle:    color.NRGBA{R: 250, G: 236, B: 212, A: 255},
		GoldBg:      color.NRGBA{R: 38, G: 58, B: 68, A: 255},
		GoldRim:     color.NRGBA{R: 136, G: 132, B: 112, A: 255},
		GoldTitle:   color.NRGBA{R: 236, G: 238, B: 234, A: 255},
		GoldNote:    color.NRGBA{R: 184, G: 194, B: 194, A: 255},
		ItemBg:      color.NRGBA{R: 46, G: 66, B: 50, A: 255},
		ItemRim:     color.NRGBA{R: 136, G: 132, B: 106, A: 255},
		ItemTitle:   color.NRGBA{R: 236, G: 238, B: 228, A: 255},
		WaitBg:      color.NRGBA{R: 90, G: 70, B: 36, A: 255},
		WaitRim:     color.NRGBA{R: 164, G: 142, B: 96, A: 255},
		WaitTitle:   color.NRGBA{R: 250, G: 238, B: 210, A: 255},
		InfoBg:      color.NRGBA{R: 68, G: 64, B: 58, A: 255},
		InfoRim:     color.NRGBA{R: 126, G: 118, B: 102, A: 255},
		InfoTitle:   color.NRGBA{R: 230, G: 224, B: 212, A: 255},
		InfoNote:    color.NRGBA{R: 178, G: 172, B: 160, A: 255},
		EndBg:       color.NRGBA{R: 70, G: 40, B: 28, A: 255},
		EndRim:      color.NRGBA{R: 162, G: 124, B: 82, A: 255},
		EndTitle:    color.NRGBA{R: 248, G: 232, B: 206, A: 255},
		CancelBg:    color.NRGBA{R: 18, G: 17, B: 17, A: 255},
		CancelRim:   color.NRGBA{R: 72, G: 68, B: 62, A: 255},
		CancelTitle: color.NRGBA{R: 174, G: 168, B: 158, A: 255},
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
		AtkBg:       color.NRGBA{R: 102, G: 42, B: 34, A: 255},
		AtkRim:      color.NRGBA{R: 174, G: 136, B: 96, A: 255},
		AtkTitle:    color.NRGBA{R: 250, G: 236, B: 212, A: 255},
		GoldBg:      color.NRGBA{R: 42, G: 60, B: 70, A: 255},
		GoldRim:     color.NRGBA{R: 142, G: 136, B: 112, A: 255},
		GoldTitle:   color.NRGBA{R: 238, G: 240, B: 234, A: 255},
		GoldNote:    color.NRGBA{R: 188, G: 196, B: 194, A: 255},
		ItemBg:      color.NRGBA{R: 50, G: 70, B: 50, A: 255},
		ItemRim:     color.NRGBA{R: 142, G: 136, B: 106, A: 255},
		ItemTitle:   color.NRGBA{R: 238, G: 240, B: 228, A: 255},
		WaitBg:      color.NRGBA{R: 96, G: 74, B: 36, A: 255},
		WaitRim:     color.NRGBA{R: 172, G: 148, B: 98, A: 255},
		WaitTitle:   color.NRGBA{R: 250, G: 238, B: 210, A: 255},
		InfoBg:      color.NRGBA{R: 74, G: 66, B: 58, A: 255},
		InfoRim:     color.NRGBA{R: 134, G: 122, B: 102, A: 255},
		InfoTitle:   color.NRGBA{R: 232, G: 226, B: 212, A: 255},
		InfoNote:    color.NRGBA{R: 182, G: 174, B: 160, A: 255},
		EndBg:       color.NRGBA{R: 74, G: 44, B: 30, A: 255},
		EndRim:      color.NRGBA{R: 168, G: 128, B: 82, A: 255},
		EndTitle:    color.NRGBA{R: 248, G: 232, B: 206, A: 255},
		CancelBg:    color.NRGBA{R: 20, G: 18, B: 17, A: 255},
		CancelRim:   color.NRGBA{R: 78, G: 72, B: 64, A: 255},
		CancelTitle: color.NRGBA{R: 178, G: 172, B: 160, A: 255},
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
