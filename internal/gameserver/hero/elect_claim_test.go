package hero

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// claimStore has hero 1 claim its status while the election reads, and
// fails every read when fail is set.
type claimStore struct {
	recordStore
	m       *Manager
	fail    bool
	claimed []bool
}

func (s *claimStore) BestNoble(context.Context, int, int) (int32, string, bool, error) {
	_, ok := s.m.Activate(1)
	s.claimed = append(s.claimed, ok)
	if s.fail {
		return 0, "", false, errors.New("injected read fault")
	}
	return 0, "", false, nil
}

// TestElectionHoldsClaims pins the claims around an election (#4697): an
// outgoing hero cannot claim its status while the election runs, nor after a
// failed attempt, which keeps the era's heroes until the election is run
// again and lands (#5734).
func TestElectionHoldsClaims(t *testing.T) {
	t.Parallel()
	for _, fail := range []bool{false, true} {
		store := &claimStore{fail: fail, recordStore: recordStore{
			rows:    []Row{{ObjectID: 1, Name: "One", ClassID: 88, Count: 1, Played: true}},
			diaries: map[int32][]DiaryRow{},
		}}
		store.m = New(store, nil, fixedNames{}, nil, 5, func() time.Time { return recordsNow }, zerolog.Nop())
		if err := store.m.Restore(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := store.m.Elect(1); (err != nil) != fail {
			t.Fatalf("fail=%v: Elect = %v", fail, err)
		}
		for _, ok := range store.claimed {
			if ok {
				t.Fatalf("fail=%v: a claim succeeded while the election ran", fail)
			}
		}
		if got := store.m.IsInactive(1); got != fail {
			t.Fatalf("fail=%v: IsInactive(1) after the election = %v, want %v", fail, got, fail)
		}
		if _, ok := store.m.Activate(1); ok {
			t.Fatalf("fail=%v: the outgoing hero claimed its status after the election", fail)
		}
		if !fail {
			continue
		}
		store.fail = false
		if err := store.m.Elect(1); err != nil || store.m.IsInactive(1) {
			t.Fatalf("the election run again = %v, hero 1 still in the era: %v", err, store.m.IsInactive(1))
		}
	}
}
