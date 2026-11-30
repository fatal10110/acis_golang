package skill

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
)

// TakeCastleDeps is what the TAKE_CASTLE handler acts through.
type TakeCastleDeps struct {
	// Check runs the castle check of the cast def by the player caster on
	// target again as it lands, telling the caster a refusal, and returns
	// the siege of the castle it would take and the caster's clan. It
	// refuses, told to no one, a caster out of the world or not leading
	// its clan.
	Check func(caster, target Actor, def modelskill.Definition) (*siege.Siege, *clan.Clan, bool)
	// Seize gives c to cl, reporting false when cl already owns a castle,
	// and returns the telling of it, which runs once the siege's lock is
	// released.
	Seize func(c *castle.Castle, cl *clan.Clan) (told func(), ok bool)
	// Won turns a siege under way at c to the castle's new owner.
	Won func(c *castle.Castle)
}

// NewTakeCastle returns the TAKE_CASTLE handler. Only a clan leader's cast
// does anything: its castle check runs again, telling the leader a
// refusal, then the leader's clan engraves its ruler on the artifact, and
// the clan whose ruler every artifact of the castle then carries takes the
// castle (Seize) in the step that saw the siege under way, the siege then
// turning to it (Won).
func NewTakeCastle(deps TakeCastleDeps) Handler { return takeCastleHandler{deps: deps} }

type takeCastleHandler struct{ deps TakeCastleDeps }

func (takeCastleHandler) Types() []modelskill.SkillType {
	return []modelskill.SkillType{modelskill.SkillTypeTakeCastle}
}

func (h takeCastleHandler) Use(c Cast) {
	if c.Caster == nil || c.Caster.Kind() != actor.KindPlayer || len(c.Targets) == 0 || h.deps.Check == nil {
		return
	}
	s, cl, ok := h.deps.Check(c.Caster, c.Targets[0], c.Skill)
	if !ok {
		return
	}
	if s.Engrave(cl, c.Targets[0].ObjectID(), func() (func(), bool) { return h.deps.Seize(s.Castle(), cl) }) {
		h.deps.Won(s.Castle())
	}
}

// SiegeFlag is a siege headquarters put up by a SIEGE_FLAG cast.
type SiegeFlag interface {
	clan.Headquarters
	// StandFor makes the flag cl's headquarters, false when cl holds one
	// already.
	StandFor(cl *clan.Clan) bool
}

// SiegeFlagDeps is what the SIEGE_FLAG handler acts through.
type SiegeFlagDeps struct {
	// Clan runs the headquarters check of the player caster again as the
	// cast lands, told to no one, and returns the caster's clan once it
	// passes.
	Clan func(caster Actor) (*clan.Clan, bool)
	// Place puts up a siege headquarters of cl, an advanced one when
	// advanced is set, at (x, y, z) facing heading.
	Place func(cl *clan.Clan, advanced bool, x, y, z, heading int) (SiegeFlag, bool)
	// InSiege reports whether hq, the headquarters clanID holds, stands on
	// the battlefield of a siege in progress the clan attacks.
	InSiege func(clanID int32, hq clan.Headquarters, registered bool) bool
}

// NewSiegeFlag returns the SIEGE_FLAG handler: once the headquarters check
// passes again, a siege headquarters of the caster's clan stands where the
// caster does, facing its way, with twice the HP for an advanced one. It
// falls again at once when the siege it was put up for is no longer one
// the clan attacks.
func NewSiegeFlag(deps SiegeFlagDeps) Handler { return siegeFlagHandler{deps: deps} }

type siegeFlagHandler struct{ deps SiegeFlagDeps }

func (siegeFlagHandler) Types() []modelskill.SkillType {
	return []modelskill.SkillType{modelskill.SkillTypeSiegeFlag}
}

func (h siegeFlagHandler) Use(c Cast) {
	if c.Caster == nil || c.Caster.Kind() != actor.KindPlayer || h.deps.Clan == nil {
		return
	}
	cl, ok := h.deps.Clan(c.Caster)
	if !ok {
		return
	}
	x, y, z := c.Caster.Position()
	flag, ok := h.deps.Place(cl, c.Skill.Advanced, x, y, z, c.Caster.Heading())
	if !ok {
		return
	}
	if !flag.StandFor(cl) {
		// Another headquarters of the clan went up meanwhile.
		flag.DeleteNow()
		return
	}
	// The siege may have ended, or turned the clan to defend, since the
	// check: its end dropped the headquarters the clan held then, so one
	// stood after it is dropped here (#5143).
	if !h.deps.InSiege(cl.ID(), flag, true) {
		cl.DropHeadquartersOf(flag.ObjectID())
	}
}
