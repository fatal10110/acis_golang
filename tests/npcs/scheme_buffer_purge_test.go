package npcs

import (
	"context"
	"errors"
	"testing"
	"time"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestSchemeWriteQueuedBeforeAPurgeStoresNothing creates a scheme while the
// player's persistence lane is held, so its write stays queued, then
// restarts, the wait for that lane giving up, onto a character list read once
// the character's grace period is over. The list leaves the character out, but
// its purge waits for the queued write (#5734). Once the lane drains, the next
// list purges the character, and no scheme of it is stored again: the purge's
// own empty write runs last (#4699).
func TestSchemeWriteQueuedBeforeAPurgeStoresNothing(t *testing.T) {
	t.Parallel()
	w, f := schemeBufferWorld(t, nil, 0, storedSchemeBuffer(t),
		gameservertest.WithPersistWait(200*time.Millisecond),
		// The wait budget is a wall-clock deadline on the connection
		// goroutine, which a driven clock would not reach.
		gameservertest.WithRealPool(),
	)
	release := w.srv.HoldPersistenceLane(t, w.player)
	w.talkTo(t, f)
	for _, command := range []string{"support", "createscheme Fight"} {
		w.c.Send(clientwire.Bypass(npcCommand(f, command)))
		readUntilOpcode(t, w.c, serverpackets.OpcodeNpcHtmlMessage, command+" page")
	}
	assertStoredSchemes(t, w, nil)

	// The deletion's grace period is already over, so the list the restart
	// reads would purge the character.
	if _, err := w.srv.DB.ExecContext(context.Background(), "UPDATE characters SET deletetime = 1 WHERE obj_Id = ?", w.player); err != nil {
		t.Fatal(err)
	}
	w.c.Send(wire.NewPacketWriter(clientpackets.OpcodeRequestRestart).Bytes())
	readUntilOpcode(t, w.c, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo")
	if _, err := w.srv.Chars.Get(context.Background(), w.player); err != nil {
		t.Fatalf("character while its write is queued: %v, want its purge postponed", err)
	}

	release()
	w.srv.FlushPersistence(t)
	w.srv.DialClient(t, "player1", 0)
	if _, err := w.srv.Chars.Get(context.Background(), w.player); !errors.Is(err, gamesql.ErrCharacterNotFound) {
		t.Fatalf("character after the next list: err %v, want it purged", err)
	}
	w.srv.FlushPersistence(t)
	assertStoredSchemes(t, w, nil)
}
