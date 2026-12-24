package roster

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/rs/zerolog"
)

// TestRosterPurgesOnDelete reports an immediate purge for a zero grace period
// (DeleteCharAfterDays = 0) and for a negative one, whose deletion time the
// reference stores already past, and a scheduled deletion otherwise.
func TestRosterPurgesOnDelete(t *testing.T) {
	for _, tc := range []struct {
		after time.Duration
		want  bool
	}{
		{DefaultDeleteAfter, false},
		{24 * time.Hour, false},
		{0, true},
		{-24 * time.Hour, true},
	} {
		r, err := New(nil, sql.NewSubclassStore(nil), nil, nil, nil, nil, noAccessLevels(t), tc.after, nil, zerolog.Nop())
		if err != nil {
			t.Fatalf("New() unexpected error: %v", err)
		}
		if got := r.PurgesOnDelete(); got != tc.want {
			t.Errorf("PurgesOnDelete() with %v = %v, want %v", tc.after, got, tc.want)
		}
	}
}
