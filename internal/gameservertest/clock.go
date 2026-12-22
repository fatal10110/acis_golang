package gameservertest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// Advance lets d pass for the actor queues. On the inline executor it first
// lets the server catch up (see catchUp), then moves the Inline clock by d
// and runs every timer and task that comes due, without waiting; on the
// real pool it sleeps for d, except that a suite's pool pass skips the rest
// of the test when d is longer than maxWallAdvance (a test WithRealPool
// pins has no inline pass, so it still sleeps). Either way the tasks posted
// by then have run when it returns, those of a timer set for the instant the
// span ends included: the real pool waits for the timers that came due
// during the sleep to post before it settles.
func (s *Server) Advance(tb testing.TB, d time.Duration) {
	tb.Helper()
	if s.queues.advance != nil {
		if err := s.catchUp(); err != nil {
			tb.Fatal(err)
		}
		s.queues.advance(d)
	} else {
		if d > maxWallAdvance && s.queues.passOfSuite {
			tb.Skipf("waiting %v on the wall clock; the driven clock covers the rest", d)
		}
		time.Sleep(d)
		end := time.Now()
		if err := s.queues.awaitDueTimers(end); err != nil {
			tb.Fatal(err)
		}
	}
	s.Settle(tb)
}

// AdvanceWithEffects is Advance with the production one-second effect sweep
// running as time passes: it lets d pass in pieces that end on every whole
// second of the time passed through here and ticks every live effect list
// (TickEffects) after each whole second, so a buff, stun or damage-over-time
// effect lands, ticks and expires on the same clock the timers run on, once
// per elapsed second however the span is cut (the part of a second left over
// counts toward the next call). A span a suite's pool pass would skip (see
// Advance) is handed to Advance whole, so it is skipped there too. The
// server's effect ticker is not otherwise running (WithProductionTickers
// starts it).
func (s *Server) AdvanceWithEffects(tb testing.TB, d time.Duration) {
	tb.Helper()
	if !s.DrivesClock() && d > maxWallAdvance && s.queues.passOfSuite {
		s.Advance(tb, d)
		return
	}
	for d > 0 {
		step := min(d, time.Second-s.effectRest)
		s.Advance(tb, step)
		d -= step
		s.effectRest += step
		if s.effectRest == time.Second {
			s.effectRest = 0
			s.TickEffects()
		}
	}
}

// maxWallAdvance is the longest single Advance a real-pool run sleeps out.
// The real pool is there for real interleavings; a long timer's exact timing
// is pinned on the driven clock, where waiting it out costs nothing.
const maxWallAdvance = 30 * time.Second

// DrivesClock reports whether the test moves the actor queues' clock (the
// inline executor) rather than the wall clock doing it (the real pool).
func (s *Server) DrivesClock() bool { return s.queues.advance != nil }

// postureDelay is how long a sit-down or stand-up transition lasts.
const postureDelay = 2500 * time.Millisecond

// SettlePosture lets the sit-down or stand-up the player objID just started
// run out: it advances the transition's length, then waits until the
// transition has ended. On the wall clock the transition's timer can fire a
// few milliseconds after that length, timed from the ChangeWaitType reply.
func (s *Server) SettlePosture(tb testing.TB, objID int32) {
	tb.Helper()
	s.Advance(tb, postureDelay)
	c := s.onlineCharacter(tb, objID)
	s.AdvanceUntil(tb, "posture transition end", func() bool { return !c.SittingNow() && !c.StandingNow() })
}

// SettlePickup lets the brief paralysis a pickup by the player objID started
// run out, so the player can act again.
func (s *Server) SettlePickup(tb testing.TB, objID int32) {
	tb.Helper()
	s.Settle(tb)
	c := s.onlineCharacter(tb, objID)
	s.AdvanceUntil(tb, "pickup paralysis end", func() bool { return !c.Paralyzed() })
}

// advanceStep is how far AdvanceUntil moves the clock between checks, and
// advanceLimit how far it goes before giving up.
const (
	advanceStep  = 10 * time.Millisecond
	advanceLimit = 10 * time.Second
)

// AdvanceUntil lets time pass in small steps until cond holds, failing the
// test once advanceLimit has passed without it. On a driven clock the steps
// take no wall time, and cond sees every client frame handled and every
// persistence job on a lane the test does not hold run before each step.
func (s *Server) AdvanceUntil(tb testing.TB, what string, cond func() bool) {
	tb.Helper()
	for passed := time.Duration(0); !cond(); passed += advanceStep {
		if passed >= advanceLimit {
			tb.Fatalf("%s not observed within %v", what, advanceLimit)
		}
		s.Advance(tb, advanceStep)
	}
}

// traffic counts the frames crossing each server connection, keyed by the
// client's address, so a driven clock can tell when the server has caught
// up with every client and whether a frame is on its way to one.
type traffic struct {
	mu      sync.Mutex
	conns   map[string]*connTraffic
	clients []*testsupport.ScriptedClient
}

type connTraffic struct {
	waits atomic.Int64 // reads started: frames fully handled + 1
	sent  atomic.Int64 // frames queued to the client
	done  atomic.Bool  // the connection's handler returned
	// closing is set once ServerClose is queued to the client: the socket
	// closes right behind it, though the handler may run on (it can wait on a
	// timer), so only the connection's own stop tells the close is on the wire.
	closing atomic.Bool
	stopped <-chan struct{}
	// expiresAt is the sent count that ends the wait of a read loop whose
	// deadline had already run out when it began waiting; zero while none did.
	expiresAt atomic.Int64
	// parked holds the owners whose saves the handler is waiting for (empty:
	// every owner), nil while it is not waiting.
	parked atomic.Pointer[[]int32]
}

// track starts counting conn's frames; sent takes each payload queued to the
// client and the returned done func marks the connection closed.
func (t *traffic) track(conn *network.Conn) (sent func(payload []byte), done func()) {
	ct := &connTraffic{stopped: conn.Stopped()}
	t.mu.Lock()
	if t.conns == nil {
		t.conns = make(map[string]*connTraffic)
	}
	t.conns[conn.RemoteAddr().String()] = ct
	t.mu.Unlock()
	conn.ObserveReads(func(timeout time.Duration) {
		// A wait that expires at once is not a read loop idling for a frame:
		// it ends its connection next, so it counts as caught up only once
		// the frame it queues on the way out (ServerClose) is queued.
		if timeout == expiredReadTimeout {
			ct.expiresAt.Store(ct.sent.Load() + 1)
			return
		}
		ct.waits.Add(1)
	})
	conn.ObservePersistWaits(func(owners []int32) func() {
		owners = append([]int32{}, owners...)
		ct.parked.Store(&owners)
		return func() { ct.parked.Store(nil) }
	})
	return func(payload []byte) {
		if len(payload) > 0 && payload[0] == serverpackets.OpcodeServerClose {
			ct.closing.Store(true)
		}
		ct.sent.Add(1)
	}, func() { ct.done.Store(true) }
}

// caughtUp reports whether ct's read loop has handled every frame c wrote and
// waits for the next, or, when that wait expires at once, has queued the frame
// it ends the connection with.
func (ct *connTraffic) caughtUp(c *testsupport.ScriptedClient) bool {
	if n := ct.expiresAt.Load(); n != 0 {
		return ct.sent.Load() >= n
	}
	return ct.waits.Load()-1 == c.Sent()
}

func (t *traffic) conn(addr net.Addr) *connTraffic {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.conns[addr.String()]
}

// addClient registers a harness client. On a driven clock its reads wait by
// moving the clock. On the wall clock (the real pool) its RequestGameStart and
// EnterWorld return only once the server has handled them; see
// awaitLoginStep.
func (s *Server) addClient(c *testsupport.ScriptedClient) {
	s.traffic.mu.Lock()
	s.traffic.clients = append(s.traffic.clients, c)
	s.traffic.mu.Unlock()
	c.SetQueued(func() (int64, error) { return s.queuedTo(c, true) })
	if s.queues.advance != nil {
		c.SetAwait(func(d time.Duration) bool { return s.awaitFrame(c, d) }, s.queues.inline.Now)
		return
	}
	c.SetAfterSend(func(payload []byte) {
		if len(payload) > 0 && (payload[0] == clientpackets.OpcodeRequestGameStart || payload[0] == clientpackets.OpcodeEnterWorld) {
			s.awaitLoginStep(c)
		}
	})
}

// loginStepTimeout bounds the wall time awaitLoginStep waits. The selection
// loads the character from the shared database and the login runs on the
// player's actor queue, and a machine running every suite at once can hold
// either back; giving up only hands the wait to the reads, so the bound is
// generous.
const loginStepTimeout = 30 * time.Second

// awaitLoginStep waits until the server has handled the RequestGameStart or
// EnterWorld c just sent. RequestGameStart loads the whole character from the
// database before it replies, which on a loaded machine outlasts a test
// body's 5s read. EnterWorld spawns the player and queues its whole burst on
// the player's actor queue while the connection waits, so on the wall clock
// a suite reading "until quiet" right after it can stop before the spawn or
// the burst, and then find no player in sight or read the burst late. On a
// driven clock every read already waits for the server to catch up, and the
// login runs on an actor queue only the clock moves, so this wait is for the
// wall clock alone. It also returns once the connection closed or the handler
// waits on a persistence lane the test holds, at once while the test locks a
// table (LockTable) it may read or a selection hold (WithSelectionHold) runs,
// and gives up quietly after loginStepTimeout, leaving the reads to report.
func (s *Server) awaitLoginStep(c *testsupport.ScriptedClient) {
	deadline := time.Now().Add(loginStepTimeout)
	for time.Now().Before(deadline) {
		ct := s.traffic.conn(c.LocalAddr())
		if ct != nil && (ct.done.Load() || ct.waits.Load()-1 >= c.Sent() || s.parkedOnHeldLane(ct)) ||
			s.lockedTables.Load() > 0 || s.selectionHolds.Load() > 0 {
			return
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// catchUpTimeout bounds the wall time the server may take to handle frames
// a client already wrote, and the persistence lanes to run their jobs. It
// only stops a server that will never catch up from hanging the test: a
// frame is handled in milliseconds, but a machine running every suite at
// once can hold the process back for seconds, so, like loginStepTimeout,
// the bound is generous.
const catchUpTimeout = 30 * time.Second

// catchUp waits until the server has handled every frame a client wrote,
// the actor queues have run everything posted and the persistence lanes the
// test does not hold have run their jobs, so nothing but the clock can start
// more work.
func (s *Server) catchUp() error {
	if err := s.awaitHandled(); err != nil {
		return err
	}
	s.queues.advance(0)
	// Database work takes no time on a driven clock: whatever the tasks
	// handed the persistence lanes lands, and its continuations run, before
	// the clock may move. A lane a test holds stays stalled.
	if err := s.flushUnheldLanes(); err != nil {
		return err
	}
	s.queues.advance(0)
	return nil
}

// awaitHandled waits until the server has handled every frame a client
// already wrote, or its connection closed, or its handler is parked on a
// lane the test holds.
func (s *Server) awaitHandled() error {
	deadline := time.Now().Add(catchUpTimeout)
	for !s.handledAll() {
		if time.Now().After(deadline) {
			return errBehind
		}
		time.Sleep(50 * time.Microsecond)
	}
	return nil
}

// parkedOnHeldLane reports whether ct's handler is waiting for saves on a
// lane the test holds: it cannot finish until the test releases the lane, so
// the clock may move meanwhile, as a slow database round trip lets time pass.
func (s *Server) parkedOnHeldLane(ct *connTraffic) bool {
	owners := ct.parked.Load()
	if owners == nil {
		return false
	}
	for lane := range s.heldLanes {
		if s.heldLanes[lane].Load() == 0 {
			continue
		}
		if len(*owners) == 0 {
			return true
		}
		for _, id := range *owners {
			if int(persist.LaneIndex(id)) == lane {
				return true
			}
		}
	}
	return false
}

func (s *Server) flushUnheldLanes() error {
	// One owner id per unheld lane: Flush takes owners, not lanes.
	// The game-wide services' lane serves persist.ServiceOwner alone, so it
	// is named; the other lanes are found by probing ids from 0.
	var owners []int32
	var seen [persist.Lanes]bool
	found := 0
	visit := func(id int32) {
		lane := persist.LaneIndex(id)
		if seen[lane] {
			return
		}
		seen[lane] = true
		found++
		if s.heldLanes[lane].Load() == 0 {
			owners = append(owners, id)
		}
	}
	visit(persist.ServiceOwner)
	for id := int32(0); found < persist.Lanes; id++ {
		visit(id)
	}
	if len(owners) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), catchUpTimeout)
	defer cancel()
	return s.persist.Flush(ctx, owners...)
}

var errBehind = fmt.Errorf("server did not handle every client frame within %v", catchUpTimeout)

func (s *Server) handledAll() bool {
	s.traffic.mu.Lock()
	clients := append([]*testsupport.ScriptedClient(nil), s.traffic.clients...)
	s.traffic.mu.Unlock()
	for _, c := range clients {
		ct := s.traffic.conn(c.LocalAddr())
		if ct == nil {
			return false // accepted but not yet tracked
		}
		if !ct.done.Load() && !ct.caughtUp(c) && !s.parkedOnHeldLane(ct) {
			return false
		}
	}
	return true
}

// awaitFrame lets up to d pass on the driven clock, a timer deadline at a
// time, until a frame is on its way to c or its connection closed.
func (s *Server) awaitFrame(c *testsupport.ScriptedClient, d time.Duration) bool {
	inline := s.queues.inline
	end := inline.Now().Add(d)
	for {
		if err := s.catchUp(); err != nil {
			return true // let the read itself time out and report
		}
		if ct := s.traffic.conn(c.LocalAddr()); ct != nil {
			if ct.done.Load() || ct.sent.Load() > c.Received() {
				return true
			}
			// ServerClose is read and the socket is about to close: letting
			// the clock run now would time the read out before the close
			// reaches the client, so wait for the close in wall time (it does
			// not depend on the clock).
			if ct.closing.Load() {
				select {
				case <-ct.stopped:
				case <-time.After(catchUpTimeout):
				}
				return true
			}
		}
		now := inline.Now()
		if !now.Before(end) {
			return false
		}
		step := end.Sub(now)
		if next, ok := inline.NextTimer(); ok && next.Sub(now) < step {
			step = max(next.Sub(now), 0)
		}
		s.queues.advance(step)
	}
}

// ReadQueued returns every frame the server has queued to c that c has not
// read yet, once the server has handled what c sent (see Settle). It lets no
// time pass on a driven clock, so no timer comes due meanwhile, and on the
// wall clock it does not stop at a quiet spell: a frame already queued is
// read however long the machine takes to deliver it. c.ReadQueued does the
// same, failing c's test instead of tb.
func (s *Server) ReadQueued(tb testing.TB, c *testsupport.ScriptedClient) [][]byte {
	tb.Helper()
	return s.readQueued(tb, c, true)
}

// ReadHandled is ReadQueued without the wait on the actor queues (see
// AwaitHandled): a test holding an actor's queue uses it to read what the
// requests it sent were answered.
func (s *Server) ReadHandled(tb testing.TB, c *testsupport.ScriptedClient) [][]byte {
	tb.Helper()
	return s.readQueued(tb, c, false)
}

func (s *Server) readQueued(tb testing.TB, c *testsupport.ScriptedClient, settle bool) [][]byte {
	tb.Helper()
	queued, err := s.queuedTo(c, settle)
	if err != nil {
		tb.Fatalf("ReadQueued: %v", err)
	}
	var frames [][]byte
	for c.Received() < queued {
		frames = append(frames, c.Read())
	}
	return frames
}

// queuedTo waits until the server has handled every frame a client wrote
// and, with settle, until the actor queues have run what was posted to them,
// then returns how many frames the server has queued to c.
func (s *Server) queuedTo(c *testsupport.ScriptedClient, settle bool) (int64, error) {
	if err := s.awaitHandled(); err != nil {
		return 0, err
	}
	if settle {
		if err := s.queues.settle(); err != nil {
			return 0, err
		}
	}
	ct := s.traffic.conn(c.LocalAddr())
	if ct == nil {
		return 0, errors.New("client connection not tracked")
	}
	return ct.sent.Load(), nil
}
