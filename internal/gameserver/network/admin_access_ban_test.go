package network

import (
	"context"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/linkpeer"
)

// TestAdminBanAccountOfLeavingPlayerReachesLogin pins that //ban account on
// a player already leaving the world still sends the ban to the login
// server: the target's queue is closed by then, so a request posted there
// would be dropped while the GM is told the account is banned.
func TestAdminBanAccountOfLeavingPlayerReachesLogin(t *testing.T) {
	peer := linkpeer.Start(t, 1, "Bartz")
	loginLink, err := loginlink.Dial(context.Background(), peer.Addr(), loginlink.Auth{ServerID: 1, HostName: "*", Port: 7777, MaxPlayers: 300},
		loginlink.Handlers{}, zerolog.Nop())
	if err != nil {
		t.Fatalf("loginlink.Dial: %v", err)
	}
	t.Cleanup(func() { _ = loginLink.Close() })
	if first := peer.Next(t); first[0] != link.OpcodeServerStatus {
		t.Fatalf("first frame opcode = %#x, want ServerStatus", first[0])
	}

	state := world.New()
	gmCap := &testsupport.FrameCapture{}
	gm := newTestLivePlayer(t, 1, gmCap)
	gm.SetName("Admin")
	target := newTestLivePlayer(t, 2, &testsupport.FrameCapture{})
	target.SetName("Leaver")
	target.Character.AccountName = "leaveracct"
	state.Spawn(target, 100, 0, 0, 0)
	state.AddPlayer(target)
	// Detach has begun: the target is still found by name, but its queue
	// refuses new tasks.
	target.Queue().Close()

	l := newBareGameClientLink(t, GameClientLinkConfig{World: state, Log: zerolog.Nop(), LoginLink: func() LoginLink { return loginLink }})
	l.adminBan(gm, "admin_ban account Leaver")

	req, err := link.DecodeChangeAccessLevel(peer.Next(t))
	if err != nil {
		t.Fatalf("decode login frame: %v", err)
	}
	if req.Account != "leaveracct" || req.Level != accountBannedLevel {
		t.Fatalf("login server got %+v, want account leaveracct level %d", req, accountBannedLevel)
	}
}
