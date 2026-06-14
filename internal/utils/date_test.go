package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStartOfDay(t *testing.T) {
	loc := time.FixedZone("TEST", 3*60*60)
	source := time.Date(2026, time.June, 3, 14, 15, 16, 17, loc)

	result := StartOfDay(source)

	assert.Equal(t, time.Date(2026, time.June, 3, 0, 0, 0, 0, loc), result)
	assert.Equal(t, loc, result.Location())
}
