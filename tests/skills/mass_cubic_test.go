package skills

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	sharedpackets "github.com/fatal10110/acis_golang/shared/network/serverpackets"
)

// massStormCubicSkill is Mass Summon Storm Cubic, a PARTY-target cubic.
const massStormCubicSkill = 1328

// TestMassCubicReplacesAPartyMembersCubic casts a mass Storm Cubic on a party
// whose member already holds its own Life Cubic. L2SkillSummon.useSkill
// (L2SkillSummon.java:120-139) runs addOrRefreshCubic on each target: without
// Cubic Mastery the member's Life Cubic is stopped and never heals again, and
// each of the two is sent one UserInfo with the new cubic. Both cubics expire
// after the lifetime with one more UserInfo.
func TestMassCubicReplacesAPartyMembersCubic(t *testing.T) {
	t.Parallel()
	const lifetime = 60 * time.Second
	defs := cubicSummonSkills(900*time.Second, 900*time.Second)
	defs = append(defs, modelskill.Definition{
		ID:            massStormCubicSkill,
		Level:         1,
		Activation:    modelskill.ActivationActive,
		Target:        modelskill.TargetParty,
		Radius:        1000,
		SkillType:     "SUMMON",
		IsCubic:       true,
		StaticHitTime: true,
		StaticReuse:   true,
	}.WithExtra(modelskill.Extra{
		NpcID:               int(cubic.Storm),
		CubicActivationTime: lifeCubicInterval,
		SummonTotalLifeTime: int(lifetime / time.Millisecond),
	}))
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Owner", 20, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithSkills(skillPersistence(t, defs)),
	)
	c, ownerID := srv.Client, srv.SoleObjectID(t)
	seedKnownSkill(t, srv, ownerID, massStormCubicSkill, 1)
	startInWorld(t, c)
	memberID := srv.SeedCharacterFor(t, "player2", "Member", 20, 0).ID
	seedKnownSkill(t, srv, memberID, summonLifeCubicSkill, 1)
	member := srv.DialClient(t, "player2", 1)
	startInWorldAmongPlayers(t, member)
	drainUntilQuiet(t, c)
	c.Send(clientwire.JoinParty("Member", 0))
	drainUntilQuiet(t, c)
	member.Send(encodePartyAnswer(1))
	drainUntilQuiet(t, member)

	setPlayerRollSource(t, srv, memberID, func(int) int { return 0 })
	member.Send(encodeRequestMagicSkillUse(summonLifeCubicSkill, false, false))
	srv.Advance(t, time.Second)
	if got := liveCubicIDs(t, srv, memberID); !slices.Equal(got, []int{int(cubic.Life)}) {
		t.Fatalf("member's cubics after its own summon = %v, want [%d]", got, cubic.Life)
	}
	drainUntilQuiet(t, member)
	drainUntilQuiet(t, c)

	c.Send(encodeRequestMagicSkillUse(massStormCubicSkill, false, false))
	srv.Advance(t, time.Second)
	want := [][]uint16{{uint16(cubic.Storm)}}
	if got := shownCubics(t, queueFrames(t, c)); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("cubics in the caster's UserInfos = %v, want %v", got, want)
	}
	if got := shownCubics(t, queueFrames(t, member)); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("cubics in the member's UserInfos = %v, want %v", got, want)
	}

	hurt, _ := damageToHealHeadroom(t, srv, memberID, 2*lifeCubicHealPower)
	srv.Advance(t, 3*lifeCubicInterval*time.Second)
	for _, frame := range queueFrames(t, member) {
		if frame[0] == serverpackets.OpcodeMagicSkillUse {
			t.Fatal("the member's replaced Life Cubic still casts")
		}
	}
	if hp := srv.PlayerCurrentHP(t, memberID); hp >= hurt+lifeCubicHealPower {
		t.Fatalf("member HP = %d, healed from %d by its replaced Life Cubic", hp, hurt)
	}
	drainUntilQuiet(t, c)

	srv.Advance(t, lifetime)
	want = [][]uint16{{}}
	if got := shownCubics(t, queueFrames(t, c)); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("cubics in the caster's UserInfos on expiry = %v, want %v", got, want)
	}
	if got := shownCubics(t, queueFrames(t, member)); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("cubics in the member's UserInfos on expiry = %v, want %v", got, want)
	}
}

// shownCubics returns the cubics each UserInfo among frames shows, in order.
func shownCubics(t *testing.T, frames [][]byte) [][]uint16 {
	t.Helper()
	var shown [][]uint16
	for _, frame := range frames {
		if frame[0] != serverpackets.OpcodeUserInfo {
			continue
		}
		info, err := sharedpackets.DecodeUserInfo(frame)
		if err != nil {
			t.Fatalf("decode UserInfo: %v", err)
		}
		ids := []uint16{}
		for _, id := range info.CubicIDs {
			ids = append(ids, uint16(id))
		}
		shown = append(shown, ids)
	}
	return shown
}
