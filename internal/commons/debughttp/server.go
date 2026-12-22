// Package debughttp serves optional pprof and expvar endpoints, and the
// operator APIs mounted on them, for a running gameserver or loginserver
// process.
package debughttp

import (
	"context"
	"expvar"
	"fmt"
	"net"
	"net/http"
	_ "net/http/pprof"
	"net/netip"
	"sync/atomic"
	"time"
)

func init() {
	expvar.Publish("players-online", expvar.Func(func() any {
		f, _ := playersOnlineFn.Load().(func() int)
		if f == nil {
			return 0
		}
		return f()
	}))
}

var playersOnlineFn atomic.Value

// SetPlayersOnlineFunc supplies the live player count published as
// players-online. The login server leaves this unset, so the value stays 0.
func SetPlayersOnlineFunc(f func() int) {
	playersOnlineFn.Store(f)
}

// Route mounts Handler on Path and every path below it.
type Route struct {
	Path    string
	Handler http.Handler
}

// AllowNonLoopbackFlag names the command-line flag, the same on both
// servers, that lets the debug listener bind beyond loopback.
const AllowNonLoopbackFlag = "debug-allow-non-loopback"

// Listen serves pprof and expvar on addr, and each route on its path and
// below. An empty addr is a no-op. pprof and expvar answer any peer, so
// unless allowNonLoopback is set, addr must name loopback only.
func Listen(addr string, allowNonLoopback bool, routes ...Route) (*http.Server, error) {
	if addr == "" {
		return nil, nil
	}
	if !allowNonLoopback {
		var err error
		if addr, err = loopbackAddr(addr, net.DefaultResolver.LookupNetIP); err != nil {
			return nil, err
		}
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	srv := &http.Server{Handler: mux(routes), ReadHeaderTimeout: 5 * time.Second}
	// Serve returns http.ErrServerClosed after Shutdown; the debug listener
	// is best-effort and has no caller to report a failure to.
	go func() { _ = srv.Serve(ln) }()
	return srv, nil
}

// loopbackAddr returns addr with its host replaced by one of the loopback
// addresses it names, so the listener binds exactly what was checked. It
// fails when the host is empty, which binds every interface, or names any
// address that is not loopback.
func loopbackAddr(addr string, lookup func(ctx context.Context, network, host string) ([]netip.Addr, error)) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	refused := fmt.Errorf("host %q is not loopback only; pass -%s to bind it anyway", host, AllowNonLoopbackFlag)
	if host == "" {
		return "", refused
	}
	ips, err := lookup(context.Background(), "ip", host)
	if err != nil {
		return "", fmt.Errorf("resolve host %q: %w", host, err)
	}
	var bind netip.Addr
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsLoopback() {
			return "", refused
		}
		// IPv4 first, as net.Listen picks among a name's addresses.
		if !bind.IsValid() || (ip.Is4() && !bind.Is4()) {
			bind = ip
		}
	}
	if !bind.IsValid() {
		return "", refused
	}
	return net.JoinHostPort(bind.String(), port), nil
}

// mux is the debug listener's handler: each route on its path and below,
// and http.DefaultServeMux, which holds pprof and expvar, for everything
// else.
func mux(routes []Route) http.Handler {
	if len(routes) == 0 {
		return http.DefaultServeMux
	}
	m := http.NewServeMux()
	m.Handle("/", http.DefaultServeMux)
	for _, r := range routes {
		m.Handle(r.Path, r.Handler)
		m.Handle(r.Path+"/", r.Handler)
	}
	return m
}

// Shutdown stops srv when non-nil.
func Shutdown(ctx context.Context, srv *http.Server) error {
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}
