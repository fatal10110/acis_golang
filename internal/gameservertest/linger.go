package gameservertest

import (
	"io"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network"
)

// dropNoticeTimeout bounds the wall time AwaitClientDropped waits; it is a
// failure guard, not a pacing delay.
const dropNoticeTimeout = 10 * time.Second

// AwaitClientDropped returns once the server has noticed that the client of
// the online player objID closed its connection: the player lingers in the
// world with its client detached, or has already left it.
//
// The close is noticed on the connection's own goroutine, not on a timer,
// and the client sent no frame for it, so Settle and AwaitHandled do not
// cover it. This waits in wall time and lets no time pass on a driven clock,
// and the server arms the player's delay before it shows the client as
// detached, so that delay runs from the drop itself.
//
// Once the delay has run out, the connection's goroutine still has to detach
// the player: wait for that with AwaitConnectionEnded, not by moving the
// clock on.
func (s *Server) AwaitClientDropped(tb testing.TB, objID int32) {
	tb.Helper()
	for deadline := time.Now().Add(dropNoticeTimeout); ; {
		if p, ok := s.State.Player(objID); !ok || network.ClientDetached(p) {
			return
		}
		if time.Now().After(deadline) {
			tb.Fatalf("the server never noticed player %d's connection drop", objID)
		}
		time.Sleep(time.Millisecond)
	}
}

// DropInCombat puts objID in combat and closes its connection conn, so the
// player lingers in the world with its client detached instead of leaving
// at once. It returns once the server has noticed the drop (see
// AwaitClientDropped), the player still in the world.
func (s *Server) DropInCombat(tb testing.TB, objID int32, conn io.Closer) {
	tb.Helper()
	s.SetPlayerInCombat(tb, objID, true)
	if _, ok := s.State.Player(objID); !ok {
		tb.Fatalf("player %d missing from the world before the drop", objID)
	}
	if err := conn.Close(); err != nil {
		tb.Fatalf("close player %d's connection: %v", objID, err)
	}
	s.AwaitClientDropped(tb, objID)
	if _, ok := s.State.Player(objID); !ok {
		tb.Fatalf("player %d, dropped in combat, left the world at once", objID)
	}
}
