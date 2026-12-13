package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func resolvePortrait(e *Engine, id string) string {
	l := e.data.Characters[id].Look
	p := l.Portrait
	for _, later := range l.Later {
		if e.Holds(later.If) && later.Portrait != "" {
			p = later.Portrait
		}
	}
	return p
}

func TestAct3PortraitsBothRomanceAndVirtualRoutes(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	cases := []struct {
		name     string
		node     string
		liubei   string
		guanyu   string
		zhangfei string
		caocao   string
	}{
		{"act2-romance", "c25-sick-news", "liubei_mid", "guanyu_mid", "zhangfei_mid", "caocao_mid"},
		{"act2-virtual", "c25v-start", "liubei_mid", "guanyu_mid", "zhangfei_mid", "caocao_mid"},
		{"act3-romance-start", "c28r-start", "liubei_late", "guanyu_late", "zhangfei_late", "caocao_late"},
		{"act3-romance-ch34", "c34r-start", "liubei_late", "guanyu_late", "zhangfei_late", "caocao_late"},
		{"act3-virtual-start", "c28v-walk", "liubei_late_ideal", "guanyu_late", "zhangfei_late", "caocao_late"},
		{"act3-virtual-ch34", "c34v-hanzhong", "liubei_late_ideal", "guanyu_late", "zhangfei_late", "caocao_late"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, err := NewAt(d, 1, tc.node, "normal")
			require.NoError(t, err)
			assert.Equal(t, tc.liubei, resolvePortrait(e, "liubei"), "liubei at %s", tc.node)
			assert.Equal(t, tc.guanyu, resolvePortrait(e, "guanyu"), "guanyu at %s", tc.node)
			assert.Equal(t, tc.zhangfei, resolvePortrait(e, "zhangfei"), "zhangfei at %s", tc.node)
			assert.Equal(t, tc.caocao, resolvePortrait(e, "caocao"), "caocao at %s", tc.node)
		})
	}
}
