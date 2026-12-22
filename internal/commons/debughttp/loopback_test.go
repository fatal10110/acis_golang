package debughttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestListenRefusesNonLoopback(t *testing.T) {
	for _, addr := range []string{
		":0",
		"0.0.0.0:0",
		"[::]:0",
		"203.0.113.5:0",
		"[2001:db8::1]:0",
		"[::ffff:203.0.113.5]:0",
	} {
		srv, err := Listen(addr, false)
		if err == nil || !strings.Contains(err.Error(), "-"+AllowNonLoopbackFlag) {
			t.Errorf("Listen(%q) error = %v, want a refusal naming the flag", addr, err)
		}
		if srv != nil {
			_ = Shutdown(context.Background(), srv)
			t.Errorf("Listen(%q) returned a server", addr)
		}
	}
}

func TestListenAcceptsLoopback(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:0", "[::1]:0", "localhost:0", "[::ffff:127.0.0.1]:0"} {
		srv, err := Listen(addr, false)
		if err != nil {
			t.Errorf("Listen(%q): %v", addr, err)
			continue
		}
		_ = Shutdown(context.Background(), srv)
	}
}

// With the flag the wide bind works, and the ban API still answers only
// loopback peers.
func TestListenAllowNonLoopback(t *testing.T) {
	api := BanHandler("login", nil, zerolog.Nop())
	for _, addr := range []string{":0", "0.0.0.0:0"} {
		srv, err := Listen(addr, true, Route{Path: BansPath, Handler: api})
		if err != nil {
			t.Fatalf("Listen(%q): %v", addr, err)
		}
		t.Cleanup(func() { _ = Shutdown(context.Background(), srv) })

		req := httptest.NewRequest(http.MethodGet, BansPath, nil)
		req.RemoteAddr = "203.0.113.5:40000"
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("ban API on %q answered a non-loopback peer %d, want 403", addr, rec.Code)
		}
	}
}

// A name is loopback only when every address it resolves to is, and the
// listener is given one of those addresses rather than the name.
func TestLoopbackAddrResolvesNames(t *testing.T) {
	v4 := netip.MustParseAddr("127.0.0.1")
	v6 := netip.MustParseAddr("::1")
	public := netip.MustParseAddr("192.0.2.10")
	for _, tc := range []struct {
		name string
		ips  []netip.Addr
		err  error
		want string // empty means refused
	}{
		{name: "both loopbacks take IPv4", ips: []netip.Addr{v6, v4}, want: "127.0.0.1:6060"},
		{name: "IPv6 loopback only", ips: []netip.Addr{v6}, want: "[::1]:6060"},
		{name: "public address", ips: []netip.Addr{public}},
		{name: "loopback and public", ips: []netip.Addr{v4, public}},
		{name: "no address"},
		{name: "lookup fails", err: errors.New("no such host")},
	} {
		got, err := loopbackAddr("debug.example:6060", func(context.Context, string, string) ([]netip.Addr, error) {
			return tc.ips, tc.err
		})
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("%s: loopbackAddr = %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}
