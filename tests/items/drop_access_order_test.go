package items

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestDropAccessRefusalOrder pins where the access gate of a drop stands
// (RequestDropItem.java): after the item's own checks and the server's
// discard rule, before the shop-mode and fishing gates. A restricted
// character asking for a zero count, or dropping with discards off, is told
// the item cannot be discarded; one running a store or fishing is told it is
// not authorized.
func TestDropAccessRefusalOrder(t *testing.T) {
	t.Parallel()
	t.Run("item checks first", func(t *testing.T) {
		t.Parallel()
		srv, objID, adena := bootDropper(t, testGMAccessLevel)
		assertDropRefused(t, srv, srv.Client, objID, adena, 0, spawnX, serverpackets.SystemMessageCannotDiscardThisItem)
	})
	t.Run("discard rule first", func(t *testing.T) {
		t.Parallel()
		srv, objID, adena := bootDropper(t, testGMAccessLevel, gameservertest.WithDiscardItemDisabled())
		assertDropRefused(t, srv, srv.Client, objID, adena, 40, spawnX, serverpackets.SystemMessageCannotDiscardThisItem)
	})
	t.Run("before shop mode and fishing", func(t *testing.T) {
		t.Parallel()
		srv, objID, adena := bootDropper(t, testGMAccessLevel)
		srv.SetPlayerOperating(t, objID, true)
		srv.SetPlayerFishing(t, objID, true)
		assertDropRefused(t, srv, srv.Client, objID, adena, 40, spawnX, serverpackets.SystemMessageNotAuthorizedToDoThat)
	})
}
