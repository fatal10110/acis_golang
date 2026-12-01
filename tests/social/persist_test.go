package social

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestRelationsWrittenAsChanged pins the friend and block list write-through
// (#4706): each add friend, block, unblock and remove friend reaches
// character_relations once the persistence lanes drain, with no shutdown
// save. The shutdown flush that follows rewrites the changed pairs as they
// stand, so a pair cleared during the run stays deleted, and a server
// killed without it boots again with the lists it held.
func TestRelationsWrittenAsChanged(t *testing.T) {
	p := bootPair(t)
	carolID := p.srv.SeedCharacterFor(t, "player3", "Carol", 1, 0).ID
	p.enterAll(t)
	step := func(what string, payload []byte) {
		t.Helper()
		p.alice.Send(payload)
		if len(drainFrames(t, p.alice)) == 0 {
			t.Fatalf("%s: Alice was told nothing", what)
		}
		drainUntilQuiet(t, p.bobby)
		p.srv.FlushPersistence(t)
	}
	blockFlag := func(owner, target int32) int {
		if owner < target {
			return 2
		}
		return 4
	}

	p.alice.Send(encodeFriendInvite("Bobby"))
	drainUntilQuiet(t, p.bobby)
	p.bobby.Send(encodeAnswerFriendInvite(1))
	drainUntilQuiet(t, p.bobby)
	drainUntilQuiet(t, p.alice)
	p.srv.FlushPersistence(t)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != 1 {
		t.Fatalf("flags after the friendship = %d, want 1", got)
	}

	step("block Bobby", encodeBlock(clientpackets.BlockAdd, "Bobby"))
	if got, want := relationRow(t, p, p.aliceID, p.bobbyID), 1|blockFlag(p.aliceID, p.bobbyID); got != want {
		t.Fatalf("flags after the block = %d, want %d", got, want)
	}
	step("unblock Bobby", encodeBlock(clientpackets.BlockRemove, "Bobby"))
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != 1 {
		t.Fatalf("flags after the unblock = %d, want 1", got)
	}
	step("block Carol", encodeBlock(clientpackets.BlockAdd, "Carol"))
	if got, want := relationRow(t, p, p.aliceID, carolID), blockFlag(p.aliceID, carolID); got != want {
		t.Fatalf("Carol's flags after the block = %d, want %d", got, want)
	}
	step("remove Bobby", encodeFriendDel("Bobby"))
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != -1 {
		t.Fatalf("Bobby's row after the friend removal = %d, want none", got)
	}

	// The shutdown flush rewrites both changed pairs: Bobby's stays gone,
	// Carol's is not written twice.
	p.srv.SaveRelations(t)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != -1 {
		t.Fatalf("Bobby's row after the shutdown flush = %d, want none", got)
	}
	var rows int
	if err := p.srv.DB.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM character_relations WHERE char_id IN (?, ?) OR friend_id IN (?, ?)", p.aliceID, carolID, p.aliceID, carolID).Scan(&rows); err != nil {
		t.Fatalf("count relations: %v", err)
	}
	if rows != 1 {
		t.Fatalf("character_relations rows of Alice and Carol = %d, want 1", rows)
	}

	// A killed server never runs the shutdown flush; the next boot loads
	// what the lanes wrote.
	p.srv.Halt(t)
	next := gameservertest.Boot(t, gameservertest.WithWantChars(1))
	if !next.Relations.IsBlocked(p.aliceID, carolID) {
		t.Fatal("Alice's block of Carol was not loaded after a killed server")
	}
	if next.Relations.AreFriends(p.aliceID, p.bobbyID) || next.Relations.IsBlocked(p.aliceID, p.bobbyID) {
		t.Fatal("Alice and Bobby are related after a killed server")
	}
}
