package npcs

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestAskedTeleportKeepsTheHateAddedAfterIt pins a player an NPC's hook
// teleports and then hates: the hate held before the teleport is gone, what
// the hook adds after it is still there once the player's queue has made the
// move. An NPC too far away to know a lingering player it pulls knows it
// from the pull on.
func TestAskedTeleportKeepsTheHateAddedAfterIt(t *testing.T) {
	t.Parallel()
	// pull has by teleport p next to it and hate it by 50.
	pull := func(t *testing.T, srv *gameservertest.Server, by *npc.Hostile, p askedPlayer) (known bool, hate float64) {
		t.Helper()
		x, y, z := by.Position()
		onNPCQueue(t, srv, by, func() {
			p.TeleportTo(x-100, y, z, 0)
			by.AddAttackDesire(p.target, 50)
			known = by.Knows(p.target)
		})
		return known, by.AggroHate(p.target)
	}
	for name, opts := range map[string][]gameservertest.Option{
		"inline": nil,
		"pool":   {gameservertest.WithRealPool()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Run("connected", func(t *testing.T) {
				t.Parallel()
				srv, jumper, _, witness := bootAsked(t, opts...)
				witness.AddDamageHate(jumper.target, 0, 1000)
				if known, hate := pull(t, srv, witness, jumper); known || hate != 50 {
					t.Errorf("known in the call %v, hated by %v; want not known, hated by 50", known, hate)
				}
			})
			t.Run("lingering", func(t *testing.T) {
				t.Parallel()
				srv, jumper, _, witness := bootAsked(t, opts...)
				x, y, z := jumper.Position()
				far := srv.SpawnHostileNPCAt(t, location.Location{X: x + 20_200, Y: y, Z: z})
				srv.DropInCombat(t, jumper.ObjectID(), jumper.client)
				witness.AddDamageHate(jumper.target, 0, 1000)
				if known, hate := pull(t, srv, witness, jumper); !known || hate != 50 {
					t.Errorf("beside it: known in the call %v, hated by %v; want known, hated by 50", known, hate)
				}
				if known, hate := pull(t, srv, far, jumper); !known || hate != 50 {
					t.Errorf("far from it: known in the call %v, hated by %v; want known, hated by 50", known, hate)
				}
				if hate := witness.AggroHate(jumper.target); hate != 0 || !far.Knows(jumper.target) {
					t.Errorf("the NPC left behind hates the player by %v, want 0; the one it landed by knows it: %v", hate, far.Knows(jumper.target))
				}
			})
		})
	}
}

// TestTeleportAskedDuringALandingDropsHate pins a teleport asked while
// the player is still landing from another: it drops no hate inside the
// call, so the jump, made once the player has landed, does.
func TestTeleportAskedDuringALandingDropsHate(t *testing.T) {
	t.Parallel()
	srv, jumper, _, witness := bootAsked(t, gameservertest.WithRealPool())
	x, y, z := jumper.Position()
	q := srv.PlayerQueue(t, jumper.ObjectID())
	onNPCQueue(t, srv, witness, func() { jumper.TeleportTo(x+100, y, z, 0) })

	// The landing is held on the player's queue while the NPC asks again.
	parked, open := park(t, q)
	<-parked
	n := q.Accepted()
	jumper.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeAppearing))
	srv.AwaitQueueAccepted(t, q, n)
	onNPCQueue(t, srv, witness, func() {
		defer open()
		jumper.TeleportTo(x+150, y, z, 0)
		witness.AddDamageHate(jumper.target, 0, 50)
	})
	if hate := witness.AggroHate(jumper.target); hate != 0 {
		t.Errorf("hated by %v after the second jump, want 0", hate)
	}
}
