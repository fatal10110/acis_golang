package app

import (
	"context"
	"time"

	"go.uber.org/fx"
)

// BootTimeout bounds constructor-time database I/O: the reachability ping,
// the object id scan, the ground-item restore and the spawn-state load. These
// run inside fx.New's constructor graph, before fx.StartTimeout applies and
// before Run installs signal handling, so without a deadline a stuck database
// hangs the process with no way to interrupt it. The object id allocator
// alone runs six full-table scans plus dozens of orphan-cleanup DELETEs
// against unindexed owner columns, so the budget is minutes rather than
// seconds: generous enough that only a genuinely hung database trips it, not
// a large but healthy one.
const BootTimeout = 5 * time.Minute

// BootContext is the constructor-time I/O deadline. Named so fx cannot inject
// it into an unrelated context.Context parameter.
type BootContext struct{ context.Context }

// NewBootContext returns the boot deadline, cancelled when the app stops.
func NewBootContext(lc fx.Lifecycle) BootContext {
	ctx, cancel := context.WithTimeout(context.Background(), BootTimeout)
	lc.Append(fx.Hook{OnStop: func(context.Context) error {
		cancel()
		return nil
	}})
	return BootContext{ctx}
}
