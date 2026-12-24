package network

import (
	"sync"
	"sync/atomic"

	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// clanBacklog keeps what a player sends its former clan mates behind the
// clan skill changes its own graduation posted to their queues: until a mate's
// queue has run them, every frame the player broadcasts to it is posted
// there too, behind them; from then on frames reach the mate directly again.
// Nothing waits on a mate's queue. The zero value holds nothing back.
type clanBacklog struct {
	// mates is len(waiting), stored under mu: a broadcast reads it first, so
	// one with no backlog, nearly all of them, takes no lock.
	mates atomic.Int32
	mu    sync.Mutex
	// waiting counts, by mate, the tasks posted to it that have not run.
	waiting map[*livePlayer]int
}

// start posts fn to mate's queue; what follow posts for mate runs behind it.
// A mate whose queue takes no more tasks is leaving the world and is told
// nothing.
func (b *clanBacklog) start(mate *livePlayer, fn func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.postLocked(mate, fn)
}

// follow posts fn to mate's queue when tasks b posted there have yet to run.
// It reports false, fn dropped, when none has or the queue is closed.
func (b *clanBacklog) follow(mate *livePlayer, fn func()) bool {
	if b.mates.Load() == 0 {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.waiting[mate] > 0 && b.postLocked(mate, fn)
}

// postLocked posts fn to mate's queue and counts it until it has run. mu is
// held throughout, so tasks are counted in the order they are posted.
func (b *clanBacklog) postLocked(mate *livePlayer, fn func()) bool {
	if !postLive(mate, func() {
		defer b.ran(mate)
		fn()
	}) {
		return false
	}
	if b.waiting == nil {
		b.waiting = make(map[*livePlayer]int)
	}
	b.waiting[mate]++
	b.mates.Store(int32(len(b.waiting)))
	return true
}

func (b *clanBacklog) ran(mate *livePlayer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.waiting[mate]--; b.waiting[mate] == 0 {
		delete(b.waiting, mate)
	}
	b.mates.Store(int32(len(b.waiting)))
}

// backlogReceiver receives one of live's broadcast frames for mate behind
// live's clan backlog, or directly when mate has none.
type backlogReceiver struct {
	live, mate *livePlayer
	// state is set for a frame that shows live to those around it: one that
	// waited is dropped when mate no longer sees live by then, since it
	// would bring live back on mate's screen.
	state *world.State
}

func (r backlogReceiver) frameRejects() *frameRejectReporter { return r.mate.frameRejects() }

func (r backlogReceiver) BroadcastFrame(frame wire.Frame) bool {
	if r.live.clanBacklog.follow(r.mate, func() {
		if r.state != nil && !knownTo(r.state, r.live, r.mate) {
			frame.Release()
			return
		}
		r.mate.SendFrame(frame)
	}) {
		return true
	}
	return r.mate.BroadcastFrame(frame)
}

// knownTo reports whether viewer is among the players who know live.
func knownTo(state *world.State, live, viewer *livePlayer) bool {
	for o := range state.KnownPlayers(live) {
		if o.ObjectID() == viewer.ObjectID() {
			return true
		}
	}
	return false
}

// viewerOf returns o, a player who knows live, as the receiver of a frame
// showing live, behind live's clan backlog; false when o takes no frames.
func (l *GameClientLink) viewerOf(live *livePlayer, o world.Tracked) (frameReceiver, bool) {
	if viewer, ok := o.(*livePlayer); ok && live.clanBacklog.mates.Load() != 0 {
		return backlogReceiver{live: live, mate: viewer, state: l.world}, true
	}
	receiver, ok := o.(frameReceiver)
	return receiver, ok
}
