package npcs

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestNPCsStopKnowingAPlayerTeleportedFromAnotherQueue pins when a teleport
// or recall asked from an NPC's queue takes the player from the NPCs around
// it: inside the call, though the move itself is made on the player's queue.
// Once it is made, or a forced one refused by the player's own landing is
// made after that landing, the player is known again wherever it lands.
func TestNPCsStopKnowingAPlayerTeleportedFromAnotherQueue(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Jumper", 20, 0), gameservertest.WithWantChars(1),
	)
	srv.Client.Send(clientwire.RequestGameStart(0))
	srv.Client.Read() // SSQInfo
	srv.Client.Read() // CharSelected
	enterWorld(t, srv, srv.Client)

	id := srv.SoleObjectID(t)
	obj, ok := srv.State.Player(id)
	if !ok {
		t.Fatal("player missing from the world")
	}
	char, ok := network.OnlineCharacter(obj)
	if !ok {
		t.Fatalf("player = %T, want an online character", obj)
	}
	target := obj.(attackable.Combatant)
	x, y, z := srv.PlayerPosition(t, id)
	witness := srv.SpawnHostileNPCAt(t, location.Location{X: x + 200, Y: y, Z: z})
	srv.Settle(t)
	if !witness.Knows(target) {
		t.Fatal("the NPC does not know the player next to it")
	}

	// fromNPC runs ask on the NPC's queue and reports whether the NPC still
	// knows the player before that task is done.
	fromNPC := func(ask func()) (knows bool) {
		t.Helper()
		done := make(chan struct{})
		if !witness.Queue().Post(func() {
			defer close(done)
			ask()
			knows = witness.Knows(target)
		}) {
			t.Fatal("the NPC's queue is closed")
		}
		srv.Settle(t)
		<-done
		return knows
	}
	land := func(what string) {
		t.Helper()
		srv.Client.Send(clientwire.SingleOpcode(clientpackets.OpcodeAppearing))
		srv.AdvanceUntil(t, what, func() bool { return witness.Knows(target) })
		srv.Settle(t)
	}

	if fromNPC(func() { char.TeleportTo(x+100, y, z, 0) }) {
		t.Fatal("the NPC knows the player inside the call that teleports it")
	}
	land("the NPC knows the teleported player once it lands")

	// The player's own teleport starts first, so the forced one is refused
	// and held until that landing.
	if fromNPC(func() {
		srv.PlayerQueue(t, id).Post(func() { char.TeleportOnQueue(x+50, y, z, 0) })
		char.ForceTeleport(x+150, y, z, 0, false)
	}) {
		t.Fatal("the NPC knows the player inside the call that forces its teleport")
	}
	srv.Client.Send(clientwire.SingleOpcode(clientpackets.OpcodeAppearing))
	srv.AdvanceUntil(t, "the held teleport is made on the first landing", func() bool {
		px, _, _ := srv.PlayerPosition(t, id)
		return px == x+150
	})
	srv.Settle(t)
	land("the NPC knows the player once the held teleport lands")

	if fromNPC(func() { char.Recall(modelskill.RecallTown) }) {
		t.Fatal("the NPC knows the player inside the call that recalls it")
	}
	srv.Client.Send(clientwire.SingleOpcode(clientpackets.OpcodeAppearing))
	srv.Settle(t)
	srv.PlayerQueue(t, id).Post(func() { char.TeleportOnQueue(x+100, y, z, 0) })
	srv.Settle(t)
	land("the NPC knows the recalled player brought back")
}
