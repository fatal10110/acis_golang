package party

import (
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/script"
)

// TestFrintezzaTeleporterRacingLeadersAdmitOneChannel (#5095): 32 entries
// raised together by the leader of a five-party channel holding two scrolls
// admit the channel once, one scroll taken and the makers told once; every
// other entry finds the tomb taken (frintessa_teleporter007.htm) or, run
// after the winner moved the channel into the tomb, a member out of range
// (frintessa_teleporter008.htm).
func TestFrintezzaTeleporterRacingLeadersAdmitOneChannel(t *testing.T) {
	t.Parallel()
	const tries = 32
	w := bootTeleporter(t, fztSetup{seats: 10})
	w.give(t, 0, fztScrollID, 2)
	w.quiet(t)
	w.formChannel(t, 5)
	tp := script.NPCOf(w.teleporter(t))
	invoke := w.srv.ScriptOffQueue(t, w.players[0].id, "FrintezzaTeleporter")
	pages := make([]string, tries)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range tries {
		wg.Go(func() {
			<-start
			if !invoke(func(sc *script.Script, p *script.Player) {
				pages[i] = sc.Hooks.OnEvent(sc, script.Event{Name: "enter", NPC: tp, Player: p})
			}) {
				t.Errorf("entry %d panicked", i)
			}
		})
	}
	close(start)
	wg.Wait()
	w.srv.Settle(t)
	admitted, taken, moved := 0, 0, 0
	for _, p := range pages {
		switch p {
		case "":
			admitted++
		case "frintessa_teleporter007.htm":
			taken++
		case "frintessa_teleporter008.htm":
			moved++
		}
	}
	if admitted != 1 || taken+moved != tries-1 {
		t.Fatalf("%d entries admitted, %d found the tomb taken and %d the channel moved, want 1 and %d in all (pages %v)", admitted, taken, moved, tries-1, pages)
	}
	if got := w.srv.PlayerItemCount(t, w.players[0].id, fztScrollID); got != 1 {
		t.Fatalf("Leader's scrolls = %d, want 1", got)
	}
	if _, makers := w.log.take(); len(makers) != 9 {
		t.Fatalf("makers = %q, want nine", makers)
	}
}
