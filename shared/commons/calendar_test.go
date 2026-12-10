package commons

import (
	"testing"
	"time"
)

// CalendarDate resolves a reading the clock skips with the offset in force
// before the change and one it repeats to its second occurrence, east and
// west of UTC alike, and normalizes out-of-range fields as time.Date does.
func TestCalendarDate(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		got  time.Time
		want time.Time
	}{
		{"skipped, west", CalendarDate(2026, 3, 8, 2, 30, 0, 0, ny), time.Date(2026, 3, 8, 7, 30, 0, 0, time.UTC)},
		{"repeated, west", CalendarDate(2026, 11, 1, 1, 30, 0, 0, ny), time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC)},
		{"skipped, east", CalendarDate(2026, 3, 29, 2, 30, 0, 0, paris), time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC)},
		{"repeated, east", CalendarDate(2026, 10, 25, 2, 30, 0, 0, paris), time.Date(2026, 10, 25, 1, 30, 0, 0, time.UTC)},
		{"plain", CalendarDate(2026, 7, 1, 18, 0, 0, 5, paris), time.Date(2026, 7, 1, 16, 0, 0, 5, time.UTC)},
		{"hour rolls the day", CalendarDate(2026, 10, 31, 25, 30, 0, 0, ny), time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC)},
		{"utc", CalendarDate(2026, 2, 30, 12, 0, 0, 0, time.UTC), time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)},
	} {
		if !tc.got.Equal(tc.want) {
			t.Errorf("%s: got %s, want %s", tc.name, tc.got.UTC(), tc.want)
		}
	}
}
