package gameservertest

import (
	"sync"
	"testing"
	"time"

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

// TestRealPoolGameStartSendReturnsDuringSelectionHold pins that the same send
// does not wait for a selection the test holds: a suite releases such a hold
// only after its send returns.
func TestRealPoolGameStartSendReturnsDuringSelectionHold(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	letGo := sync.OnceFunc(func() { close(release) })
	srv := Boot(t, WithRealPool(), WithCharacter("Newbie", 5, 0), WithWantChars(1),
		WithSelectionHold(func(int32) {
			select {
			case <-release:
			case <-time.After(loginStepTimeout / 2):
				t.Error("the send of RequestGameStart waited for the held selection")
			}
		}))
	t.Cleanup(letGo)
	srv.Client.Send(clientwire.RequestGameStart(0))
	letGo()
	srv.Client.Read()
}
