# Test strategy: behaviour-first, fakes vs. real boundaries

Tests in this repo are **behavior-first**: a feature's primary coverage is a full-flow scenario
driven through the real wire protocol against a real MariaDB, not per-function unit tests. This
doc records the tier structure, the shared harness, and the remaining decision rule for when a
fake may stand in for a real type.

Current state (post #1682): the scripted client lives
in `internal/testsupport`, the server boot harness in `internal/gameservertest`, the shared-MariaDB
helpers and database pool in `internal/dbtest`, and the gameserver schema with its pool in
`internal/gameserver/data/sql/sqltest`. The legacy per-package fixtures and
the integration build tag is gone: #1677 and its children deleted flow-covered unit tests,
and #1682 consolidated the pure-function survivors into `<pkg>_core_test.go` files.

## Test tiers

### Tier 1 — behavior suites (`tests/<domain>/`) — the tier that matters

One package per player-facing domain (`character`, `items`, `skills`, `combat`, `trade`, `pets`,
`lifecycle`). Each file drives one full player-facing flow end to end through
`gameservertest.Boot` and asserts on three surfaces:

1. client-visible packets (opcode sequence + key payload fields),
2. world state (live actors, positions, flags),
3. persisted DB rows (`characters`, `items`, `character_skills`, ...).

New features land here. If a behavior can't be triggered through a client packet or an explicit
domain entry point, that is a product gap to raise — not a reason to write a white-box unit test.

Harness usage:

```go
func TestPlayerPicksUpDroppedItem(t *testing.T) {
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Newbie", 1, 0),
		gameservertest.WithWantChars(1),
	)
	c := srv.Client

	c.Send(encodeRequestGameStart(0))
	// ... read SSQInfo / CharSelected, send EnterWorld, consume the burst ...

	objID := srv.SoleObjectID(t)
	srv.GiveItem(t, objID, item.AdenaID, 1000)
	srv.InventoryUpdates.Tick() // drive batching deterministically
}
```

Rules:

- Setup goes through `testsupport.ScriptedClient` and `gameservertest` fixtures only — no
  per-suite reimplementations of the handshake, no struct-literal surgery on production types.
- Use `SyncBarrier` when a triggering request has no synchronous reply and you need ordering
  before driving a task tick.
- Suites need the shared MariaDB service (`make test-db-up`); each suite package calls
  `dbtest.Main(m)` from `TestMain` to release its uniquely named database.
- Never wait on the wall clock (`time.Sleep`, polling loops). Every `gameservertest.Boot` runs
  actor queues on `sim.Inline` with a clock that moves only when the test lets time pass: `srv.Advance(t, d)` for a known
  delay, `srv.AdvanceUntil(t, what, cond)` for "until this happens", and client reads, which
  advance to the next timer while no frame is on its way. Before the clock moves, the server has
  handled every client frame and the persistence lanes have run their jobs, so hold a lane
  (`HoldPersistenceLane`) to keep a database round trip outstanding — a slow store does not.
  One clock feeds every subsystem (`Server.Now`); an option such as `WithTradeClock` gives one its
  own. It starts at `gameservertest.BootTime()`, a fixed Wednesday afternoon, so no schedule
  depends on the day the tests run: date the rows and fixtures a subsystem compares with its clock
  by `BootTime` before the boot and `Server.Now` after it. `time.Now` is for the values production
  itself reads from the wall clock (clan and alliance penalties, character deletion, playtime,
  item entry times, NPC respawn deadlines, a corpse's age). A value production dates by `time.Now`
  and a subsystem then compares with its own clock (a dissolution a player requests, which sieges,
  halls and auctions check) is already past on the fixed start: start that test at the wall clock,
  `WithDrivenClockStart(time.Now())`.
  `ACIS_SIM_EXECUTOR=pool` runs the same suite on the real pool, where those calls wait for real,
  except that a single `Advance` over 30 s skips the rest of its test there (the inline pass pins
  long timers); `WithRealPool()` pins one test there (pool task-panic recovery, the slow-task
  watchdog, perf), and its waits are never cut.
- CI runs every `tests/` package on the real pool except the ones `POOL_EXCLUDED` names in
  `.github/workflows/go.yml`, each with its reason (none now); `.github/scripts/test-shards.sh
  check` fails when a package is on no `pool` list and not excluded. `tests/ai` has two shards
  of its own: its boss and hall scenarios wait out minutes of timers on the wall clock, so the
  package took about nine minutes alone. `pool-ai-serial` runs its top-level tests that never
  call `t.Parallel()` (Go runs those one at a time before any parallel test starts) and
  `pool-ai-parallel` skips exactly those; `test-shards.sh serial` derives the list from the
  sources. Both run `-parallel 64` (the shard's `parallel` key) and raise MariaDB's
  `max_connections` first: their tests mostly sleep, and with 16 slots the runner's CPUs sat
  mostly idle. Other pool shards keep 16: a test's server opens up to 8 connections, and 64 on
  every shard failed most of them with `Too many connections` and broke timing in some. A test that pins a state a millisecond before a
  timer's deadline calls `needsDrivenClock` and runs only on the inline pass; a timer due on the span's end is delivered before `Advance` returns on either executor. Measured on the main run for `d3fc17dc0`
  (2026-11-17; job wall time includes checkout and setup, the pool step is `go test` alone;
  `gotest.sh` ends every log with the slowest packages):

  | Job | Wall | Pool step | Packages (pool wall time each, run in parallel inside a package) |
  |---|---|---|---|
  | `pool-admin-npcs` | 214 s | 173 s | npcs 63 s, admin 44 s |
  | `pool-skills-pets` | 165 s | 125 s | skills 94 s, pets 64 s |
  | `pool-rest` | 157 s | 62 s (+ 52 s static, no race) | character 39 s, lifecycle 20 s, trade 15 s, social 15 s |
  | `pool-small` | 135 s | 93 s | clan 58 s, party 34 s, duel 25 s, boat 13 s, petition 12 s, bbs 10 s, botswarm 5 s, wedding 4 s, fishchamp 2 s, lottery 2 s, perf 1 s, idfactory under 1 s |
  | `pool-combat-items` | 129 s | 97 s | combat 74 s, items 61 s |

  The longest pool job (214 s) is shorter than the inline `lint` (450 s), `suites` (408 s) and
  `rest` (368 s) jobs of the same run, so the pool shards do not set the run's wall time. A new
  `tests/` package goes on the `pool` list of the shard with the most headroom (`pool-small`,
  `pool-rest`) or into `POOL_EXCLUDED` with its reason; re-measure from the log's slowest
  packages when a shard approaches the longest inline job.
- Per-script behavior (a quest's dialog, an NPC behavior's reactions) is a scenario file, not Go
  code: `tests/quest/testdata/scenarios/*.scenario` or `tests/ai/testdata/scenarios/*.scenario`,
  run by each suite's `TestScenarios` (format: package `internal/testsupport/scenario`). A ported
  script joins the suite's `scenarioScripts` catalog; a scenario with a reference trace names it
  in a `trace` line, so its steps are checked against the trace before they run.

### Tier 2 — pure-function core tests (`<pkg>_core_test.go`)

The only unit tests allowed outside `tests/`: packet encode/decode round-trips, damage/stat
formulas (`shared/skill/formulas`, `shared/skill/stat*`), config/property parsing, crypt primitives, container slot
arithmetic. Table-driven, zero shared fixtures, no build tag. A new file outside `tests/` must fit
one of these categories.

Two other exceptions:

- Concurrency primitives (`internal/gameserver/sim`, `internal/commons/scheduler`): their scheduling,
  ordering, and ownership contracts cannot be observed through packets, so they keep in-package
  `-race` tests. `sim`'s `simdebug`-tagged tests are the only allowed build tag.
- The rejection guardrail (`internal/gameserver/network/silent_action*_test.go`): one place that
  checks that refused client actions get an answer where the reference sends one. Extend it for each
  such new branch; the behavior itself is still tested in `tests/<domain>/`.

### Legacy in-package tests

Existing per-package tests remain until their domain's behavior suite covers them, then get
deleted wholesale (#1678–#1682). Do not add new members to them; extend the behavior suite instead.

## Fakes vs. real types

Replace a fake with the real type only when **both** hold:

1. A real, already-existing production type satisfies the same method set the fake stands in for.
   Verify with `gopls` or a direct `rg` *before* converting — do not assume.
2. Building the real type is not disproportionate to the behavior under test. A DB-store boundary
   reachable via `sqltest` always qualifies. A heavy actor requiring full `world.State`/geodata
   wiring may not, unless the test is about that wiring — but prefer moving such coverage into a
   behavior suite over keeping a bespoke fake.

Keep a double as-is when:

- It serves a tier-2 pure-algorithm test (`shared/skill/formulas`, packet byte fixtures,
  `internal/commons`, `shared/commons`) — there is no boundary to integrate against.
- It satisfies a package-local interface whose real implementation doesn't exist yet (e.g.
  `shared/skill/conditions`' clan-runtime interfaces). Leave a comment pointing here so nobody "fixes" it
  by adding stub methods to production types. Revisit when the real implementation lands.
- It's a narrow sanctioned infra seam (clock, timer, RNG source) where determinism is the point:
  e.g. `fakeCastClock`/`fakeCastTimer` in `model/actor/cast`.
- It's part of the shared harness itself: `testsupport.FrameCapture` and the world-presence doubles
  used by direct frame-sender assertions are sanctioned; they observe rather than reimplement.

Worked example of the risk: `fakeChargesTarget.IncreaseCharges`
(`skill/effect/hooks_buff_test.go`) once reimplemented the cap/overflow logic that already existed
on `(*player.Character).IncreaseCharges` and silently drifted. When a fake duplicates real logic,
delete the fake and call the real type.

## Naming and tagging

- New behavior suites: `tests/<domain>/<flow>_test.go`, no build tag.
- New pure-core tests: `<pkg>_core_test.go`, no build tag.
- No file carries the integration build tag (removed tree-wide in #1682). Default `go test ./...`
  runs everything; Docker is a hard dependency of the default tier.
- A plain core test must not duplicate a scenario a behavior suite already covers without a
  documented reason.

## Actor construction in core tests

Tier-2 tests construct `&player.Character{ID: N}` directly and rely on zero-value safety: a bare
character is what a stored row is. A test that exercises the live character makes it one through
`playertest.Assemble` (`internal/testsupport/playertest`), which runs the production step,
`Character.Assemble`, over explicit fakes the test replaces as it needs; do not wire a collaborator
into the character any other way. Older tests that only need a runtime still add
`creature.NewLive(loc, heading, geoStub, ch)` + `ch.Live = live`; do not add more. Behavior
suites never hand-build actors — they enter the world through packets and use `gameservertest`
handles. Apply the Rule of Three before extracting any new shared builder.

## DB-backed tests

Two entry points, both untagged:

- `sqltest.SharedDB(tb)` — a database checked out of a per-package pool on the shared MariaDB
  service, held until the test ends, then emptied and returned. Each test running in parallel
  gets its own, and a `t.Run` subtest gets a different one from its parent, so seed and `Boot`
  on the same `t`. Pair it with `TestMain(m) { os.Exit(dbtest.Main(m)) }`. This is what
  behavior suites and `gameservertest.Boot` use. Suites may call `t.Parallel()`: gameplay
  settings are per server (`Boot` options), never package globals.
- `sqltest.NewDB(t)` — a dedicated database per call on the shared MariaDB service; reserved for
  store-level tests that want full isolation.

Construct the real store (`sql.NewCharacterStore(db)`, ...) and assert on what it reads back, not
on captured in-memory state.

## Checklist before writing any test

1. Is this a player-facing flow? → tier 1: extend `tests/<domain>/` via `gameservertest`.
2. Is this a pure function (codec/formula/config/crypt)? → tier 2 `<pkg>_core_test.go`.
3. Neither, and no behavior suite covers the domain yet? → write the behavior suite first
   (or extend an adjacent one), then decide whether anything remains worth a core test.
4. Converting an existing fake? Follow "Fakes vs. real types" above; confirm the converted test
   asserts the same-or-superset of what the fake-based version proved.
