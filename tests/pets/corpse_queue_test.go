package pets

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// A pet corpse's work runs on three queues in turn: its owner's session's,
// one of its own once that session leaves, and the next session's. These
// scenarios relog the owner while a revive or a decay is under way and check
// what the queue a pet left may still do: nothing. Each move is followed by
// the close of the queue it left, so no timer armed there before the move
// runs after it, and a job that queue had accepted is handed on to the queue
// the pet moved to.

// assertQueueDone checks that q, a queue the pet moved off, is closed and
// holds no armed timer or ticker.
func assertQueueDone(t *testing.T, name string, q *sim.Queue) {
	t.Helper()
	if q.DueTimers(q.Now().Add(100 * 365 * 24 * time.Hour)) {
		t.Fatalf("%s still holds an armed timer", name)
	}
	if q.Post(func() {}) {
		t.Fatalf("%s still accepts work", name)
	}
}

// relogDuring selects the owner's character and enters the world while job
// is posted for the pet. With held, the corpse's queue is busy from before
// the selection until job is posted behind it and the owner is registered in
// the world, so the relink and job both wait for the queue; otherwise job
// races the whole selection. Either way they may run in either order.
func (o *offlinePetWorld) relogDuring(t *testing.T, held bool, job func()) {
	t.Helper()
	release := func() {}
	if held {
		started, hold := make(chan struct{}), make(chan struct{})
		if !o.wolf.Queue().Post(func() { close(started); <-hold }) {
			t.Fatal("corpse queue closed before the relog")
		}
		<-started
		release = func() { close(hold) }
	}
	// Send returns once the server has handled the selection, which the held
	// queue keeps from ending.
	selected := make(chan struct{})
	go func() {
		defer close(selected)
		o.client.Send(clientwire.RequestGameStart(0))
	}()
	for held && t.Context().Err() == nil {
		if _, ok := o.srv.State.Player(o.ownerID); ok {
			break
		}
		runtime.Gosched()
	}
	job()
	release()
	<-selected
	readUntilOpcode(t, o.client, serverpackets.OpcodeCharSelected, "CharSelected")
	o.client.Send(clientwire.EnterWorld())
	readUntilOpcode(t, o.client, serverpackets.OpcodeActionFailed, "end of the EnterWorld burst")
	o.srv.Settle(t)
}

// relogOrders are the two ways relogDuring lines a job up with the relog.
var relogOrders = []struct {
	name string
	held bool
}{{"behind a busy corpse queue", true}, {"racing the selection", false}}

// TestRelogDuringAPetRevive: a resurrection reaches the pet corpse while its
// owner is coming back for it. Whichever is first, the pet stands up once,
// with its lost exp back and its adena on it, as the new session's pet: both
// queues it left are closed with no timer left on them, and it walks up to a
// monster and hits it on the session's own.
func TestRelogDuringAPetRevive(t *testing.T) {
	t.Parallel()
	for _, order := range relogOrders {
		t.Run(order.name, func(t *testing.T) {
			t.Parallel()
			o := leaveWolfDead(t, gameservertest.WithRealPool())
			wolf, corpse := o.wolf, o.wolf.Queue()
			o.srv.Settle(t)
			assertQueueDone(t, "the departed session's queue", o.left)

			o.relogDuring(t, order.held, func() { wolf.ResurrectOutright(100) })
			o.srv.AdvanceUntil(t, "pet revived", func() bool { return !wolf.Dead() })
			o.srv.Settle(t)
			if got := frameCount(drainFrames(t, o.observer), serverpackets.OpcodeRevive, wolf.ObjectID()); got != 1 {
				t.Fatalf("observer saw the pet revive %d times, want once", got)
			}
			if got, want := wolf.Exp(), wolfExpAfterRevive(t, 510, 481, 100); got != want {
				t.Fatalf("revived pet exp = %d, want %d", got, want)
			}
			session := o.srv.PlayerQueue(t, o.ownerID)
			if wolf.OwnerLeft() || wolf.Queue() != session || wolf.EffectList().Queue() != session || wolf.Move().Queue() != session {
				t.Fatal("revived pet does not run on its owner's new session")
			}
			assertQueueDone(t, "the corpse's queue", corpse)
			if got := petItemCount(wolf, item.AdenaID); got != 40 {
				t.Fatalf("relinked pet carries %d adena, want 40", got)
			}

			x, y, z := wolf.Position()
			target := o.srv.SpawnHostileNPCAt(t, location.Location{X: x + 100, Y: y, Z: z})
			runOn(t, session, func() {
				wolf.SetRollSource(landNoCrit())
				wolf.AttackTarget(target)
			})
			o.srv.AdvanceUntil(t, "relinked pet reaching and hitting the monster", func() bool {
				return target.CurrentHP() < target.MaxHP()
			})
		})
	}
}

// TestRelogDuringAPetDecay: the corpse's 20 minutes run out while its owner
// is coming back for it. Whichever is first, the corpse decays once: it is
// out of the world and of its owner's summon slot, its adena is the owner's,
// the collar and the pets row are gone, and the queues it left are closed
// with no timer left on them.
func TestRelogDuringAPetDecay(t *testing.T) {
	t.Parallel()
	for _, order := range relogOrders {
		t.Run(order.name, func(t *testing.T) {
			t.Parallel()
			o := leaveWolfDead(t, gameservertest.WithRealPool())
			wolf, corpse := o.wolf, o.wolf.Queue()
			o.decay.mu.Lock()
			o.decay.now = o.decay.now.Add(1201 * time.Second)
			o.decay.mu.Unlock()

			o.relogDuring(t, order.held, func() {
				if err := o.decay.task.Tick(); err != nil {
					t.Errorf("decay tick: %v", err)
				}
			})
			o.srv.AdvanceUntil(t, "corpse decayed", func() bool {
				_, ok := o.srv.State.Object(wolf.ObjectID())
				return !ok
			})
			o.srv.Settle(t)
			o.srv.FlushPersistence(t)
			o.srv.Settle(t)
			if _, ok := o.srv.State.Summon(o.ownerID); ok {
				t.Fatal("decayed corpse still holds its owner's summon slot")
			}
			if !sawDeleteObject(drainFrames(t, o.observer), wolf.ObjectID()) {
				t.Fatal("observer never saw the decayed corpse removed")
			}
			inv := o.ownerInventory(t)
			if inv.ItemByObjectID(o.collarID) != nil {
				t.Fatal("new session still holds the decayed pet's collar")
			}
			if inst := inv.ItemByTemplateID(item.AdenaID); inst == nil || inst.Snapshot().Count != 40 {
				t.Fatal("new session does not hold the decayed pet's 40 adena")
			}
			o.srv.FlushPersistence(t)
			if got := o.ownerItemCount(t, wolfCollarID); got != 0 {
				t.Fatalf("collar rows after the decay = %d, want none", got)
			}
			if got := o.ownerItemCount(t, item.AdenaID); got != 40 {
				t.Fatalf("owner adena rows after the decay = %d, want 40", got)
			}
			if _, ok, err := o.srv.Pets.Get(context.Background(), o.collarID); err != nil || ok {
				t.Fatalf("pets row after decay: present=%v err=%v, want it deleted", ok, err)
			}
			assertQueueDone(t, "the departed session's queue", o.left)
			assertQueueDone(t, "the corpse's queue", corpse)
		})
	}
}

// TestPetChasesOnEveryQueueItMovesTo: a pet's offensive-follow recheck moves
// with it. Revived on its corpse's own queue, and again once its owner is
// back, it turns after a target that moves mid-chase at the next 500 ms
// recheck, long before it reaches the spot it first ran for.
func TestPetChasesOnEveryQueueItMovesTo(t *testing.T) {
	t.Parallel()
	o := leaveWolfDead(t)
	wolf := o.wolf
	o.npcResurrects(t)
	o.assertChaseTurns(t)
	runOn(t, wolf.Queue(), wolf.AI().AbortAll)
	o.relogIn(t)
	o.assertChaseTurns(t)
}

// assertChaseTurns sends the wolf after a monster 600 east, moves the
// monster 600 west of the wolf and checks that the wolf runs west within one
// recheck.
func (o *offlinePetWorld) assertChaseTurns(t *testing.T) {
	t.Helper()
	wolf := o.wolf
	x, y, z := wolf.Position()
	target := o.srv.SpawnHostileNPCAt(t, location.Location{X: x + 600, Y: y, Z: z})
	runOn(t, wolf.Queue(), func() { wolf.AttackTarget(target) })
	if dest := wolf.Move().Destination(); !wolf.Move().Moving() || dest.X <= x {
		t.Fatalf("wolf at x %d heads for x %d, want it running east", x, dest.X)
	}
	runOn(t, target.Queue(), func() { target.SyncPosition(location.Location{X: x - 600, Y: y, Z: z}) })
	o.srv.Advance(t, 550*time.Millisecond)
	if dest := wolf.Move().Destination(); !wolf.Move().Moving() || dest.X >= x {
		t.Fatalf("wolf at x %d still heads for x %d a recheck later, want it running west", x, dest.X)
	}
}
