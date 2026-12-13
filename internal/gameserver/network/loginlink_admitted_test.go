package network

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/link"
)

// An account counts as admitted on the link only when the login server's
// approval reaches a waiting client: no logout follows an approval nobody
// takes, so recording it would outlive the login server's own admission.
func TestOnlyApprovalTakenByAClientAdmitsTheAccount(t *testing.T) {
	t.Parallel()
	addr, servers, sessions := newTestLoginServer(t, false)
	servers.Register(1, testHexID)

	v := newSessionValidator(0)
	var l *LoginLink
	ready := make(chan struct{})
	answer := PlayerAuthAnswers(v, func() *LoginLink { <-ready; return l }, zerolog.Nop())
	handled := make(chan bool, 1)
	handlers := LoginLinkHandlers{PlayerAuthResponse: func(account string, ok bool) {
		answer(account, ok)
		handled <- ok
	}}

	l, err := DialLoginLink(context.Background(), addr,
		LoginServerAuth{ServerID: 1, HexID: testHexID, HostName: "*", Port: 7777, MaxPlayers: 300}, handlers, zerolog.Nop())
	if err != nil {
		t.Fatalf("DialLoginLink: %v", err)
	}
	defer l.Close()
	close(ready)

	approve := func(account string) {
		t.Helper()
		key := link.SessionKey{PlayKey1: 1, PlayKey2: 2, LoginKey1: 3, LoginKey2: 4}
		sessions.Put(account, key, 1)
		if err := l.SendPlayerAuthRequest(link.PlayerAuthRequest{Account: account, SessionKey: key}); err != nil {
			t.Fatalf("SendPlayerAuthRequest(%s): %v", account, err)
		}
		select {
		case ok := <-handled:
			if !ok {
				t.Fatalf("login server refused %s", account)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no answer for %s", account)
		}
	}

	approve("gone")
	if l.Admitted("gone") {
		t.Error("an approval no client waited on admitted the account")
	}

	waiting := queuedRequest(t, v, "here", nil)
	approve("here")
	expectAnswer(t, waiting, true, "waiting client")
	if !l.Admitted("HERE") {
		t.Error("an approval a client took did not admit the account")
	}
	if err := l.SendPlayerLogout("Here"); err != nil {
		t.Fatalf("SendPlayerLogout: %v", err)
	}
	if l.Admitted("here") {
		t.Error("the account stayed admitted after its logout")
	}
}
