package gameservertest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// TestRealPoolGameStartSendReturnsOnceHandled pins the wait that keeps a
// suite's read of the RequestGameStart replies off the selection's database
// loads: on the real pool the send returns once the server has handled it, so
// the 5s read deadline covers only the delivery.
func TestRealPoolGameStartSendReturnsOnceHandled(t *testing.T) {
	t.Parallel()
	srv := Boot(t, WithRealPool(), WithCharacter("Newbie", 5, 0), WithWantChars(1))
	srv.Client.Send(clientwire.RequestGameStart(0))
	if ct := srv.traffic.conn(srv.Client.LocalAddr()); !ct.caughtUp(srv.Client) {
		t.Fatal("Send of RequestGameStart returned before the server handled it")
	}
}
