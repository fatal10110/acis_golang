// Package linkserver runs the real login server's game server link acceptor
// for a test, so a link under test completes its handshake against the login
// server instead of hand-rolled wire bytes.
package linkserver

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/loginserver"
	"github.com/fatal10110/acis_golang/internal/loginserver/data/manager"
)

// HexID is a registration key for a test's game server. Nothing here is
// backed by a database, so a test pre-registers its server id under it, as
// a prior boot's load would.
var HexID = []byte{0x01, 0x02, 0x03, 0x04}

// Start serves the acceptor on an ephemeral port until the test ends and
// returns its address, server registry and session store.
func Start(t testing.TB, allowNewServers bool) (addr string, servers *manager.ServerRegistry, sessions *manager.SessionStore) {
	t.Helper()
	return StartWith(t, allowNewServers, nil, nil)
}

// StartWith is Start behind flood (none when nil), serving on the listener
// wrap returns for the bound one (the bound one itself when wrap is nil).
func StartWith(t testing.TB, allowNewServers bool, flood *netutil.FloodGuard, wrap func(net.Listener) net.Listener) (addr string, servers *manager.ServerRegistry, sessions *manager.SessionStore) {
	t.Helper()

	dir := t.TempDir()
	namesPath := filepath.Join(dir, "serverNames.xml")
	if err := os.WriteFile(namesPath, []byte(`<?xml version='1.0'?><list>
		<server id="1" name="Bartz" />
		<server id="2" name="Sieghardt" />
	</list>`), 0o644); err != nil {
		t.Fatalf("write serverNames.xml: %v", err)
	}
	names, err := manager.LoadServerNames(namesPath)
	if err != nil {
		t.Fatalf("LoadServerNames: %v", err)
	}

	keys, err := manager.NewRSAKeyPool()
	if err != nil {
		t.Fatalf("NewRSAKeyPool: %v", err)
	}

	servers = manager.NewServerRegistry()
	sessions = manager.NewSessionStore()
	bans := manager.NewIPBanList(zerolog.Nop())

	gsLink := loginserver.NewGameServerLink(servers, names, keys, sessions, bans, nil, nil, allowNewServers, flood, loginserver.NewLinkRoster(), zerolog.Nop())

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	served := ln
	if wrap != nil {
		served = wrap(ln)
	}
	go func() { _ = gsLink.Serve(ctx, served) }()

	return ln.Addr().String(), servers, sessions
}
