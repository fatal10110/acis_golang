package festival

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

// A festival is wired once, with a world, before it is restored: a restore
// without it fails, leaving the stored status unread.
func TestWireIsRequiredOnce(t *testing.T) {
	ctx := context.Background()
	m := New(DefaultConfig(), &memStore{status: Status{FestivalCycle: 4}}, &fakeCalendar{}, zerolog.Nop(), time.Now, nil, nil,
		func(time.Duration, func()) Timer { return nil })
	if err := m.Wire(nil); err == nil {
		t.Fatal("Wire without a world succeeded")
	}
	if err := m.Restore(ctx, 1); err == nil || m.status.FestivalCycle != 0 {
		t.Fatalf("Restore before Wire = %v with festival cycle %d, want an error and nothing restored", err, m.status.FestivalCycle)
	}
	w := &fakeWorld{unspawns: map[NPC]int{}}
	if err := m.Wire(w); err != nil {
		t.Fatal(err)
	}
	if err := m.Wire(w); err == nil {
		t.Fatal("a second Wire succeeded")
	}
	if err := m.Restore(ctx, 1); err != nil || m.status.FestivalCycle != 4 {
		t.Fatalf("Restore = %v with festival cycle %d, want 4", err, m.status.FestivalCycle)
	}
}
