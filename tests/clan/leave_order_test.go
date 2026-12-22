package clan

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// ownFrames drops the CharInfo and RelationChanged another leaver's own
// queue sends about it, which have no order against the frames of the
// player's leave.
func ownFrames(frames [][]byte) [][]byte {
	var out [][]byte
	for _, f := range frames {
		if f[0] != serverpackets.OpcodeCharInfo && f[0] != serverpackets.OpcodeRelationChanged {
			out = append(out, f)
		}
	}
	return out
}

// TestDispersalSendOrderAndKeptItems has a clan owning Gludio Castle
// disperse: each member is told, then gets its skill list, its status and
// its cleared clan window. Nothing is checked against the clan that has
// already left the table, so the member keeps its castle circlet on.
func TestDispersalSendOrderAndKeptItems(t *testing.T) {
	t.Parallel()
	w, circlet := bootCastleLeaver(t, 1, circletOfGludio, knightsSeed(t, 5, 1, dissolutionRanOut()))
	if !w.srv.DrivesClock() {
		t.Skip("the minute after boot is waited out on the test clock")
	}
	member := comeDue(t, w, w.member)
	want := []byte{serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSkillList, serverpackets.OpcodeUserInfo, serverpackets.OpcodePledgeShowMemberListDelAll}
	for _, tc := range []struct {
		who    string
		frames [][]byte
	}{
		{"member", member},
		{"leader", drainFrames(t, w.leader)},
	} {
		got := ownFrames(tc.frames)
		if string(opcodes(got)) != string(want) {
			t.Fatalf("%s frames = %x, want %x", tc.who, opcodes(got), want)
		}
		if ids := messages(t, got); !slices.Equal(ids, []int{msgClanHasDispersed}) {
			t.Fatalf("%s messages = %v, want CLAN_HAS_DISPERSED", tc.who, ids)
		}
	}
	if loc := itemLoc(t, w, circlet); loc != "PAPERDOLL" {
		t.Fatalf("circlet after the dispersal = %s, want PAPERDOLL", loc)
	}
}

// TestGraduationSendOrderChecksItemsAfterItsNotices has a member wearing
// the Lord's Crown graduate from the academy of a clan owning Gludio
// Castle: every graduation notice reaches it before the crown comes off
// through the equip toggle, then it gets its skill list, its status, its
// cleared clan window and the circlet.
func TestGraduationSendOrderChecksItemsAfterItsNotices(t *testing.T) {
	t.Parallel()
	const crownObjectID = 0x7f100100
	castle := castleClanOptions(t) // loads the shipped castle items
	crown, ok := shippedCastleItems.table.Get(lordsCrown)
	if !ok {
		t.Fatal("shipped Lord's Crown missing")
	}
	items := item.NewTable(append(append([]*item.Template(nil), graduationItems().All()...), crown))
	w := bootGraduationWith(t, append(castle, gameservertest.WithItemTemplates(items)), warriorClassID, 40, 7,
		`UPDATE clan_data SET hasCastle = 1 WHERE clan_id = `+itoa(subunitClanID),
		`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data) VALUES (`+
			itoa(graduateID)+`, `+itoa(crownObjectID)+`, `+itoa(lordsCrown)+`, 1, 'PAPERDOLL', `+itoa(faceSlot)+`)`)

	frames, _ := w.change(t, "2ndClass", gladiatorClassID)
	want := []byte{
		serverpackets.OpcodePledgeShowInfoUpdate,
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodeUserInfo,
		serverpackets.OpcodeSkillList, serverpackets.OpcodeUserInfo, serverpackets.OpcodePledgeShowMemberListDelAll,
		serverpackets.OpcodeSystemMessage,
	}
	got := opcodes(frames)
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Fatalf("graduate's frames = %x, want %x first", got, want)
	}
	wantIDs := []int{smGraduatedFromAcademy, smAcademyMembershipEnded, smYouHaveWithdrawnFromClan, serverpackets.SystemMessageS1Disarmed, smYouPickedUpS1}
	if ids := messages(t, frames); len(ids) < len(wantIDs) || !slices.Equal(ids[:len(wantIDs)], wantIDs) {
		t.Fatalf("graduate's messages = %v, want %v first", ids, wantIDs)
	}
}
