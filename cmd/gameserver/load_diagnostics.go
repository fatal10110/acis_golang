package main

import (
	"sync/atomic"

	"github.com/rs/zerolog"
)

// loadDiagnostics counts the diagnostics, records logged at warn level or
// above, each boot data loader logs, so boot can report them on one line.
// A loader's records still go to the base logger unchanged.
type loadDiagnostics struct {
	base    zerolog.Logger
	loaders []loaderDiagnostics // in the order loaders were named
}

type loaderDiagnostics struct {
	name  string
	count *atomic.Int64 // loaders may log from their own goroutines
}

func newLoadDiagnostics(base zerolog.Logger) *loadDiagnostics {
	return &loadDiagnostics{base: base}
}

// logger returns the base logger, counting the diagnostics it logs under
// the loader name.
func (d *loadDiagnostics) logger(name string) zerolog.Logger {
	count := new(atomic.Int64)
	d.loaders = append(d.loaders, loaderDiagnostics{name: name, count: count})
	return d.base.Hook(zerolog.HookFunc(func(_ *zerolog.Event, level zerolog.Level, _ string) {
		if level >= zerolog.WarnLevel && level <= zerolog.PanicLevel {
			count.Add(1)
		}
	}))
}

// logSummary logs one line with each loader's diagnostic count and their
// total: at info level when the total is zero, else at warn level.
func (d *loadDiagnostics) logSummary() {
	var total int64
	for _, l := range d.loaders {
		total += l.count.Load()
	}
	ev := d.base.Info()
	if total > 0 {
		ev = d.base.Warn()
	}
	for _, l := range d.loaders {
		ev = ev.Int64(l.name, l.count.Load())
	}
	ev.Int64("total", total).Msg("game data load diagnostics")
}
