package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"srpg/internal/content"
)

// TestEveryNeedHasALabel: a trait card names every Need token a trait may hold, so no condition shows blank (P-470).
func TestEveryNeedHasALabel(t *testing.T) {
	for need := range content.Needs {
		assert.NotEmpty(t, needLabels[need], need)
	}
}
