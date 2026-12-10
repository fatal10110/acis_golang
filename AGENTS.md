# Agent rules

The rules for this repository live in `CLAUDE.md` (`AGENTS.md` points to it) at the root of the outer
`acis_public/` workspace that contains this checkout next to `aCis_gameserver/` and `aCis_datapack/`
(this repository's own `aCis_datapack/` is a test copy of the latter without geodata).
Launch agents from that workspace root and read that file first. Scoped guides stay in
[`docs/agents/`](docs/agents/); package rules in
[`internal/gameserver/network/AGENTS.md`](internal/gameserver/network/AGENTS.md).

The packages under [`shared/`](shared/) have a consumer outside this repository: a change to one of
their exported names or to their behavior is a version bump, and the pull request says so.
