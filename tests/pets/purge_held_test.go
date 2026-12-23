package pets

import (
	"errors"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestImmediatePurgeWaitsForHeldPetSave: a pet's row is written under its
// collar's id, not its owner's. While that write is held, deleting the owner
// at once fails, as over a save still queued; once it has landed the deletion
// takes the row with it, and no retry puts it back.
func TestImmediatePurgeWaitsForHeldPetSave(t *testing.T) {
	t.Parallel()
	h := bootOwnerWithCollarOpts(t, []gameservertest.Option{
		gameservertest.WithCharacterDeleteAfter(0),
		gameservertest.WithReuseDelays(0, 0),
	})
	h.spawnWolf(t)
	allow := h.srv.RefuseWrites(t, "pets", "INSERT")
	h.returnPetUnsaved(t)
	h.requireHeld(t, 1)
	h.client.Send(clientwire.SingleOpcode(clientpackets.OpcodeRequestRestart))
	readUntilOpcode(t, h.client, serverpackets.OpcodeRestartResponse, "RestartResponse")
	readUntilOpcode(t, h.client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo")

	h.client.Send(encodeRequestCharacterDelete(0))
	frames := readUntilOpcode(t, h.client, serverpackets.OpcodeCharDeleteFail, "CharDeleteFail")
	fail := frames[len(frames)-1]
	if reason := wire.NewReader(fail[1:]).ReadInt32(); reason != int32(serverpackets.CharDeleteFailReasonDeletionFailed) {
		t.Fatalf("CharDeleteFail reason = %d, want deletion failed", reason)
	}
	readUntilOpcode(t, h.client, serverpackets.OpcodeCharSelectInfo, "CharSelectInfo refresh")

	allow()
	h.client.Send(encodeRequestCharacterDelete(0))
	readUntilOpcode(t, h.client, serverpackets.OpcodeCharDeleteOk, "CharDeleteOk")
	h.srv.RetryHeldWrites(t)
	h.requireHeld(t, 0)
	if _, err := h.srv.Chars.Get(petCtx(), h.ownerID); !errors.Is(err, gamesql.ErrCharacterNotFound) {
		t.Fatalf("character after the purge: err %v, want ErrCharacterNotFound", err)
	}
	h.requireNoPetsRow(t, "after the purge")
}
