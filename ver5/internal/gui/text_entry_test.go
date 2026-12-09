package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextEntryShowsTheSyllableBeingComposed(t *testing.T) {
	e := newTextEntry("장비가 ", true)
	e.comp, e.compCaret = "주", len("주")
	s, from, to, caret := e.shown()
	assert.Equal(t, "장비가 주", s)
	assert.Equal(t, "주", s[from:to])
	assert.Equal(t, len(s), caret)
	e.comp = ""
	e.insert("주점에")
	e.caret = len("장비가 ")
	e.insert("\n")
	assert.Equal(t, "장비가 \n주점에", e.text)

	one := newTextEntry("", false)
	one.insert("한\n줄")
	assert.Equal(t, "한 줄", one.text, "a one-line entry takes no line break")

	one.all = true
	one.comp, one.compCaret = "관", len("관")
	s, _, _, _ = one.shown()
	assert.Equal(t, "관", s, "composing over select-all hides the old text")
	one.comp = ""
	one.insert("관우")
	assert.Equal(t, "관우", one.text, "inserting over select-all replaces the old text")
	assert.False(t, one.all)
}

func TestBreakRunesKeepsEveryByte(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	s := "장비가 주점에 안 가요. 관우는 수염을 쓸어내리며 고개를 젓는다."
	lines := g.breakRunes(s, 15, 120)
	assert.Greater(t, len(lines), 1)
	joined := ""
	for _, l := range lines {
		joined += l
		assert.LessOrEqual(t, g.width(l, 15), 120.0+15)
	}
	assert.Equal(t, s, joined)
}
