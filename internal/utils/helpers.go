package utils

import (
	"time"
// rewrote this part
)

// ParseDuration safely parses a duration string, falling back to a default.
func ParseDuration(s string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(s); err == nil {
		return d
	}
	return fallback
}