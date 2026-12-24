package roster

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/rs/zerolog"
)

// TestNewRequiresItsSources refuses a roster that could not read a
// character's subclasses or resolve the access level it is granted.
func TestNewRequiresItsSources(t *testing.T) {
	if _, err := New(nil, nil, nil, nil, nil, nil, noAccessLevels(t), DefaultDeleteAfter, nil, zerolog.Nop()); err == nil {
		t.Error("New() without a subclass store succeeded")
	}
	if _, err := New(nil, sql.NewSubclassStore(nil), nil, nil, nil, nil, nil, DefaultDeleteAfter, nil, zerolog.Nop()); err == nil {
		t.Error("New() without an access level table succeeded")
	}
}
