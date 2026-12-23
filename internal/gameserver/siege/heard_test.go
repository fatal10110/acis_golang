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

// notedFlag is the headquarters of clan, noting when it leaves.
type notedFlag struct {
	notes *recordingNotifier
	clan  string
}

func (notedFlag) ObjectID() int32         { return 1 }
func (notedFlag) Position() (x, y, z int) { return 0, 0, 0 }
func (f notedFlag) DeleteNow()            { f.notes.add("headquarters of %s leaves", f.clan) }

// TestSiegeStepsWaitForNotices has the players of a mid-victory slow to take
// their notices: the guards wait for the notices before the step, the gates
// for the alliance notice. An end decided meanwhile, and what AfterEffects
// was given, run behind the whole step, the effects going on the sieges'
// queue. The end's headquarters wait for its result, its guards and gates
// for the next date.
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
	w.clan(rivals).SetHeadquarters(notedFlag{w.notes, "Rivals"})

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
	expectLines(t, "mid-victory, then the end", w.notes.take(), []string{
		"respawn gludio_gate,gludio_wall weak=true field=true",
		"state [Lords,Rivals]=1",
		"state [BandOne]=2",
		"after the step",
		"all 712 castle=1",
		"sound systemmsg_e.18",
		"all 291 BandOne castle=1",
		"taken 1 by BandOne from Lords",
	})
	hear()
	expectLines(t, "before the players heard the next date", w.notes.take(), []string{
		"headquarters of Rivals leaves",
		"reputation Lords -1000 1772 n=1000",
		"reputation BandOne +1000 1773 n=1000",
		"state [Lords,Rivals]=0",
		"state [BandOne]=0",
		"all 292 castle=1",
	})
	hear()
	expectLines(t, "end last", w.notes.take(), []string{
		"guards despawn 1 field=true",
		"respawn gludio_gate,gludio_wall weak=false field=true",
	})
	if len(waits) != 0 {
		t.Fatalf("%d waits left, want none", len(waits))
	}
}
