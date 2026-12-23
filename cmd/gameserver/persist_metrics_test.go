package main

import (
	"encoding/json"
	"expvar"
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/fx/fxtest"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
)

// The persistence lanes are on /debug/vars for whichever worker was built
// last, and building another one does not publish the key a second time.
func TestDebugVarsPublishThePersistLanes(t *testing.T) {
	read := func() persist.Stats {
		t.Helper()
		published := expvar.Get("persist")
		if published == nil {
			t.Fatal("expvar has no persist key")
		}
		var got persist.Stats
		if err := json.Unmarshal([]byte(published.String()), &got); err != nil {
			t.Fatalf("decode persist = %s: %v", published, err)
		}
		return got
	}

	for range 2 {
		lc := fxtest.NewLifecycle(t)
		worker := app.NewPersistWorker(lc, nil, zerolog.Nop())
		lc.RequireStart()

		release := make(chan struct{})
		worker.Enqueue(1, func() { <-release })
		if got := read(); got.Queued != 1 || got.Held != 0 {
			t.Errorf("persist = %+v, want one queued job", got)
		}
		close(release)
		lc.RequireStop()
		if got := read(); got != (persist.Stats{}) {
			t.Errorf("persist after the drain = %+v, want nothing outstanding", got)
		}
	}
}
