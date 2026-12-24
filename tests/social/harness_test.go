package social

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/flow"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// pair is a booted server with two dialed clients, Alice (the primary
// account) and Bobby, seeded but not yet in the world.
type pair struct {
	srv     *gameservertest.Server
	alice   *testsupport.ScriptedClient
	aliceID int32
	bobby   *testsupport.ScriptedClient
	bobbyID int32
}

func bootPair(t *testing.T, opts ...gameservertest.Option) *pair {
	t.Helper()
	srv := gameservertest.Boot(t, append([]gameservertest.Option{
		gameservertest.WithCharacter("Alice", 1, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
	}, opts...)...)
	p := &pair{
		srv:     srv,
		alice:   srv.Client,
		aliceID: srv.SoleObjectID(t),
		bobbyID: srv.SeedCharacterFor(t, "player2", "Bobby", 1, 0).ID,
	}
	p.bobby = srv.DialClient(t, "player2", 1)
	return p
}

// enterAll brings both players into the world and drains the mutual
// spawn noise.
func (p *pair) enterAll(t *testing.T) {
	t.Helper()
	startInWorld(t, p.alice)
	startInWorld(t, p.bobby)
	drainUntilQuiet(t, p.alice)
	drainUntilQuiet(t, p.bobby)
}

// third dials and enters a third player on its own account.
func (p *pair) third(t *testing.T, account, name string) (*testsupport.ScriptedClient, int32) {
	t.Helper()
	id := p.srv.SeedCharacterFor(t, account, name, 1, 0).ID
	c := p.srv.DialClient(t, account, 1)
	startInWorld(t, c)
	drainUntilQuiet(t, p.alice)
	drainUntilQuiet(t, p.bobby)
	drainUntilQuiet(t, c)
	return c, id
}

// awaitOffline lets time pass until objID has left the world.
func (p *pair) awaitOffline(t *testing.T, objID int32) {
	t.Helper()
	p.srv.AdvanceUntil(t, "player leaves the world", func() bool {
		_, ok := p.srv.State.Player(objID)
		return !ok
	})
}

// restart takes c's character back to character selection.
func (p *pair) restart(t *testing.T, c *testsupport.ScriptedClient, objID int32) {
	t.Helper()
	c.Send(wire.NewPacketWriter(clientpackets.OpcodeRequestRestart).Bytes())
	assertOpcode(t, c.Read(), serverpackets.OpcodeRestartResponse, "RestartResponse")
	p.awaitOffline(t, objID)
	drainUntilQuiet(t, c)
}

func (p *pair) setAccessLevel(t *testing.T, objID int32, level int) {
	t.Helper()
	if _, err := p.srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = ? WHERE obj_Id = ?", level, objID); err != nil {
		t.Fatalf("set access level of %d: %v", objID, err)
	}
}

func startInWorld(t *testing.T, c *testsupport.ScriptedClient) [][]byte {
	t.Helper()
	flow.SelectCharacter(t, c)
	c.Send(clientwire.EnterWorld())
	return readEnterWorldBurst(t, c)
}

// readEnterWorldBurst consumes the EnterWorld reply burst and returns its
// frames in wire order.
func readEnterWorldBurst(t *testing.T, c *testsupport.ScriptedClient) [][]byte {
	t.Helper()
	frames, _ := flow.ReadEnterWorldBurst(t, c, flow.EnterWorldBurst{
		Compass: gameservertest.ReadInitialCompass,
		// A client that already knows another player receives that player's
		// CharInfo ahead of its own burst.
		Skip: []byte{serverpackets.OpcodeCharInfo, serverpackets.OpcodeRelationChanged},
	})
	return frames
}

func encodeNamed(opcode byte, name string) []byte {
	w := wire.NewPacketWriter(opcode)
	w.WriteString(name)
	return w.Bytes()
}

func encodeFriendInvite(name string) []byte {
	return encodeNamed(clientpackets.OpcodeRequestFriendInvite, name)
}

func encodeFriendDel(name string) []byte {
	return encodeNamed(clientpackets.OpcodeRequestFriendDel, name)
}

func encodeAnswerFriendInvite(response int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestAnswerFriendInvite)
	w.WriteInt32(response)
	return w.Bytes()
}

func encodeFriendList() []byte {
	return wire.NewPacketWriter(clientpackets.OpcodeRequestFriendList).Bytes()
}

func encodeBlock(typ int32, name string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestBlock)
	w.WriteInt32(typ)
	if typ == clientpackets.BlockAdd || typ == clientpackets.BlockRemove {
		w.WriteString(name)
	}
	return w.Bytes()
}

func encodeFriendSay(message, recipient string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestSendL2FriendSay)
	w.WriteString(message)
	w.WriteString(recipient)
	return w.Bytes()
}

func encodeTradeRequest(objectID int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeTradeRequest)
	w.WriteInt32(objectID)
	return w.Bytes()
}

var drainUntilQuiet = flow.DrainFrames

var drainFrames = flow.DrainFrames

func assertSilent(t *testing.T, c *testsupport.ScriptedClient, what string) {
	t.Helper()
	if queued := c.ReadQueued(); len(queued) != 0 {
		t.Fatalf("%s: received %#x, want silence", what, queued[0][0])
	}
}

var assertOpcode = flow.AssertFrameOpcode

var assertStaticSystemMessage = flow.AssertStaticSystemMessage

// assertSystemMessageText asserts a SystemMessage with one text param.
func assertSystemMessageText(t *testing.T, frame []byte, messageID int, text string) {
	t.Helper()
	assertOpcode(t, frame, serverpackets.OpcodeSystemMessage, "SystemMessage")
	r := wire.NewReader(frame[1:])
	if id := r.ReadInt32(); id != int32(messageID) {
		t.Fatalf("system message id = %d, want %d", id, messageID)
	}
	if params := r.ReadInt32(); params != 1 {
		t.Fatalf("system message %d params = %d, want 1", messageID, params)
	}
	if typ := r.ReadInt32(); typ != serverpackets.SystemMessageParamText {
		t.Fatalf("system message %d param type = %d, want text", messageID, typ)
	}
	if got := r.ReadString(); got != text {
		t.Fatalf("system message %d text = %q, want %q", messageID, got, text)
	}
}

// assertAddResult asserts a FriendAddRequestResult.
func assertAddResult(t *testing.T, frame []byte, accepted bool) {
	t.Helper()
	assertOpcode(t, frame, serverpackets.OpcodeFriendAddRequestResult, "FriendAddRequestResult")
	want := int32(0)
	if accepted {
		want = 1
	}
	if got := wire.NewReader(frame[1:]).ReadInt32(); got != want {
		t.Fatalf("FriendAddRequestResult = %d, want %d", got, want)
	}
}

// assertL2Friend asserts an L2Friend row change.
func assertL2Friend(t *testing.T, frame []byte, action int32, name string, online bool, objectID int32) {
	t.Helper()
	assertOpcode(t, frame, serverpackets.OpcodeL2Friend, "L2Friend")
	r := wire.NewReader(frame[1:])
	gotAction, zero, gotName, gotOnline, gotID := r.ReadInt32(), r.ReadInt32(), r.ReadString(), r.ReadInt32(), r.ReadInt32()
	wantOnline := int32(0)
	if online {
		wantOnline = 1
	}
	if gotAction != action || zero != 0 || gotName != name || gotOnline != wantOnline || gotID != objectID {
		t.Fatalf("L2Friend = (%d, %d, %q, %d, %d), want (%d, 0, %q, %d, %d)", gotAction, zero, gotName, gotOnline, gotID, action, name, wantOnline, objectID)
	}
}

// relationRow reads the character_relations flags of the pair a, b (lower
// id first), or -1 when there is no row.
func relationRow(t *testing.T, p *pair, a, b int32) int {
	t.Helper()
	if a > b {
		a, b = b, a
	}
	var rel int
	err := p.srv.DB.QueryRowContext(context.Background(), "SELECT relation FROM character_relations WHERE char_id = ? AND friend_id = ?", a, b).Scan(&rel)
	if err != nil {
		return -1
	}
	return rel
}
