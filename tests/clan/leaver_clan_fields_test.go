package clan

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"

	gameclan "github.com/fatal10110/acis_golang/internal/gameserver/clan"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	wirepackets "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The clan values the leaver tests seed, all non-zero so that a refresh
// without the clan reads differently.
const (
	seededCrest      int32 = 11
	seededLargeCrest int32 = 22
	seededAllyCrest  int32 = 33
	seededPrivileges int32 = 1234

	allyCrestFileSize = 192
)

// userInfoLeaderBit is UserInfo's relation bit for a clan leader.
const userInfoLeaderBit int32 = 0x40

// clanLook is what a UserInfo or CharInfo shows of its player's clan.
// CharInfo carries no privileges and no leader bit.
type clanLook struct {
	crest, largeCrest, ally, allyCrest, privileges, pledgeType int32
	leader                                                     bool
}

// memberLook is the look of a member of the seeded clan clanID, in the
// alliance of the same id.
func memberLook(clanID, privileges, pledgeType int32, leader bool) clanLook {
	return clanLook{
		crest: seededCrest, largeCrest: seededLargeCrest, ally: clanID, allyCrest: seededAllyCrest,
		privileges: privileges, pledgeType: pledgeType, leader: leader,
	}
}

// crestStmts gives clanID crests, an alliance of its own and the privileges
// of power grade rank.
func crestStmts(clanID int32, rank int) []string {
	return []string{
		`UPDATE clan_data SET crest_id = ` + itoa(seededCrest) + `, crest_large_id = ` + itoa(seededLargeCrest) +
			`, ally_id = ` + itoa(clanID) + `, ally_name = 'Pact', ally_crest_id = ` + itoa(seededAllyCrest) +
			` WHERE clan_id = ` + itoa(clanID),
		`INSERT INTO clan_privs (clan_id, ranking, privs) VALUES (` + itoa(clanID) + `, ` + itoa(int32(rank)) + `, ` + itoa(seededPrivileges) + `)`,
	}
}

// seededCrests holds the seeded crests' files: boot clears a clan row's
// crest that the crest directory lacks.
func seededCrests(t *testing.T) gameservertest.Option {
	t.Helper()
	dir := t.TempDir()
	for name, size := range map[string]int{
		"Crest_" + itoa(seededCrest) + ".dds":           pledgeCrestSize,
		"LargeCrest_" + itoa(seededLargeCrest) + ".dds": largeCrestSize,
		"AllyCrest_" + itoa(seededAllyCrest) + ".dds":   allyCrestFileSize,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0o644); err != nil {
			t.Fatalf("seed crest: %v", err)
		}
	}
	crests, _, _ := datacache.LoadCrests(dir)
	if crests == nil {
		t.Fatalf("LoadCrests(%q) returned no cache", dir)
	}
	return gameservertest.WithCrests(crests)
}

func userInfoLook(t *testing.T, frame []byte) clanLook {
	t.Helper()
	u, err := wirepackets.DecodeUserInfo(frame)
	if err != nil {
		t.Fatalf("decode UserInfo: %v", err)
	}
	return clanLook{
		crest: u.ClanCrestID, largeCrest: u.ClanCrestLargeID, ally: u.AllyID, allyCrest: u.AllyCrestID,
		privileges: u.ClanPrivileges, pledgeType: u.PledgeType, leader: u.Relation&userInfoLeaderBit != 0,
	}
}

// checkOwnRefreshes fails unless every UserInfo in the leaver's frames up
// to its SkillList, the item check's, shows old, and those after it show no
// clan.
func checkOwnRefreshes(t *testing.T, who string, frames [][]byte, old clanLook) {
	t.Helper()
	frames = ownFrames(frames)
	left := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeSkillList })
	if left < 0 {
		t.Fatalf("%s frames = %x, want the leave's SkillList", who, opcodes(frames))
	}
	checked, after := 0, 0
	for i, f := range frames {
		if f[0] != serverpackets.OpcodeUserInfo {
			continue
		}
		want := clanLook{}
		if i < left {
			want = old
			checked++
		} else {
			after++
		}
		if got := userInfoLook(t, f); got != want {
			t.Fatalf("%s UserInfo %d of %x shows %+v, want %+v", who, i, opcodes(frames), got, want)
		}
	}
	if checked == 0 || after == 0 {
		t.Fatalf("%s frames = %x, want a UserInfo on each side of the SkillList", who, opcodes(frames))
	}
}

// checkSeenRefreshes fails unless the CharInfo of leaver in frames, one or
// more, carry old's clan fields and those after them, one or more, show no
// clan. It returns the relation bits of the RelationChanged following each,
// and how many carry the fields.
func checkSeenRefreshes(t *testing.T, who string, frames [][]byte, leaver int32, old clanLook) (relations []int32, within int) {
	t.Helper()
	old.privileges, old.leader = 0, false // not on CharInfo
	var looks []clanLook
	for i, f := range frames {
		if f[0] != serverpackets.OpcodeCharInfo {
			continue
		}
		c, err := wirepackets.DecodeCharInfo(f)
		if err != nil {
			t.Fatalf("decode CharInfo: %v", err)
		}
		if c.ObjectID != leaver {
			continue
		}
		looks = append(looks, clanLook{
			crest: c.ClanCrestID, largeCrest: c.ClanCrestLargeID, ally: c.AllyID, allyCrest: c.AllyCrestID,
			pledgeType: c.PledgeType,
		})
		relations = append(relations, relationAfterCharInfo(t, frames[i:], leaver).relation)
	}
	for within < len(looks) && looks[within] == old {
		within++
	}
	after := looks[within:]
	if within == 0 || len(after) == 0 || slices.ContainsFunc(after, func(l clanLook) bool { return l != clanLook{} }) {
		t.Fatalf("%s CharInfo of the leaver show %+v, want %+v from the item check, then no clan", who, looks, old)
	}
	return relations, within
}

// TestLeavingMemberItemCheckShowsTheClanBeingLeft has a member wearing the
// Lord's Crown withdraw or be expelled from a clan owning Gludio Castle. The
// crown's refresh, to itself and to the leader, still shows the crests, the
// alliance, the privileges and the pledge type it had: the reference checks
// items before it clears the member's clan (Clan.removeClanMember). The
// leave's own refresh shows none.
//
// An expulsion's leave runs on the expelled member's queue while the leader,
// who expels, is answered on its own, so those answers may reach the leader
// between a CharInfo of the leave and its relation; they are set aside
// until the server orders the two queues (#5850). The reference removes the
// member before it answers (RequestOustPledgeMember), so nothing else comes
// between.
func TestLeavingMemberItemCheckShowsTheClanBeingLeft(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		leave func(t *testing.T, w *clanWorld)
		// answers are the frames the leader is sent from its own queue
		// while the leave runs on the member's.
		answers []byte
	}{
		{"withdrawal", func(_ *testing.T, w *clanWorld) {
			w.member.Send(wire.NewPacketWriter(clientpackets.OpcodeRequestWithdrawPledge).Bytes())
		}, nil},
		{"expulsion", func(_ *testing.T, w *clanWorld) {
			w.leader.Send(encodeRequestOustPledgeMember("Recruit"))
		}, []byte{serverpackets.OpcodePledgeShowMemberListDelete, serverpackets.OpcodeSystemMessage}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w, _ := bootCastleLeaver(t, 1, lordsCrown, seededCrests(t),
				knightsSeed(t, 5, 1, crestStmts(titleClanID, gameclan.MemberPowerGrade)...))

			tc.leave(t, w)

			old := memberLook(titleClanID, seededPrivileges, 0, false)
			checkOwnRefreshes(t, "leaver", drainFrames(t, w.member), old)
			seen := slices.DeleteFunc(drainFrames(t, w.leader), func(f []byte) bool {
				return slices.Contains(tc.answers, f[0])
			})
			checkSeenRefreshes(t, "leader", seen, w.memberID, old)
		})
	}
}

// TestDispersalItemCheckShowsTheClanDispersed has a clan owning Gludio
// Castle and a siegable hall disperse with its leader and a member both
// wearing the Pledge Shield, which the hall's loss takes off. Each shield's
// refresh still shows the clan, the leader's with the leader bit, every
// privilege and the leader relation, though the clan is gone from the
// registry by then (ClanTable.destroyClan).
func TestDispersalItemCheckShowsTheClanDispersed(t *testing.T) {
	t.Parallel()
	const leaderShieldID, memberShieldID = 0x7f100202, 0x7f100203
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
	wearShield := func(objectID int32, name string) string {
		return `INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data)
			SELECT obj_Id, ` + itoa(objectID) + `, ` + itoa(pledgeShield) + `, 1, 'PAPERDOLL', ` + itoa(int32(item.PaperdollLHand)) + `
			FROM characters WHERE char_name = '` + name + `'`
	}
	srv := gameservertest.Boot(t, append(opts,
		gameservertest.WithItemTemplates(item.NewTable(append(append([]*item.Template(nil), gameservertest.ItemTemplates().All()...), shield))),
		gameservertest.WithClanHalls(halls, decos),
		seededCrests(t),
		gameservertest.WithCharacter("Founder", 40, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
		knightsSeed(t, 5, 1, append(crestStmts(titleClanID, gameclan.MemberPowerGrade),
			dissolutionRanOut(),
			`INSERT INTO clanhall (id, ownerId, paidUntil, paid) VALUES (`+itoa(devastatedCastle)+`, `+itoa(titleClanID)+`, 4102444800000, 1)`,
			wearShield(leaderShieldID, "Founder"))...),
	)...)
	if !srv.DrivesClock() {
		t.Skip("the minute after boot is waited out on the test clock")
	}
	w := &clanWorld{srv: srv, leader: srv.Client, leaderID: srv.SoleObjectID(t)}
	w.memberID = srv.SeedCharacterFor(t, "player2", "Recruit", 40, 0).ID
	seedStatements(t, srv.DB, wearShield(memberShieldID, "Recruit"))
	w.member = srv.DialClient(t, "player2", 1)
	startInWorld(t, w.leader)
	startInWorld(t, w.member)
	drainFrames(t, w.leader)
	drainFrames(t, w.member)
	w.recruit(t)

	member := comeDue(t, w, w.member)
	leader := drainFrames(t, w.leader)

	oldMember := memberLook(titleClanID, seededPrivileges, 0, false)
	oldLeader := memberLook(titleClanID, int32(gameclan.PrivAll), 0, true)
	checkOwnRefreshes(t, "member", member, oldMember)
	checkOwnRefreshes(t, "leader", leader, oldLeader)
	checkSeenRefreshes(t, "leader", leader, w.memberID, oldMember)
	seen, within := checkSeenRefreshes(t, "member", member, w.leaderID, oldLeader)
	for i, relation := range seen {
		want := int32(0)
		if i < within {
			want = relLeader
		}
		if relation != want {
			t.Fatalf("member's relations of the leader = %#x, want the leader bit on the %d of the item check", seen, within)
		}
	}
	for _, id := range []int32{leaderShieldID, memberShieldID} {
		if loc := itemLoc(t, w, id); loc != "INVENTORY" {
			t.Fatalf("shield %d after the dispersal = %s, want INVENTORY", id, loc)
		}
	}
}

// TestGraduationItemCheckShowsTheAcademyBeingLeft has a member wearing the
// Lord's Crown graduate from the academy of a clan owning Gludio Castle: the
// crown's refresh still shows the clan, at the academy's pledge type and
// privileges.
func TestGraduationItemCheckShowsTheAcademyBeingLeft(t *testing.T) {
	t.Parallel()
	w := bootCastleGraduation(t)

	member, leader := w.change(t, "2ndClass", gladiatorClassID)

	old := memberLook(subunitClanID, seededPrivileges, int32(gameclan.SubunitAcademy), false)
	disarmed := slices.IndexFunc(member, func(f []byte) bool {
		if f[0] != serverpackets.OpcodeSystemMessage {
			return false
		}
		id, _ := sysMsg(t, f)
		return id == serverpackets.SystemMessageS1Disarmed
	})
	if disarmed < 0 {
		t.Fatalf("graduate's frames = %x, want the crown taken off", opcodes(member))
	}
	checkOwnRefreshes(t, "graduate", member[disarmed:], old)
	checkSeenRefreshes(t, "leader", leader, graduateID, old)
}

// bootCastleGraduation is bootGraduationWith for a clan owning Gludio
// Castle, its academy member wearing the Lord's Crown and its crests seeded;
// opts are applied last.
func bootCastleGraduation(t *testing.T, opts ...gameservertest.Option) *graduationWorld {
	t.Helper()
	const crownObjectID = 0x7f100101
	castle := castleClanOptions(t) // loads the shipped castle items
	crown, ok := shippedCastleItems.table.Get(lordsCrown)
	if !ok {
		t.Fatal("shipped Lord's Crown missing")
	}
	items := item.NewTable(append(append([]*item.Template(nil), graduationItems().All()...), crown))
	const academyRank = 9
	boot := append(castle, gameservertest.WithItemTemplates(items), seededCrests(t))
	return bootGraduationWith(t, append(boot, opts...), warriorClassID, 40, 7,
		append(crestStmts(subunitClanID, academyRank),
			`UPDATE clan_data SET hasCastle = 1 WHERE clan_id = `+itoa(subunitClanID),
			`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data) VALUES (`+
				itoa(graduateID)+`, `+itoa(crownObjectID)+`, `+itoa(lordsCrown)+`, 1, 'PAPERDOLL', `+itoa(faceSlot)+`)`)...)
}

// TestGraduationClanFramesPrecedeTheLeaverRefreshes has that academy member
// graduate while the leader's queue is held. The leader is still told of the
// graduation — the reputation header, the notice, the row deleted and the
// withdrawal — before the first CharInfo of the leave, the order the
// reference sends them in, all four ahead of the member's removal
// (Player.setClassId).
func TestGraduationClanFramesPrecedeTheLeaverRefreshes(t *testing.T) {
	t.Parallel()
	w := bootCastleGraduation(t, gameservertest.WithRealPool())

	leader := w.graduateWithLeaderHeld(t, nil)

	first := slices.IndexFunc(leader, func(f []byte) bool {
		if f[0] != serverpackets.OpcodeCharInfo {
			return false
		}
		c, err := wirepackets.DecodeCharInfo(f)
		return err == nil && c.ObjectID == graduateID
	})
	if first < 0 {
		t.Fatalf("leader's frames = %x, want a CharInfo of the graduate", opcodes(leader))
	}
	want := []byte{
		serverpackets.OpcodePledgeShowInfoUpdate, serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodePledgeShowMemberListDelete, serverpackets.OpcodeSystemMessage,
	}
	if got := only(leader[:first], want...); !slices.Equal(got, want) {
		t.Fatalf("leader's frames = %x, want %x before the graduate's first CharInfo", opcodes(leader), want)
	}
}

// TestGraduationKeepsTheNewestClanHeader has the clan's score change while
// the leader's queue is held, so that change's header waits there, and then
// the academy member graduate, whose header reaches the leader directly. No
// header the leader is sent afterwards takes its clan window back to the
// score before the graduation: the reference sends each as the score changes
// (Clan.addReputationScore).
func TestGraduationKeepsTheNewestClanHeader(t *testing.T) {
	t.Parallel()
	w := bootCastleGraduation(t, gameservertest.WithRealPool())
	cl, ok := w.srv.Clans.Table().Get(subunitClanID)
	if !ok {
		t.Fatal("seeded clan missing")
	}

	leader := w.graduateWithLeaderHeld(t, func() { w.srv.Clans.AddReputation(cl, 1, 0) })

	var scores []int32
	for _, f := range leader {
		if f[0] != serverpackets.OpcodePledgeShowInfoUpdate {
			continue
		}
		header, err := wirepackets.DecodePledgeShowInfoUpdate(f)
		if err != nil {
			t.Fatalf("decode PledgeShowInfoUpdate: %v", err)
		}
		scores = append(scores, header.Reputation)
	}
	final := int32(cl.Reputation())
	if len(scores) != 2 || scores[0] != final || scores[1] != final {
		t.Fatalf("leader's header scores = %v, want both the clan's %d", scores, final)
	}
}

// graduateWithLeaderHeld has the academy member take the Gladiator class
// while the leader's queue is held, after meanwhile, when set, ran behind
// that hold, and returns the leader's frames.
func (w *graduationWorld) graduateWithLeaderHeld(t *testing.T, meanwhile func()) [][]byte {
	t.Helper()
	bypass := func(cmd string) {
		w.graduate.Send(clientwire.Bypass("npc_" + strconv.Itoa(int(w.manager.ObjectID())) + "_" + cmd))
	}
	bypass("2ndClass")
	drainFrames(t, w.graduate)
	queue := w.srv.PlayerQueue(t, w.srv.SoleObjectID(t))
	held, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	letGo := func() { once.Do(func() { close(release) }) }
	t.Cleanup(letGo) // a failure below must not leave the queue held at shutdown
	if !queue.Post(func() { close(held); <-release }) {
		t.Fatal("post to the leader's queue: queue closed")
	}
	<-held
	if meanwhile != nil {
		meanwhile()
	}
	bypass("change_class " + strconv.Itoa(gladiatorClassID))
	w.srv.AwaitHandled(t)
	// Draining waits for every queue: whatever was posted to the leader's
	// has gone out by then.
	letGo()
	return drainFrames(t, w.leader)
}

// TestLeavingAcademyMemberItemCheckShowsNoClanWar has a Rivals academy
// member wearing the Lord's Crown withdraw while Rivals, owning Gludio
// Castle, and Knights are at war: the crown's refresh reaches the Knights
// leader with no war relation, the leaver still being an academy member
// (Player.getRelation).
func TestLeavingAcademyMemberItemCheckShowsNoClanWar(t *testing.T) {
	t.Parallel()
	const crownObjectID = 0x7f100102
	srv := gameservertest.Boot(t, append(castleClanOptions(t),
		gameservertest.WithCharacter("Founder", 10, 0),
		gameservertest.WithWantChars(1),
		seedRival(t, castMember{pupilID, "player3", "Pupil"}),
		seedAllianceClans(t,
			`UPDATE characters SET clanid = `+itoa(rivalsClanID)+`, subpledge = -1, power_grade = 9, lvl_joined_academy = 10 WHERE obj_Id = `+itoa(pupilID),
			`UPDATE clan_data SET hasCastle = 1 WHERE clan_id = `+itoa(rivalsClanID),
			`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data) VALUES (`+
				itoa(pupilID)+`, `+itoa(crownObjectID)+`, `+itoa(lordsCrown)+`, 1, 'PAPERDOLL', `+itoa(faceSlot)+`)`,
			warStmt(knightsClanID, rivalsClanID),
			warStmt(rivalsClanID, knightsClanID)),
	)...)
	startInWorld(t, srv.Client)
	drainFrames(t, srv.Client)
	var pupil *testsupport.ScriptedClient
	pupil, _, _ = enterBeside(t, srv, "player3")

	pupil.Send(wire.NewPacketWriter(clientpackets.OpcodeRequestWithdrawPledge).Bytes())
	drainFrames(t, pupil)

	seen := drainFrames(t, srv.Client)
	relations := 0
	for i, f := range seen {
		if f[0] != serverpackets.OpcodeCharInfo {
			continue
		}
		if c, err := wirepackets.DecodeCharInfo(f); err != nil || c.ObjectID != pupilID {
			continue
		}
		relations++
		if got := relationAfterCharInfo(t, seen[i:], pupilID).relation; got != 0 {
			t.Fatalf("leader's relation %d of the pupil = %#x, want none", relations, got)
		}
	}
	if relations < 2 {
		t.Fatalf("leader saw %d CharInfo of the pupil, want the item check's and the leave's", relations)
	}
}
