// Package flow holds the client-side steps and frame assertions that several
// behavior suites take, so the suites share one copy of each.
//
// It imports neither the game server's network package nor gameservertest, so
// the tests of both can use it too.
package flow

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SelectCharacter selects the character in slot 0 and consumes the two
// replies, SSQInfo and CharSelected. EnterWorld is the caller's to send.
func SelectCharacter(tb testing.TB, c *testsupport.ScriptedClient) {
	tb.Helper()
	c.Send(clientwire.RequestGameStart(0))
	AssertFrameOpcode(tb, c.Read(), serverpackets.OpcodeSSQInfo, "game start SSQInfo")
	AssertFrameOpcode(tb, c.Read(), serverpackets.OpcodeCharSelected, "game start CharSelected")
}

// DrainFrames returns every frame the server has queued to the client once it
// has caught up (see ScriptedClient.ReadQueued). A caller that only needs a
// quiet stream ignores the result.
func DrainFrames(tb testing.TB, c *testsupport.ScriptedClient) [][]byte {
	tb.Helper()
	return c.ReadQueued()
}

// AssertFrameOpcode fails the test unless frame, named what, starts with want.
func AssertFrameOpcode(tb testing.TB, frame []byte, want byte, what string) {
	tb.Helper()
	if len(frame) == 0 {
		tb.Fatalf("%s frame never arrived", what)
	}
	if frame[0] != want {
		tb.Fatalf("%s opcode = %#x, want %#x", what, frame[0], want)
	}
}

// AssertStaticSystemMessage fails the test unless frame is the SystemMessage
// with messageID and no parameters.
func AssertStaticSystemMessage(tb testing.TB, frame []byte, messageID int) {
	tb.Helper()
	AssertFrameOpcode(tb, frame, serverpackets.OpcodeSystemMessage, "SystemMessage")
	// Opcode, message id and a zero parameter count.
	if len(frame) != 9 {
		tb.Fatalf("SystemMessage frame = %x, want a static 9-byte frame", frame)
	}
	r := wire.NewReader(frame[1:])
	if got := r.ReadInt32(); got != int32(messageID) {
		tb.Fatalf("system message id = %d, want %d", got, messageID)
	}
	if got := r.ReadInt32(); got != 0 {
		tb.Fatalf("system message %d params = %d, want 0", messageID, got)
	}
}
