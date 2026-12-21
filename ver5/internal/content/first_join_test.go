package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFirstJoinLevel(t *testing.T) {
	r := Rules{PromoteLevels: []int{20, 40}, MaxLevel: 99}
	for level := 1; level <= r.MaxLevel; level++ {
		want := level
		if level == 19 || level == 39 {
			want++
		}
		assert.Equal(t, want, r.FirstJoinLevel(level), "level %d", level)
	}
	r.MaxLevel = 39
	assert.Equal(t, 39, r.FirstJoinLevel(39))
}
