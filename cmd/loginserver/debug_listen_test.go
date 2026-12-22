package main

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/fx/fxtest"
)

// TestDebugAddrBeyondLoopbackNeedsFlag: boot fails on a -debug-addr that binds
// beyond loopback unless the second flag allows it.
func TestDebugAddrBeyondLoopbackNeedsFlag(t *testing.T) {
	for _, tc := range []struct {
		paths   loginServerPaths
		refused bool
	}{
		{loginServerPaths{}, false},
		{loginServerPaths{DebugAddr: "127.0.0.1:0"}, false},
		{loginServerPaths{DebugAddr: ":0"}, true},
		{loginServerPaths{DebugAddr: ":0", DebugAllowNonLoopback: true}, false},
	} {
		lc := fxtest.NewLifecycle(t)
		startDebugHTTP(lc, tc.paths, nil, nil, zerolog.Nop())
		err := lc.Start(context.Background())
		if (err != nil) != tc.refused {
			t.Errorf("start with %+v: error = %v, refused want %t", tc.paths, err, tc.refused)
		}
		if err := lc.Stop(context.Background()); err != nil {
			t.Errorf("stop with %+v: %v", tc.paths, err)
		}
	}
}
