package textfmt

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ParseGameDuration parses a data-file duration string: a decimal number
// immediately followed by one unit suffix "hour", "min", or "sec", or the
// literal "no" (case-insensitive) meaning the timed event never fires,
// returned as a negative duration so callers can keep treating it as a
// single ordered value rather than a separate sentinel. The empty string
// parses to zero. Anything else is an error: a missing or unknown suffix, a
// non-numeric or negative number, or a duration above math.MaxInt32 seconds,
// which keeps a delay plus its random spread inside time.Duration.
func ParseGameDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	if strings.EqualFold(s, "no") {
		return -time.Second, nil
	}

	units := []struct {
		suffix string
		unit   time.Duration
	}{
		{"hour", time.Hour},
		{"min", time.Minute},
		{"sec", time.Second},
	}
	for _, u := range units {
		n, ok := strings.CutSuffix(s, u.suffix)
		if !ok {
			continue
		}
		v, err := strconv.Atoi(n)
		if err != nil {
			return 0, fmt.Errorf("commons: game duration %q: %w", s, err)
		}
		if v < 0 || int64(v) > math.MaxInt32/int64(u.unit/time.Second) {
			return 0, fmt.Errorf("commons: game duration %q: out of range", s)
		}
		return time.Duration(v) * u.unit, nil
	}
	return 0, fmt.Errorf("commons: game duration %q: unknown unit", s)
}
