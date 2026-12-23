package network

import (
	"bytes"
	"context"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/internal/testsupport/linkpeer"
)

// TestPlayerAuthApprovalReportsAccountInGameBeforeReleasingClient answers an
// approval for a client still waiting: the login server is told the account
// is in game, as the reference's PlayerInGame, and the client is released with
// its approval. A rejection reports nothing and releases the
// client with a refusal.
func TestPlayerAuthApprovalReportsAccountInGameBeforeReleasingClient(t *testing.T) {
	t.Parallel()
	peer := linkpeer.Start(t, 1, "Bartz")
	l, err := loginlink.Dial(context.Background(), peer.Addr(), loginlink.Auth{ServerID: 1, HostName: "*", Port: 7777, MaxPlayers: 300},
		loginlink.Handlers{}, zerolog.Nop())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer l.Close()
	if first := peer.Next(t); first[0] != link.OpcodeServerStatus {
		t.Fatalf("first frame opcode = %#x, want ServerStatus", first[0])
	}

	v := newSessionValidator(0)
	answer := PlayerAuthAnswers(v, func() LoginLink { return l }, zerolog.Nop())

	rejected := queuedRequest(t, v, "carol", nil)
	answer("carol", false)
	expectAnswer(t, rejected, false, "rejected client")

	approved := queuedRequest(t, v, "carol", nil)
	answer("carol", true)
	expectAnswer(t, approved, true, "approved client")

	// The rejection sent nothing: the first frame after the status is the
	// approval's PlayerInGame, byte for byte the reference's.
	const rosterLen = 1 + 2 + len("carol")*2 + 2
	got := peer.Next(t)
	want := linkpeer.ReferencePayload(t, "../../link/testdata/link.golden", "playeringame", "carol")
	if len(got) != len(want) || !bytes.Equal(got[:rosterLen], want[:rosterLen]) {
		t.Fatalf("frame after the approval = %x, want the reference's PlayerInGame %x", got, want)
	}
}
