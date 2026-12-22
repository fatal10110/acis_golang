# Network package agent rules

These rules apply to every change under `internal/gameserver/network`. Workspace-wide rules in the
outer `acis_public/CLAUDE.md` still apply.

## Packet impact is part of scope

Before planning, identify the client-visible packet surface of the behavior being changed. The
completion check at the end of this file confirms it.

- Start from the relevant milestone and packet appendices in
  `../../../../aCis_gameserver/docs/go-rewrite/`, including opcode and field-layout documents.
- Search the behavioral source for inbound handlers and outbound sends: handler registration,
  client packets, server packets, direct sends, broadcasts, and packet imports are all scope clues.
- List related inbound and outbound packets for any client-visible data, world, movement, door,
  teleport, item, inventory, skill, combat, death, pet, quest, clan, store, manor, recipe, henna, or
  similar flow.
- Implement and wire packets required by the current milestone. If a packet depends on a deliberately
  later system, document the dependency, reason, and future integration point.
- Never leave an accepted opcode as an undocumented no-op or omit an expected send silently.

## Adding an inbound opcode

The value is written once, in `shared/opcode` (`gameclient.go`): `GameClient<Name>`, typed `uint16`
when it is an Extended sub-opcode. `shared/network/clientpackets` only forwards it
(`Opcode<Name> = opcode.GameClient<Name>`), beside the packet's layout: the struct, `Decode<Name>`
and `Encode<Name>` in one file. The encoder appends the whole payload, opcode included, to the
`*wire.Writer` it is given, and writes a conditional field exactly when the decoder reads it. Add the
packet to `gameDecoders` (a hand-built seed) and `roundTrips`; the tests there fail without both.
An outbound opcode does the same with `GameServer<Name>` in `gameserver.go` and `serverpackets`
(its layout is below). A login packet does the same with `LoginClient<Name>` in
`shared/login/clientpackets` or `LoginServer<Name>` in `shared/login/serverpackets`: the struct,
`Encode<Name>` and `Decode<Name>` in one file, with a round trip in that package's tests (the
login server builds the payload itself; a client cuts a decrypted frame down with
`serverpackets.Unpad`). `TestPacketOpcodesForwardToTheSharedPackage` fails on a value written in a
packet package. `shared/` is a public API: the pull request says what it adds.

A system message id, and any type, state or flag value a server packet field takes, is written once
too, in `shared/network/wireconst`; `serverpackets` forwards it under the same name
(`SystemMessage<Name> = wireconst.SystemMessage<Name>`, an enum type as a type alias).
`TestPacketNumbersForwardToTheSharedPackage` fails on a numeric constant written in `serverpackets`
that is not listed there as local.

## Adding an outbound packet

The layout goes in `shared/network/serverpackets`: a struct of the wire fields, `Encode<Name>` and
`Decode<Name>` in one file. The encoder appends the whole payload, opcode included, to the
`*wire.Writer` it is given. The decoder consumes exactly that payload and refuses whatever the
encoder never writes (a fixed field with another value, a flag other than 0 or 1, a count the bytes
left cannot hold). A layout that depends on state decodes with the condition the encoder used; if
that condition is not in the packet, the decoder takes it as a parameter. A packet with nothing the
sender chooses has the two functions and no struct. Add it to `roundTrips`, which also seeds the
fuzz target, and to `TestSharedDecodersReadTheReferencePackets`. Where the server picks rows from a
longer list (the clan roster), also export an encoder of the head and one of a row, so the `Frame`
function writes them without building a second list.

The `Frame<Name>` function stays in `serverpackets`: it turns server values into the struct and
calls the encoder on a pooled writer from `newWriter`. Call the encoder directly, not through a
function value, so a slice field does not escape to the heap. A packet that takes server model
types keeps the model-to-fields step there, and so does every rule about what a viewer is shown;
`serverpackets` writes no body of its own.

Inbound frames dispatch through the registries in `client_dispatch.go`: `newGameInbound` keys the
opcode byte, `newGameExInbound` the Extended sub-opcode. A new packet is one `register(...)` line
(`registerCapped` for an item-list request with the per-packet cap, `registerFrame` only for a
handler that reads the raw frame) plus one handler method; wrap a handler that acts on the player
in the world with `whenLive` (`whenLiveCtx` when it needs the connection's context). The adapter owns the decode policy (short frame disconnects pre-auth
or past the underflow threshold, any other decode error drops the frame), so handlers never repeat
it. Allow a new opcode byte for its states in `allowedOpcodes` (`state.go`). An opcode byte that
means something else in one state gets that state's handler in `stateInbound`; a state that allows
only some Extended sub-opcodes lists them in `stateExInbound`, and every other sub-opcode is counted
as an unknown packet there. Never branch on the client state inside a handler to pick a meaning.
`TestEveryAcceptedOpcodeHasAHandler` fails when an allowed opcode byte has no handler in its state,
a `gameInbound` handler is allowed in no state, a `stateInbound` handler is not allowed in its state,
or a `stateExInbound` state does not accept `OpcodeExtended`. Do not dispatch
on opcodes in `client_loop.go`: it only reads, gates, and hands the frame to the registry.

## Exact protocol behavior

Verify opcode, field order and width, byte order, state gating, send/broadcast target, packet order,
and framing. Use known-good byte fixtures, focused packet tests, or `cmd/packetdiff`; do not recreate
expected bytes from the encoder being tested.

Search both sides of a flow. A correct decoder with a missing response, or a correct packet type sent
in the wrong order, is incomplete behavior.

## Rejections match the reference

Every rejection branch in a handler for a client action sends exactly what the reference sends there.
After decoding a request, check the reference for each early return: a missing object, invalid state,
insufficient material, inactive session, ownership failure, or domain rejection. Where it answers,
send the same answer:

- the appropriate domain packet;
- a system message;
- `ActionFailed` when that is the protocol contract.

Where the reference sends nothing, send nothing, and say so in a comment at the branch. Do not add an
`ActionFailed` the reference does not send, and do not drop one it does. The only exceptions are the
owner-approved "Parity exception" entries in
[`../../../docs/agents/porting-playbook.md`](../../../docs/agents/porting-playbook.md): keep those,
and add one only on an owner decision. Walk every early return,
including errors returned by domain services. Extend `silent_action_test.go` for every new rejection
branch the reference answers, and assert a silent one in `tests/<domain>/`; passing registration
checks alone is not sufficient.

Rejections are not the only way to leave a client's pending action outstanding: some flows must also
release the click when the action *succeeds*, and others must not. Before adding or changing a handler
for a client action, read
[`../../../docs/agents/action-response-contract.md`](../../../docs/agents/action-response-contract.md).

## Orchestration boundary

Network code decodes fields, resolves session/world context, calls a domain API, and translates a
typed outcome into packets. It does not own target rules, skill or cast validation, costs, HP/MP
changes, item filtering, trade or pet rules, persistence decisions, or other game rules.

If a handler needs substantial rule logic, move that logic into a focused domain package first. Keep
the network-facing outcome explicit enough to map every success and rejection branch.

## Concurrency and lifecycle

- One goroutine writes each connection; other goroutines enqueue work through the owned path.
- Session and handler dependencies have documented ownership and cancellation.
- Do not hold a state lock while sending a packet, performing database I/O, or calling unknown code.
- Run focused race tests for changed shared state or lifecycle behavior.

## Completion check

Before completion, confirm the inbound/outbound packet list, opcode and field layout, state gates,
send order, rejection responses, pending-action release on both success and rejection paths, byte
fixtures, `silent_action_test.go` coverage, domain boundary, concurrency ownership, and every explicit
deferral.
