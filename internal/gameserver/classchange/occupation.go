package classchange

import (
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The visual an occupation change shows around the player.
const (
	occupationSkillID      = 5103
	occupationSkillHitTime = 1000
)

// Promoter changes a player's occupation and makes it a noble. A nil Skills leaves
// that part out.
//
// Its methods run on the player's queue. Each reports what the client is shown
// to events, the player's own sink, as Switcher.Switch does: as soon as the
// steps it shows are done and before the next step, so a step moved past a
// report changes what is sent.
type Promoter struct {
	Skills *skillstate.Persistence
	// AutoLearn grants every skill the new occupation makes available.
	AutoLearn bool
	Clans     *clan.Service
	// LeaveClan takes the player, which g took off its clan's roster, through
	// the leave every way out of a clan goes through. apply clears the
	// player's clan state; LeaveClan runs it at that point of the leave, and
	// is done when it returns.
	LeaveClan func(g clan.Graduation, apply func())
	// NextID allocates the object id of a graduate's circlet.
	NextID func() (int32, error)
	// StoreNoble queues the write of the player's noblesse.
	StoreNoble func()
	Log        zerolog.Logger
}

// ChangeOccupation moves c to classID, played with tmpl, as every occupation
// change does: the visual shown around c, the new class in place of the old one
// (an active subclass's slot included), the change reported, and, under
// AutoLearn, every skill now available granted. An academy member taking its
// second occupation first graduates from its clan. The base class stays: that
// is SetBaseClass's. It reports false, having done nothing, while another class
// change of c is in progress.
func (p Promoter) ChangeOccupation(c *player.Character, events event.Sink, classID int, tmpl *player.Template) bool {
	if !c.TryLockClassChange() {
		return false
	}
	defer c.UnlockClassChange()
	p.graduate(c, events, classID)
	x, y, z := c.Position()
	at := location.Location{X: x, Y: y, Z: z}
	events.Emit(event.MagicSkillUse{
		CasterID: c.ObjectID(), TargetID: c.ObjectID(), CasterAt: at, TargetAt: at,
		SkillID: occupationSkillID, Level: 1, HitTime: occupationSkillHitTime,
	})
	c.ChangeOccupation(classID, tmpl)
	tier, _ := player.ClassLevel(classID)
	events.Emit(event.OccupationChanged{Tier: tier})
	if p.AutoLearn {
		p.RewardSkills(c, events)
	}
	return true
}

// graduate graduates c from its clan's academy as it takes classID, when
// classID is a second occupation and c joined the academy: the clan earns the
// graduation's reputation, c leaves the clan with no join penalty and picks up
// the Academy Circlet.
func (p Promoter) graduate(c *player.Character, events event.Sink, classID int) {
	g, ok := p.Clans.Graduate(c, classID, time.Now())
	if !ok {
		return
	}
	// The clan is told ahead of what leaving and the occupation change show
	// of c.
	events.Emit(event.AcademyGraduated{MemberIDs: g.Clan.OnlineMemberIDs(), Points: g.Points})
	p.LeaveClan(g, func() { p.Clans.ApplyGraduated(c, g.Member) })
	clan.GiveGraduateCirclet(c, p.NextID)
}

// RewardSkills grants c every skill its class and level make available: bought
// grants stored, free ones level-derived, Lucky taken away past its level and
// skills the level no longer supports corrected.
func (p Promoter) RewardSkills(c *player.Character, events event.Sink) {
	if p.Skills == nil {
		return
	}
	before := c.SkillLevels()
	if err := p.Skills.RewardSkills(c, c.Template()); err != nil {
		p.Log.Error().Err(err).Int32("object_id", c.ObjectID()).Msg("reward skills")
	}
	events.Emit(event.SkillsRewarded{Before: before})
}

// MakeNoble grants c noblesse: the status, the noble skills, which are not
// stored, and the status stored at once.
func (p Promoter) MakeNoble(c *player.Character, events event.Sink) {
	c.SetNoble(true)
	if p.Skills != nil {
		if err := p.Skills.GiveNobleSkills(c); err != nil {
			p.Log.Error().Err(err).Int32("object_id", c.ObjectID()).Msg("give noble skills")
		}
	}
	events.Emit(event.SkillListChanged{})
	events.Emit(event.UserInfoChanged{})
	p.StoreNoble()
}
