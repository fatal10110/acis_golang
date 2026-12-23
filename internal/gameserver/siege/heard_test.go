package siege

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// waitingNotifier is a guardNotifier whose players take the notices only
// when the test calls the functions WhenHeard left in waits.
type waitingNotifier struct {
	guardNotifier
	waits *[]func()
}

func (n waitingNotifier) WhenHeard(then func()) { *n.waits = append(*n.waits, then) }

// TestSiegeStepsWaitForNotices has the players of a mid-victory slow to take
// their notices: the guards wait for the notices before the step, the gates
// for the alliance notice. An end decided meanwhile, and what AfterEffects
// was given, run behind the whole step, the effects going on the sieges'
// queue.
func TestSiegeStepsWaitForNotices(t *testing.T) {
	w := newWorldOf(t, DefaultConfig(), gatedCastles(t))
	gludio := w.siege(1)
	for _, id := range []int32{band1, rivals} {
		if _, refused := gludio.RegisterAttacker(w.clan(id)); refused {
			t.Fatalf("%#x refused", id)
		}
	}
	w.only(1)
	var waits []func()
	hear := func() {
		t.Helper()
		if len(waits) != 1 {
			t.Fatalf("%d waits, want one", len(waits))
		}
		then := waits[0]
		waits = nil
		then()
		w.clock.Advance(0)
	}
	w.clock = sim.NewInline(saturday.Add(-time.Second))
	w.e.Start(w.clock.NewQueue("sieges"), waitingNotifier{
		guardNotifier: guardNotifier{gateNotifier{recordingNotifier: w.notes, field: w.field}}, waits: &waits,
	})
	gludio.Start()
	hear()
	w.notes.take()

	if _, ok := w.castles.SetOwner(gludio.Castle(), w.clan(band1)); !ok {
		t.Fatal("BandOne did not take Gludio")
	}
	gludio.MidVictory()
	gludio.AfterEffects(func() { w.notes.add("after the step") })
	expectLines(t, "before the players heard the taking", w.notes.take(), nil)
	hear()
	expectLines(t, "before the players heard the alliance end", w.notes.take(), []string{
		"guards despawn 1 field=true",
		"guards spawn 1 owner=0x10000005 field=true",
		"tell [BandOne,Rivals] 1190",
	})
	gludio.End()
	expectLines(t, "the end decided while the step waits", w.notes.take(), nil)
	hear()
	got := w.notes.take()
	want := []string{
		"respawn gludio_gate,gludio_wall weak=true field=true",
		"state [Lords,Rivals]=1",
		"state [BandOne]=2",
		"after the step",
		"all 712 castle=1",
	}
	if len(got) < len(want) {
		t.Fatalf("steps: %q", got)
	}
	expectLines(t, "mid-victory, then the end", got[:len(want)], want)
	for len(waits) > 0 {
		hear()
	}
	got = w.notes.take()
	expectLines(t, "end last", got[len(got)-2:], []string{
		"guards despawn 1 field=true",
		"respawn gludio_gate,gludio_wall weak=false field=true",
	})
}
