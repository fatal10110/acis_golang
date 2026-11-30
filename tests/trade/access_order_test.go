package trade

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestTradeRequestAccessRefusalComesFirst pins where the requester's access
// gate stands: before the target lookup and the self/known check. A
// restricted requester naming itself or an id nobody holds is told it is
// not authorized, where a user-level requester is told the target is
// incorrect and an unknown id answers nothing.
func TestTradeRequestAccessRefusalComesFirst(t *testing.T) {
	t.Parallel()
	h := bootTraders(t, gameservertest.WithAdmin(shippedAccessLevels(t)))
	setCharacterColumn(t, h, h.firstID, "accesslevel", testGMLevel)
	h.enterAll(t)

	h.first.Send(encodeTradeRequest(h.firstID))
	assertStaticSystemMessage(t, h.first.Read(), serverpackets.SystemMessageNotAuthorizedToDoThat)
	assertSilent(t, h.first, "restricted requester naming itself")
	h.first.Send(encodeTradeRequest(0x7fff0000))
	assertStaticSystemMessage(t, h.first.Read(), serverpackets.SystemMessageNotAuthorizedToDoThat)
	assertSilent(t, h.first, "restricted requester naming an unknown id")

	h.second.Send(encodeTradeRequest(h.secondID))
	assertStaticSystemMessage(t, h.second.Read(), serverpackets.SystemMessageTargetIncorrect)
	h.second.Send(encodeTradeRequest(0x7fff0000))
	assertSilent(t, h.second, "user-level requester naming an unknown id")
}
