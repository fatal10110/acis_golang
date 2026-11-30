package network

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/clientpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
)

// TestTradeDoneAccessRefusalBeforeRangeCheck pins that the TradeDone access
// gate answers before the first-confirm range check: a restricted trader
// confirming with the partner out of reach is told it is not authorized and
// the trade stays open, where the range check alone would cancel it for
// both sides.
func TestTradeDoneAccessRefusalBeforeRangeCheck(t *testing.T) {
	link, _, firstCap, secondCap, first, second := newDirectTradeFixture(t)
	openDirectTrade(t, link, first, second, firstCap, secondCap)
	if err := link.world.Move(second, 1000, 0, 0); err != nil {
		t.Fatalf("move partner out of reach: %v", err)
	}
	testsupport.ResetCapture(firstCap, secondCap)

	forbidTransactions(first)
	link.handleTradeDone(context.Background(), first, clientpackets.TradeDone{Response: 1})

	testsupport.AssertOpcodeSequence(t, firstCap.Frames(), serverpackets.OpcodeSystemMessage)
	assertSystemMessageIDFrame(t, firstCap.Frames()[0], serverpackets.SystemMessageNotAuthorizedToDoThat)
	if n := len(secondCap.Frames()); n != 0 {
		t.Fatalf("partner received %d frames, want none", n)
	}
	if !link.trades.HasActive(first.ObjectID()) || !link.trades.HasActive(second.ObjectID()) {
		t.Fatal("access-refused confirm out of reach closed the trade")
	}
}
