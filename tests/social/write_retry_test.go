package social

import (
	"context"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

const relationWriteLog = "relation: write character relation"

// block has Alice add Bobby to her block list, or take him off it, and waits
// for the write.
func (p *pair) block(t *testing.T, typ int32) {
	t.Helper()
	p.alice.Send(encodeBlock(typ, "Bobby"))
	if len(drainFrames(t, p.alice)) == 0 {
		t.Fatal("Alice was told nothing")
	}
	drainUntilQuiet(t, p.bobby)
	p.srv.FlushPersistence(t)
}

// aliceBlocks is the stored flags of a pair where only Alice blocks Bobby.
func (p *pair) aliceBlocks() int {
	if p.aliceID < p.bobbyID {
		return 2
	}
	return 4
}

// TestRelationWriteRetriesAFailedRow pins that a block and an unblock the
// database fails once are written again, not dropped, and that running
// either write twice leaves the same row.
func TestRelationWriteRetriesAFailedRow(t *testing.T) {
	fault := &dbtest.Fault{}
	p := bootPair(t, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	p.enterAll(t)
	store := gamesql.NewRelationStore(p.srv.DB)
	replay := func(flags, want int) {
		t.Helper()
		row := relation.Row{CharID: min(p.aliceID, p.bobbyID), FriendID: max(p.aliceID, p.bobbyID), Relation: int32(flags)}
		for range 2 {
			if err := store.Save(context.Background(), []relation.Row{row}); err != nil {
				t.Fatalf("save %+v again: %v", row, err)
			}
		}
		if got := relationRow(t, p, p.aliceID, p.bobbyID); got != want {
			t.Fatalf("flags after saving %+v again = %d, want %d", row, got, want)
		}
	}

	fault.FailNth("INSERT INTO character_relations", 1)
	p.block(t, clientpackets.BlockAdd)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != p.aliceBlocks() {
		t.Fatalf("flags after the block = %d, want %d", got, p.aliceBlocks())
	}
	if got := strings.Count(p.srv.LogText(), relationWriteLog); got != 1 {
		t.Fatalf("failed attempts logged = %d, want 1:\n%s", got, p.srv.LogText())
	}
	replay(p.aliceBlocks(), p.aliceBlocks())

	fault.FailNth("DELETE FROM character_relations", 1)
	p.block(t, clientpackets.BlockRemove)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != -1 {
		t.Fatalf("flags after the unblock = %d, want no row", got)
	}
	if got := strings.Count(p.srv.LogText(), relationWriteLog); got != 2 {
		t.Fatalf("failed attempts logged = %d, want 2:\n%s", got, p.srv.LogText())
	}
	replay(0, -1)
}

// relationTrigger creates the trigger name on the suite's database and
// returns the call that drops it, run again when the test ends.
func relationTrigger(t *testing.T, p *pair, name, body string) func() {
	t.Helper()
	if _, err := p.srv.DB.ExecContext(context.Background(), "CREATE TRIGGER "+name+" "+body); err != nil {
		t.Fatalf("create trigger %s: %v", name, err)
	}
	drop := func() {
		if _, err := p.srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+name); err != nil {
			t.Errorf("drop trigger %s: %v", name, err)
		}
	}
	t.Cleanup(drop)
	return drop
}

// TestFailingRelationWriteIsGivenUp pins that a row the database keeps
// refusing is written three times and logged, and that its lane then carries
// the next write.
func TestFailingRelationWriteIsGivenUp(t *testing.T) {
	p := bootPair(t, gameservertest.WithCapturedLog())
	p.enterAll(t)
	drop := relationTrigger(t, p, "character_relations_refused_row",
		"BEFORE INSERT ON character_relations FOR EACH ROW SIGNAL SQLSTATE '45000'")

	p.block(t, clientpackets.BlockAdd)
	if got := strings.Count(p.srv.LogText(), relationWriteLog); got != 3 {
		t.Fatalf("failed attempts logged = %d, want 3:\n%s", got, p.srv.LogText())
	}
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != -1 {
		t.Fatalf("flags after the failing block = %d, want no row", got)
	}

	drop()
	p.block(t, clientpackets.BlockRemove)
	p.block(t, clientpackets.BlockAdd)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != p.aliceBlocks() {
		t.Fatalf("flags after the next block = %d, want %d", got, p.aliceBlocks())
	}
}

// TestRelationWriteOutlastsAStalledRow pins that a row a loaded database
// holds for 2.5 s is stored by its first attempt.
func TestRelationWriteOutlastsAStalledRow(t *testing.T) {
	p := bootPair(t, gameservertest.WithCapturedLog())
	p.enterAll(t)
	relationTrigger(t, p, "character_relations_stalled_row",
		"BEFORE INSERT ON character_relations FOR EACH ROW SET @slept = SLEEP(2.5)")

	p.block(t, clientpackets.BlockAdd)
	if got := relationRow(t, p, p.aliceID, p.bobbyID); got != p.aliceBlocks() {
		t.Fatalf("flags after the block = %d, want %d", got, p.aliceBlocks())
	}
	if log := p.srv.LogText(); strings.Contains(log, relationWriteLog) {
		t.Fatalf("the stalled write failed an attempt:\n%s", log)
	}
}
