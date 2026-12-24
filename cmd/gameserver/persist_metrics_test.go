package main

import (
	"context"
	"encoding/json"
	"errors"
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
		persist.RetryWrite(worker, 1, zerolog.Nop(), "write", func(context.Context) error {
			return errors.New("database down")
		})
		close(release)
		lc.RequireStop()
		// Three attempts in place and a last one at the close. The counts are
		// the current worker's, so they start over with each one.
		want := `{"queued":0,"held":0,"oldestWait":0,"failed":4,"lost":1}`
		if got := expvar.Get("persist").String(); got != want {
			t.Errorf("persist after the drain = %s, want %s", got, want)
		}
	}
}
