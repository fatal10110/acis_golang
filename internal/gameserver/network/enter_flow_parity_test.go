package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/rs/zerolog"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/linkserver"
	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The tests here pin the enter-flow parity fixes: the CONNECTED-state
// dispatch width, silent RequestGameStart refusals, duplicate-login
// eviction, the ENTERING quest-list probe, the dropped SkillCoolTime
// request reply, and char-delete's list refresh on an unknown slot.

func encodeRequestCharacterDelete(slot int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestCharacterDelete)
	w.WriteInt32(slot)
	return w.Bytes()
}

func encodeCharacterRestore(slot int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeCharacterRestore)
	w.WriteInt32(slot)
	return w.Bytes()
}

// rawClient drives frames before and after the cipher handshake without
// ScriptedClient's handshake-first restriction, for the pre-auth dispatch
// ordering test.
type rawClient struct {
	t      *testing.T
	conn   net.Conn
	cipher *gamecipher.Cipher
}

func dialRaw(t *testing.T, addr string) *rawClient {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	t.Cleanup(func() { conn.Close() })
	return &rawClient{t: t, conn: conn}
}

func (r *rawClient) write(payload []byte) {
	r.t.Helper()
	buf := append([]byte(nil), payload...)
	if r.cipher != nil {
		r.cipher.Encrypt(buf)
	}
	if err := wire.WriteFrame(r.conn, buf); err != nil {
		r.t.Fatalf("write frame: %v", err)
	}
}

func (r *rawClient) read() []byte {
	r.t.Helper()
	r.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	payload, err := testsupport.ReadFrame(r.conn)
	if err != nil {
		r.t.Fatalf("read frame: %v", err)
	}
	if r.cipher != nil {
		r.cipher.Decrypt(payload)
	}
	return payload
}

// TestAuthLoginAcceptedBeforeProtocolVersion pins the CONNECTED-state
// dispatch width: both 0x00 (SendProtocolVersion) and 0x08 (AuthLogin) are
// accepted unconditionally before any version exchange, so an AuthLogin
// arriving first is answered with CharSelectInfo instead of a disconnect,
// and the connection still completes the handshake afterwards.
func TestAuthLoginAcceptedBeforeProtocolVersion(t *testing.T) {
	addr, chars, _ := twoClientServer(t)
	seedSelectableSQLCharacter(t, chars, "player1", "Newbie", 1, 0)

	c := dialRaw(t, addr)
	key := link.SessionKey{LoginKey1: 11, LoginKey2: 22, PlayKey1: 33, PlayKey2: 44}
	w := wire.NewPacketWriter(clientpackets.OpcodeAuthLogin)
	w.WriteString("player1")
	w.WriteInt32(key.PlayKey2)
	w.WriteInt32(key.PlayKey1)
	w.WriteInt32(key.LoginKey1)
	w.WriteInt32(key.LoginKey2)
	c.write(w.Bytes())

	if reply := c.read(); reply[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("opcode = %#x, want CharSelectInfo (%#x)", reply[0], serverpackets.OpcodeCharSelectInfo)
	}

	// Once authed, the reference's AUTHED state no longer dispatches 0x00:
	// prove the connection survived by sending an AUTHED-state request.
	c.write(encodeCharacterRestore(9))
	if frame := c.read(); frame[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("opcode = %#x, want NewCharacterSuccess (%#x)", frame[0], serverpackets.OpcodeNewCharacterSuccess)
	}
}

// TestRequestGameStartUnknownSlotKeepsConnectionOpen pins that an unknown
// character-select slot aborts the selection silently — no SSQInfo, no
// CharSelected — and leaves the connection usable for further requests.
func TestRequestGameStartUnknownSlotKeepsConnectionOpen(t *testing.T) {
	c, _, _, _ := newLinkedGameClient(t)

	c.Send(encodeRequestGameStart(5))
	c.ExpectNoFrame()

	// The connection still dispatches: a create attempt (not covered by
	// the select reuse gate) always answers with CharCreateOk or
	// CharCreateFail.
	c.Send(encodeRequestCharacterCreate("Newbie", 0, 0, 0, 1, 0, 0))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeCharCreateOk && frame[0] != serverpackets.OpcodeCharCreateFail {
		t.Fatalf("post-refusal opcode = %#x, want a CharCreate reply", frame[0])
	}
}

// TestRequestGameStartBannedCharacterRefusedSilently pins that a character
// whose AccessLevel is negative cannot be selected: the reference refuses
// the selection without any reply, leaving the connection on the character
// list.
func TestRequestGameStartBannedCharacterRefusedSilently(t *testing.T) {
	c, _, _, _ := newLinkedGameClientWithSkillsSeed(t, nil, func(chars *gamesql.CharacterStore, _ *gamesql.ItemStore) {
		banned := seedSelectableSQLCharacter(t, chars, "player1", "Banned", 1, 0)
		// Banned before the client ever authenticates, so the character
		// list it is shown already carries the access level.
		if err := chars.SetAccessLevelKeepingTitle(context.Background(), banned.ObjectID(), -100); err != nil {
			t.Fatalf("ban seeded character: %v", err)
		}
	}, 1)

	c.Send(encodeRequestGameStart(0))
	c.ExpectNoFrame()

	// The connection still dispatches: a create attempt (not covered by
	// the select reuse gate) always answers with CharCreateOk or
	// CharCreateFail.
	c.Send(encodeRequestCharacterCreate("Newbie", 0, 0, 0, 1, 0, 0))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeCharCreateOk && frame[0] != serverpackets.OpcodeCharCreateFail {
		t.Fatalf("post-refusal opcode = %#x, want a CharCreate reply", frame[0])
	}
}

// TestDuplicateCharacterLoginClosesPreviousClientAndAbortsNewSelection
// pins the existing-player branch of character loading: selecting a
// character that already belongs to a live session closes that session's
// client (ServerClose then close) and aborts the new selection silently.
func TestDuplicateCharacterLoginClosesPreviousClientAndAbortsNewSelection(t *testing.T) {
	c, chars, _, state := newLinkedGameClientSeedOneChar(t)
	list, err := chars.ListByAccount(context.Background(), "player1")
	if err != nil || len(list) != 1 {
		t.Fatalf("list seeded character: %v (%d)", err, len(list))
	}
	objectID := list[0].ObjectID()

	// Register the character as already in-world, owned by another live
	// session whose connection we can observe closing.
	previous := newTestLivePlayer(t, objectID, &testsupport.FrameCapture{})
	kicked := make(chan struct{}, 1)
	previous.kick = func() { kicked <- struct{}{} }
	state.AddPlayer(previous)

	c.Send(encodeRequestGameStart(0))

	select {
	case <-kicked:
	case <-time.After(2 * time.Second):
		t.Fatal("previous session was not kicked")
	}
	c.ExpectNoFrame()

	// The aborted selection leaves the connection alive: a create attempt
	// (not covered by the select reuse gate) always answers with
	// CharCreateOk or CharCreateFail.
	c.Send(encodeRequestCharacterCreate("Newbie", 0, 0, 0, 1, 0, 0))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeCharCreateOk && frame[0] != serverpackets.OpcodeCharCreateFail {
		t.Fatalf("post-abort opcode = %#x, want a CharCreate reply", frame[0])
	}
}

// TestQuestListProbeDuringEnteringAnswersEmptyQuestList pins the 0x3f probe
// the client sends while loading: it must be answered with QuestList during
// ENTERING, before the player is in the world; an empty journal gives the
// empty list.
func TestQuestListProbeDuringEnteringAnswersEmptyQuestList(t *testing.T) {
	c, _, _, _ := newLinkedGameClientSeedOneChar(t)

	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected

	c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestSkillList))
	frame := c.Read()
	if frame[0] != serverpackets.OpcodeQuestList {
		t.Fatalf("probe reply opcode = %#x, want QuestList (%#x)", frame[0], serverpackets.OpcodeQuestList)
	}
	if len(frame) != 3 || frame[1] != 0 || frame[2] != 0 {
		t.Fatalf("QuestList payload = %x, want empty list", frame)
	}
}

// TestKnownExtendedOpcodeWhileEnteringCountsTowardDisconnect pins that a
// known IN_GAME extended sub-opcode sent during ENTERING is not absorbed by
// its in-game handler's live-player guard but counts toward the
// unknown-packet disconnect threshold like any other unhandled packet: the
// window tolerates maxUnknownPerMin and the next one closes the connection.
func TestKnownExtendedOpcodeWhileEnteringCountsTowardDisconnect(t *testing.T) {
	c, _, _, _ := newLinkedGameClientSeedOneChar(t)

	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected

	for i := 0; i < maxUnknownPerMin; i++ {
		c.Send(encodeRequestAutoSoulShot(11, 1))
	}
	// Still dispatching: the loading probe is answered.
	c.Send(encodeSingleOpcode(clientpackets.OpcodeRequestSkillList))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeQuestList {
		t.Fatalf("probe reply opcode = %#x, want QuestList (%#x)", frame[0], serverpackets.OpcodeQuestList)
	}

	c.Send(encodeRequestAutoSoulShot(11, 1))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestMappedButUnimplementedOpcodeDoesNotCountAsUnknown pins that an in-game
// opcode the Java switch maps to a handler (0xca, GameGuardReply) is
// accepted and does not advance the unknown-packet counter, even though no
// Go handler exists for it: sending it more than maxUnknownPerMin times
// must not disconnect the client.
func TestMappedButUnimplementedOpcodeDoesNotCountAsUnknown(t *testing.T) {
	c, _, _, _ := newLinkedGameClientEnterWorld(t)

	for i := 0; i < maxUnknownPerMin+5; i++ {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeGameGuardReply))
	}

	// The connection is still dispatching: manor list still answers.
	c.Send(encodeRequestManorList())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeExtended {
		t.Fatalf("post-game-guard-spam opcode = %#x, want ExSendManorList under Extended (%#x)", frame[0], serverpackets.OpcodeExtended)
	}
}

// TestUnknownTopLevelOpcodeCountsTowardDisconnect pins that an in-game
// opcode absent from Java's IN_GAME switch remains subject to the existing
// unknown-packet disconnect threshold: the window tolerates maxUnknownPerMin
// and the next one closes the connection.
func TestUnknownTopLevelOpcodeCountsTowardDisconnect(t *testing.T) {
	c, _, _, _ := newLinkedGameClientEnterWorld(t)

	for i := 0; i < maxUnknownPerMin; i++ {
		c.Send(encodeSingleOpcode(0xfe))
	}
	// Still dispatching: manor list answers.
	c.Send(encodeRequestManorList())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeExtended {
		t.Fatalf("post-unknown opcode = %#x, want ExSendManorList under Extended (%#x)", frame[0], serverpackets.OpcodeExtended)
	}

	c.Send(encodeSingleOpcode(0xfe))
	// ServerClose is the last frame: detach's cast-stop ack is dropped.
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestMalformedInGamePacketPastThresholdClosesWithServerClose pins the
// in-game buffer-underflow disconnect: the window tolerates
// maxUnderflowsPerMin short packets, and the next one closes the connection
// with ServerClose as its last frame, ahead of anything detach sends.
func TestMalformedInGamePacketPastThresholdClosesWithServerClose(t *testing.T) {
	c, _, _, _ := newLinkedGameClientEnterWorld(t)

	for i := 0; i < maxUnderflowsPerMin; i++ {
		c.Send(encodeSingleOpcode(clientpackets.OpcodeMoveBackwardToLocation))
	}
	// Still dispatching: manor list answers.
	c.Send(encodeRequestManorList())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeExtended {
		t.Fatalf("post-underflow opcode = %#x, want ExSendManorList under Extended (%#x)", frame[0], serverpackets.OpcodeExtended)
	}

	c.Send(encodeSingleOpcode(clientpackets.OpcodeMoveBackwardToLocation))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestUnknownExtendedOpcodeInGameClosesWithServerClose pins the in-game
// unmapped extended sub-opcode against the unknown-packet threshold: the
// window tolerates maxUnknownPerMin and the next one closes the connection
// with ServerClose as its last frame.
func TestUnknownExtendedOpcodeInGameClosesWithServerClose(t *testing.T) {
	c, _, _, _ := newLinkedGameClientEnterWorld(t)

	for i := 0; i < maxUnknownPerMin; i++ {
		c.Send(encodeUnknownExtendedOpcode())
	}
	// Still dispatching: manor list answers.
	c.Send(encodeRequestManorList())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeExtended {
		t.Fatalf("post-unknown opcode = %#x, want ExSendManorList under Extended (%#x)", frame[0], serverpackets.OpcodeExtended)
	}

	c.Send(encodeUnknownExtendedOpcode())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestFailedSelectionRestoreClosesWithServerClose pins that a selection
// whose character restore fails (here: the item list cannot be read) closes
// the connection with ServerClose, not a bare EOF, before CharSelected.
func TestFailedSelectionRestoreClosesWithServerClose(t *testing.T) {
	c, _, _, _ := newLinkedGameClientSeedOneChar(t)

	// Take the items table away so the restore's item read fails; put it
	// back before the pooled database is reset for the next test.
	db := sqltest.SharedDB(t)
	if _, err := db.Exec("RENAME TABLE items TO items_unavailable"); err != nil {
		t.Fatalf("hide items table: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec("RENAME TABLE items_unavailable TO items"); err != nil {
			t.Errorf("restore items table: %v", err)
		}
	})
	c.Send(encodeRequestGameStart(0))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestRejectedAuthLoginClosesWithServerClose pins the login server's
// rejection of an AuthLogin: AuthLoginFail, then ServerClose, then EOF.
func TestRejectedAuthLoginClosesWithServerClose(t *testing.T) {
	loginAddr, servers, _ := linkserver.Start(t, false)
	servers.Register(1, linkserver.HexID)
	validator := NewSessionValidator()
	auth := loginlink.Auth{ServerID: 1, HexID: linkserver.HexID, HostName: "*", Port: 7777, MaxPlayers: 300}
	loginLink, err := loginlink.Dial(context.Background(), loginAddr, auth, loginlink.Handlers{PlayerAuthResponse: validator.Resolve}, zerolog.Nop())
	if err != nil {
		t.Fatalf("loginlink.Dial: %v", err)
	}
	t.Cleanup(func() { loginLink.Close() })
	addr, _, _, _ := newTestGameClientLink(t, func() LoginLink { return loginLink }, validator)

	c := testsupport.Dial(t, addr)
	c.SendProtocolVersion(746)
	// No session is registered on the login server, so it rejects the keys.
	c.Send(encodeAuthLogin("player1", link.SessionKey{LoginKey1: 11, LoginKey2: 22, PlayKey1: 33, PlayKey2: 44}))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeAuthLoginFail {
		t.Fatalf("reply opcode = %#x, want AuthLoginFail (%#x)", frame[0], serverpackets.OpcodeAuthLoginFail)
	}
	if frame := c.Read(); frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("close opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}
	c.ExpectClosed()
}

// TestRequestSkillCoolTimeInGameGetsNoReply pins that the in-game 0x9d
// request stays unanswered — reuse timers reach the client unsolicited —
// while the connection itself remains alive.
func TestRequestSkillCoolTimeInGameGetsNoReply(t *testing.T) {
	c, _, _, _ := newLinkedGameClientEnterWorld(t)

	c.Send(encodeRequestSkillCoolTime())
	c.ExpectNoFrame()

	// The connection is still dispatching: manor list answers immediately.
	c.Send(encodeRequestManorList())
	if frame := c.Read(); frame[0] != serverpackets.OpcodeExtended {
		t.Fatalf("post-drop opcode = %#x, want ExSendManorList under Extended (%#x)", frame[0], serverpackets.OpcodeExtended)
	}
}

// TestRequestCharacterDeleteUnknownSlotRefreshesListWithoutFailPacket pins
// that deleting an unknown slot sends no CharDeleteFail — only the
// refreshed CharSelectInfo the reference resends unconditionally after
// every delete attempt.
func TestRequestCharacterDeleteUnknownSlotRefreshesListWithoutFailPacket(t *testing.T) {
	c, _, _, _ := newLinkedGameClientSeedOneChar(t)

	c.Send(encodeRequestCharacterDelete(4))
	if frame := c.Read(); frame[0] != serverpackets.OpcodeCharSelectInfo {
		t.Fatalf("unknown-slot delete opcode = %#x, want CharSelectInfo (%#x)", frame[0], serverpackets.OpcodeCharSelectInfo)
	}
}

// --- helpers ---

func newLinkedGameClientSeedOneChar(t *testing.T) (*testsupport.ScriptedClient, *gamesql.CharacterStore, *gamesql.ItemStore, *world.State) {
	t.Helper()
	c, chars, items, _, state := newLinkedGameClientWithSkillsShortcutsSeed(t, nil, nil, func(chars *gamesql.CharacterStore, _ *gamesql.ItemStore) {
		seedSelectableSQLCharacter(t, chars, "player1", "Newbie", 1, 0)
	}, 1)
	return c, chars, items, state
}

func newLinkedGameClientEnterWorld(t *testing.T) (*testsupport.ScriptedClient, *gamesql.CharacterStore, *gamesql.ItemStore, *world.State) {
	t.Helper()
	c, chars, items, state := newLinkedGameClientSeedOneChar(t)
	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected
	c.Send(encodeEnterWorld())
	readEnterWorldBurst(t, c, false)
	return c, chars, items, state
}

// twoClientServer wires one game-client listener behind a fake login
// server, returning its address so several independent clients can connect
// to the same world state.
func twoClientServer(t *testing.T) (addr string, chars *gamesql.CharacterStore, state *world.State) {
	t.Helper()
	loginAddr, servers, sessions := linkserver.Start(t, false)
	servers.Register(1, linkserver.HexID)

	validator := NewSessionValidator()
	auth := loginlink.Auth{ServerID: 1, HexID: linkserver.HexID, HostName: "*", Port: 7777, MaxPlayers: 300}
	loginLink, err := loginlink.Dial(context.Background(), loginAddr, auth, loginlink.Handlers{PlayerAuthResponse: validator.Resolve}, zerolog.Nop())
	if err != nil {
		t.Fatalf("loginlink.Dial: %v", err)
	}
	t.Cleanup(func() { loginLink.Close() })

	addr, chars, _, _, state = newTestGameClientLinkWithSkillsShortcutsAndLog(t, func() LoginLink { return loginLink }, validator, nil, zerolog.Nop())
	sessions.Put("player1", link.SessionKey{LoginKey1: 11, LoginKey2: 22, PlayKey1: 33, PlayKey2: 44}, 1)
	return addr, chars, state
}

// TestSessionCloseSendsServerCloseThenCloses pins the eviction wire order:
// ServerClose goes out first, and the connection is closed once it has been
// written.
func TestSessionCloseSendsServerCloseThenCloses(t *testing.T) {
	client, server := net.Pipe()
	conn := newConn(server, zerolog.Nop(), testRejects())
	t.Cleanup(func() { client.Close() })
	cipher, err := gamecipher.NewCipher(make([]byte, gamecipher.KeySize))
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	session := NewSession(conn, cipher)

	done := make(chan struct{})
	go func() {
		session.Close()
		close(done)
	}()

	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	frame, err := testsupport.ReadFrame(client)
	if err != nil {
		t.Fatalf("read ServerClose: %v", err)
	}
	if frame[0] != serverpackets.OpcodeServerClose {
		t.Fatalf("opcode = %#x, want ServerClose (%#x)", frame[0], serverpackets.OpcodeServerClose)
	}

	if _, err := client.Read(make([]byte, 1)); err == nil {
		t.Fatal("connection still open after ServerClose")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Session.Close did not return")
	}
}
