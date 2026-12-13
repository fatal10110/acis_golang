package loginserver

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"

	loginsql "github.com/fatal10110/acis_golang/internal/loginserver/data/sql"
)

// TestChangeAccessLevelByTrustedServer: a server the operator trusts may
// also change the access level of an account no other server holds, offline
// or reported online by itself without an admission (as after a login-server
// restart). It may not change one another server admitted or reports online,
// and a server that is not trusted gains nothing (#5480).
func TestChangeAccessLevelByTrustedServer(t *testing.T) {
	db := newIntegrationDB(t)
	ctx := context.Background()
	accounts := loginsql.NewAccountStore(db)
	for _, login := range []string{"offline1", "offline2", "restart1", "elsewhere1", "elsewhere2", "shared1"} {
		if _, err := accounts.CreateAccount(ctx, login, "hash", time.UnixMilli(1_700_000_000_000)); err != nil {
			t.Fatalf("CreateAccount(%s): %v", login, err)
		}
	}

	var logs syncBuffer
	addr, _, servers, sessions, _ := newTestLinkCommon(t, false, accounts, loginsql.NewGameServerStore(db), func(l *GameServerLink) {
		l.log = zerolog.New(&logs)
		l.TrustGameServers(1)
	})
	servers.Register(1, testHexID)
	servers.Register(2, secondHexID)
	trusted := authGameServer(t, addr, 1, testHexID)
	other := authGameServer(t, addr, 2, secondHexID)

	// elsewhere1 was admitted by server 2, elsewhere2 and shared1 are on its
	// roster only; shared1 is on the trusted server's roster too.
	admitOn(t, other, sessions, 2, "elsewhere1")
	other.sendPlayerInGame("elsewhere2", "shared1")
	trusted.sendPlayerInGame("restart1", "shared1")
	waitUntil(t, "both rosters", func() bool {
		return servers.OnlineAccountCount(1) == 2 && servers.OnlineAccountCount(2) == 2
	})

	other.sendChangeAccessLevel(8, "offline2")
	waitUntil(t, "the untrusted server's change refused", func() bool {
		return ignoredChangeLogged(logs.String(), "offline2")
	})

	// One connection's requests are handled in order, so once the last
	// change is applied the earlier ones were already decided.
	// A name in another case is the same account.
	for _, login := range []string{"Elsewhere1", "elsewhere2", "shared1", "restart1", "Offline1"} {
		trusted.sendChangeAccessLevel(-100, login)
	}
	level := func(login string) int {
		t.Helper()
		got, err := accounts.Account(ctx, login)
		if err != nil {
			t.Fatalf("Account(%s): %v", login, err)
		}
		return got.AccessLevel
	}
	waitUntil(t, "offline1 AccessLevel = -100", func() bool { return level("offline1") == -100 })

	if got := level("restart1"); got != -100 {
		t.Errorf("restart1 AccessLevel = %d, want -100", got)
	}
	for _, login := range []string{"offline2", "elsewhere1", "elsewhere2", "shared1"} {
		if got := level(login); got != 0 {
			t.Errorf("%s AccessLevel = %d, want 0 (request ignored)", login, got)
		}
		if !ignoredChangeLogged(logs.String(), login) {
			t.Errorf("no log for the ignored change of %s; logs:\n%s", login, logs.String())
		}
	}

	// An unban reaches an offline account the same way.
	trusted.sendChangeAccessLevel(0, "offline1")
	waitUntil(t, "offline1 AccessLevel = 0", func() bool { return level("offline1") == 0 })
}
