package lifecycle

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestHeldWritesLandAtShutdown changes a pair's relation twice with the
// database down, so both writes are held, and shuts the server down once it
// is back, with no retry tick in between. The shutdown lands them in order: the
// row ends on the newer flags, and the next boot restores them.
func TestHeldWritesLandAtShutdown(t *testing.T) {
	t.Parallel()
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithDBFault(fault),
	)
	me := srv.SoleObjectID(t)
	other := srv.SeedCharacterFor(t, "player2", "Bobby", 1, 0).ID

	fault.Arm()
	srv.Relations.AddFriend(me, other)
	srv.FlushPersistence(t)
	srv.Relations.Block(me, other)
	srv.FlushPersistence(t)
	if got := srv.HeldWrites(); got != 2 {
		t.Fatalf("held writes = %d, want both changes", got)
	}
	fault.Disarm()
	srv.Shutdown(t)

	rows, err := gamesql.NewRelationStore(srv.DB).Load(context.Background())
	if err != nil {
		t.Fatalf("load relations: %v", err)
	}
	restored := relation.NewManager(rows)
	if len(rows) != 1 || !restored.AreFriends(me, other) || !restored.IsBlocked(me, other) {
		t.Fatalf("stored relations = %+v, want one pair, friends with the block", rows)
	}
}
