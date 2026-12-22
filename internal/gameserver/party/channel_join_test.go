package party

import (
	"sync"
	"sync/atomic"
	"testing"
)

// JoinFormedChannel joins a party into the requester's existing channel as
// JoinChannel does, but forms none when the requester's party is in no
// channel: an answer authorized only to join must not form one for free.
func TestJoinFormedChannelNeverForms(t *testing.T) {
	r := NewRegistry[*member](nil)
	ms := newMembers(6)
	formParty(t, r, ms[0], ms[1])
	formParty(t, r, ms[2], ms[3])
	formParty(t, r, ms[4], ms[5])

	if got := r.JoinFormedChannel(ms[0], ms[2]); got != nil {
		t.Fatalf("JoinFormedChannel without a channel = %v, want nothing", messages(got))
	}
	if r.SameChannel(ms[0].id, ms[2].id) {
		t.Fatal("JoinFormedChannel formed a channel")
	}

	r.JoinChannel(ms[0], ms[2], nil)
	joined := r.JoinFormedChannel(ms[0], ms[4])
	if !hasMessage(joined, MsgJoinedChannel, ms[5].id) || !r.SameChannel(ms[1].id, ms[5].id) {
		t.Fatalf("JoinFormedChannel into a channel = %v, want the party joined", messages(joined))
	}
}

// What forming a channel costs is asked only as one forms: not when a party
// broke up after the answer was judged, nothing forms when it is not paid,
// and a party joining a standing channel pays nothing.
func TestJoinChannelPaysOnlyAsTheChannelForms(t *testing.T) {
	r := NewRegistry[*member](nil)
	ms := newMembers(8)
	formParty(t, r, ms[0], ms[1])
	formParty(t, r, ms[2], ms[3])
	formParty(t, r, ms[4], ms[5])
	formParty(t, r, ms[6], ms[7])
	asked := 0
	pay := func(ok bool) func() bool {
		return func() bool { asked++; return ok }
	}

	if forms, ok := r.ChannelAnswerForms(ms[0].id, ms[6].id); !forms || !ok {
		t.Fatalf("ChannelAnswerForms = %v, %v, want a standing invitation that forms", forms, ok)
	}
	r.Leave(ms[7], Expelled)
	if got := r.JoinChannel(ms[0], ms[6], pay(true)); got != nil || asked != 0 {
		t.Fatalf("JoinChannel with a party broken up = %v, asked %d times, want nothing paid", messages(got), asked)
	}

	if got := r.JoinChannel(ms[0], ms[2], pay(false)); got != nil || r.SameChannel(ms[0].id, ms[2].id) {
		t.Fatalf("JoinChannel unpaid = %v, want no channel", messages(got))
	}
	formed := r.JoinChannel(ms[0], ms[2], pay(true))
	if !hasMessage(formed, MsgChannelFormed, ms[0].id) || asked != 2 {
		t.Fatalf("JoinChannel paid = %v, asked %d times in all, want the channel formed, paid once", messages(formed), asked)
	}
	joined := r.JoinChannel(ms[0], ms[4], pay(false))
	if !hasMessage(joined, MsgJoinedChannel, ms[5].id) || asked != 2 {
		t.Fatalf("JoinChannel into a channel = %v, asked %d times in all, want the party joined for free", messages(joined), asked)
	}
}

// Two answers racing to form one channel pay for it once, both parties
// ending up in it; with nothing to pay with, neither forms it.
func TestJoinChannelRacingAnswersPayOnce(t *testing.T) {
	for _, guides := range []int32{1, 0} {
		for range 100 {
			r := NewRegistry[*member](nil)
			ms := newMembers(6)
			formParty(t, r, ms[0], ms[1])
			formParty(t, r, ms[2], ms[3])
			formParty(t, r, ms[4], ms[5])
			var held, paid atomic.Int32
			held.Store(guides)
			pay := func() bool {
				if held.Add(-1) < 0 {
					return false
				}
				paid.Add(1)
				return true
			}

			var wg sync.WaitGroup
			for _, target := range []*member{ms[2], ms[4]} {
				wg.Go(func() { r.JoinChannel(ms[0], target, pay) })
			}
			wg.Wait()

			both := r.SameChannel(ms[0].id, ms[2].id) && r.SameChannel(ms[0].id, ms[4].id)
			none := !r.SameChannel(ms[0].id, ms[2].id) && !r.SameChannel(ms[0].id, ms[4].id)
			if paid.Load() != guides || both != (guides == 1) || none != (guides == 0) {
				t.Fatalf("with %d guide: paid %d, both joined %v, neither %v", guides, paid.Load(), both, none)
			}
		}
	}
}
