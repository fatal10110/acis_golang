package network

import (
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	actorcast "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cast"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// showAddedCubics refreshes the character info of every player a cast gave a
// new cubic: the caster first, then its other targets in target order.
func (l *GameClientLink) showAddedCubics(caster *livePlayer, result actorcast.EffectResult) {
	if result.CubicAdded {
		l.broadcastCharacterInfo(caster)
	}
	for _, target := range result.CubicAddedTargets {
		if live, ok := target.(*livePlayer); ok {
			l.broadcastCharacterInfo(live)
		}
	}
}

// cubicHost is the cubic.Host of a live player: it resolves the session and
// world context a cubic's tick needs, and tells clients what a cast did as it
// lands. When and on whom a cubic acts is decided by the cubic and cast
// packages.
type cubicHost struct{ *livePlayer }

var _ cubic.Host = cubicHost{}

func (h cubicHost) Detached() bool { return h.detached() }

func (h cubicHost) InAttackStance() bool {
	stance := h.link.combat.attackStance
	return stance != nil && stance.InAttackStance(h.livePlayer)
}

func (h cubicHost) PickEnemy(skillIDs []int, chance int) (int, cubic.Target, bool) {
	return actorcast.DecideCubicFire(cubicFireOwner(h), skillIDs, chance)
}

func (h cubicHost) PickHealTarget() (cubic.Target, bool) {
	return actorcast.DecideLifeCubicTarget(cubicFireOwner(h), h.link.lifeCubicParty(h.livePlayer))
}

func (h cubicHost) Definition(ref modelskill.Ref) (*modelskill.Definition, bool) {
	return h.link.skills.Definition(ref)
}

// Heal sends a healed player its own status, then the heal message; the owner
// gets no status of its own for a heal that landed on someone else.
func (h cubicHost) Heal(def *modelskill.Definition, target cubic.Target) {
	if !actorcast.ApplyCubicHeal(def.Power, target) {
		return
	}
	if recipient, ok := target.(cubicHealMessageTarget); ok {
		recipient.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageRejuvenatingHP))
	}
}

// ReadyStrike reads the owner's vitals now, so once the strike has landed the
// owner is told what changed in them since the cast was announced.
func (h cubicHost) ReadyStrike(def *modelskill.Definition, mAtk int, target cubic.Target) func() {
	l, live := h.link, h.livePlayer
	before := live.Vitals()
	return func() {
		sink := l.playerMessageSink(live, func() { before = live.Vitals() })
		actorcast.ApplyCubicEffect(l.combat.skillHandlers, live, *def, float64(mAtk), target, sink)
		sendMagicStatusUpdate(live, before)
	}
}

// cubicHealMessageTarget is the narrow surface a Life Cubic heal target
// sends the REJUVENATING_HP feedback message to; only a player-shaped
// target gets it.
type cubicHealMessageTarget interface {
	SendFrame(wire.Frame) bool
}

// cubicFireOwner adapts *livePlayer to actorcast.CubicFireOwner: Roll,
// CurrentHP, MaxHPValue, ObjectID and Position already match through
// promotion from the embedded Character. Target() below is a plain
// passthrough, not a boxing conversion — Character.Target() already returns
// world.Tracked, the same type CubicFireOwner's Target() wants.
type cubicFireOwner struct{ *livePlayer }

func (o cubicFireOwner) Target() world.Tracked { return o.livePlayer.Target() }

// Attacker is the owner as the attacker an enemy is checked against.
func (o cubicFireOwner) Attacker() skilltarget.Actor { return o.Character }

// lifeCubicParty returns live's party, in party order, as the Life Cubic's
// heal scan reads it; nil outside a party, in Olympiad mode, and in a duel
// other than a party duel, where the cubic heals only its owner.
func (l *GameClientLink) lifeCubicParty(live *livePlayer) []actorcast.LifeCubicMember {
	if l.parties == nil || live.OlympiadMode() {
		return nil
	}
	if live.InDuel() && (l.duels == nil || !l.duels.PartyDuel(live)) {
		return nil
	}
	view, ok := l.parties.View(live.ObjectID())
	if !ok {
		return nil
	}
	members := make([]actorcast.LifeCubicMember, len(view.Members))
	for i, m := range view.Members {
		ratio := 1.0
		if res := m.ResourceValues(); res.MaxHP > 0 {
			ratio = res.CurrentHP / res.MaxHP
		}
		members[i] = actorcast.LifeCubicMember{Target: m, Dead: m.Dead(), HPRatio: ratio}
	}
	return members
}
