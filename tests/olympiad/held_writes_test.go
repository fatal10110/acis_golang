package olympiad

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/rs/zerolog"
)

// TestHeldOlympiadEndLandsInOrder pins #5734 for an Olympiad's end: with the
// database down the era keeps its heroes and every write of the end is held;
// once it is back they land in order, on a retry as at shutdown, so the
// heroes are elected from the records, once, the month's standings kept and
// the end marked finished. An outgoing hero's claim made meanwhile lands
// behind the election and stores nothing of the old era.
func TestHeldOlympiadEndLandsInOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		land func(*testing.T, *gameservertest.Server)
	}{
		{"retry", func(t *testing.T, srv *gameservertest.Server) { srv.RetryHeldWrites(t) }},
		{"shutdown", func(t *testing.T, srv *gameservertest.Server) { srv.Shutdown(t) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fault := &dbtest.Fault{}
			srv, login := bootElection(t, &faultyHeroStore{failClass: -1}, gameservertest.WithDBFault(fault))
			before := readElectionState(t, srv)

			fault.Arm()
			runElection(t, srv)
			if srv.HeldWrites() == 0 {
				t.Fatal("no write of the end is held")
			}
			wantKept(t, srv, login, before)
			if _, ok := srv.Heroes.Activate(foxtrot); !ok {
				t.Fatal("a claim made before the election ran was refused")
			}

			fault.Disarm()
			tc.land(t, srv)
			if got := srv.HeldWrites(); got != 0 {
				t.Fatalf("held writes = %d after they could land", got)
			}
			wantElected(t, srv, login)
			if got, e := memo(t, srv.DB, "olympiad_election"), memo(t, srv.DB, "olympiad_electing"); got != "1" || e != "0" {
				t.Fatalf("stored election = %q, electing %q; want 1 finished", got, e)
			}
			if got := countRows(t, srv.DB, "olympiad_nobles_eom"); got == 0 {
				t.Fatal("the month's standings were not kept")
			}
		})
	}
}

// unreportedStore lands a write and reports it failed, fails times, and
// fails loads reads of a diary.
type unreportedStore struct {
	hero.Store
	fails, loads atomic.Int32
}

var errUnreported = errors.New("connection lost after the commit")

func (s *unreportedStore) report(err error) error {
	if err == nil && s.fails.Add(-1) >= 0 {
		return errUnreported
	}
	return err
}

func (s *unreportedStore) StoreElection(ctx context.Context, heroes map[int32]hero.Hero, election int64) error {
	return s.report(s.Store.StoreElection(ctx, heroes, election))
}

func (s *unreportedStore) AddDiaryEntry(ctx context.Context, objectID int32, at int64, action, param int) error {
	return s.report(s.Store.AddDiaryEntry(ctx, objectID, at, action, param))
}

func (s *unreportedStore) LoadDiary(ctx context.Context, objectID int32) ([]hero.DiaryRow, error) {
	if s.loads.Add(-1) >= 0 {
		return nil, errInjectedRead
	}
	return s.Store.LoadDiary(ctx, objectID)
}

// TestUnreportedElectionIsEntered pins an election whose commit landed
// although it failed (#5734): the next attempt finds it stored, counts no
// hero twice, and the elected heroes are the era's in memory too.
func TestUnreportedElectionIsEntered(t *testing.T) {
	t.Parallel()
	store := &unreportedStore{}
	srv, login := bootElection(t, &faultyHeroStore{failClass: -1}, gameservertest.WithHeroStore(func(st hero.Store) hero.Store {
		store.Store = st
		return store
	}))
	store.fails.Store(1)
	runElection(t, srv)
	if got := store.fails.Load(); got > 0 {
		t.Fatal("no election went unreported")
	}
	wantElected(t, srv, login)
}

type bossNames struct{}

func (bossNames) NpcName(int) (string, bool)    { return "Shadith", true }
func (bossNames) CastleName(int) (string, bool) { return "", false }

// TestHeldHeroClaimWritesOnce pins #5734 for a hero's claim and its diary:
// entries that landed unreported and a page load that failed partway are run
// again until they land, leaving one row and one page line for each entry.
func TestHeldHeroClaimWritesOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedHeroToBe(t, db)
	if _, err := db.ExecContext(ctx, "INSERT INTO heroes (char_id, class_id, count, played, active) VALUES (1001, 88, 1, 1, 0)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO olympiad_fights (charOneId, charTwoId, charOneClass, charTwoClass, winner, start, time) VALUES (1001, 1001, 88, 88, 1, 1000, 1000)"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	worker := persist.New(zerolog.Nop())
	t.Cleanup(func() { _ = worker.Close(ctx) })
	store := &unreportedStore{Store: gamesql.NewHeroStore(db)}
	m := hero.New(store, nil, bossNames{}, worker, 5, func() time.Time { return now }, zerolog.Nop())
	if err := m.Restore(ctx); err != nil {
		t.Fatal(err)
	}

	// An entry fails its three attempts, so it is held, and the retry after
	// them.
	store.fails.Store(4)
	m.AddDiaryEntry(1001, hero.DiaryRaidKilled, 25001)
	flush(t, worker)
	if got := worker.Held(); got != 1 {
		t.Fatalf("held writes = %d, want the diary entry", got)
	}
	flush(t, worker)
	store.fails.Store(4)
	store.loads.Store(2)
	if _, ok := m.Activate(1001); !ok {
		t.Fatal("the claim was refused")
	}
	for range 4 {
		flush(t, worker)
	}
	if got := worker.Held(); got != 0 {
		t.Fatalf("held writes = %d after they could land", got)
	}

	if got := countRows(t, db, "heroes_diary"); got != 2 {
		t.Fatalf("diary rows = %d, want the kill and the claim once each", got)
	}
	var active int
	if err := db.QueryRowContext(ctx, "SELECT active FROM heroes WHERE char_id = 1001").Scan(&active); err != nil || active != 1 {
		t.Fatalf("stored hero active = %d, %v; want 1", active, err)
	}
	page, ok := m.DiaryPage("%list%", "Noble1001", 88, 1001, 1)
	// The kill shows once as it was made and once read back by the claim.
	if kills, claims := strings.Count(page, "Shadith was defeated"), strings.Count(page, "Gained Hero status"); !ok || kills != 2 || claims != 1 {
		t.Fatalf("diary page shows %d kills and %d claims (sent %v), want 2 and 1: %s", kills, claims, ok, page)
	}
	// The fight shows once from the boot and once from the claim, however
	// often the claim's load read it.
	page, ok = m.FightsPage("%list%", "Noble1001", 88, 1001, 1)
	if got := strings.Count(page, ">victory<"); !ok || got != 2 {
		t.Fatalf("fights page shows %d victories (sent %v), want 2: %s", got, ok, page)
	}
}

// failingElection is a hero store whose reads of the nobles always fail.
type failingElection struct{ hero.Store }

func (failingElection) BestNoble(context.Context, int, int) (int32, string, bool, error) {
	return 0, "", false, errInjectedRead
}

// TestElectionLostAtShutdownRunsAtBoot pins an election that still fails as
// the server stops (#5734): the records and the status behind it land with
// the end marked unfinished, and the next boot elects the heroes.
func TestElectionLostAtShutdownRunsAtBoot(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedHeroToBe(t, db)
	start := time.Date(2026, 10, 31, 20, 0, 0, 0, time.UTC)
	worker := persist.New(zerolog.Nop())
	loop := sim.NewInline(start)
	heroes := hero.New(failingElection{gamesql.NewHeroStore(db)}, nil, nil, worker, 5, loop.Now, zerolog.Nop())
	o := olympiad.New(olympiad.DefaultConfig(), gamesql.NewOlympiadStore(db), worker, discard{}, heroes, loop.NewQueue("olympiad"), zerolog.Nop())
	if err := o.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	o.Start()
	loop.Advance(0)
	loop.Advance(17 * time.Hour)
	o.Stop(ctx)
	if err := worker.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if got, e := memo(t, db, "olympiad_election"), memo(t, db, "olympiad_electing"); got != "1" || e != "1" {
		t.Fatalf("stored election = %q, electing %q; want 1 unfinished", got, e)
	}
	if got := heroCount(t, db, 1001); got != 0 {
		t.Fatalf("hero count of 1001 = %d before the election could run", got)
	}

	o, loop, worker = heroOlympiad(t, db, start.Add(18*time.Hour))
	o.Start()
	loop.Advance(0)
	flush(t, worker)
	if got := heroCount(t, db, 1001); got != 1 {
		t.Fatalf("hero count of 1001 after the boot = %d, want 1", got)
	}
	if got := memo(t, db, "olympiad_electing"); got != "0" {
		t.Fatalf("stored electing = %q after the boot, want the end finished", got)
	}
	o.Stop(ctx)
}

// lateNobleStore refuses every save of the nobles' records until two status
// saves have landed once refusing is set: the end's one and the one marking
// it finished. The end's own records saves are thus given up at shutdown, and
// the one the stop queued lands.
type lateNobleStore struct {
	olympiad.Store
	refusing         bool
	statuses, denied atomic.Int32
}

func (s *lateNobleStore) SaveStatus(ctx context.Context, st olympiad.Status) error {
	err := s.Store.SaveStatus(ctx, st)
	if s.refusing && err == nil {
		s.statuses.Add(1)
	}
	return err
}

func (s *lateNobleStore) SaveNobles(ctx context.Context, nobles map[int32]olympiad.Noble) error {
	if s.refusing && s.statuses.Load() < 2 {
		s.denied.Add(1)
		return errInjectedRead
	}
	return s.Store.SaveNobles(ctx, nobles)
}

// TestElectionWaitsForTheEndsRecords pins an end whose records save is given
// up as the server stops, the database back right after (#5734): neither the
// heroes nor the month's standings come from the older rows, the end is
// stored unfinished, and the next boot makes both from the records the stop
// saved.
func TestElectionWaitsForTheEndsRecords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedHeroToBe(t, db)
	start := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	worker := persist.New(zerolog.Nop())
	loop := sim.NewInline(start)
	heroes := hero.New(gamesql.NewHeroStore(db), nil, nil, worker, 5, loop.Now, zerolog.Nop())
	store := &lateNobleStore{Store: gamesql.NewOlympiadStore(db)}
	o := olympiad.New(olympiad.DefaultConfig(), store, worker, discard{}, heroes, loop.NewQueue("olympiad"), zerolog.Nop())
	if err := o.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	// The wins are in memory only: by the stored record the noble is no hero.
	if _, err := db.ExecContext(ctx, "UPDATE olympiad_nobles SET competitions_won = 0 WHERE char_id = 1001"); err != nil {
		t.Fatal(err)
	}
	o.Start()
	loop.Advance(0)
	flush(t, worker)
	store.refusing = true
	o.SelectHeroes()
	loop.Run()
	o.Stop(ctx)
	if err := worker.Close(ctx); err != nil {
		t.Fatal(err)
	}

	wins := func(table string) (won int) {
		t.Helper()
		if err := db.QueryRowContext(ctx, "SELECT competitions_won FROM "+table+" WHERE char_id = 1001").Scan(&won); err != nil {
			t.Fatalf("read %s: %v", table, err)
		}
		return won
	}
	if store.denied.Load() == 0 || wins("olympiad_nobles") != 4 {
		t.Fatalf("%d records saves refused, %d wins stored; want the stop's save alone to land", store.denied.Load(), wins("olympiad_nobles"))
	}
	if got, e := memo(t, db, "olympiad_election"), memo(t, db, "olympiad_electing"); got != "1" || e != "1" {
		t.Fatalf("stored election = %q, electing %q; want 1 unfinished", got, e)
	}
	if got := countRows(t, db, "olympiad_nobles_eom"); got != 0 {
		t.Fatalf("%d of the month's standings kept from the older records", got)
	}

	o, loop, worker = heroOlympiad(t, db, start.Add(time.Hour))
	o.Start()
	loop.Advance(0)
	flush(t, worker)
	if got := heroCount(t, db, 1001); got != 1 {
		t.Fatalf("hero count of 1001 after the boot = %d, want 1", got)
	}
	if got := wins("olympiad_nobles_eom"); got != 4 {
		t.Fatalf("wins in the month's standings = %d, want 4", got)
	}
	if got := memo(t, db, "olympiad_electing"); got != "0" {
		t.Fatalf("stored electing = %q after the boot, want the end finished", got)
	}
	o.Stop(ctx)
}

// TestPassClaimBehindAHeldSave pins a noblesse pass claim made while an older
// save of the same record is held (#5734): one given up before its turn pays
// nothing, stores nothing and stays open; one still waiting when the saves
// land is stored behind them and pays, so the older record never makes it
// claimable again.
func TestPassClaimBehindAHeldSave(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := sqltest.SharedDB(t)
	seedNobles(t, db, 4, map[int32]int{1001: 60})
	fault := &dbtest.Fault{}
	worker := persist.New(zerolog.Nop())
	t.Cleanup(func() { _ = worker.Close(ctx) })
	loop := sim.NewInline(time.Date(2026, 10, 31, 20, 0, 0, 0, time.UTC))
	o := olympiad.New(olympiad.DefaultConfig(), gamesql.NewOlympiadStore(fault.Wrap(t, db)), worker, discard{}, nil, loop.NewQueue("olympiad"), zerolog.Nop())
	if err := o.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	o.Start()
	loop.Advance(0)
	fault.Arm()
	loop.Advance(17 * time.Hour)
	drain := func() {
		t.Helper()
		if err := worker.Flush(ctx); err != nil {
			t.Fatal(err)
		}
	}
	drain()
	held := worker.Held()
	if held == 0 {
		t.Fatal("no save of the end is held")
	}

	type claim struct {
		passes int
		err    error
	}
	// start makes a claim and returns once it waits behind the held saves.
	startClaim := func(ctx context.Context) <-chan claim {
		t.Helper()
		done := make(chan claim, 1)
		before := worker.Held()
		go func() {
			passes, err := o.Passes(ctx, 1001, false)
			done <- claim{passes, err}
		}()
		for worker.Held() == before {
			select {
			case c := <-done:
				t.Fatalf("claim behind a held save = %+v, want it waiting", c)
			default:
				drain()
			}
		}
		return done
	}
	stored := func() (points, rewarded int) {
		t.Helper()
		if err := db.QueryRowContext(ctx, "SELECT olympiad_points, rewarded FROM olympiad_nobles WHERE char_id = 1001").Scan(&points, &rewarded); err != nil {
			t.Fatal(err)
		}
		return points, rewarded
	}

	claimCtx, cancel := context.WithCancel(ctx)
	done := startClaim(claimCtx)
	cancel()
	if c := <-done; c.passes != 0 || !errors.Is(c.err, context.Canceled) {
		t.Fatalf("claim given up = %+v, want nothing paid", c)
	}
	if n, _ := o.Noble(1001); n.Rewarded || n.Points != 60 {
		t.Fatalf("record after a claim given up = %+v, want it unclaimed", n)
	}
	fault.Disarm()
	flush(t, worker)
	if points, rewarded := stored(); worker.Held() != 0 || points != 60 || rewarded != 0 {
		t.Fatalf("held %d, stored record %d points, rewarded %d; want the claim given up stored nowhere", worker.Held(), points, rewarded)
	}

	fault.Arm()
	o.SelectHeroes()
	loop.Run()
	drain()
	done = startClaim(ctx)
	fault.Disarm()
	flush(t, worker)
	if c := <-done; c.err != nil || c.passes != 60000 {
		t.Fatalf("claim that waited = %+v, want 60000 passes", c)
	}
	if points, rewarded := stored(); worker.Held() != 0 || points != 0 || rewarded != 1 {
		t.Fatalf("held %d, stored record %d points, rewarded %d; want the claim", worker.Held(), points, rewarded)
	}
	if passes, err := o.Passes(ctx, 1001, false); err != nil || passes != 0 {
		t.Fatalf("second claim = %d, %v; want nothing", passes, err)
	}
}
