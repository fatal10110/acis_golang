package trade

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
)

// TestRequestTimesOutAsTheHarnessClockMoves boots without a clock of its own
// for the requests: a trade request answered a millisecond before its time
// runs out still opens the trade, and one answered as it runs out finds no
// requester.
func TestRequestTimesOutAsTheHarnessClockMoves(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		waited time.Duration
		opcode byte
	}{
		{"in time", request.RequestTimeout - time.Millisecond, serverpackets.OpcodeTradeStart},
		{"timed out", request.RequestTimeout, serverpackets.OpcodeSendTradeDone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := bootTraders(t)
			if !h.srv.DrivesClock() {
				t.Skip("the wall clock cannot stop a millisecond short of the timeout")
			}
			h.enterAll(t)
			h.sendRequest(t)
			h.srv.Advance(t, tc.waited)

			h.second.Send(encodeAnswerTradeRequest(1))
			frames := h.srv.ReadQueued(t, h.second)
			for _, frame := range frames {
				if frame[0] == tc.opcode {
					return
				}
			}
			t.Fatalf("answer after %v = %x, want opcode %#x", tc.waited, frames, tc.opcode)
		})
	}
}
