package admin

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// mayBeRefused ends the answer to an access level request the login server
// applies only if it trusts this game server.
const mayBeRefused = " The login server applies it only if it lets this server change that account."

// TestAdminBanOfflineAccountFromTrustedServer: a login server that trusts
// this game server applies //ban account and //unban account to an offline
// account, and the ban to a player the login server never admitted on this
// link (#5480).
func TestAdminBanOfflineAccountFromTrustedServer(t *testing.T) {
	t.Parallel()
	srv, _ := bootAdmin(t, adminLevel, gameservertest.WithTrustedGameServer())
	gm := srv.Client
	enterWorld(t, gm)
	user, _ := addPlayer(t, srv, "player2", "Player", userLevel)
	drain(t, gm)
	seedAccount(t, srv, "player2")
	seedAccount(t, srv, "offline")

	assertTexts(t, exchange(t, gm, encodeBuildCmd("ban account offline")), "Ban request sent for account offline."+mayBeRefused)
	awaitAccountAccessWrite(t, srv, "offline", bannedAcctLevel)
	assertTexts(t, exchange(t, gm, encodeBuildCmd("unban account offline")), "Unban request sent for account offline."+mayBeRefused)
	awaitAccountAccessWrite(t, srv, "offline", userLevel)

	srv.RelinkLogin(t, srv.Account(), "player2")
	exchange(t, gm, encodeAction(srvObjectID(t, srv, "Player")))
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("ban account"))), "Ban request sent for account player2."+mayBeRefused)
	expectKicked(t, user)
	awaitAccountAccessWrite(t, srv, "player2", bannedAcctLevel)
}

// TestAdminBanAfterLoginRelinkFromUntrustedServer: a login server that does
// not trust this game server admitted no one on a new link, so it refuses a
// ban on a player in the world since before it, and the GM is not told the
// account is banned (#5480).
func TestAdminBanAfterLoginRelinkFromUntrustedServer(t *testing.T) {
	t.Parallel()
	srv, _ := bootAdmin(t, adminLevel)
	gm := srv.Client
	enterWorld(t, gm)
	user, _ := addPlayer(t, srv, "player2", "Player", userLevel)
	drain(t, gm)
	seedAccount(t, srv, "player2")

	srv.RelinkLogin(t, srv.Account(), "player2")
	exchange(t, gm, encodeAction(srvObjectID(t, srv, "Player")))
	assertTexts(t, messages(exchange(t, gm, encodeBuildCmd("ban account"))), "Ban request sent for account player2."+mayBeRefused)
	expectKicked(t, user)
	srv.AwaitConnectionEnded(t, user)
	// The link handles requests in order, so once the logout the kick
	// reports is in, the ban before it was decided.
	srv.AwaitLoginLogout(t, "player2")
	accountAccessLevel(t, srv, "player2", userLevel)
}
