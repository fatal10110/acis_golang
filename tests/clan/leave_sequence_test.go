package clan

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Reference: one thread runs a clan leave, so a viewer reads its frames in
// one order. Player.setClassId sends every clan notice of a graduation
// before Clan.removeClanMember shows the graduate out of the clan, and the
// occupation change after it; RequestOustPledgeMember removes the member
// before it sends the row's deletion, the expelled notice and the
// expeller's answers; ClanTable.destroyClan removes the members one after
// another. These tests hold one player's queue, which must hold back
// whatever comes after its part and nothing else.

// charInfoAt is the index in frames of the first CharInfo of objectID, -1
// for none.
func charInfoAt(t *testing.T, frames [][]byte, objectID int32) int {
	t.Helper()
	return slices.IndexFunc(frames, func(f []byte) bool {
		return f[0] == serverpackets.OpcodeCharInfo && decodeCharInfo(t, f).ObjectID == objectID
	})
}

// graduateAcrossZero boots a clan at -100 reputation whose academy member
// graduates while the leader's queue is held, and returns what releases it.
// The points take the score above 0, so the leader's skill change waits.
func graduateAcrossZero(t *testing.T) (w *graduationWorld, release func()) {
	t.Helper()
	w = bootGraduationWith(t, []gameservertest.Option{gameservertest.WithRealPool()}, warriorClassID, 40, 7,
		`UPDATE clan_data SET reputation_score = -100 WHERE clan_id = `+itoa(subunitClanID))
	bypass := func(cmd string) {
		w.graduate.Send(clientwire.Bypass("npc_" + strconv.Itoa(int(w.manager.ObjectID())) + "_" + cmd))
	}
	bypass("2ndClass")
	drainFrames(t, w.graduate)
	drainFrames(t, w.leader)
	parked, release := postPark(t, w.srv.PlayerQueue(t, w.srv.SoleObjectID(t)))
	<-parked
	bypass("change_class " + strconv.Itoa(gladiatorClassID))
	w.srv.AwaitHandled(t)
	return w, release
}

// TestGraduationAcrossZeroShowsClanFramesFirst has a graduation take the
// clan's score above 0 while the leader's queue, which its clan skills
// change on, is held: the leader still reads the skills turned on, its skill
// list, the clan's header, the graduation, the row deleted and the
// withdrawal, and only then the graduate out of the clan and its occupation
// changing.
func TestGraduationAcrossZeroShowsClanFramesFirst(t *testing.T) {
	t.Parallel()
	w, release := graduateAcrossZero(t)
	release()
	frames := drainFrames(t, w.leader)

	want := []byte{
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSkillList, serverpackets.OpcodePledgeShowInfoUpdate,
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodePledgeShowMemberListDelete, serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodeCharInfo, serverpackets.OpcodeRelationChanged,
		serverpackets.OpcodeMagicSkillUse,
		serverpackets.OpcodeCharInfo, serverpackets.OpcodeRelationChanged,
	}
	if got := only(frames, want...); !slices.Equal(got, want) {
		t.Fatalf("leader's frames = %x, want %x", opcodes(frames), want)
	}
	if ids := messages(t, frames); !slices.Equal(ids, []int{serverpackets.SystemMessageClanSkillsActivatedReputation, smGraduatedFromAcademy, smS1HasWithdrawnFromClan}) {
		t.Fatalf("leader's messages = %v", ids)
	}
	if c := decodeCharInfo(t, frames[charInfoAt(t, frames, graduateID)]); c.ClanID != 0 {
		t.Fatalf("graduate's first CharInfo shows clan %d, want none", c.ClanID)
	}
}

const stalledObserverID int32 = 0x7f000001

// stalledObserver stands in the crowd around a player that leaves the world:
// told to forget it, it holds up the callbacks of whoever comes after it.
type stalledObserver struct {
	world.Presence
	reached, gate chan struct{}
}

func (*stalledObserver) ObjectID() int32        { return stalledObserverID }
func (*stalledObserver) Kind() actor.Kind       { return actor.KindNPC }
func (*stalledObserver) Discover(world.Tracked) {}
func (o *stalledObserver) Forget(obj world.Tracked) {
	if obj.ObjectID() == graduateID {
		close(o.reached)
		<-o.gate
	}
}

// TestGraduateGoneBeforeItsClanCaughtUp has that graduate leave the world
// while the leader's queue is still held, and lets the queue go on once the
// leader was told of it but others around the graduate were not: the leader
// reads the clan's notices, but no CharInfo that would bring the graduate
// back on its screen after its DeleteObject.
func TestGraduateGoneBeforeItsClanCaughtUp(t *testing.T) {
	t.Parallel()
	w, release := graduateAcrossZero(t)
	crowd := &stalledObserver{reached: make(chan struct{}), gate: make(chan struct{})}
	goOn := sync.OnceFunc(func() { close(crowd.gate) })
	t.Cleanup(goOn)
	x, y, z := w.srv.PlayerPosition(t, graduateID)
	w.srv.State.Spawn(crowd, x, y, z, 0)
	w.graduate.Send(wire.NewPacketWriter(clientpackets.OpcodeLogout).Bytes())
	select {
	case <-crowd.reached:
	case <-time.After(5 * time.Second):
		t.Fatal("the graduate did not leave the world after Logout")
	}
	release()
	onPlayerQueue(t, w.srv, w.srv.SoleObjectID(t), func() {})
	goOn()
	if !w.graduate.AwaitClose(5 * time.Second) {
		t.Fatal("server kept the connection open after Logout")
	}
	frames := drainFrames(t, w.leader)

	if ids := messages(t, frames); !slices.Contains(ids, smS1HasWithdrawnFromClan) {
		t.Fatalf("leader's messages = %v, want the withdrawal", ids)
	}
	if !slices.Contains(opcodes(frames), serverpackets.OpcodeDeleteObject) {
		t.Fatalf("leader's frames = %x, want the graduate's DeleteObject", opcodes(frames))
	}
	if i := charInfoAt(t, frames, graduateID); i >= 0 {
		t.Fatalf("leader's frames = %x, frame %d shows the graduate that left the world", opcodes(frames), i)
	}
}

// TestGraduateFightsBeforeItsClanCaughtUp has that graduate select a
// monster, attack it and drop the selection while the leader's queue is
// still held: the leader reads all of it in turn, behind the clan's notices
// and the graduate's new looks.
func TestGraduateFightsBeforeItsClanCaughtUp(t *testing.T) {
	t.Parallel()
	w, release := graduateAcrossZero(t)
	x, y, z := w.srv.PlayerPosition(t, graduateID)
	at := location.Location{X: x, Y: y, Z: z}
	monster := w.srv.SpawnHostileNPCAt(t, location.Location{X: x + 20, Y: y, Z: z})
	w.graduate.Send(encodeAction(monster.ObjectID(), at))
	w.srv.AwaitHandled(t)
	w.graduate.Send(encodeAction(monster.ObjectID(), at))
	readUntilFrame(t, w.graduate, "the graduate's Attack", func(f []byte) bool { return f[0] == serverpackets.OpcodeAttack })
	cancel := wire.NewPacketWriter(clientpackets.OpcodeRequestTargetCancel)
	cancel.WriteUint16(0)
	w.graduate.Send(cancel.Bytes())
	readUntilFrame(t, w.graduate, "the graduate's TargetUnselected", func(f []byte) bool { return f[0] == serverpackets.OpcodeTargetUnselected })
	release()
	frames := drainFrames(t, w.leader)

	acts := []byte{serverpackets.OpcodeTargetSelected, serverpackets.OpcodeAttack, serverpackets.OpcodeTargetUnselected}
	looks := charInfoAt(t, frames, graduateID)
	if looks < 0 {
		t.Fatalf("leader's frames = %x, want the graduate's CharInfo", opcodes(frames))
	}
	if early := only(frames[:looks], acts...); len(early) != 0 {
		t.Fatalf("leader's frames = %x, %x ahead of the graduate's CharInfo", opcodes(frames), early)
	}
	if got := only(frames[looks:], acts...); !slices.Equal(slices.Compact(got), acts) {
		t.Fatalf("leader's frames = %x, want %x behind the graduate's CharInfo, got %x", opcodes(frames), acts, got)
	}
}

// TestExpulsionAnswersFollowTheLeave expels the recruit while its queue is
// held: the founder reads the recruit out of the clan, its CharInfo and
// RelationChanged together, before the row's deletion, the expelled notice
// and its own two answers.
func TestExpulsionAnswersFollowTheLeave(t *testing.T) {
	t.Parallel()
	w := bootSeededClan(t, 5, 0, false, gameservertest.WithRealPool())
	w.recruit(t)
	drainFrames(t, w.leader)
	drainFrames(t, w.member)
	parked, release := postPark(t, w.srv.PlayerQueue(t, w.memberID))
	<-parked
	w.leader.Send(encodeRequestOustPledgeMember("Recruit"))
	w.srv.AwaitHandled(t)
	if cl, _ := w.srv.Clans.Table().Get(titleClanID); cl.IsMember(w.memberID) {
		t.Fatal("the recruit is still listed in the clan")
	}
	release()

	frames := drainFrames(t, w.leader)
	want := []byte{
		serverpackets.OpcodeCharInfo, serverpackets.OpcodeRelationChanged,
		serverpackets.OpcodePledgeShowMemberListDelete, serverpackets.OpcodeSystemMessage,
		serverpackets.OpcodeSystemMessage, serverpackets.OpcodeSystemMessage,
	}
	if got := only(frames, want...); !slices.Equal(got, want) {
		t.Fatalf("founder's frames = %x, want %x", opcodes(frames), want)
	}
	if ids := messages(t, frames); !slices.Equal(ids, []int{
		serverpackets.SystemMessageClanMemberS1Expelled,
		serverpackets.SystemMessageSucceededInExpellingClanMember,
		serverpackets.SystemMessageMustWaitBeforeAcceptingNewMember,
	}) {
		t.Fatalf("founder's messages = %v", ids)
	}
	if ids := messages(t, drainFrames(t, w.member)); !slices.Equal(ids, []int{serverpackets.SystemMessageClanMembershipTerminated}) {
		t.Fatalf("recruit's messages = %v, want CLAN_MEMBERSHIP_TERMINATED", ids)
	}
}

// The members, in the order they leave, of the clan the dispersal tests
// dissolve.
var turnMembers = []castMember{
	{rivalLeaderID + 111, "player3", "First"},
	{rivalLeaderID + 112, "player4", "Second"},
	{rivalLeaderID + 113, "player5", "Third"},
}

// disperseHeld boots Knights, the founder leading turnMembers, everyone in
// the world, and has the founder dissolve it at once while the first
// member's queue is held. It returns the members' clients and what releases
// the queue; the founder has left the clan by then.
func disperseHeld(t *testing.T) (w *clanWorld, members []*testsupport.ScriptedClient, release func()) {
	t.Helper()
	cfg := clan.DefaultConfig()
	cfg.DissolveDays = 0
	var seed []string
	for _, m := range turnMembers {
		seed = append(seed, `UPDATE characters SET clanid = `+itoa(knightsClanID)+`, power_grade = 5 WHERE obj_Id = `+itoa(m.id))
	}
	w = bootAllianceCast(t, turnMembers, seed,
		dissolutionPages(t), gameservertest.WithClanConfig(cfg), gameservertest.WithRealPool())
	for _, m := range turnMembers {
		members = append(members, w.bringIn(t, m))
	}
	w.talkToMaster(t)
	for _, c := range append([]*testsupport.ScriptedClient{w.leader}, members...) {
		drainFrames(t, c)
	}
	parked, release := postPark(t, w.srv.PlayerQueue(t, turnMembers[0].id))
	<-parked
	w.leader.Send(clientwire.Bypass("npc_" + itoa(w.master.ObjectID()) + "_dissolve_clan"))
	readUntilFrame(t, w.leader, "the founder's cleared clan window", func(f []byte) bool {
		return f[0] == serverpackets.OpcodePledgeShowMemberListDelAll
	})
	// The founder's task that disperses the clan has ended.
	onPlayerQueue(t, w.srv, w.leaderID, func() {})
	return w, members, release
}

// clanOnQueue is the clan id of the player id once its queue ran what was
// posted to it.
func clanOnQueue(t *testing.T, w *clanWorld, id int32) (clanID int32) {
	t.Helper()
	c := onlineCharacter(t, w.srv, id)
	onPlayerQueue(t, w.srv, id, func() { clanID = c.ClanID() })
	return clanID
}

// TestDispersalMembersLeaveInTurn holds the first member's queue: the
// members behind it wait for its leave, and the founder then reads each
// leave's CharInfo and RelationChanged together, one member after another.
func TestDispersalMembersLeaveInTurn(t *testing.T) {
	t.Parallel()
	w, _, release := disperseHeld(t)
	for _, m := range turnMembers[1:] {
		if got := clanOnQueue(t, w, m.id); got != knightsClanID {
			t.Fatalf("%s's clan = %d while First has yet to leave, want still %d", m.name, got, knightsClanID)
		}
	}
	release()

	var ids []int32
	frames := drainFrames(t, w.leader)
	for i, f := range frames {
		if f[0] != serverpackets.OpcodeCharInfo {
			continue
		}
		id := decodeCharInfo(t, f).ObjectID
		relationAfterCharInfo(t, frames[i:], id) // fails when another frame sits between
		ids = append(ids, id)
	}
	if want := []int32{turnMembers[0].id, turnMembers[1].id, turnMembers[2].id}; !slices.Equal(ids, want) {
		t.Fatalf("founder saw %v leave, want %v", ids, want)
	}
	for _, m := range turnMembers {
		if got := clanOnQueue(t, w, m.id); got != 0 {
			t.Fatalf("%s's clan after the dispersal = %d, want none", m.name, got)
		}
	}
}

// TestDispersalPassesOverAMemberGone has the second member leave the world
// while the first one's leave is still to run, so its queue takes no more
// tasks when its turn comes: the third still leaves the clan, and the
// second's row, its logout save landing after the dispersal's, stays
// clanless.
func TestDispersalPassesOverAMemberGone(t *testing.T) {
	t.Parallel()
	w, members, release := disperseHeld(t)
	members[1].Send(wire.NewPacketWriter(clientpackets.OpcodeLogout).Bytes())
	if !members[1].AwaitClose(5 * time.Second) {
		t.Fatal("server kept the connection open after Logout")
	}
	release()

	if !slices.Contains(opcodes(drainFrames(t, members[2])), serverpackets.OpcodePledgeShowMemberListDelAll) {
		t.Fatal("Third's clan window was not cleared")
	}
	if got := clanOnQueue(t, w, turnMembers[2].id); got != 0 {
		t.Fatalf("Third's clan = %d, want none", got)
	}
	for _, m := range turnMembers {
		if got := queryInt(t, w, `SELECT COUNT(*) FROM characters WHERE obj_Id = ? AND COALESCE(clanid, 0) = 0 AND title = ''`, m.id); got != 1 {
			t.Errorf("%s's row is not clanless and untitled", m.name)
		}
	}
}
