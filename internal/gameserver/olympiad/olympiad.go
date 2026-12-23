// Package olympiad owns the Olympiad calendar and the nobles' records.
//
// An Olympiad is one cycle: it runs until noon on the first day of the next
// month. Inside it each day has a competition window, from the configured
// start time for the configured length, and a weekly grant adds points to
// every noble's record. Its end elects the heroes and keeps a copy of the
// records as the month's standings; a validation period of a day follows,
// with no competition window, in which nobles trade their points for
// Noblesse Gate Passes. Only once the validation period is over does the
// next cycle open, with the records cleared. The cycle number, the
// records and a running validation period persist across restarts.
//
// The waiting lists nobles register on during a competition window, and
// the trade of a cycle's points for Noblesse Gate Passes, are in
// registration.go. The rules of a match between two nobles are in game.go;
// the stadiums that run the matches, in stadium.go, are filled by the draws
// of games.go while a competition window is open. The end of an Olympiad
// elects the heroes, behind the save of the records they are elected from.
package olympiad

import (
	"context"
	"errors"
	"maps"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/rs/zerolog"
)

// TaskTimeout bounds the wait for one database write.
const TaskTimeout = persist.ServiceTaskTimeout

// Period is the part of the calendar the Olympiad is in.
type Period int

const (
	// Competition is a daily match window of a running Olympiad.
	Competition Period = iota
	// Validation follows the end of an Olympiad until the next cycle opens:
	// no window opens, and nobles trade their points for passes.
	Validation
	// Interval is the time between two competition windows of a running
	// Olympiad.
	Interval
)

// Config is the Olympiad's configuration.
type Config struct {
	// StartHour and StartMinute are the local time each day's competition
	// window opens at.
	StartHour, StartMinute int
	// CompetitionMillis is the length of the competition window.
	CompetitionMillis int64
	// WeeklyPoints is added to every noble's points each week.
	WeeklyPoints int
	// MaxPoints caps the points one match moves.
	MaxPoints int
	// DividerClassed and DividerNonClassed divide the lower of the two
	// competitors' points into what a classed or non-classed match moves.
	DividerClassed, DividerNonClassed int
	// ClassedReward and NonClassedReward are the items the winner of a
	// classed or non-classed match is given.
	ClassedReward, NonClassedReward []Reward
	// StartPoints are the points a noble's record starts a cycle with.
	StartPoints int
	// MinMatches is how many matches a noble needs in a month to stand in
	// its class's ranking.
	MinMatches int
	// GPPerPoint is how many Noblesse Gate Passes one point trades for, and
	// HeroPoints the points a hero trades on top of its own.
	GPPerPoint, HeroPoints int
	// BattleMillis is how long a match's fight may last.
	BattleMillis int64
	// WaitTime, WaitBattle and WaitEnd are the seconds counted down before
	// a match's competitors enter the stadium, before they may fight, and
	// before they are sent back.
	WaitTime, WaitBattle, WaitEnd int
	// ClassedParticipants and NonClassedParticipants are how many
	// registrations a class queue and the non-classed list need for a draw
	// to take matches from them.
	ClassedParticipants, NonClassedParticipants int
	// AnnounceGames has the Grand Olympiad Managers shout each match as its
	// competitors enter the stadium.
	AnnounceGames bool
}

// Reward is a stack of items a match's winner is given.
type Reward struct {
	ItemID int32
	Count  int
}

// DefaultConfig returns the configuration used when no setting overrides
// it: a six-hour window opening at 18:00, three weekly points; matches
// moving at most 10 points, a third of the lower total in classed matches
// and a fifth in non-classed ones, their winners given 50 and 30 Noblesse
// Gate Passes; records starting with 18 points, rankings counting nobles
// with 5 matches, and 1000 passes a point with 300 more points for a hero;
// fights of three minutes, after 30 seconds to enter the stadium and 60 to
// start, then 40 to be sent back; draws needing 5 registrations of a class
// or 9 non-classed ones, and the managers shouting each match.
func DefaultConfig() Config {
	return Config{
		StartHour: 18, CompetitionMillis: 21600000, WeeklyPoints: 3,
		MaxPoints: 10, DividerClassed: 3, DividerNonClassed: 5,
		ClassedReward:    []Reward{{ItemID: 6651, Count: 50}},
		NonClassedReward: []Reward{{ItemID: 6651, Count: 30}},
		StartPoints:      18, MinMatches: 5, GPPerPoint: 1000, HeroPoints: 300,
		BattleMillis: 180000, WaitTime: 30, WaitBattle: 60, WaitEnd: 40,
		ClassedParticipants: 5, NonClassedParticipants: 9, AnnounceGames: true,
	}
}

// Notice is a calendar change announced to every player online.
type Notice int

const (
	// NoticeCompetitionStarted: a competition window opened.
	NoticeCompetitionStarted Notice = iota
	// NoticeCompetitionEnded: a competition window closed.
	NoticeCompetitionEnded
	// NoticeRegistrationEnded: registration for this window closed.
	NoticeRegistrationEnded
	// NoticeCycleStarted: a new cycle, numbered by the announcement, began.
	NoticeCycleStarted
	// NoticeCycleEnded: the cycle numbered by the announcement ended.
	NoticeCycleEnded
)

// Announcer tells every player online about a calendar change. cycle is the
// cycle number for NoticeCycleStarted and NoticeCycleEnded, zero otherwise.
type Announcer interface {
	Announce(n Notice, cycle int32)
}

// Writer runs a database write later, on ownerID's persistence lane, so
// the calendar never waits on the database. Flush waits for the writes
// queued on ownerIDs' lanes.
type Writer interface {
	Enqueue(ownerID int32, job func()) bool
	Flush(ctx context.Context, ownerIDs ...int32) error
}

// Status is the calendar state kept across restarts.
type Status struct {
	Cycle int32
	// ValidationEnd is when the validation period running after an
	// Olympiad's end closes, in Unix milliseconds; zero outside one.
	ValidationEnd int64
	// End and NextPoints are when the running Olympiad ends and when the
	// next weekly grant falls due, in Unix milliseconds; zero when not
	// stored yet (#4695).
	End, NextPoints int64
	// Election numbers the latest Olympiad end, counting up from 1; zero
	// before the first. Electing reports that its election and the
	// month's standings may not be stored yet, so a restart finishes them
	// (#4695).
	Election int64
	Electing bool
}

// Store persists the calendar's status and the nobles' records.
type Store interface {
	// LoadStatus returns the stored status, found=false when no cycle was
	// stored yet.
	LoadStatus(ctx context.Context) (st Status, found bool, err error)
	SaveStatus(ctx context.Context, st Status) error
	// LoadNobles returns the record of every noble whose character still
	// exists, keyed by character object id.
	LoadNobles(ctx context.Context) (map[int32]Noble, error)
	// SaveNobles inserts or updates each record.
	SaveNobles(ctx context.Context, nobles map[int32]Noble) error
	// DeleteNobles removes every record.
	DeleteNobles(ctx context.Context) error
	// SnapshotMonth replaces the month's standings with a copy of the
	// stored records.
	SnapshotMonth(ctx context.Context) error
	// SaveFight stores the result of one match; one stored already is not
	// stored again.
	SaveFight(ctx context.Context, f Fight) error
	// ClassLeaders returns the names of the ten best of classID in the
	// month's standings with at least minMatches matches, by points, then
	// matches, then wins.
	ClassLeaders(ctx context.Context, classID, minMatches int) ([]string, error)
}

// Heroes elects the heroes from the stored nobles' records.
type Heroes interface {
	// Elect makes one attempt at election, the number of an Olympiad end,
	// and is called again until it returns no error. An election stored
	// under that number or a later one is not run again. It runs on the
	// Olympiad's persistence lane once the records the Olympiad saved
	// before it have landed, so it reads them. It bounds its own database
	// work.
	Elect(election int64) error
}

// step is one scheduled calendar change. The order breaks ties between
// steps due at the same moment: the earlier one runs first, so a window
// cut short by the Olympiad's end closes before the end runs, and the end
// runs before a window due to open at that moment.
type step int

const (
	stepNoblePoints step = iota
	stepCompetitionEnd
	stepOlympiadEnd
	stepCompetitionStart
	stepValidationEnd
	stepRegistrationEnd
	stepCount
)

// periodEnding is the period each of the steps ending one closes.
var periodEnding = [stepCount]Period{stepCompetitionEnd: Competition, stepCompetitionStart: Interval, stepValidationEnd: Validation}

// Olympiad is the calendar and the nobles' records. Its calendar steps run
// on its queue and hand their database writes to its writer; the reads are
// safe from any goroutine.
type Olympiad struct {
	cfg    Config
	store  Store
	writes Writer
	out    Announcer
	heroes Heroes
	log    zerolog.Logger
	queue  *sim.Queue

	// run serializes the calendar steps with Stop. It guards the fields
	// below it.
	run     sync.Mutex
	stopped bool
	timer   *sim.Timer
	due     step
	// olympiadEnd and nextPoints are Unix milliseconds.
	olympiadEnd int64
	nextPoints  int64
	// election numbers the latest Olympiad end.
	election int64
	// finished is the latest end whose election and standings are stored,
	// set on the persistence lane once both are.
	finished atomic.Int64
	// registrationEnd is how long, from the latest scheduling, registration
	// stays open; negative when it is not counting down.
	registrationEnd int64

	// games is the game manager BindStadiums sets before Start; nil runs
	// no match.
	games *games

	// order keeps the records' writes in the order the records changed: it
	// is held from a change to the records, or the copy of them a write
	// takes, until that write is queued.
	order sync.Mutex

	// mu guards the fields below it; never held across I/O or an
	// announcement.
	mu     sync.Mutex
	cycle  int32
	period Period
	// periodEnd is when period ends, in Unix milliseconds: the window's
	// close, the next window's opening, or the validation period's close.
	periodEnd int64
	nobles    map[int32]Noble
	// classed holds the waiting list of each base class anyone registered
	// for, nonClassed the one for non-classed matches, both in registration
	// order.
	classed    map[int][]int32
	nonClassed []int32
}

// New returns an Olympiad persisting through store, its writes queued on
// writes (run inline when nil), announcing through out, and electing the
// heroes at its end through heroes (none elected when nil). Its calendar
// runs on queue, which it owns from then on. Restore then Start bring it
// up.
func New(cfg Config, store Store, writes Writer, out Announcer, heroes Heroes, queue *sim.Queue, log zerolog.Logger) *Olympiad {
	return &Olympiad{cfg: cfg, store: store, writes: writes, out: out, heroes: heroes, queue: queue, log: log, registrationEnd: -1, nobles: map[int32]Noble{}, classed: map[int][]int32{}}
}

// Restore loads the cycle number, the first when none is stored, a running
// validation period, the Olympiad's end, the next weekly grant, an
// unfinished end and the nobles' records.
func (o *Olympiad) Restore(ctx context.Context) error {
	st, found, err := o.store.LoadStatus(ctx)
	if err != nil {
		return err
	}
	if !found {
		st.Cycle = 1
	}
	nobles, err := o.store.LoadNobles(ctx)
	if err != nil {
		return err
	}
	o.run.Lock()
	o.olympiadEnd, o.nextPoints = st.End, st.NextPoints
	o.election = st.Election
	finished := st.Election
	if st.Electing {
		finished--
	}
	o.finished.Store(finished)
	o.run.Unlock()
	o.mu.Lock()
	o.cycle = st.Cycle
	if st.ValidationEnd != 0 {
		o.period, o.periodEnd = Validation, st.ValidationEnd
	}
	o.nobles = nobles
	o.mu.Unlock()
	o.log.Info().Int("nobles", len(nobles)).Int32("cycle", st.Cycle).Msg("olympiad: restored")
	return nil
}

// Start schedules the next calendar step. An end a restart cut short is
// finished first. A restored validation period runs to its end, or opens
// the next cycle at once when already over; otherwise the period the clock
// is in is entered. The Olympiad ends when it was stored to, at noon on the
// first of the next month when none was stored, and a stored end or weekly
// grant the clock has passed is run at once, in the order they fell due
// (#4695).
func (o *Olympiad) Start() {
	o.queue.Post(func() {
		o.run.Lock()
		defer o.run.Unlock()
		if o.stopped {
			return
		}
		now := o.queue.Now()
		o.mu.Lock()
		validation, validationEnd := o.period == Validation, o.periodEnd
		o.mu.Unlock()
		if o.election > o.finished.Load() {
			// The records it elects from are the ones just restored.
			saved := true
			o.finishEnd(&saved)
		}
		switch {
		case !validation:
			if o.olympiadEnd == 0 {
				o.olympiadEnd = nextOlympiadEnd(now)
			}
			o.enterPeriod()
		case validationEnd <= now.UnixMilli():
			o.startCycle()
		}
		o.schedule()
	})
}

// Stop cancels the pending calendar step, waits for a running one, queues
// the save of the cycle number and the nobles' records, and waits until
// ctx ends for every write it queued to run. A write still queued then, or
// held because it failed, is run once more when the writer drains.
func (o *Olympiad) Stop(ctx context.Context) {
	o.queue.Close()
	o.run.Lock()
	defer o.run.Unlock()
	o.stopped = true
	if o.timer != nil {
		o.timer.Stop()
		o.timer = nil
	}
	o.stopGames()
	if o.games != nil {
		o.games.close()
	}
	o.saveStatus()
	if o.writes == nil {
		return
	}
	// Every write is queued under persist.OlympiadOwner, which keeps them in
	// the order the calendar made them, held ones included, so a truncate
	// never lands after the records saved behind it. Flushing that owner
	// waits for all of them and runs the held ones again; one that fails
	// once more is left to the writer's drain.
	if err := o.writes.Flush(ctx, persist.OlympiadOwner); err != nil {
		o.log.Error().Err(err).Msg("olympiad: wait for the final save")
	}
}

// Noble returns objectID's record for the running cycle.
func (o *Olympiad) Noble(objectID int32) (Noble, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	n, ok := o.nobles[objectID]
	return n, ok
}

// updateNoble changes objectID's record in place; a noble without one is
// left without.
func (o *Olympiad) updateNoble(objectID int32, change func(*Noble)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if n, ok := o.nobles[objectID]; ok {
		change(&n)
		o.nobles[objectID] = n
	}
}

// Period returns the period the Olympiad is in.
func (o *Olympiad) Period() Period {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.period
}

// Cycle returns the running cycle's number.
func (o *Olympiad) Cycle() int32 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.cycle
}

// fire runs the due calendar step, on the queue, then schedules the next.
func (o *Olympiad) fire() {
	o.run.Lock()
	defer o.run.Unlock()
	if o.stopped {
		return
	}
	o.timer = nil
	switch o.due {
	case stepCompetitionEnd:
		o.out.Announce(NoticeCompetitionEnded, 0)
		o.closeCompetition()
	case stepCompetitionStart:
		o.enterPeriod()
	case stepValidationEnd:
		o.startCycle()
	case stepNoblePoints:
		// A grant due in the validation period adds nothing. A grant
		// made, even to no record, is saved with the next grant's time,
		// so a restart neither repeats nor loses it, whatever was saved
		// since (#4695, #4696).
		o.nextPoints = nextNoblePointsUpdate(o.queue.Now(), o.cfg)
		o.mu.Lock()
		open := o.period != Validation
		if open {
			for id, n := range o.nobles {
				n.addPoints(o.cfg.WeeklyPoints)
				o.nobles[id] = n
			}
		}
		o.mu.Unlock()
		if open {
			o.saveStatus()
		}
	case stepRegistrationEnd:
		o.out.Announce(NoticeRegistrationEnded, 0)
		o.registrationEnd = -1
	case stepOlympiadEnd:
		o.endOlympiad()
	}
	o.schedule()
}

// schedule arms the timer for the step due soonest; ties go to the step
// listed first. Each period's own end is a candidate only during it, the
// Olympiad's end only outside the validation period, and the weekly grant
// once it is set. A step the clock has passed is due at once, the earliest
// of them first.
func (o *Olympiad) schedule() {
	now := o.queue.Now().UnixMilli()
	o.mu.Lock()
	period, periodEnd := o.period, o.periodEnd
	o.mu.Unlock()

	best, bestDelay := stepCount, int64(math.MaxInt64)
	for s := range stepCount {
		var delay int64
		switch s {
		case stepCompetitionEnd, stepCompetitionStart, stepValidationEnd:
			if period != periodEnding[s] {
				continue
			}
			delay = periodEnd - now
		case stepOlympiadEnd:
			if period == Validation {
				continue
			}
			delay = o.olympiadEnd - now
		case stepNoblePoints:
			if o.nextPoints == 0 {
				continue
			}
			delay = o.nextPoints - now
		case stepRegistrationEnd:
			if o.registrationEnd < 0 {
				continue
			}
			delay = o.registrationEnd
		}
		if delay < bestDelay {
			best, bestDelay = s, delay
		}
	}
	if best == stepCount {
		o.log.Warn().Msg("olympiad: no calendar step to schedule")
		return
	}
	o.due = best
	o.timer = o.queue.After(time.Duration(max(bestDelay, 0))*time.Millisecond, o.fire)
}

// enterPeriod sets the weekly grant when none is set, then enters the part
// of the running Olympiad's day the clock is in, opening the competition
// window when inside it. A grant the clock has passed is kept, to be made
// at once (#4695).
func (o *Olympiad) enterPeriod() {
	now := o.queue.Now()
	if o.nextPoints == 0 {
		o.nextPoints = nextNoblePointsUpdate(now, o.cfg)
	}
	period, end := periodAt(now, o.cfg, o.olympiadEnd)
	o.mu.Lock()
	o.period, o.periodEnd = period, end
	o.mu.Unlock()

	if period == Competition {
		o.openCompetition()
		return
	}
	o.registrationEnd = -1
	o.stopGames()
}

// openCompetition announces the competition window, starts its draws and
// the countdown to its registration's close, ten minutes before it ends.
func (o *Olympiad) openCompetition() {
	o.out.Announce(NoticeCompetitionStarted, 0)
	o.startGames()
	o.mu.Lock()
	end := o.periodEnd
	o.mu.Unlock()
	o.registrationEnd = end - o.queue.Now().UnixMilli() - registrationCloseMillis
}

// closeCompetition stops the window's draws, saves the status and enters
// the next period. A match still running goes on to its end in its stadium
// and is saved once judged.
func (o *Olympiad) closeCompetition() {
	o.stopGames()
	o.saveStatus()
	o.enterPeriod()
}

// startCycle closes the validation period: the next cycle opens with no
// records, its Olympiad ending at noon on the first of the next month; the
// status is saved, so a restart opens no second cycle, and the period the
// clock is in is entered.
func (o *Olympiad) startCycle() {
	o.mu.Lock()
	o.period = Interval
	o.cycle++
	cycle := o.cycle
	o.mu.Unlock()
	o.deleteNobles()
	o.out.Announce(NoticeCycleStarted, cycle)
	o.olympiadEnd = nextOlympiadEnd(o.queue.Now())
	o.saveStatus()
	o.enterPeriod()
}

// SelectHeroes ends the running Olympiad at once, as its end would: the
// pending calendar step is cancelled, an open competition window closes
// with no announcement, the heroes are elected from the records as they
// stand and the validation period starts, the next cycle opening once it
// is over. Run during a validation period it ends the Olympiad again, the
// validation period starting over.
func (o *Olympiad) SelectHeroes() {
	o.queue.Post(func() {
		o.run.Lock()
		defer o.run.Unlock()
		if o.stopped {
			return
		}
		if o.timer != nil {
			o.timer.Stop()
			o.timer = nil
		}
		o.endOlympiad()
		o.schedule()
	})
}

// endOlympiad closes the running Olympiad: it stops the draws, saves the
// records, enters the validation period and saves the status with the end
// marked unfinished, then elects the heroes from the saved records, keeps
// the month's standings and saves the status with the end finished. The
// writes land in that order on the persistence lane, so a restart after a
// crash finds the Olympiad either still running, to end it again, or its
// end unfinished, to finish it; the election, numbered, runs once (#4695).
// One the database refuses is held with those behind it until it lands
// (#5734).
func (o *Olympiad) endOlympiad() {
	o.stopGames()
	o.registrationEnd = -1
	o.out.Announce(NoticeCycleEnded, o.Cycle())
	saved := o.saveNobles()
	o.mu.Lock()
	o.period, o.periodEnd = Validation, o.queue.Now().UnixMilli()+validationMillis
	o.mu.Unlock()
	o.election++
	o.saveStatus()
	o.finishEnd(saved)
}

// finishEnd queues the steps finishing the latest end after its first
// status save: the election, the month's standings and the status save
// marking the end finished. saved, read only by those jobs, tells that the
// end's records are stored. When the shutdown gave up on their save, the
// election and the standings would come from older ones, so neither runs. The
// mark is left out when either did not land, so the next boot runs both
// again.
func (o *Olympiad) finishEnd(saved *bool) {
	heroes, election := o.heroes, o.election
	// Only the jobs touch these two, one at a time.
	elected, kept := heroes == nil, false
	if heroes != nil {
		o.write("elect heroes", func(context.Context, Store) error {
			if !*saved {
				return nil
			}
			err := heroes.Elect(election)
			elected = err == nil
			return err
		})
	}
	o.write("keep the month's standings", func(ctx context.Context, st Store) error {
		if !*saved {
			return nil
		}
		err := st.SnapshotMonth(ctx)
		kept = err == nil
		return err
	})
	st := o.status()
	o.write("save status", func(ctx context.Context, s Store) error {
		if elected && kept {
			o.finished.Store(election)
		}
		return o.storeStatus(ctx, s, st)
	})
}

// storeStatus stores st, its end marked unfinished while the election or the
// standings of that end are not stored. Once the next cycle opened the end
// is over either way: the records it would elect from are gone.
func (o *Olympiad) storeStatus(ctx context.Context, s Store, st Status) error {
	st.Electing = st.ValidationEnd != 0 && st.Election > o.finished.Load()
	return s.SaveStatus(ctx, st)
}

// status is the calendar state to store, but for Electing, which
// storeStatus sets.
func (o *Olympiad) status() Status {
	st := Status{End: o.olympiadEnd, NextPoints: o.nextPoints, Election: o.election}
	o.mu.Lock()
	st.Cycle = o.cycle
	if o.period == Validation {
		st.ValidationEnd = o.periodEnd
	}
	o.mu.Unlock()
	return st
}

// saveStatus queues the save of the status and the nobles' records.
func (o *Olympiad) saveStatus() {
	st := o.status()
	o.write("save status", func(ctx context.Context, s Store) error { return o.storeStatus(ctx, s, st) })
	o.saveNobles()
}

// saveRecords queues the save of the records of ids as they stand now;
// none held writes nothing.
func (o *Olympiad) saveRecords(ids ...int32) {
	o.order.Lock()
	defer o.order.Unlock()
	nobles := make(map[int32]Noble, len(ids))
	o.mu.Lock()
	for _, id := range ids {
		if n, ok := o.nobles[id]; ok {
			nobles[id] = n
		}
	}
	o.mu.Unlock()
	if len(nobles) == 0 {
		return
	}
	o.write("save match records", func(ctx context.Context, st Store) error { return st.SaveNobles(ctx, nobles) })
}

// saveNobles queues the save of every noble's record as it stands now;
// none held writes nothing. The result turns true once they are stored; only
// a later job of the Olympiad's may read it.
func (o *Olympiad) saveNobles() *bool {
	o.order.Lock()
	defer o.order.Unlock()
	o.mu.Lock()
	nobles := maps.Clone(o.nobles)
	o.mu.Unlock()
	saved := new(bool)
	if len(nobles) == 0 {
		*saved = true
		return saved
	}
	o.write("save nobles", func(ctx context.Context, st Store) error {
		err := st.SaveNobles(ctx, nobles)
		*saved = err == nil
		return err
	})
	return saved
}

// deleteNobles removes every noble's record held, and both waiting lists
// with them so no noble waits without a record (#5117), and queues the
// removal of the stored records; the held ones go even when the stored
// ones cannot.
func (o *Olympiad) deleteNobles() {
	o.order.Lock()
	defer o.order.Unlock()
	o.write("delete nobles", func(ctx context.Context, st Store) error { return st.DeleteNobles(ctx) })
	o.mu.Lock()
	clear(o.nobles)
	clear(o.classed)
	o.nonClassed = nil
	o.mu.Unlock()
}

// write queues fn on the Olympiad's persistence lane, or runs it at once
// without a writer. One that keeps failing is held and run again until it
// lands, the later ones behind it (persist.RetryWrite), so fn must leave the
// same rows when run twice.
func (o *Olympiad) write(what string, fn func(context.Context, Store) error) {
	store := o.store
	persist.RetryWrite(o.writes, persist.OlympiadOwner, o.log, "olympiad: "+what, func(ctx context.Context) error { return fn(ctx, store) })
}

// writeLanded queues fn in its place among the Olympiad's writes, behind the
// held ones, for a caller that undoes its change when the write fails. fn is
// therefore run once, never held, and not at all once ctx, the caller's,
// ended. The channel receives fn's result, ctx's error, or errWriteDropped
// when fn never runs.
func (o *Olympiad) writeLanded(ctx context.Context, what string, fn func(context.Context, Store) error) <-chan error {
	store := o.store
	landed := make(chan error, 1)
	if !persist.QueueWrite(o.writes, persist.OlympiadOwner, o.log, "olympiad: "+what, func(jobCtx context.Context) error {
		err := ctx.Err()
		if err == nil {
			err = fn(jobCtx, store)
		}
		landed <- err
		// An error returned here would hold the write.
		return nil
	}) {
		landed <- errWriteDropped
	}
	return landed
}

// errWriteDropped is the result of a write the writer refused.
var errWriteDropped = errors.New("olympiad: write dropped")

// awaitLanded waits until ctx ends for the result writeLanded sends on
// landed; one already sent wins over an ended ctx.
func awaitLanded(ctx context.Context, landed <-chan error) error {
	select {
	case err := <-landed:
		return err
	default:
	}
	select {
	case err := <-landed:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
