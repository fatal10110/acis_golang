package quest

import (
	"encoding/binary"
	"fmt"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

// The suites below pin where the frames of a script's writes stand among the
// frames the rest of the hook sends: a write is done, its frames sent, when
// its call returns. The skill call is pinned by own_queue_ops_test.go.

// markBefore and markAfter are the system messages a hook sends around the
// write under test.
const (
	markBefore = 1777
	markAfter  = 1778
)

// writeNames names the frames the writes send.
var writeNames = map[byte]string{
	serverpackets.OpcodeUserInfo:               "UserInfo",
	serverpackets.OpcodeEtcStatusUpdate:        "EtcStatusUpdate",
	serverpackets.OpcodeCharInfo:               "CharInfo",
	serverpackets.OpcodeRelationChanged:        "RelationChanged",
	serverpackets.OpcodeSkillList:              "SkillList",
	serverpackets.OpcodeMagicSkillUse:          "MagicSkillUse",
	serverpackets.OpcodePartySmallWindowUpdate: "PartySmallWindowUpdate",
	serverpackets.OpcodePledgeShowInfoUpdate:   "PledgeShowInfoUpdate",
}

// writeFrames names every frame, a system message with its id and one no
// write sends by its opcode. The updates sent once the hook is over are left
// out.
func writeFrames(frames [][]byte) []string {
	var out []string
	for _, f := range frames {
		name, ok := writeNames[f[0]]
		switch {
		case deferredUpdate(f):
			continue
		case f[0] == serverpackets.OpcodeSystemMessage:
			name = fmt.Sprintf("SystemMessage %d", binary.LittleEndian.Uint32(f[1:]))
		case !ok:
			name = fmt.Sprintf("opcode %#x", f[0])
		}
		out = append(out, name)
	}
	return out
}

// TestScriptTakeUnequipsBeforeTheItemGoes: taking a worn item takes it off
// first. The grade penalty the sword brought goes, the player is shown anew
// bare-handed, then told of the item, and a watcher sees its new look; the hook
// reads all of it done right after the call.
func TestScriptTakeUnequipsBeforeTheItemGoes(t *testing.T) {
	t.Parallel()
	srv, player, _, mateClient := partyPair(t, "1", "1")
	run(t, srv, player, func(sc *script.Script, p *script.Player) { sc.GiveItems(p, swordID, 1) })
	c := onlineCharacter(t, srv, player)
	sword := c.Inventory().ItemByTemplateID(swordID)
	srv.Client.Send(clientwire.UseItem(sword.ObjectID, false))
	srv.ReadQueued(t, srv.Client)
	srv.ReadQueued(t, mateClient)
	if c.Inventory().ItemAt(itemcontainer.RHand) != sword {
		t.Fatal("test setup: the sword is not worn")
	}

	run(t, srv, player, func(sc *script.Script, p *script.Player) {
		p.SystemMessage(markBefore)
		sc.TakeItems(p, swordID, 1)
		if got := p.ItemCount(swordID); got != 0 || c.RightHandItemID() != 0 {
			t.Errorf("after TakeItems: %d swords, right hand %d, want none", got, c.RightHandItemID())
		}
		p.SystemMessage(markAfter)
	})
	got := writeFrames(srv.ReadQueued(t, srv.Client))
	if want := []string{"SystemMessage 1777", "SkillList", "EtcStatusUpdate", "UserInfo", "SystemMessage 302", "SystemMessage 1778"}; !slices.Equal(got, want) {
		t.Errorf("player frames:\n got %q\nwant %q", got, want)
	}
	if got, want := writeFrames(srv.ReadQueued(t, mateClient)), []string{"CharInfo", "RelationChanged"}; !slices.Equal(got, want) {
		t.Errorf("watcher frames:\n got %q\nwant %q", got, want)
	}
	srv.FlushItems(t)
	if n := itemRows(t, srv, player)[swordID]; n != 0 {
		t.Errorf("stored swords = %d, want none", n)
	}
}

// TestScriptClassWritesOrder: the class change of a partied player shows its
// visual, names the transfer and refreshes the player's party row; the base
// class then moves with no frame. Both are done when their calls return.
func TestScriptClassWritesOrder(t *testing.T) {
	t.Parallel()
	warrior := gameservertest.ClassTemplate()
	warrior.ID = 1
	srv, player, _, mateClient := partyPair(t, "1", "1", gameservertest.WithClassTemplates(warrior))
	srv.ReadQueued(t, srv.Client)
	srv.ReadQueued(t, mateClient)
	run(t, srv, player, func(_ *script.Script, p *script.Player) {
		p.SystemMessage(markBefore)
		p.SetClassID(1)
		if class, base := p.ClassID(), p.BaseClass(); class != 1 || base != 0 {
			t.Errorf("after SetClassID: class %d base %d, want 1 and 0", class, base)
		}
		p.SystemMessage(markAfter)
		p.SetBaseClass(1)
		if base := p.BaseClass(); base != 1 {
			t.Errorf("after SetBaseClass: base %d, want 1", base)
		}
		p.SystemMessage(markAfter)
	})
	got := writeFrames(srv.ReadQueued(t, srv.Client))
	if want := []string{"SystemMessage 1777", "MagicSkillUse", "SystemMessage 1308", "PartySmallWindowUpdate", "SystemMessage 1778", "SystemMessage 1778"}; !slices.Equal(got, want) {
		t.Errorf("player frames:\n got %q\nwant %q", got, want)
	}
	if got, want := writeFrames(srv.ReadQueued(t, mateClient)), []string{"MagicSkillUse", "PartySmallWindowUpdate"}; !slices.Equal(got, want) {
		t.Errorf("mate frames:\n got %q\nwant %q", got, want)
	}
}

// TestScriptMakeNobleOrder: the noble player gets its skill list and UserInfo
// inside the call.
func TestScriptMakeNobleOrder(t *testing.T) {
	t.Parallel()
	srv, player := bootHelpers(t)
	srv.ReadQueued(t, srv.Client)
	run(t, srv, player, func(_ *script.Script, p *script.Player) {
		p.SystemMessage(markBefore)
		p.MakeNoble()
		p.SystemMessage(markAfter)
	})
	got := writeFrames(srv.ReadQueued(t, srv.Client))
	if want := []string{"SystemMessage 1777", "SkillList", "UserInfo", "SystemMessage 1778"}; !slices.Equal(got, want) {
		t.Errorf("frames:\n got %q\nwant %q", got, want)
	}
}

// TestScriptClanReputationCrossingOrder: a script's points that bring the
// score to 0 or below, or back above it, tell the player its clan skills
// turned off or on, then show its skill list and the clan's header, before
// what the hook sends next. The other members get the same on their queues.
func TestScriptClanReputationCrossingOrder(t *testing.T) {
	t.Parallel()
	srv, member := bootJournal(t, clanOf(t, 5))
	enterWorld(t, srv)
	chief := enterChief(t, srv)
	for _, tc := range []struct {
		points  int32
		message string
	}{{-150, "SystemMessage 1789"}, {100, "SystemMessage 1862"}} {
		run(t, srv, member, func(_ *script.Script, p *script.Player) {
			p.SystemMessage(markBefore)
			p.AddClanReputation(tc.points)
			p.SystemMessage(markAfter)
		})
		crossing := []string{tc.message, "SkillList", "PledgeShowInfoUpdate"}
		want := append(append([]string{"SystemMessage 1777"}, crossing...), "SystemMessage 1778")
		if got := writeFrames(srv.ReadQueued(t, srv.Client)); !slices.Equal(got, want) {
			t.Errorf("%d points, member frames:\n got %q\nwant %q", tc.points, got, want)
		}
		if got := writeFrames(srv.ReadQueued(t, chief)); !slices.Equal(got, crossing) {
			t.Errorf("%d points, leader frames:\n got %q\nwant %q", tc.points, got, crossing)
		}
	}
	clanReputation(t, srv, 50)
}
