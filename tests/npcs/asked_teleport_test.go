package npcs

import (
	"encoding/binary"
	"slices"
	"sync"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// askedPlayer is an online player an NPC's hook asks to teleport.
type askedPlayer struct {
	*player.Character
	client *testsupport.ScriptedClient
	target attackable.Combatant
}

// bootAsked boots two players, Jumper and Bystander, standing together with
// an NPC.
func bootAsked(t *testing.T, opts ...gameservertest.Option) (*gameservertest.Server, askedPlayer, askedPlayer, *npc.Hostile) {
	t.Helper()
	srv := gameservertest.Boot(t, append([]gameservertest.Option{
		gameservertest.WithCharacter("Jumper", 20, 0), gameservertest.WithWantChars(1),
	}, opts...)...)
	enter := func(c *testsupport.ScriptedClient, id int32) askedPlayer {
		c.Send(clientwire.RequestGameStart(0))
		c.Read() // SSQInfo
		c.Read() // CharSelected
		enterWorld(t, srv, c)
		obj, ok := srv.State.Player(id)
		if !ok {
			t.Fatalf("player %d missing from the world", id)
		}
		char, ok := network.OnlineCharacter(obj)
		if !ok {
			t.Fatalf("player %d = %T, want an online character", id, obj)
		}
		return askedPlayer{Character: char, client: c, target: obj.(attackable.Combatant)}
	}
	jumperID := srv.SoleObjectID(t)
	other := srv.SeedCharacterFor(t, "player2", "Bystander", 20, 0)
	jumper := enter(srv.Client, jumperID)
	bystander := enter(srv.DialClient(t, "player2", 1), other.ID)
	x, y, z := srv.PlayerPosition(t, jumperID)
	witness := srv.SpawnHostileNPCAt(t, location.Location{X: x + 200, Y: y, Z: z})
	srv.Settle(t)
	drainFrames(t, jumper.client)
	drainFrames(t, bystander.client)
	if !witness.Knows(jumper.target) || !bystander.Knows(jumper.target) {
		t.Fatal("the NPC or the bystander does not know the player next to it")
	}
	return srv, jumper, bystander, witness
}

// onNPCQueue runs fn as one task of h's queue and lets what it asked settle.
func onNPCQueue(t *testing.T, srv *gameservertest.Server, h *npc.Hostile, fn func()) {
	t.Helper()
	done := make(chan struct{})
	if !h.Queue().Post(func() {
		defer close(done)
		fn()
	}) {
		t.Fatal("the NPC's queue is closed")
	}
	srv.Settle(t)
	<-done
}

// park has q hold a task until open is called; parked is closed once it runs.
func park(t *testing.T, q *sim.Queue) (parked <-chan struct{}, open func()) {
	t.Helper()
	p, gate := make(chan struct{}), make(chan struct{})
	open = sync.OnceFunc(func() { close(gate) })
	t.Cleanup(open)
	if !q.Post(func() {
		close(p)
		<-gate
	}) {
		t.Fatal("the queue to park is closed")
	}
	return p, open
}

func scans(h *npc.Hostile, id int32) bool {
	found := false
	h.ForEachKnownCombatantInRadius(1000, func(c attackable.Combatant) { found = found || c.ObjectID() == id })
	return found
}

// TestAskedTeleportTakesThePlayerFromItsSurroundings pins what the rest of
// an NPC's hook, after it teleported a player, finds around it:
// the reference has taken the player off its region (Creature.teleportTo,
// setRegion(null)), so no broadcast reaches it, no scan returns it and
// another player does not know it. The packets of the teleport itself, to
// the player and to those around, are as ever.
func TestAskedTeleportTakesThePlayerFromItsSurroundings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		ask  func(p askedPlayer, x, y, z int)
	}{
		{"teleport", func(p askedPlayer, x, y, z int) { p.TeleportTo(x+100, y, z, 0) }},
		{"forced", func(p askedPlayer, x, y, z int) { p.ForceTeleport(x+100, y, z, 0, false) }},
	} {
		for _, pool := range []bool{false, true} {
			name, opts := tc.name, []gameservertest.Option(nil)
			if pool {
				name, opts = name+" on the pool", append(opts, gameservertest.WithRealPool())
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				srv, jumper, bystander, witness := bootAsked(t, opts...)
				id := jumper.ObjectID()
				x, y, z := jumper.Position()
				var scannedBefore, scanned, known bool
				onNPCQueue(t, srv, witness, func() {
					scannedBefore = scans(witness, id)
					witness.Say("before")
					tc.ask(jumper, x, y, z)
					witness.Say("after")
					scanned = scans(witness, id)
					known = bystander.Knows(jumper.target)
				})
				if !scannedBefore {
					t.Fatal("the NPC's scan misses the player before the teleport")
				}
				if scanned {
					t.Error("the NPC's scan returns the player it has teleported away")
				}
				if known {
					t.Error("the bystander knows the player teleported away")
				}
				frames := drainFrames(t, jumper.client)
				if got := countOpcode(frames, serverpackets.OpcodeNpcSay); got != 1 {
					t.Errorf("the player got %d NpcSay, want only the one before its teleport", got)
				}
				jump := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeTeleportToLocation })
				gone := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeDeleteObject })
				if jump < 0 || gone < jump {
					t.Errorf("TeleportToLocation at %d, first DeleteObject at %d, want the teleport, then the old surroundings gone", jump, gone)
				}
				frames = drainFrames(t, bystander.client)
				if got := countOpcode(frames, serverpackets.OpcodeNpcSay); got != 2 {
					t.Errorf("the bystander got %d NpcSay, want both", got)
				}
				if got := countOpcode(frames, serverpackets.OpcodeTeleportToLocation); got != 1 {
					t.Errorf("the bystander got %d TeleportToLocation, want 1", got)
				}
			})
		}
	}
}

// moves lists the TeleportToLocation and DeleteObject of the two players
// among frames.
func moves(frames [][]byte, jumper, bystander askedPlayer) []string {
	names := map[uint32]string{uint32(jumper.ObjectID()): "jumper", uint32(bystander.ObjectID()): "bystander"}
	kinds := map[byte]string{serverpackets.OpcodeTeleportToLocation: "teleport", serverpackets.OpcodeDeleteObject: "delete"}
	var out []string
	for _, f := range frames {
		kind, ok := kinds[f[0]]
		if !ok {
			continue
		}
		if name, ok := names[binary.LittleEndian.Uint32(f[1:])]; ok {
			out = append(out, kind+" "+name)
		}
	}
	return out
}

// TestAskedTeleportsOfTwoPlayers pins a hook that teleports one player, then
// another next to it: the reference makes the first teleport whole before
// the second, so the second player is shown it, and the first, gone by then,
// is not shown the second's.
func TestAskedTeleportsOfTwoPlayers(t *testing.T) {
	t.Parallel()
	bothMoves := []string{"teleport jumper", "delete jumper", "teleport bystander"}
	ask := func(jumper, bystander askedPlayer) {
		x, y, z := jumper.Position()
		jumper.TeleportTo(x+20_000, y, z, 0)
		bystander.TeleportTo(x+20_000, y, z, 0)
	}
	check := func(t *testing.T, jumper, bystander askedPlayer, wantBystander []string) {
		t.Helper()
		if got, want := moves(drainFrames(t, jumper.client), jumper, bystander), []string{"teleport jumper"}; !slices.Equal(
			slices.DeleteFunc(got, func(s string) bool { return s == "delete bystander" }), want) {
			t.Errorf("the first player got %q, want %q", got, want)
		}
		if wantBystander == nil {
			return
		}
		if got := moves(drainFrames(t, bystander.client), jumper, bystander); !slices.Equal(got, wantBystander) {
			t.Errorf("the second player got %q, want %q", got, wantBystander)
		}
	}

	t.Run("inline", func(t *testing.T) {
		t.Parallel()
		srv, jumper, bystander, witness := bootAsked(t)
		if !srv.DrivesClock() {
			t.Skip("on the pool the players' queues run in either order; the cases below hold them")
		}
		onNPCQueue(t, srv, witness, func() { ask(jumper, bystander) })
		check(t, jumper, bystander, bothMoves)
	})
	// On the pool the players' queues are held, so that the hook is over
	// before either moves, and let go one after the other.
	t.Run("first player's queue first", func(t *testing.T) {
		t.Parallel()
		srv, jumper, bystander, witness := bootAsked(t, gameservertest.WithRealPool())
		first, second := srv.PlayerQueue(t, jumper.ObjectID()), srv.PlayerQueue(t, bystander.ObjectID())
		parkedFirst, openFirst := park(t, first)
		parkedSecond, openSecond := park(t, second)
		<-parkedFirst
		<-parkedSecond
		onNPCQueue(t, srv, witness, func() {
			ask(jumper, bystander)
			first.Post(openSecond)
			openFirst()
		})
		check(t, jumper, bystander, bothMoves)
	})
	// Asked of again after the second, the first player still left before it.
	t.Run("second player's queue first", func(t *testing.T) {
		t.Parallel()
		srv, jumper, bystander, witness := bootAsked(t, gameservertest.WithRealPool())
		first, second := srv.PlayerQueue(t, jumper.ObjectID()), srv.PlayerQueue(t, bystander.ObjectID())
		parkedFirst, openFirst := park(t, first)
		parkedSecond, openSecond := park(t, second)
		<-parkedFirst
		<-parkedSecond
		x, y, z := jumper.Position()
		onNPCQueue(t, srv, witness, func() {
			ask(jumper, bystander)
			jumper.TeleportTo(x+20_000, y, z, 0)
			second.Post(openFirst)
			openSecond()
		})
		check(t, jumper, bystander, nil)
	})
}

// TestAskedRecallRefused pins a recall that finds nowhere to go (this server
// has no restart points): the player is gone for the rest of the hook, and
// back once its queue has given the move up.
func TestAskedRecallRefused(t *testing.T) {
	t.Parallel()
	srv, jumper, bystander, witness := bootAsked(t, gameservertest.WithRealPool())
	// The player's queue is held, so the refusal comes after the hook.
	parked, open := park(t, srv.PlayerQueue(t, jumper.ObjectID()))
	<-parked
	var known bool
	onNPCQueue(t, srv, witness, func() {
		defer open()
		jumper.Recall(modelskill.RecallTown)
		known = witness.Knows(jumper.target) || bystander.Knows(jumper.target) || scans(witness, jumper.ObjectID())
	})
	if known {
		t.Error("the player is known around the NPC that has recalled it")
	}
	if !witness.Knows(jumper.target) || !bystander.Knows(jumper.target) || !scans(witness, jumper.ObjectID()) {
		t.Error("the player whose recall was refused is still gone")
	}
}

// TestAskedTeleportOfALingeringPlayer pins an NPC's hook teleporting a
// player that lingers without a client, which lands inside the teleport: an
// NPC that does not see the landing stops knowing it inside the call, one
// that does goes on knowing it, and once landed it is known there.
func TestAskedTeleportOfALingeringPlayer(t *testing.T) {
	t.Parallel()
	srv, jumper, _, witness := bootAsked(t)
	x, y, z := jumper.Position()
	there := srv.SpawnHostileNPCAt(t, location.Location{X: x + 20_200, Y: y, Z: z})
	srv.DropInCombat(t, jumper.ObjectID(), jumper.client)

	var near, far bool
	onNPCQueue(t, srv, witness, func() {
		jumper.TeleportTo(x+100, y, z, 0)
		near = witness.Knows(jumper.target)
	})
	if !near || !witness.Knows(jumper.target) {
		t.Fatal("the NPC lost a lingering player that landed next to it")
	}
	onNPCQueue(t, srv, witness, func() {
		jumper.TeleportTo(x+20_000, y, z, 0)
		far = witness.Knows(jumper.target) || scans(witness, jumper.ObjectID())
	})
	if far {
		t.Error("the NPC knows the lingering player it has teleported far away")
	}
	if !there.Knows(jumper.target) {
		t.Error("the NPC at the destination does not know the player landed there")
	}
}

// TestAskedTeleportEndsWithALogout pins that a player is not left marked
// gone when it leaves the world before its queue makes the teleport asked
// of it: placed on the grid again, it is known again.
func TestAskedTeleportEndsWithALogout(t *testing.T) {
	t.Parallel()
	srv, jumper, _, witness := bootAsked(t, gameservertest.WithRealPool())
	id, q := jumper.ObjectID(), srv.PlayerQueue(t, jumper.ObjectID())
	x, y, z := jumper.Position()
	obj, _ := srv.State.Player(id)

	first, openFirst := park(t, q)
	<-first
	n := q.Accepted()
	jumper.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeLogout))
	srv.AwaitQueueAccepted(t, q, n) // the logout check
	second, openSecond := park(t, q)
	n = q.Accepted()
	openFirst()
	<-second
	srv.AwaitQueueAccepted(t, q, n) // the detach

	known := make(chan bool, 1)
	witness.Queue().Post(func() {
		jumper.TeleportTo(x+20_000, y, z, 0)
		known <- witness.Knows(jumper.target)
	})
	if <-known {
		t.Error("the NPC knows the player it has teleported away")
	}
	openSecond()
	srv.AdvanceUntil(t, "the player left the world", func() bool {
		_, ok := srv.State.Player(id)
		return !ok
	})
	srv.Settle(t)
	if got, _, _ := jumper.Position(); got != x {
		t.Fatalf("the leaving player moved to x=%d, want it left at %d", got, x)
	}
	srv.State.Spawn(obj.(world.Tracked), x, y, z, 0)
	defer srv.State.Despawn(obj.(world.Tracked))
	if !witness.Knows(jumper.target) {
		t.Fatal("the player is still marked gone after its logout")
	}
}
