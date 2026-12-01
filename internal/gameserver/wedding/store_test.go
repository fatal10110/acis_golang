package wedding

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/rs/zerolog"
)

// fakeStore records the couple writes, and the payments taken when each
// insert ran.
type fakeStore struct {
	spouses   []*fakeSpouse
	insertErr error
	writes    []string
	paidAt    []int
}

func (s *fakeStore) InsertCouple(_ context.Context, c Couple) error {
	paid := 0
	for _, sp := range s.spouses {
		paid += sp.paid
	}
	s.paidAt = append(s.paidAt, paid)
	if s.insertErr != nil {
		return s.insertErr
	}
	s.writes = append(s.writes, fmt.Sprintf("insert %d %d-%d", c.ID, c.RequesterID, c.PartnerID))
	return nil
}

// refusingWriter is a persistence lane that accepts no job.
type refusingWriter struct{}

func (refusingWriter) Enqueue(int32, func()) bool { return false }

func (s *fakeStore) DeleteCouple(_ context.Context, id int32) error {
	s.writes = append(s.writes, fmt.Sprintf("delete %d", id))
	return nil
}

// TestMarriageStoresCoupleBeforePayment pins the write order of #4706: the
// couple's row is stored before either spouse pays, so a crash never
// leaves a price paid without its couple. A row that cannot be stored
// marries nobody and takes nothing, nor does one the persistence lane
// refuses; a payment that fails after it drops
// the row again, and a divorce drops it too.
func TestMarriageStoresCoupleBeforePayment(t *testing.T) {
	for _, tc := range []struct {
		name         string
		insertErr    error
		partnerFails bool
		laneRefuses  bool
		outcome      AnswerOutcome
		writes       []string
		paid         int
	}{
		{name: "married", outcome: AnswerMarried, writes: []string{"insert 41 100-200"}, paid: testPrice},
		{name: "row not stored", insertErr: errors.New("db down"), outcome: AnswerVoid, writes: nil},
		{name: "lane refuses the write", laneRefuses: true, outcome: AnswerVoid, writes: nil},
		{name: "partner payment fails", partnerFails: true, outcome: AnswerUnpaid, writes: []string{"insert 41 100-200", "delete 41"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requester, partner := pair()
			partner.payFails = tc.partnerFails
			store := &fakeStore{spouses: []*fakeSpouse{requester, partner}, insertErr: tc.insertErr}
			ids := &fakeIDs{next: 40}
			var writes Writer
			if tc.laneRefuses {
				writes = refusingWriter{}
			}
			m := NewManager(testConfig(), ids, nil, nil, WithStore(store, writes, zerolog.Nop()))
			asked(t, m, requester, partner)

			out := m.Answer(partner, true, onlineOf(requester, partner))
			if out.Outcome != tc.outcome {
				t.Fatalf("Outcome = %v, want %v", out.Outcome, tc.outcome)
			}
			wantPaidAt := []int{0}
			if tc.laneRefuses {
				wantPaidAt = nil
			}
			if !slices.Equal(store.paidAt, wantPaidAt) {
				t.Fatalf("adena paid when the row was stored = %v, want %v", store.paidAt, wantPaidAt)
			}
			if !slices.Equal(store.writes, tc.writes) {
				t.Fatalf("writes = %q, want %q", store.writes, tc.writes)
			}
			if requester.paid-requester.refunded != tc.paid || partner.paid != tc.paid {
				t.Fatalf("kept payments %d/%d, want %d each", requester.paid-requester.refunded, partner.paid, tc.paid)
			}
			if tc.outcome != AnswerMarried {
				if !slices.Equal(ids.released, []int32{41}) || len(m.Couples()) != 0 {
					t.Fatalf("released %v with couples %v, want 41 freed and none", ids.released, m.Couples())
				}
				return
			}
			if _, ok := m.Divorce(requester.id); !ok {
				t.Fatal("Divorce found no couple")
			}
			if want := append(slices.Clone(tc.writes), "delete 41"); !slices.Equal(store.writes, want) {
				t.Fatalf("writes after the divorce = %q, want %q", store.writes, want)
			}
		})
	}
}
