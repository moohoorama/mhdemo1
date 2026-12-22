package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/session"
)

// titleIntroSpec describes one selectable real-time title backdrop.
type titleIntroSpec struct {
	mode    titleMode
	id      string
	name    string
	group   string
	chapter string
}

var titleIntroCatalog = []titleIntroSpec{
	// 공통 (1~24장)
	{mode: titleDefault, id: "oath", name: "도원결의", group: "공통 (1~24장)", chapter: "1장"},
	{mode: titleCoalition, id: "coalition", name: "반동탁연맹 회맹", group: "공통 (1~24장)", chapter: "5장"},
	{mode: titleXuzhou, id: "xuzhou", name: "서주 불탄 마을", group: "공통 (1~24장)", chapter: "12장"},
	{mode: titleBaimen, id: "baimen", name: "백문루의 비", group: "공통 (1~24장)", chapter: "16장"},
	{mode: titleGuandu, id: "guandu", name: "관도대전", group: "공통 (1~24장)", chapter: "19장"},
	{mode: titleLongzhong, id: "longzhong", name: "융중의 봄", group: "공통 (1~24장)", chapter: "24장"},
	// 연의 분기
	{mode: titleRedCliff, id: "redcliff", name: "적벽대전", group: "연의 분기", chapter: "연의 27장"},
	{mode: titleJiameng, id: "jiameng", name: "가맹관", group: "연의 분기", chapter: "연의 33장"},
	{mode: titleFlood, id: "fancheng", name: "수몰된 번성", group: "연의 분기", chapter: "연의 38장"},
	{mode: titleYiling, id: "yiling", name: "이릉대전", group: "연의 분기", chapter: "연의 40장"},
	// 가상 분기
	{mode: titleXiangyang, id: "xiangyang", name: "양양성", group: "가상 분기", chapter: "가상 27장"},
	{mode: titleHanzhong, id: "hanzhong", name: "한중왕 즉위", group: "가상 분기", chapter: "가상 35장"},
}

var titleIntroGroups = []string{"공통 (1~24장)", "연의 분기", "가상 분기"}

func titleIntroByID(id string) (titleIntroSpec, bool) {
	for _, s := range titleIntroCatalog {
		if s.id == id {
			return s, true
		}
	}
	return titleIntroSpec{}, false
}

func titleIntroByMode(m titleMode) (titleIntroSpec, bool) {
	for _, s := range titleIntroCatalog {
		if s.mode == m {
			return s, true
		}
	}
	return titleIntroSpec{}, false
}

// titleUnlockedModes reports which title backdrops are unlocked for the player.
// Common, Romance (연의), and Virtual (가상) branches unlock independently based on Chronicle progress.
// Long-pressing the build stamp unlocks every scene via g.perf.enabled.
func (g *Game) titleUnlockedModes() map[titleMode]bool {
	unlocked := map[titleMode]bool{titleDefault: true}
	r := g.reel
	if r == nil || r.reel == nil || r.reel.Loop != "oath" {
		return unlocked
	}
	floodReady := r.reel.Flood != nil && g.mapArt(r.reel.Flood.Map) != nil
	if g.perf.enabled {
		for _, s := range titleIntroCatalog {
			if s.mode == titleFlood && !floodReady {
				continue
			}
			unlocked[s.mode] = true
		}
		return unlocked
	}
	reached := map[string]bool{}
	for _, e := range g.S.Chronicle() {
		if !e.Bad {
			reached[e.Node] = true
		}
	}
	if len(reached) == 0 {
		return unlocked
	}
	for _, w := range g.S.Data.Waypoints() {
		if !reached[w.Node] {
			continue
		}
		if w.Chapter > 5 || w.Chapter == 5 && w.Stage != "" {
			unlocked[titleCoalition] = true
		}
		if w.Chapter >= 12 {
			unlocked[titleXuzhou] = true
		}
		if w.Chapter >= 16 {
			unlocked[titleBaimen] = true
		}
		if w.Chapter >= 19 {
			unlocked[titleGuandu] = true
		}
		if w.Chapter >= 24 {
			unlocked[titleLongzhong] = true
		}
		romance := strings.HasSuffix(w.Act, "-연의")
		if romance {
			if w.Chapter > 27 || w.Chapter == 27 && w.Recap {
				unlocked[titleRedCliff] = true
			}
			if w.Chapter > 33 || w.Chapter == 33 && (w.Stage != "" || w.Recap) {
				unlocked[titleRedCliff] = true
				unlocked[titleJiameng] = true
			}
			if w.Chapter >= 38 {
				unlocked[titleRedCliff] = true
				unlocked[titleJiameng] = true
				if floodReady {
					unlocked[titleFlood] = true
				}
			}
			if w.Chapter > 40 || w.Chapter == 40 && w.Stage != "" {
				unlocked[titleRedCliff] = true
				unlocked[titleJiameng] = true
				if floodReady {
					unlocked[titleFlood] = true
				}
				unlocked[titleYiling] = true
			}
		}
		virtual := strings.HasSuffix(w.Act, "-가상")
		if virtual {
			if w.Chapter > 27 || w.Chapter == 27 && (w.Stage != "" || w.Recap) {
				unlocked[titleXiangyang] = true
			}
			if w.Chapter >= 35 {
				unlocked[titleXiangyang] = true
				unlocked[titleHanzhong] = true
			}
		}
	}
	return unlocked
}

func (g *Game) titleUnlockedCount(unlocked map[titleMode]bool) (int, int) {
	have := 0
	for _, s := range titleIntroCatalog {
		if unlocked[s.mode] {
			have++
		}
	}
	return have, len(titleIntroCatalog)
}

// desiredTitleMode returns the backdrop the title screen should play now:
// either the player's pinned selection (if unlocked) or the furthest progress backdrop.
func (g *Game) desiredTitleMode() titleMode {
	r := g.reel
	if r == nil || r.reel == nil || r.reel.Loop != "oath" {
		return titleDefault
	}
	if id := g.S.Settings.TitleIntro; id != "" {
		if spec, ok := titleIntroByID(id); ok {
			if g.titleUnlockedModes()[spec.mode] {
				return spec.mode
			}
		}
	}
	return g.titleProgress()
}

func (g *Game) selectTitleIntro(id string) {
	v := g.S.Settings
	if v.TitleIntro == id {
		return
	}
	v.TitleIntro = id
	g.S.Settings.TitleIntro = id
	g.request(session.Request{Op: "settings", Settings: &v})
}

// drawTitleIntroChip draws the single corner chip (bottom-left in landscape, top-left in portrait)
// that opens the title backdrop selector.
func (g *Game) drawTitleIntroChip(dst *ebiten.Image) {
	r := g.reel
	if r == nil || r.reel == nil || r.reel.Loop != "oath" || !g.reelPlaying() || g.titlePreviewOnly {
		return
	}
	spec, ok := titleIntroByMode(r.mode)
	if !ok {
		return
	}
	unlocked := g.titleUnlockedModes()
	have, total := g.titleUnlockedCount(unlocked)

	text := fmt.Sprintf("배경 · %s (%d/%d)", spec.name, have, total)
	fontSz := 14.0
	chipHeight := 36
	if touchUI {
		chipHeight = 40
	}
	if portrait {
		fontSz = 13.0
	}
	tw := g.width(text, fontSz)
	maxW := uiW - 32
	if !portrait {
		maxW = min(maxW, uiW/2)
	}
	const caretReserve = 16
	if int(tw)+36+caretReserve > maxW {
		text = fmt.Sprintf("배경 · %s", spec.name)
		tw = g.width(text, fontSz)
	}
	w := min(maxW, int(math.Ceil(tw))+34+caretReserve)

	var x, y int
	leftMargin := 16
	if !safe.Empty() {
		leftMargin = max(leftMargin, safe.Min.X+12)
	}
	if portrait {
		x = leftMargin
		y = 12
		if !safe.Empty() {
			y = max(y, safe.Min.Y+10)
		}
		if g.perf.enabled {
			y += perfOverlayHeight() + 8
		}
	} else {
		x = leftMargin
		bottom := uiH - 12
		if !safe.Empty() {
			bottom = min(bottom, safe.Max.Y-12)
		}
		y = bottom - chipHeight
	}
	box := image.Rect(x, y, x+w, y+chipHeight)
	g.addButton(box, "타이틀 배경", func() {
		g.titleIntroScroll = tableList{}
		g.openOverlay("title_intro")
	})

	body := color.NRGBA{R: 18, G: 13, B: 10, A: 208}
	rim := color.NRGBA{R: 196, G: 158, B: 92, A: 165}
	fg := color.NRGBA{R: 240, G: 223, B: 185, A: 255}
	if hovered(box) {
		body = color.NRGBA{R: 36, G: 26, B: 18, A: 235}
		rim = gold
		fg = color.NRGBA{R: 255, G: 242, B: 205, A: 255}
	}
	fx, fy, fw, fh := float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy())
	rect(dst, fx, fy, fw, fh, body)
	strokeRect(dst, fx+.5, fy+.5, fw-1, fh-1, 1.2, rim)

	dotCol := gold
	if g.S.Settings.TitleIntro == "" {
		dotCol = color.NRGBA{R: 146, G: 198, B: 158, A: 255}
	}
	rect(dst, fx+10, fy+fh/2-3, 6, 6, dotCol)
	g.label(dst, text, float64(box.Min.X)+22, btnTextY(box, fontSz), fontSz, fg)
	// Crisp pixel-art caret (up in landscape, down in portrait) without relying on Unicode triangle glyphs.
	drawPixelCaret(dst, fx+fw-14, fy+fh/2, !portrait, rim)
}

func drawPixelCaret(dst *ebiten.Image, cx, cy float32, up bool, c color.NRGBA) {
	if up {
		rect(dst, cx-1, cy-2, 2, 1, c)
		rect(dst, cx-2.5, cy-1, 5, 1.5, c)
		rect(dst, cx-4, cy+0.5, 8, 1.5, c)
		return
	}
	rect(dst, cx-4, cy-2, 8, 1.5, c)
	rect(dst, cx-2.5, cy-0.5, 5, 1.5, c)
	rect(dst, cx-1, cy+1, 2, 1, c)
}

func (g *Game) titleIntroWindowSize() (int, int) {
	w := 600
	if uiW < 640 {
		w = max(300, uiW-40)
	}
	const fullContentH = 516
	maxH := max(260, safeHeight()-closeStrip-56)
	return w, min(fullContentH, maxH)
}

func (g *Game) titleIntroWindow(dst *ebiten.Image, x, y, w, h int) {
	unlocked := g.titleUnlockedModes()
	have, total := g.titleUnlockedCount(unlocked)
	autoMode := g.S.Settings.TitleIntro == ""
	curMode := g.desiredTitleMode()
	curName := ""
	if s, ok := titleIntroByMode(curMode); ok {
		curName = s.name
	}

	g.overlayActs = append(g.overlayActs, action{
		label: "UI 숨기고 감상",
		role:  "info",
		click: func() {
			g.closeOverlay()
			g.titlePreviewOnly = true
			g.titlePreviewHintT = 3.0
		},
	})

	pad := 24
	if w < 440 {
		pad = 16
	}
	left := x + pad
	innerW := w - 2*pad

	// Header row: Auto (latest progress) toggle + unlock summary
	topY := y + 54
	autoW := min(176, innerW/2)
	autoRect := image.Rect(left, topY, left+autoW, topY+36)
	g.mBtn(dst, autoRect, "자동 (최신 진행도)", autoMode, func() { g.selectTitleIntro("") })

	status := fmt.Sprintf("해금 %d/%d", have, total)
	if g.perf.enabled {
		status = fmt.Sprintf("전체 해금 %d/%d", have, total)
	}
	if autoMode {
		status += " · 자동: " + curName
	} else {
		status += " · 반복: " + curName
	}
	statusX := float64(autoRect.Max.X + 12)
	statusSz := 13.0
	if float64(x+w-pad)-statusX < g.width(status, statusSz) {
		status = fmt.Sprintf("%d/%d · %s", have, total, curName)
	}
	g.label(dst, status, statusX, btnTextY(autoRect, statusSz), statusSz, muted)

	// Scrollable grouped scene list
	listTop := topY + 46
	listBottom := y + h - 8
	vp := image.Rect(left, listTop, x+w-pad, listBottom)

	cols := 2
	if innerW < 340 {
		cols = 1
	}
	const (
		groupHeadH = 26
		rowH       = 44
		rowGap     = 6
		groupGap   = 10
		colGap     = 8
	)

	// Compute total virtual height
	totalH := 0
	for gi, grp := range titleIntroGroups {
		if gi > 0 {
			totalH += groupGap
		}
		totalH += groupHeadH
		cnt := 0
		for _, s := range titleIntroCatalog {
			if s.group == grp {
				cnt++
			}
		}
		rows := (cnt + cols - 1) / cols
		totalH += rows*rowH + max(0, rows-1)*rowGap
	}

	scrollable := totalH > vp.Dy()
	contentW := innerW
	if scrollable {
		contentW -= tableBarW + 6
	}
	const scrollStep = 24
	steps := 0
	if scrollable {
		steps = max(0, int(math.Ceil(float64(totalH-vp.Dy())/scrollStep)))
	}
	g.titleIntroScroll.top = max(0, min(g.titleIntroScroll.top, steps))
	g.titleIntroScroll.end = steps

	var area int
	if scrollable {
		area = g.beginScroll(vp, &g.titleIntroScroll, scrollStep)
	}
	clip := clipped(dst, vp)
	curY := vp.Min.Y - g.titleIntroScroll.top*scrollStep
	cellW := (contentW - (cols-1)*colGap) / cols

	for gi, grp := range titleIntroGroups {
		if gi > 0 {
			curY += groupGap
		}
		g.label(clip, grp, float64(left+2), float64(curY+4), 13, muted)
		curY += groupHeadH

		var items []titleIntroSpec
		for _, s := range titleIntroCatalog {
			if s.group == grp {
				items = append(items, s)
			}
		}
		for i, s := range items {
			col := i % cols
			row := i / cols
			rx := left + col*(cellW+colGap)
			ry := curY + row*(rowH+rowGap)
			r := image.Rect(rx, ry, rx+cellW, ry+rowH)
			if r.Max.Y >= vp.Min.Y && r.Min.Y <= vp.Max.Y {
				isUnlocked := unlocked[s.mode]
				isSelected := !autoMode && g.S.Settings.TitleIntro == s.id
				isAutoCurrent := autoMode && curMode == s.mode
				g.drawTitleIntroCell(clip, vp, r, s, isUnlocked, isSelected, isAutoCurrent)
			}
		}
		rows := (len(items) + cols - 1) / cols
		curY += rows*rowH + max(0, rows-1)*rowGap
	}

	if scrollable {
		g.endScroll(area)
		fit := max(1, vp.Dy()/scrollStep)
		g.tableBar(dst, &g.titleIntroScroll, image.Rect(vp.Max.X-tableBarW, vp.Min.Y, vp.Max.X, vp.Max.Y), fit, fit+steps)
	}
}

func (g *Game) drawTitleIntroCell(dst *ebiten.Image, vp, r image.Rectangle, spec titleIntroSpec, unlocked, selected, autoCurrent bool) {
	hit := r.Intersect(vp)
	var click func()
	if unlocked && !hit.Empty() {
		id := spec.id
		click = func() { g.selectTitleIntro(id) }
	}
	if click != nil {
		g.addButton(hit, spec.name, click)
	}

	bg := color.NRGBA{R: 38, G: 28, B: 21, A: 235}
	rim := color.NRGBA{R: 120, G: 98, B: 70, A: 185}
	nameCol := ink
	metaCol := muted

	switch {
	case !unlocked:
		bg = color.NRGBA{R: 22, G: 18, B: 15, A: 205}
		rim = color.NRGBA{R: 72, G: 64, B: 56, A: 130}
		nameCol = faintInk
		metaCol = color.NRGBA{R: 100, G: 92, B: 82, A: 220}
	case selected:
		bg = color.NRGBA{R: 92, G: 66, B: 30, A: 245}
		rim = gold
		nameCol = color.NRGBA{R: 255, G: 240, B: 196, A: 255}
		metaCol = gold
	case autoCurrent:
		bg = color.NRGBA{R: 40, G: 56, B: 46, A: 235}
		rim = color.NRGBA{R: 132, G: 190, B: 148, A: 230}
		nameCol = color.NRGBA{R: 234, G: 246, B: 236, A: 255}
		metaCol = color.NRGBA{R: 152, G: 208, B: 168, A: 255}
	case click != nil && hovered(hit):
		bg = color.NRGBA{R: 58, G: 43, B: 31, A: 245}
		rim = gold
	}

	fx, fy, fw, fh := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	rect(dst, fx, fy, fw, fh, bg)
	strokeRect(dst, fx+.5, fy+.5, fw-1, fh-1, 1.2, rim)

	nameText := "???"
	nameOffset := 10.0
	if unlocked {
		nameText = spec.name
		if selected {
			rect(dst, fx+10, fy+fh/2-3, 6, 6, gold)
			nameOffset = 22.0
		}
	}
	metaText := spec.chapter
	if autoCurrent && unlocked {
		metaText = "자동 · " + spec.chapter
	} else if selected && unlocked {
		metaText = "반복 · " + spec.chapter
	}

	nameSz := 14.0
	metaSz := 11.5
	metaW := g.width(metaText, metaSz)
	nameMaxW := float64(r.Dx()) - metaW - nameOffset - 14
	if nameMaxW < g.width(nameText, nameSz) {
		nameSz = 12.5
	}
	g.label(dst, nameText, float64(r.Min.X)+nameOffset, btnTextY(r, nameSz), nameSz, nameCol)
	g.label(dst, metaText, float64(r.Max.X)-metaW-10, btnTextY(r, metaSz), metaSz, metaCol)
}

func (g *Game) drawTitlePreviewHint(dst *ebiten.Image) {
	if !g.titlePreviewOnly {
		return
	}
	alpha := 1.0
	if g.titlePreviewHintT <= 0 {
		alpha = 0.35
	} else if g.titlePreviewHintT < 1.0 {
		alpha = 0.35 + 0.65*g.titlePreviewHintT
	}
	text := "화면을 누르면 돌아갑니다"
	const sz = 13.0
	tw := g.width(text, sz)
	padX, padY := 12, 6
	w, h := int(math.Ceil(tw))+padX*2, int(math.Ceil(sz*1.45))+padY*2
	right := uiW - 14
	bottom := uiH - 14
	if !safe.Empty() {
		right = min(right, safe.Max.X-14)
		bottom = min(bottom, safe.Max.Y-14)
	}
	x, y := right-w, bottom-h
	rect(dst, float32(x), float32(y), float32(w), float32(h), color.NRGBA{R: 14, G: 11, B: 9, A: uint8(170 * alpha)})
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(w)-1, float32(h)-1, 1, color.NRGBA{R: 196, G: 158, B: 92, A: uint8(130 * alpha)})
	g.label(dst, text, float64(x+padX), float64(y+padY), sz, color.NRGBA{R: 235, G: 224, B: 202, A: uint8(230 * alpha)})
}
