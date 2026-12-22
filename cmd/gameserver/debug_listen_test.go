package main

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/fx/fxtest"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestDebugAddrBeyondLoopbackNeedsFlag: boot fails on a -debug-addr that binds
// beyond loopback unless the second flag allows it.
func TestDebugAddrBeyondLoopbackNeedsFlag(t *testing.T) {
	for _, tc := range []struct {
		paths   app.Paths
		refused bool
	}{
		{app.Paths{}, false},
		{app.Paths{DebugAddr: "127.0.0.1:0"}, false},
		{app.Paths{DebugAddr: ":0"}, true},
		{app.Paths{DebugAddr: ":0", DebugAllowNonLoopback: true}, false},
	} {
		lc := fxtest.NewLifecycle(t)
		startDebugHTTP(lc, tc.paths, nil, &app.ClientBans{}, nil, zerolog.Nop())
		err := lc.Start(context.Background())
		if (err != nil) != tc.refused {
			t.Errorf("start with %+v: error = %v, refused want %t", tc.paths, err, tc.refused)
		}
		if err := lc.Stop(context.Background()); err != nil {
			t.Errorf("stop with %+v: %v", tc.paths, err)
		}
	}
}
