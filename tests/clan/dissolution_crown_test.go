package clan

import (
	"context"
	"slices"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// pledgeShield asks for a clan owning any clan hall.
const pledgeShield = 6902

// dispersedOnly is a member's answer to a dispersal that takes nothing off:
// told the clan dispersed, then its skill list, its status and its cleared
// clan window.
var dispersedOnly = []byte{
	serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSkillList,
	serverpackets.OpcodeUserInfo, serverpackets.OpcodePledgeShowMemberListDelAll,
}

// dispersedUnequipping is dispersedOnly with one item taken off between the
// dispersal notice and the leave: S1_DISARMED, then the refreshed UserInfo.
var dispersedUnequipping = []byte{
	serverpackets.OpcodeSystemMessage,
	serverpackets.OpcodeSystemMessage, serverpackets.OpcodeUserInfo,
	serverpackets.OpcodeSkillList, serverpackets.OpcodeUserInfo, serverpackets.OpcodePledgeShowMemberListDelAll,
}

// checkDispersed fails unless frames are want, told the clan dispersed
// first and then, when disarmed is not 0, that disarmed came off.
func checkDispersed(t *testing.T, who string, frames [][]byte, want []byte, disarmed int32) {
	t.Helper()
	got := ownFrames(frames)
	if string(opcodes(got)) != string(want) {
		t.Fatalf("%s frames = %x, want %x", who, opcodes(got), want)
	}
	if id, _ := sysMsg(t, got[0]); id != msgClanHasDispersed {
		t.Fatalf("%s first message = %d, want CLAN_HAS_DISPERSED", who, id)
	}
	if disarmed == 0 {
		return
	}
	if id, params := sysMsg(t, got[1]); id != serverpackets.SystemMessageS1Disarmed || !slices.Equal(params, []string{itoa(disarmed)}) {
		t.Fatalf("%s unequip message = %d %v, want S1_DISARMED %d", who, id, params, disarmed)
	}
}

// dispersedDisarmingShield is dispersedUnequipping for the Pledge Shield,
// whose stats leaving the character send a UserInfo of their own ahead of the
// equipment refresh.
var dispersedDisarmingShield = slices.Concat(
	dispersedUnequipping[:2], []byte{serverpackets.OpcodeUserInfo}, dispersedUnequipping[2:])

// dispersedFreeingHall is dispersedDisarmingShield with the clan header,
// without the freed hall, right after the dispersal notice.
var dispersedFreeingHall = slices.Concat(
	dispersedDisarmingShield[:1], []byte{serverpackets.OpcodePledgeShowInfoUpdate}, dispersedDisarmingShield[1:])

// checkFreedHallHeader fails unless frame is the clan header as the hall is
// freed: the castle still held, no clan hall, the war not yet forgotten.
func checkFreedHallHeader(t *testing.T, who string, frame []byte) {
	t.Helper()
	r := wire.NewReader(frame[1:])
	var head [5]int32 // clan id, crest, level, castle, clan hall
	for i := range head {
		head[i] = r.ReadInt32()
	}
	if head[0] != titleClanID || head[3] != 1 || head[4] != 0 {
		t.Fatalf("%s header = %v, want clan %d with castle 1 and no clan hall", who, head, titleClanID)
	}
	if got := headerAtWar(t, frame); got != 1 {
		t.Fatalf("%s header at war = %d, want 1", who, got)
	}
}

// TestDispersalTakesTheLordsCrownOffANonLeader has a clan owning Gludio
// Castle disperse with its leader and a member both wearing the Lord's
// Crown. Each is judged as still in the clan: the member, not its leader,
// loses the crown between the dispersal notice and its leave, while the
// leader keeps its own on.
func TestDispersalTakesTheLordsCrownOffANonLeader(t *testing.T) {
	t.Parallel()
	const leaderCrownID = 0x7f100200
	w, crown := bootCastleLeaver(t, 1, lordsCrown, knightsSeed(t, 5, 1, dissolutionRanOut(),
		`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data)
			SELECT obj_Id, `+itoa(leaderCrownID)+`, `+itoa(lordsCrown)+`, 1, 'PAPERDOLL', `+itoa(faceSlot)+`
			FROM characters WHERE char_name = 'Founder'`))
	if !w.srv.DrivesClock() {
		t.Skip("the minute after boot is waited out on the test clock")
	}

	member := comeDue(t, w, w.member)

	checkDispersed(t, "member", member, dispersedUnequipping, lordsCrown)
	checkDispersed(t, "leader", drainFrames(t, w.leader), dispersedOnly, 0)
	if loc := itemLoc(t, w, crown); loc != "INVENTORY" {
		t.Fatalf("member's crown after the dispersal = %s, want INVENTORY", loc)
	}
	if loc := itemLoc(t, w, leaderCrownID); loc != "PAPERDOLL" {
		t.Fatalf("leader's crown after the dispersal = %s, want PAPERDOLL", loc)
	}
}

// TestDispersalJudgesClanHallItemsByTheHallsLeft has a clan owning Gludio
// Castle and a clan hall, at war, disperse with a member wearing the Pledge
// Shield. A clan hall outlives the dispersal until the member has been
// judged, so the shield stays on and no clan header is sent; a siegable
// hall is freed first, the members sent the header without it, so the shield
// comes off.
func TestDispersalJudgesClanHallItemsByTheHallsLeft(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		hall     int32
		frames   []byte
		disarmed int32
		want     string
	}{
		{"clan hall", moonstoneHall, dispersedOnly, 0, "PAPERDOLL"},
		{"siegable hall", devastatedCastle, dispersedFreeingHall, pledgeShield, "INVENTORY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w, shield := bootShieldedMember(t, tc.hall)
			if !w.srv.DrivesClock() {
				t.Skip("the minute after boot is waited out on the test clock")
			}
			if loc := itemLoc(t, w, shield); loc != "PAPERDOLL" {
				t.Fatalf("shield before the dispersal = %s, want PAPERDOLL", loc)
			}

			member := comeDue(t, w, w.member)
			if tc.hall == devastatedCastle {
				leader := ownFrames(drainFrames(t, w.leader))
				want := slices.Concat(dispersedOnly[:1], []byte{serverpackets.OpcodePledgeShowInfoUpdate}, dispersedOnly[1:])
				if string(opcodes(leader)) != string(want) {
					t.Fatalf("leader frames = %x, want %x", opcodes(leader), want)
				}
				checkFreedHallHeader(t, "leader", leader[1])
				got := ownFrames(member)
				if string(opcodes(got)) != string(tc.frames) {
					t.Fatalf("member frames = %x, want %x", opcodes(got), tc.frames)
				}
				checkFreedHallHeader(t, "member", got[1])
				// The rest reads as a dispersal that frees no hall.
				member = slices.Delete(got, 1, 2)
				tc.frames = dispersedDisarmingShield
			}

			checkDispersed(t, "member", member, tc.frames, tc.disarmed)

			if loc := itemLoc(t, w, shield); loc != tc.want {
				t.Fatalf("shield after the dispersal = %s, want %s", loc, tc.want)
			}
		})
	}
}

// bootShieldedMember boots Knights, due to disperse, owning Gludio Castle
// and clan hall hall, with the recruit in the world wearing the Pledge
// Shield. It returns the world and the shield's object id.
func bootShieldedMember(t *testing.T, hall int32) (*clanWorld, int32) {
	t.Helper()
	const shieldID = 0x7f100201
	opts := castleClanOptions(t) // loads the shipped items
	shield, ok := shippedCastleItems.table.Get(pledgeShield)
	if !ok {
		t.Fatal("shipped Pledge Shield missing")
	}
	halls, err := gamexml.LoadClanHalls(datapack.Path(t, "data", "xml", "clanHalls.xml"))
	if err != nil {
		t.Fatalf("load clan halls: %v", err)
	}
	decos, err := gamexml.LoadClanHallDeco(datapack.Path(t, "data", "xml", "clanHallDeco.xml"))
	if err != nil {
		t.Fatalf("load clan hall decorations: %v", err)
	}
	srv := gameservertest.Boot(t, append(opts,
		gameservertest.WithItemTemplates(item.NewTable(append(append([]*item.Template(nil), gameservertest.ItemTemplates().All()...), shield))),
		gameservertest.WithClanHalls(halls, decos),
		gameservertest.WithCharacter("Founder", 40, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
		knightsSeed(t, 5, 1, dissolutionRanOut(),
			`INSERT INTO clanhall (id, ownerId, paidUntil, paid) VALUES (`+itoa(hall)+`, `+itoa(titleClanID)+`, 4102444800000, 1)`,
			`INSERT INTO clan_data (clan_id, clan_name, clan_level) VALUES (`+itoa(rivalsClanID)+`, 'Rivals', 3)`,
			warStmt(titleClanID, rivalsClanID)),
	)...)
	w := &clanWorld{srv: srv, leader: srv.Client, leaderID: srv.SoleObjectID(t)}
	w.memberID = srv.SeedCharacterFor(t, "player2", "Recruit", 40, 0).ID
	if _, err := srv.DB.ExecContext(context.Background(),
		`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data) VALUES (?, ?, ?, 1, 'PAPERDOLL', ?)`,
		w.memberID, shieldID, pledgeShield, item.PaperdollLHand); err != nil {
		t.Fatalf("wear the Pledge Shield: %v", err)
	}
	w.member = srv.DialClient(t, "player2", 1)
	startInWorld(t, w.leader)
	startInWorld(t, w.member)
	drainFrames(t, w.leader)
	drainFrames(t, w.member)
	w.recruit(t)
	return w, shieldID
}
