# Verification policy

Verification has two levels: fast feedback while editing and complete gates before claiming an
implementation change is done.

## Focused checks during implementation

Choose the smallest command that exercises the changed behavior:

```bash
rtk go -C acis_golang test ./internal/gameserver/<affected-package>
rtk go -C acis_golang test ./internal/gameserver/<affected-package> -run '<FocusedTest>'
rtk go -C acis_golang test -race ./internal/gameserver/<affected-concurrent-package>
```

Use the equivalent `internal/loginserver/...`, `internal/commons/...`, or `cmd/...` package when that
is the actual scope (a package under `shared/` is its own module: `go -C acis_golang/shared test`). Do not repeatedly run the full repository suite after each small edit.

Contract-specific checks supplement unit tests:

- packets: opcode, byte layout, state gate, send order, rejection response, and `packetdiff` or
  committed byte fixtures;
- formulas: independent oracle vectors, including boundary, rounding, and overflow cases;
- loaders: same-file load counts and representative field dumps;
- geodata: `geoprobe` comparisons for movement, line of sight, and paths;
- script pages: `scriptpages.CheckPackage` against the committed page index (regenerate it with
  `cmd/pageindex` only when the datapack changes);
- script ports: `scriptfp.Check` against the committed reference fingerprints (literals, how
  often each NPC id is written outside event registrations, engine calls through `apimap.txt`,
  hook parent-call shape); regenerate the fingerprints and the engine call census with
  `cmd/scriptfp` when the reference or `apimap.txt` changes. The registrations themselves are
  compared with the reference manifest by `TestCatalogRegistrationsMatchReferenceManifest`;
- static script checks location: for a `quest/*`, `feature/*` or `teleport/*` package, a test that
  only runs `scriptfp.Check` and `scriptpages.CheckPackage` lives in the parent package as
  `<tree>/<pkg>_test.go`, named `Test<Pkg>…`, so all of them share one test binary; run one with
  `go test ./internal/gameserver/script/quest -run '^TestQ260'` (the sub-package itself reports
  `[no test files]`). A sub-package keeps its own test file only when the test uses its symbols;
- script engine contracts: run every row of the contract's goldens with `scriptcontract.Run`
  (`scriptcontract.Contracts` lists the tables per contract and slice); the probe goldens are
  regenerated only by `internal/gameserver/script/testdata/oracle/run.sh`;
- persistence: integration tests against the expected schema and transaction effects;
- concurrency: focused `-race` coverage and lifecycle cancellation.

## Server-initiated update checks

Rules for this class of change live in
[`server-initiated-updates.md`](server-initiated-updates.md); these are its checks. Unit tests assert
the changed value, not its delivery, so check delivery separately whenever a change touches rewards,
tasks, effect actions, AI, or any other server-driven path.

Confirm the new state has a live consumer:

```bash
go run golang.org/x/tools/cmd/deadcode@latest ./cmd/gameserver | rg 'gameserver/task/'
rg -n --multiline 'func \([a-zA-Z ]*[Ee]ffects\) [A-Z][A-Za-z]*\([^)]*\) *\{\}' cmd/gameserver
```

The first command lists ticking subsystems no production path constructs; the second lists
composition-root adapters whose methods are empty stubs. Both mean the subsystem runs, or appears to
run, while doing nothing. `deadcode` reports a method of an `fx`-provided type as reachable through
reflection even when nothing calls it, so for those types also confirm a real caller with `rg` before
concluding the subsystem is wired.

Then confirm the change is delivered: trace the mutating call to a `SendFrame`, a broadcast, or a
queue that a running task drains, and cover it with a domain test that counts runtime-hook calls.

## Complete implementation gates

Before claiming completion of a source-code change, the formatting check must print nothing, and
the build, vet and scoped tests must pass:

```bash
(cd <go-root> && golangci-lint fmt --diff)
rtk go -C <go-root> vet ./...
rtk go -C <go-root> build ./...
rtk go -C <go-root>/shared vet ./...
ACIS_REQUIRE_DATAPACK=1 rtk go -C <go-root> test -race -count=1 <changed packages> -run '<tests that exercise the change>'
```

Run only the tests the change can affect: the unit tests of the changed packages and the behavior
suites in `tests/<domain>/` that exercise the change, selected with `-run`. Do not run the full suite
(`go test ./...`, `./tests/...`, `./internal/...`, `make test`) locally: PR CI runs it on every push
and is the gate for everything except the geodata and reference suites (next section). The PR body lists the scoped
tests run and says "full suite: CI".

There is no separate integration tier: `go test ./...` is CI's only run and needs Docker (the
persistence suites boot MariaDB via testcontainers). The integration build tag was removed
tree-wide in #1682; never reintroduce it.

### Colima: the default test run needs an explicit Docker host and Ryuk disabled

The persistence suites spin up mariadb via testcontainers-go. On a machine running Colima instead of
Docker Desktop, the default socket discovery fails with `rootless Docker not found`, and even after
pointing at the Colima socket, testcontainers' Ryuk reaper sidecar fails to start (`error while
creating mount source path .../docker.sock: operation not supported`) because it bind-mounts the
socket the way Docker Desktop's layout expects, which Colima's does not match. Set both before
running the suite:

```bash
export DOCKER_HOST=unix://$HOME/.colima/default/docker.sock
export TESTCONTAINERS_RYUK_DISABLED=true
rtk go -C acis_golang test -race -count=1 ./...
```

Confirm the actual socket path with `docker context ls` first — `default/docker.sock` assumes the
default Colima profile. Disabling Ryuk only skips its container-cleanup sidecar; testcontainers still
tears down each container it starts.

### `sqltest.SharedDB`: pooled databases, one per running test

`sqltest.NewDB(t)` creates a fresh database and applies the schema for that single test. For a
package with many persistence tests, repeating the schema dominates wall-clock time.
`sqltest.SharedDB(tb)` instead checks a database out of a per-test-binary `dbtest.Pool` (Go
compiles each package's tests into its own binary, so the pool is per package). The test holds it until its
`tb.Cleanup`, which empties the tables and returns it. Sequential tests therefore reuse one
database, and each test running at the same time under `t.Parallel()` gets its own. Repeated
calls with the same `tb` return the same database.

- **Subtests:** a `t.Run` subtest is a different `tb`, so it gets a different database from its
  parent. Seed rows and call `gameservertest.Boot` on the same `t`.
- **Gameplay settings:** each `Boot` carries its own (`WithCancelLesserEffect`,
  `WithMagicFailures`, ...), so a test that overrides one may still call `t.Parallel()`. A new
  setting reaches its consumer through a constructor or option, never a package global.

The pooled databases outlive individual tests, so a package using `SharedDB` must add a
`TestMain` that drops them once, after every test in the package has run:

```go
func TestMain(m *testing.M) { os.Exit(dbtest.Main(m)) }
```

Without it the pooled databases would leak on the shared MariaDB instance, so `SharedDB` fails the
test when the package's `TestMain` does not call `dbtest.Main`. Add it to any new package that
adopts `SharedDB`. Another schema gets its own pool the same way `sqltest` does:
`dbtest.NewPool(dbtest.PoolConfig{Schema: ..., Seed: ...})`.

Use `NewDB` instead of `SharedDB` for a test that mutates the schema itself (e.g. dropping a table to
force a downstream failure), because the database goes back to the pool for the package's next test.

### Datapack, geodata and reference tests

The repository carries a copy of the datapack in `aCis_datapack/` (`data/xml`, `data/html`,
`data/serverNames.xml`, `sql`, `tools`, `build.xml`), byte for byte as the full checkout ships it,
plus the server's own additions, which the full checkout lacks:
`data/xml/spawnlist/custom_classmaster.xml` (the class master in the towns, #5419). The deploy
workflow packages this copy, so the additions reach production; keep them when resyncing the copy.
Every test that reads it resolves the path through `internal/testsupport/datapack` (the shared
module's geodata tests through `shared/geo/internal/datapack`), which searches the module root and
every ancestor, so the in-repo copy wins. CI sets `ACIS_REQUIRE_DATAPACK=1`:
a datapack test that cannot find its data fails there instead of skipping, so CI is their gate.

Two groups of test cannot run in CI. The owner accepts both as **local-only** (decision on #4426):
CI does not run them, no CI geodata store exists (a private release asset with `actions/cache` can be
revisited later), and `ACIS_REQUIRE_REFERENCE=0` stays in CI. The local run is their only gate.

- **geodata** (`datapack.Geodata`): the region files are too large for the repository. They are
  found in a full datapack checkout above the module (the outer `acis_public/aCis_datapack/`) or
  `ACIS_GEODATA_DIR`, and always skip without one, even under `ACIS_REQUIRE_DATAPACK`. The tests:
  - `shared/geo/engine`: `TestClosedDoorLiftOnSingleLayerCellsOfMultilayerBlocks`,
    `TestClosedDoorLiftOnEveryShippedDoor`, `TestQueriesMatchReferenceOnShippedGeodata`,
    `TestFlyThroughRoofOnShippedRegion`;
  - `shared/geo/geodata`: `TestCacheMatchesLegacyDecoderOnRealGeodata`,
    `TestNearestMatchesFileOrderScanAtMidpoints`;
  - `shared/geo/pathfind`: `TestFindGeodataResultsMatchCapturedFingerprint` and the
    benchmarks `BenchmarkGeodataQueries` and `BenchmarkFinderSearch` (both load `loadGeodataSample`).
- **reference** (`datapack.Reference`): they read `aCis_gameserver/`, which is not in the repository.
  A missing checkout skips, or fails when `ACIS_REQUIRE_REFERENCE` is set to anything but `0`;
  unset, it follows `ACIS_REQUIRE_DATAPACK`. CI sets `ACIS_REQUIRE_REFERENCE=0`. The tests:
  - `internal/testsupport/scriptfp`: `TestCommittedGoldensMatchReference`,
    `TestEveryListedScriptHasAFingerprint`, `TestHooksMatchProbeManifest`;
  - `internal/testsupport/scriptcontract`: `TestSourcesMatchReference`;
  - `internal/config`: `TestReferenceKeysGolden`;
  - `cmd/gameserver`: `TestMakerTypesMatchReference`;
  - `internal/gameserver/festival`: `TestSpawnTablesMatchTheReference`.

A change to geo code (readers, cache, pathfinding), or to what the reference tests cover
(`census.golden`, `apimap.txt`, the script-facing API or script content, config keys, maker types,
festival spawns), must run the related tests locally with `ACIS_REQUIRE_DATAPACK=1` and the
reference checkout present. Scope them with `-run`, confirm in `-v` output that they ran (a SKIP
verifies nothing), and report them in the PR body with each result, or "none related".
Re-find the full set with `rg -l 'datapack\.(Geodata|Reference)\(' --glob '*_test.go'`.

```bash
ACIS_REQUIRE_DATAPACK=1 rtk go -C <go-root> test -race -count=1 -v <packages> -run '<tests>'
# the shared module is its own module: run its packages from inside it
ACIS_REQUIRE_DATAPACK=1 rtk go -C <go-root>/shared test -race -count=1 -v ./geo/... -run '<tests>'
```

The in-repo copy mirrors the full datapack and is not edited on its own: change the full checkout
first (an owner decision), then resync the copy (`rsync -a --delete` of the listed paths), run
`ops/datapack-manifest.sh write`, and commit the copy and `ops/datapack.sha256` together. CI's
docker job runs `ops/datapack-manifest.sh check`, so an edit without a manifest refresh, or a
checkout that converted line endings, fails. A server run from the in-repo copy writes into
`data/` (crests, announcements); run servers from the full checkout instead.

The installed `rtk` version exposes compact `go test`, `go build`, and `go vet` wrappers.
Formatting is gofumpt, configured in `.golangci.yml`; `golangci-lint fmt` applies it. CI runs
`golangci-lint run` over the whole tree, which must stay at 0 issues: run
`(cd <go-root> && rtk err golangci-lint run <touched package dirs>)` before completion. If the binary is unavailable,
report it as unavailable, never as passed.

`shared/` is a module of its own, so `./...` and package paths at the root do not reach it. Run its
tests and lint from inside it: `rtk go -C <go-root>/shared test ./...` and
`(cd <go-root>/shared && rtk err golangci-lint run)`.

If an external integration service is unavailable, run all independent gates and report the exact
blocked test; do not convert the missing service into a passing result.

### Inbound-packet fuzzing

Changes to the frame reader, `wire.Reader`, login or link decryption, or any client or link packet
decoder also run the fuzz target that covers them for at least 60s (no database needed):

```bash
make -C acis_golang fuzz FUZZ=FuzzGameClientPackets   # one target
make -C acis_golang fuzz FUZZTIME=60s                  # all seven, 60s each
```

Each target fails on a panic or on a decode whose heap allocation exceeds 64 KiB plus 4x its input
(`shared/decodefuzz`). A new decoder joins its listener's table in the package's
`*_fuzz_test.go` with a well-formed seed; the `*FuzzSeedsDecode` test proves the seed decodes.

## Documentation and agent configuration

When only Markdown, TOML, JSON, YAML, or agent configuration changes, the full game-server suite is
not required unless another repository policy says otherwise. Instead:

- parse every changed TOML, JSON, and YAML file;
- validate installed-tool configuration with the tool's strict/local parser where available;
- check Markdown links and required headings;
- search for stale paths and contradictory duplicate rules;
- verify no source or shared data file changed;
- compare instruction line, word, and byte counts before and after.

## Completion evidence

Report the commands actually run and their exit status. Do not claim an unrun gate passed. Preserve
the exact-contract fixtures, packet-impact check, silent-rejection check, concurrency ownership, and
documented deferrals in the final review. For each shipped gap or out-of-scope item, report the live
follow-up issue number, confirm its comments were checked, and confirm that its body and milestone
cover the deferred work. For issue implementation, report the draft pull-request URL and confirm it
targets `main`, contains the issue-closing keyword, and includes only the scoped commit; omit this
only when the user explicitly requested local-only work. Before staging or opening the pull request,
audit the final diff for gaps and require `Gap audit: no shipped gaps` or one verified open issue,
checked comments, and milestone for every shipped gap.
