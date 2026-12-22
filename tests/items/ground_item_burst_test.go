package items

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// A character entering the world beside a pile of 24000 ground items, more
// than one backlog of their SpawnItem frames could once hold, is sent every
// one of them, once, and stays connected. Its writes are held until the
// server has queued the whole burst, so the backlog holds all of it at once.
func TestEnterWorldBesideGroundItemPileDeliversEveryItem(t *testing.T) {
	t.Parallel()
	const pile = 24_000
	srv := gameservertest.Boot(t, gameservertest.WithCharacter("Newbie", 1, 0), gameservertest.WithWantChars(1),
		gameservertest.WithWriteStalls())
	c := srv.Client
	for i := range pile {
		srv.SeedGroundItem(t, 0, item.AdenaID, 1, spawnX+i%200, spawnY+i/200, spawnZ)
	}
	c.Send(clientwire.RequestGameStart(0))
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeSSQInfo, "game start")
	assertFrameOpcode(t, c.Read(), serverpackets.OpcodeCharSelected, "game start")
	release := srv.StallWrites(t, c)
	c.Send(clientwire.EnterWorld())
	srv.AwaitHandled(t)
	srv.Settle(t)
	release()

	seen := make(map[uint32]bool, pile)
	for len(seen) < pile {
		frame := c.ReadWithTimeout(10 * time.Second)
		if frame == nil {
			t.Fatalf("received %d of %d ground items", len(seen), pile)
		}
		if frame[0] != serverpackets.OpcodeSpawnItem {
			continue
		}
		id := binary.LittleEndian.Uint32(frame[1:5])
		if seen[id] {
			t.Fatalf("ground item %d sent twice", id)
		}
		seen[id] = true
	}
	testsupport.SyncBarrierFrames(t, c, func() { c.Send(encodeRequestItemList()) }, serverpackets.OpcodeItemList)
}
