package clan

import (
	"bytes"
	"context"
	"database/sql"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

const (
	raceRivalsID = seededClanID + 1
	raceRounds   = 8
	// raceRights are the rights the recruit's rank is granted.
	raceRights = int32(clan.PrivDismiss | clan.PrivClanWar | clan.PrivEditCrest)
)

// rightsRaceWorld is a level-3 clan whose recruit holds, by its rank, the
// rights to expel, to declare and stop wars and to edit the crest, beside a
// rival clan it can war on.
type rightsRaceWorld struct {
	*clanWorld
	crests         *datacache.Crests
	cl, rivals     *clan.Clan
	leader, member *player.Character
	grade          int
}

func bootRightsRaceWorld(t *testing.T) *rightsRaceWorld {
	t.Helper()
	crests := datacache.NewCrestsIn(t.TempDir())
	cfg := warConfig()
	cfg.WarPenaltyDays = 0
	world := bootClanWorld(t, 40, 0, 0,
		gameservertest.WithClanConfig(cfg),
		gameservertest.WithCrests(crests),
		gameservertest.WithClanSeed(func(db *sql.DB) {
			seedClanRows(t, clanSeed{level: 3, fillers: raceRounds}, db)
			for _, stmt := range []string{
				`INSERT INTO characters (account_name, obj_Id, char_name, level, clanid, power_grade) VALUES ('rival', 910000, 'RivalLead', 40, ` + itoa(raceRivalsID) + `, 0)`,
				`INSERT INTO clan_data (clan_id, clan_name, clan_level, leader_id) VALUES (` + itoa(raceRivalsID) + `, 'Rivals', 3, 910000)`,
			} {
				if _, err := db.ExecContext(context.Background(), stmt); err != nil {
					t.Fatalf("seed rivals: %v", err)
				}
			}
		}))
	world.recruit(t)
	w := &rightsRaceWorld{clanWorld: world, crests: crests}
	var ok bool
	if w.cl, ok = w.srv.Clans.Table().Get(seededClanID); !ok {
		t.Fatal("seeded clan not loaded")
	}
	if w.rivals, ok = w.srv.Clans.Table().Get(raceRivalsID); !ok {
		t.Fatal("Rivals not loaded")
	}
	m, ok := w.cl.Member(w.memberID)
	if !ok {
		t.Fatal("recruit is no member")
	}
	w.grade = m.PowerGrade
	w.leader = w.character(t, w.leaderID)
	w.member = w.character(t, w.memberID)
	w.grant(t)
	return w
}

func (w *rightsRaceWorld) character(t *testing.T, id int32) *player.Character {
	t.Helper()
	p, ok := w.srv.State.Player(id)
	if !ok {
		t.Fatalf("player %d is not in the world", id)
	}
	c, ok := network.OnlineCharacter(p)
	if !ok {
		t.Fatalf("player %d is not an online character", id)
	}
	return c
}

// grant gives the recruit's rank the rights again.
func (w *rightsRaceWorld) grant(t *testing.T) {
	t.Helper()
	if _, ok := w.srv.Clans.SetRankPrivileges(w.leader, w.grade, raceRights); !ok {
		t.Fatal("rank privileges not set")
	}
}

// revoke has the leader take every right from the recruit's rank.
func (w *rightsRaceWorld) revoke(t *testing.T) {
	t.Helper()
	w.clanWorld.leader.Send(encodeRequestPledgePower(int32(w.grade), 2, 0))
	w.srv.Settle(t)
}

// race sends the recruit's request and the leader's revocation at once, each
// on its own connection, and reports whether the request was refused as not
// authorized.
func (w *rightsRaceWorld) race(t *testing.T, request []byte) (refused bool) {
	t.Helper()
	w.grant(t)
	drainFrames(t, w.clanWorld.member)
	w.clanWorld.member.Send(request)
	w.clanWorld.leader.Send(encodeRequestPledgePower(int32(w.grade), 2, 0))
	w.srv.Settle(t)
	refused = slices.Contains(messages(t, drainFrames(t, w.clanWorld.member)), msgNotAuthorized)
	drainFrames(t, w.clanWorld.leader)
	return refused
}

// TestRightsRaceStopWarRevokedMidRequest revokes the recruit's war right
// while its stop is being judged: the war goes on.
func TestRightsRaceStopWarRevokedMidRequest(t *testing.T) {
	w := bootRightsRaceWorld(t)
	if _, got := w.srv.Clans.DeclareWar(w.leader, "Rivals", time.Now()); got != clan.WarDone {
		t.Fatalf("declaration = %d, want done", got)
	}
	revoked := false
	_, got := w.srv.Clans.StopWar(w.member, "Rivals", func(int32) bool {
		if !revoked {
			revoked = true
			w.revoke(t)
		}
		return false
	}, time.Now())
	if !revoked || got != clan.WarNotAuthorized {
		t.Fatalf("StopWar = %d (revoked %v), want WarNotAuthorized", got, revoked)
	}
	if !w.cl.AtWarWith(raceRivalsID) {
		t.Fatal("a revoked right stopped the war")
	}
}

// TestRightsRaceOustRevokedMidRequest revokes the recruit's dismissal right
// while its expulsion of a member in the world is being judged: the member
// stays.
func TestRightsRaceOustRevokedMidRequest(t *testing.T) {
	w := bootRightsRaceWorld(t)
	thirdID := w.srv.SeedCharacterFor(t, "player3", "Third", 40, 0).ID
	third := w.srv.DialClient(t, "player3", 1)
	startInWorld(t, third)
	// The leader's invitation of the recruit still holds it from inviting
	// again, so Third joins through the service.
	if got := w.srv.Clans.Join(w.cl, w.leaderID, w.character(t, thirdID), relation.NotBlocked, clan.SubunitMain, time.Now()); got != clan.JoinAllowed {
		t.Fatalf("Third's join = %d, want allowed", got)
	}

	revoked := false
	_, _, got := w.srv.Clans.Oust(w.member, "Third", func(id int32) *player.Character {
		if !revoked {
			revoked = true
			w.revoke(t)
		}
		return w.character(t, id)
	}, func(int32) bool { return true }, time.Now())
	if !revoked || got != clan.OustNotAuthorized {
		t.Fatalf("Oust = %d (revoked %v), want OustNotAuthorized", got, revoked)
	}
	if !w.cl.IsMember(thirdID) {
		t.Fatal("a revoked right expelled the member")
	}
}

// TestRightsRaceRequestsAgainstRevocation races each request that needs a
// right against the leader revoking it: a request is refused as not
// authorized and changes nothing, or passes and makes its whole change.
func TestRightsRaceRequestsAgainstRevocation(t *testing.T) {
	w := bootRightsRaceWorld(t)
	check := func(what string, round int, refused, changed bool) {
		t.Helper()
		if refused == changed {
			t.Fatalf("%s round %d: refused %v and changed %v, want exactly one", what, round, refused, changed)
		}
	}

	for round := range raceRounds {
		refused := w.race(t, encodeWarName(clientpackets.OpcodeRequestStartPledgeWar, "Rivals"))
		check("declare war", round, refused, w.cl.AtWarWith(raceRivalsID))
		w.srv.Clans.EndWar(w.cl, w.rivals, time.Now())
	}

	for round := range raceRounds {
		if !w.cl.AtWarWith(raceRivalsID) {
			if _, got := w.srv.Clans.DeclareWar(w.leader, "Rivals", time.Now()); got != clan.WarDone {
				t.Fatalf("declaration = %d, want done", got)
			}
		}
		refused := w.race(t, encodeWarName(clientpackets.OpcodeRequestStopPledgeWar, "Rivals"))
		check("stop war", round, refused, !w.cl.AtWarWith(raceRivalsID))
	}

	for round := range raceRounds {
		name := "Filler" + strconv.Itoa(round)
		refused := w.race(t, encodeRequestOustPledgeMember(name))
		_, kept := w.cl.MemberByName(name)
		check("oust", round, refused, !kept)
	}

	for round := range raceRounds {
		if !w.cl.AtWarWith(raceRivalsID) {
			if _, got := w.srv.Clans.DeclareWar(w.leader, "Rivals", time.Now()); got != clan.WarDone {
				t.Fatalf("declaration = %d, want done", got)
			}
		}
		refused := w.race(t, encodeWarName(clientpackets.OpcodeRequestSurrenderPledgeWar, "Rivals"))
		check("surrender", round, refused, !w.cl.AtWarWith(raceRivalsID))
	}

	image := bytes.Repeat([]byte{0x02}, 256)
	for round := range raceRounds {
		if w.cl.Info().CrestID == 0 {
			_, _, up := w.srv.Clans.SetCrest(w.leader, datacache.PledgeCrest, image, w.crests, time.Now())
			if !w.srv.Clans.StoreCrest(up, w.crests) {
				t.Fatal("crest image not stored")
			}
			if _, got := w.srv.Clans.CommitCrest(w.leader, up, w.crests, time.Now()); got != clan.CrestRegistered {
				t.Fatalf("crest upload = %d, want registered", got)
			}
		}
		refused := w.race(t, encodeSetPledgeCrest(nil))
		check("delete crest", round, refused, w.cl.Info().CrestID == 0)
	}
}
