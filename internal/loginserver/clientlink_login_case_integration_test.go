package loginserver

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/loginserver/model"
)

// The name the client sends is folded before any lookup: a login typed in
// another case reaches the stored account and its session, and creates no
// second account.
func TestClientLinkLoginFoldsNameCase(t *testing.T) {
	accounts := newFakeAccountStore(model.NewAccount("player1", mustHashPassword(t, "s3cret"), 0, 1))
	addr, l, _, sessions, _ := newTestClientLink(t, accounts, true)
	c := dialLoginClient(t, addr)

	c.login(l, "PlaYer1", "s3cret")

	if _, ok := sessions.Get("player1"); !ok {
		t.Fatal("expected the session to be stored under the folded name")
	}
	if n := accounts.creations(); n != 0 {
		t.Fatalf("accounts created = %d, want 0", n)
	}
}
