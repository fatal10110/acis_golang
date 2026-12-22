package loginserver

import "testing"

// TestGameServerLinkDropsSecondAuth sends a second GameServerAuth on a
// registered link, for the same id and for another: the login server closes
// the link without an answer, takes the registered server offline, and
// neither registers nor stores the second id.
func TestGameServerLinkDropsSecondAuth(t *testing.T) {
	for _, tc := range []struct {
		name     string
		secondID byte
	}{
		{"same id", 1},
		{"other id", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeRegistrationStore{}
			addr, _, servers, _, _ := newTestLinkWithRegistrationStore(t, true, nil, store)
			servers.Register(1, testHexID)

			gs := dialGameServer(t, addr)
			gs.handshake()
			gs.sendGameServerAuth(1, false, false, "*", 7777, 300, testHexID)
			if ok, id, _, _ := gs.readAuthResult(); !ok || id != 1 {
				t.Fatalf("readAuthResult() = ok=%v id=%d, want ok=true id=1", ok, id)
			}

			gs.sendGameServerAuth(tc.secondID, false, false, "*", 7777, 300, testHexID)
			gs.expectClosed()

			waitUntil(t, "server 1 offline", func() bool {
				entry, ok := servers.Get(1)
				return ok && !entry.Authed
			})
			if _, ok := servers.Get(2); ok {
				t.Fatal("second auth registered server 2")
			}
			if len(store.created) != 0 {
				t.Fatalf("second auth stored %d registrations, want none", len(store.created))
			}
		})
	}
}
