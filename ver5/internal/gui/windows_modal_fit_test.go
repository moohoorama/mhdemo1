package gui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfirmAndObjectiveNeverRefuseSmallScreens(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "hudpanel"})
	require.NoError(t, err)
	g := d.g

	cases := []struct {
		name string
		w, h int
	}{
		{"landscape-160", 1180, 531},
		{"landscape-180", 1049, 472},
		{"portrait-160", 531, 1180},
		{"portrait-180", 472, 1049},
	}

	longMsg := strings.Repeat("모든 아군에게 명령을 내렸습니다. 턴을 넘기겠습니까? ", 12)
	for _, tc := range cases {
		t.Run("confirm/"+tc.name, func(t *testing.T) {
			uiW, uiH = tc.w, tc.h
			portrait = tc.h > tc.w
			safe = image.Rect(0, 0, tc.w, tc.h)
			g.closeOverlays()

			ok := g.askWith("모든 아군에게 명령을 내렸습니다.\n턴을 넘기겠습니까?", "예", "아니오", func() {})
			require.True(t, ok, "short confirm must open on %s", tc.name)
			assert.Equal(t, "confirm", g.overlay())
			g.closeOverlays()

			ok = g.askWith(longMsg, "예", "아니오", func() {})
			require.True(t, ok, "long confirm must still open (scrollable) on %s", tc.name)
			w, h, _, _, _ := g.confirmRenderLayout(longMsg, uiW, safeHeight())
			assert.LessOrEqual(t, w, tc.w-24)
			assert.LessOrEqual(t, h, tc.h-24)
			g.closeOverlays()
		})
	}

	// Build a dense 9-row objective list (similar to late stages with 3 subs + 3 duels)
	denseRows := []objectiveRow{
		{name: "승리 조건", text: "적 주력 부대를 전멸시키거나 적 본영을 점령한다"},
		{name: "패배 조건", text: "유비 퇴각 / 20턴 초과"},
		{name: "부목표", text: "10턴 이내에 남쪽 성문을 돌파한다", state: "미달성"},
		{name: "", text: "아군 장수 전원 생존", state: "지키는 중", lit: true},
		{name: "", text: "군량고에 불을 지른다", state: "달성", lit: true},
		{name: "턴", text: "1턴째 · 20턴까지"},
		{name: "일기토", text: "관우 대 화웅", duel: 1},
		{name: "", text: "장비·유비 대 여포", duel: 2},
		{name: "", text: "조운 대 문추", duel: 3},
	}
	for _, tc := range cases {
		t.Run("objective/"+tc.name, func(t *testing.T) {
			uiW, uiH = tc.w, tc.h
			portrait = tc.h > tc.w
			safe = image.Rect(0, 0, tc.w, tc.h)
			spec := g.objectiveRenderSpec(denseRows, uiW, uiH)
			assert.False(t, spec.box.Empty())
			assert.LessOrEqual(t, spec.box.Dx(), tc.w-24)
			assert.LessOrEqual(t, spec.box.Dy(), tc.h-24)
		})
	}

	// Verify actual draw of confirm overlay at portrait-180 has non-overlapping 예/아니오 buttons
	uiW, uiH, uiPx, drawPx = 472, 1049, 1, 1
	portrait = true
	safe = image.Rect(0, 0, uiW, uiH)
	g.askWith("모든 아군에게 명령을 내렸습니다.\n턴을 넘기겠습니까?", "예", "아니오", func() {})
	dst := ebiten.NewImage(uiW, uiH)
	g.drawOverlay(dst)
	var yesR, noR image.Rectangle
	for _, b := range g.buttons {
		if b.label == "예" {
			yesR = b.rect
		} else if b.label == "아니오" {
			noR = b.rect
		}
	}
	assert.False(t, yesR.Empty())
	assert.False(t, noR.Empty())
	assert.True(t, yesR.Intersect(noR).Empty(), "예(%v) and 아니오(%v) must not overlap", yesR, noR)
	g.closeOverlays()

	assert.Contains(t, uiScales, 180)
}
