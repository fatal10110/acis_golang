# 0014. Put the code that outside clients need in a nested `shared` module

- **Status:** Accepted
- **Date:** 2026-12-10
- **Sources:** issue #5652 (owner approved the layout)

## Context

A client that plays through the real protocol, such as
[acis_golang_bot](https://github.com/fatal10110/acis_golang_bot), needs the server's wire encoding,
ciphers and geodata format. It is its own Go module, and Go does not let another module import
`internal/` packages, where all our code was. So it kept hand-made copies. A copy drifts silently:
nothing fails until a live run against the server does.

## Decision

We keep that code in `shared/`, a second Go module in this repository
(`github.com/fatal10110/acis_golang/shared`). The server module requires it and points at the
directory with a `replace`, so one checkout always builds both together. An outside consumer pins it
at a commit of `main` by pseudo-version; a `shared/vX.Y.Z` tag is optional, and the deploy workflow
ignores it because it runs on a published release only.

The first packages are the ones that needed no refactor: `wire`, `crypt`, `login/crypt`, `cipher`,
`geo/block` and `geo/reader`, plus the `decodefuzz` helper their fuzz tests share with the server's.
They moved; the old import paths are gone.

The combat arithmetic and the types it is written over followed (#5654), so that a client estimating a
fight calls the server's own functions instead of copying them: `skill/statbonus`, `skill/stat`,
`skill/funcs`, `skill/formulas`, `skill/conditions`, `model/item`, `model/skill`, `model/location`,
`model/geometry`, and the helpers those import (`commons`, `commons/rnd`, `commons/textfmt`).

So did the opcodes of the game and login connections, in `opcode` (#5653): a client needed the values,
and the packet packages that declared them compile most of the server. Those packages keep their own
names and forward to it.

The system message ids and the other numbers server packets carry followed, in `network/wireconst`
(#5669), for the same reason and with the same forwarding names. Enum types are aliases, so a value
crosses between the two packages without a conversion.

Then the static door templates, in `model/door` (#5656): shaping a closed door into geodata needs the
template only, and the server's door package also holds the live door and everything it imports. That
package keeps the names and forwards to it.

Then the terrain engine, region loader and pathfinder, in `geo`, `geo/engine`, `geo/dynamic`,
`geo/geodata` and `geo/pathfind` (#5656), so that a client moves over the same ground the server
does. They take plain values: reading `geoengine.properties` into them stays on the server
(`internal/gameserver/geo/geoconfig`), because the properties reader is the server's configuration
layer and a client has its own. The `geoprobe` query code stays on the server too.

Then the step arithmetic of a move, in `geo/walk` (#5656): a client predicts where each move it sends
will stop. The server's mover takes every ground step from it, and `geoprobe` replays whole walks with
it. Swimming and flying share its leg arithmetic, but their heights, which depend on water zones, stay
in the mover.

Then the game client packets, in `network/clientpackets` (#5657): each packet's struct with its
decoder, which the server runs, and its encoder, which a client runs. The old import path is gone.

Game server packets follow a few at a time, in `network/serverpackets`: the struct, the encoder the
server runs and the decoder a client runs. The server's package keeps the functions that build a
frame from server values, so its callers do not change.

Then the datapack loaders start to follow (#5655), with the types they fill, so that a client reads a
datapack file with the code the server reads it with: `data/xml` holds the loaders, `data/xmlread`
the attribute and file readers they share with the loaders still on the server, and the types are in
`model/recipe`, `model/buylist`, `model/henna`, `model/multisell` and `model/travel`. The old type
import paths are gone. A shared loader takes no logger: a file or row it cannot load is its returned
error, and what it passed over without failing (an element or attribute it does not know, a row it
skipped) goes to a function the caller may give it (`xml.OnProblem`). The server gives none.

## Consequences

- Server and client run one implementation of the encoding, and a protocol change is one pull
  request.
- The exported names and behavior under `shared/` are now a public API. Changing one is a new version
  for a consumer, and the pull request says so.
- `shared/` imports no server package. The compiler would not stop it, since the module path sits
  under the server's, so `shared/boundary_test.go` fails on such an import or a `go.mod` requirement.
- `./...` stops at a module boundary. CI tests, lints and format-checks both modules, and the
  `Makefile` targets cover both.
- A behavior only a client wants is an option the server does not turn on
  (`wire.NewResumableFrameReader`).

## Alternatives considered

- **Move the packages out of `internal/` in the server module.** A consumer would then depend on the
  whole server module: its dependencies, and a download that carries the datapack copy.
- **A third repository.** Every protocol change would become two pull requests in two repositories.
- **The client in this repository.** It would let a client import server internals it should only
  know through the protocol.
- **Keep the copies.** Drift is found only by live runs.
