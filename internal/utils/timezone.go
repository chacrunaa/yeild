package utils

import (
	"sync"
	"time"
)

var moscowLocationOnce = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return time.FixedZone("MSK", 3*60*60)
	}
	return loc
})

// MoscowLocation returns a *time.Location for Europe/Moscow.
// Loaded once; if tzdata is unavailable, falls back to a fixed UTC+3.
func MoscowLocation() *time.Location {
	return moscowLocationOnce()
}
