package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"srpg/internal/content"
	"srpg/internal/session"
)

func TestSpoilLabelAndOrder(t *testing.T) {
	g := &Game{
		S: &session.Session{
			Data: &content.Data{
				Traits: map[string]content.Trait{
					content.Plunder: {Name: "탈취"},
				},
				Items: map[string]content.Item{
					"bean": {Name: "콩"},
				},
			},
		},
	}

	assert.Equal(t, "돈 500", g.spoilLabel(content.Money, 500))
	assert.Equal(t, "탈취 200", g.spoilLabel(content.Plunder, 200))
	assert.Equal(t, "콩 ×2", g.spoilLabel("bean", 2))
	assert.Equal(t, "탈취", g.pieceName(content.Plunder))

	assert.Less(t, spoilOrder(content.Money), spoilOrder(content.Plunder))
	assert.Less(t, spoilOrder(content.Plunder), spoilOrder("bean"))

	delete(g.S.Data.Traits, content.Plunder)
	assert.Equal(t, "돈 200", g.spoilLabel(content.Plunder, 200))
}
