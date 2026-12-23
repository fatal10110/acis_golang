package clan

import (
	"slices"
	"sync"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	wirepackets "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The characters the leaver-read tests seed beside the founder.
const (
	outRecruitID int32 = rivalLeaderID + 101
	outAdminID   int32 = rivalLeaderID + 102
)

// bootLeaverReads boots the founder leading Knights, a level 5 clan with
// crests and an alliance of its own, owning castle (0 for none), with the
// titled Recruit its rank 5 member, and Rival leading Rivals, then runs
// stmts. The founder and the recruit enter the world; Rival does not.
func bootLeaverReads(t *testing.T, castle int, stmts []string, extra ...gameservertest.Option) *clanWorld {
	t.Helper()
	seed := append(crestStmts(titleClanID, 5),
		`UPDATE characters SET clanid = `+itoa(titleClanID)+`, power_grade = 5, title = 'Squire' WHERE obj_Id = `+itoa(outRecruitID),
		`INSERT INTO clan_data (clan_id, clan_name, clan_level, leader_id)
			VALUES (`+itoa(rivalsClanID)+`, 'Rivals', 5, `+itoa(rivalLeaderID)+`)`,
		`UPDATE characters SET clanid = `+itoa(rivalsClanID)+`, power_grade = 0 WHERE obj_Id = `+itoa(rivalLeaderID),
	)
	srv := gameservertest.Boot(t, append([]gameservertest.Option{
		gameservertest.WithCharacter("Founder", 40, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
		seedRival(t, castMember{outRecruitID, "player3", "Recruit"}, castMember{outAdminID, "gm", "Admin"}),
		seededCrests(t),
		knightsSeed(t, 5, castle, append(seed, stmts...)...),
	}, extra...)...)
	w := &clanWorld{srv: srv, leader: srv.Client, leaderID: srv.SoleObjectID(t), memberID: outRecruitID}
	w.member = srv.DialClient(t, "player3", 1)
	startInWorld(t, w.leader)
	startInWorld(t, w.member)
	drainFrames(t, w.leader)
	drainFrames(t, w.member)
	return w
}

// TestDispersalItemCheckKeepsTheAlliance has Knights, in one alliance with
// Rivals, disperse while the karma recruit wears the Lord's Crown, which the
// castle's loss takes off. The crown's refresh still shows Rival an ally it
// needs force to attack, though Knights is gone from the registry by then;
// once out the recruit needs none (Playable.isAttackableWithoutForceBy).
func TestDispersalItemCheckKeepsTheAlliance(t *testing.T) {
	t.Parallel()
	const crownID = 0x7f100204
	w := bootLeaverReads(t, 1, []string{
		`UPDATE clan_data SET ally_id = ` + itoa(titleClanID) + `, ally_name = 'Pact' WHERE clan_id = ` + itoa(rivalsClanID),
		`UPDATE characters SET karma = 200 WHERE obj_Id = ` + itoa(outRecruitID),
		`INSERT INTO items (owner_id, object_id, item_id, count, loc, loc_data)
			VALUES (` + itoa(outRecruitID) + `, ` + itoa(crownID) + `, ` + itoa(lordsCrown) + `, 1, 'PAPERDOLL', ` + itoa(faceSlot) + `)`,
		dissolutionRanOut(),
	}, castleClanOptions(t)...)
	if !w.srv.DrivesClock() {
		t.Skip("the minute after boot is waited out on the test clock")
	}
	rival := w.srv.DialClient(t, "player2", 1)
	startInWorld(t, rival)
	drainFrames(t, w.member)
	drainFrames(t, rival)

	comeDue(t, w, w.member)
	frames := drainFrames(t, rival)

	within, after := 0, 0
	for i, f := range frames {
		if f[0] != serverpackets.OpcodeCharInfo {
			continue
		}
		c := decodeCharInfo(t, f)
		if c.ObjectID != outRecruitID {
			continue
		}
		want := int32(1)
		if c.AllyID != 0 {
			want = 0
			within++
		} else {
			after++
		}
		if got := relationAfterCharInfo(t, frames[i:], outRecruitID); got.autoAttackable != want {
			t.Fatalf("Rival's relation to the recruit, shown in alliance %d, = %+v, want auto-attackable %d", c.AllyID, got, want)
		}
	}
	if within == 0 || after == 0 {
		t.Fatalf("Rival got %d CharInfo in the alliance and %d out of it, want both", within, after)
	}
	if loc := itemLoc(t, w, crownID); loc != "INVENTORY" {
		t.Fatalf("crown after the dispersal = %s, want INVENTORY", loc)
	}
}

// TestQueuedLeaveShowsTheMemberOut holds the recruit's queue while it is
// expelled, or its clan dismissed, so that its leave waits. What is sent
// about it meanwhile shows it out of the clan already, as a removal that
// clears the member in the same call leaves it (Clan.removeClanMember ->
// Player.setClan(null)): no clan, title, pledge class, siege or war standing.
func TestQueuedLeaveShowsTheMemberOut(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		dismiss bool
	}{
		{"expelled", false},
		{"clan dismissed", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			data, err := gamexml.LoadAdminData(datapack.Path(t, "data", "xml"))
			if err != nil {
				t.Fatalf("load admin data: %v", err)
			}
			w := bootLeaverReads(t, 0, []string{
				warStmt(titleClanID, rivalsClanID), warStmt(rivalsClanID, titleClanID),
				`UPDATE characters SET accesslevel = 7 WHERE obj_Id = ` + itoa(outAdminID),
			}, gameservertest.WithAdmin(data), gameservertest.WithRealPool())
			var gm *testsupport.ScriptedClient
			if tc.dismiss {
				gm = w.srv.DialClient(t, "gm", 1)
				startInWorld(t, gm)
				x, y, z := w.srv.PlayerPosition(t, w.leaderID)
				w.at.X, w.at.Y, w.at.Z = x, y, z
				gm.Send(encodeAction(w.leaderID, w.at))
				drainFrames(t, gm)
			}

			obj, ok := w.srv.State.Player(outRecruitID)
			if !ok {
				t.Fatal("recruit not in the world")
			}
			recruit, ok := obj.(interface {
				SetSiegeState(int32)
				UpdateAbnormalEffect()
			})
			if !ok {
				t.Fatalf("recruit %T takes no siege state", obj)
			}
			queue := w.srv.PlayerQueue(t, outRecruitID)
			held, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			letGo := func() { once.Do(func() { close(release) }) }
			t.Cleanup(letGo)
			// The recruit attacks in a siege, then waits; its own refresh is
			// queued ahead of the leave.
			if !queue.Post(func() { recruit.SetSiegeState(player.SiegeStateAttacker) }) ||
				!queue.Post(func() { close(held); <-release }) ||
				!queue.Post(recruit.UpdateAbnormalEffect) {
				t.Fatal("post to the recruit's queue: queue closed")
			}
			<-held
			if tc.dismiss {
				gm.Send(encodeBuildCmd("pledge dismiss"))
				// The answer follows the dispersal, once the warehouse is read.
				for {
					if f := gm.Read(); f[0] == serverpackets.OpcodeSystemMessage {
						if id, params := sysMsg(t, f); id == serverpackets.SystemMessageS1 && params[0] == "The clan is now disbanded." {
							break
						}
					}
				}
			} else {
				w.leader.Send(encodeRequestOustPledgeMember("Recruit"))
				w.srv.AwaitHandled(t)
			}

			// The founder, attacking in the same siege, refreshes its relations
			// while the leave waits.
			if !tc.dismiss {
				obj, ok := w.srv.State.Player(w.leaderID)
				if !ok {
					t.Fatal("founder not in the world")
				}
				founder, ok := obj.(interface {
					SetSiegeState(int32)
					SetKarma(int)
				})
				if !ok {
					t.Fatalf("founder %T takes no siege state", obj)
				}
				done := make(chan struct{})
				if !w.srv.PlayerQueue(t, w.leaderID).Post(func() {
					defer close(done)
					founder.SetSiegeState(player.SiegeStateAttacker)
					founder.SetKarma(1)
				}) {
					t.Fatal("post to the founder's queue: queue closed")
				}
				<-done
			}

			// Rival comes into view while the leave waits.
			rival := w.srv.DialClient(t, "player2", 1)
			rival.Send(clientwire.RequestGameStart(0))
			rival.Read()
			rival.Read()
			rival.Send(wire.NewPacketWriter(clientpackets.OpcodeEnterWorld).Bytes())
			met := w.srv.ReadHandled(t, rival)
			checkSeenOut(t, "Rival entering", met)

			letGo()
			own := drainFrames(t, w.member)
			checkSeenOut(t, "founder", drainFrames(t, w.leader))
			checkSeenOut(t, "Rival", drainFrames(t, rival))

			left := slices.IndexFunc(own, func(f []byte) bool { return f[0] == serverpackets.OpcodeSkillList })
			before := 0
			seen := map[int32]int32{}
			for i, f := range own {
				if f[0] == serverpackets.OpcodeRelationChanged && i < left {
					r := wire.NewReader(f[1:])
					id := r.ReadInt32()
					seen[id] = r.ReadInt32()
				}
				if f[0] != serverpackets.OpcodeUserInfo {
					continue
				}
				if i < left {
					before++
				}
				u, err := wirepackets.DecodeUserInfo(f)
				if err != nil {
					t.Fatalf("decode UserInfo: %v", err)
				}
				if look := userInfoLook(t, f); look != (clanLook{}) || u.ClanID != 0 || u.Title != "" || u.PledgeClass != 0 || u.Relation != 0 {
					t.Fatalf("recruit's UserInfo %d of %x: clan %d, title %q, pledge class %d, relation %#x, %+v, want out of the clan",
						i, opcodes(own), u.ClanID, u.Title, u.PledgeClass, u.Relation, look)
				}
			}
			if before == 0 {
				t.Fatalf("recruit frames = %x, want a UserInfo ahead of the leave's SkillList", opcodes(own))
			}
			// Out of the clan, the recruit is shown no war with Rival, and no
			// siege side shared with the founder.
			const war = serverpackets.RelationOneSidedWar | serverpackets.RelationMutualWar
			if got, ok := seen[rivalLeaderID]; !ok || got&war != 0 {
				t.Fatalf("relation of Rival shown to the recruit = %#x (sent %t), want one with no war bit", got, ok)
			}
			if got := seen[w.leaderID]; !tc.dismiss &&
				(got&serverpackets.RelationEnemy == 0 || got&serverpackets.RelationAlly != 0) {
				t.Fatalf("relation of the founder shown to the recruit = %#x, want the enemy bit", got)
			}
		})
	}
}

func decodeCharInfo(t *testing.T, frame []byte) wirepackets.CharInfo {
	t.Helper()
	c, err := wirepackets.DecodeCharInfo(frame)
	if err != nil {
		t.Fatalf("decode CharInfo: %v", err)
	}
	return c
}

// checkSeenOut fails unless frames hold a CharInfo of the recruit and every
// one shows it out of its clan, with no relation bit.
func checkSeenOut(t *testing.T, who string, frames [][]byte) {
	t.Helper()
	seen := 0
	for i, f := range frames {
		if f[0] != serverpackets.OpcodeCharInfo {
			continue
		}
		c := decodeCharInfo(t, f)
		if c.ObjectID != outRecruitID {
			continue
		}
		seen++
		if c.ClanID != 0 || c.Title != "" || c.ClanCrestID != 0 || c.AllyID != 0 || c.PledgeClass != 0 || c.PledgeType != 0 {
			t.Fatalf("%s: CharInfo of the recruit has clan %d, title %q, crest %d, alliance %d, pledge class %d, pledge type %d, want none",
				who, c.ClanID, c.Title, c.ClanCrestID, c.AllyID, c.PledgeClass, c.PledgeType)
		}
		if got := relationAfterCharInfo(t, frames[i:], outRecruitID); got.relation != 0 {
			t.Fatalf("%s: relation of the recruit = %#x, want none", who, got.relation)
		}
	}
	if seen == 0 {
		t.Fatalf("%s: no CharInfo of the recruit in %x", who, opcodes(frames))
	}
}
