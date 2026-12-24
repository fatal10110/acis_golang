package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// relationTo returns the RelationChanged bitmask subject shows observer:
// its PvP flag and karma, its clan leadership, its siege standing, and the
// clan wars between their two clans, which a clan academy member on either
// side neither shows nor sees. A player in a siege shows the in-siege bit,
// the attacker bit when it attacks, and the ally bit to an observer of the
// same siege state or the enemy bit to any other. Either of the two off its
// clan's roster with the leave still queued (offRoster) is out of that clan.
func (l *GameClientLink) relationTo(subject, observer *livePlayer) int32 {
	var bits int32
	if subject.PvPFlagState() != task.PvPFlagNone {
		bits |= serverpackets.RelationPvPFlag
	}
	if subject.Karma() > 0 {
		bits |= serverpackets.RelationHasKarma
	}
	// A member leaving its clan still counts as in it while the items it
	// wears are checked, though the roster, and a dispersed clan's registry
	// entry, are already gone (departure). Once out of it, it shows no
	// leader, siege or war bit.
	gone := subject.leaving.Load()
	if gone == nil && l.offRoster(subject.Character) {
		return bits
	}
	if subject.IsClanLeader() || gone != nil && gone.cl.Info().LeaderID == subject.ObjectID() {
		bits |= serverpackets.RelationLeader
	}
	if state := subject.SiegeState(); state != player.SiegeStateNone {
		bits |= serverpackets.RelationInSiege
		// An observer out of its clan is on no siege side.
		out := observer.leaving.Load() == nil && l.offRoster(observer.Character)
		if !out && state == observer.SiegeState() {
			bits |= serverpackets.RelationAlly
		} else {
			bits |= serverpackets.RelationEnemy
		}
		if state == player.SiegeStateAttacker {
			bits |= serverpackets.RelationAttacker
		}
	}
	own, ok := l.warClan(subject.Character, gone)
	if !ok {
		return bits
	}
	other, ok := l.warClan(observer.Character, observer.leaving.Load())
	if ok && other.AtWarWith(own.ID()) {
		bits |= serverpackets.RelationOneSidedWar
		if own.AtWarWith(other.ID()) {
			bits |= serverpackets.RelationMutualWar
		}
	}
	return bits
}

// warClan returns the clan whose wars c's relations carry: the one gone says
// c is leaving, or else the one whose roster lists it. It reports false for a
// character in no clan and for an academy member.
func (l *GameClientLink) warClan(c *player.Character, gone *departure) (*clan.Clan, bool) {
	if gone != nil {
		return gone.cl, gone.m.PledgeType != clan.SubunitAcademy
	}
	if l.clans == nil {
		return nil, false
	}
	cl, ok := l.clans.ClanOf(c)
	return cl, ok && !academyMember(cl, c.ID)
}

// academyMember reports whether objectID is in cl's academy.
func academyMember(cl *clan.Clan, objectID int32) bool {
	m, ok := cl.Member(objectID)
	return ok && m.PledgeType == clan.SubunitAcademy
}

// sendRelations sends, through send, the RelationChanged observer gets for
// subject and then, when subject has one, for its summon pet: both carry
// subject's relation to observer and whether observer may attack subject
// without force.
func (l *GameClientLink) sendRelations(subject *livePlayer, pet world.Tracked, observer *livePlayer, send func(wire.Frame) bool) {
	info := serverpackets.RelationChangedInfo{
		ObjectID:         subject.ObjectID(),
		Relation:         l.relationTo(subject, observer),
		IsAutoAttackable: subject.AttackableWithoutForceBy(observer.Character),
		Karma:            int32(subject.Karma()),
		PvPFlag:          int32(subject.PvPFlagState()),
	}
	send(serverpackets.FrameRelationChanged(info))
	if pet != nil {
		info.ObjectID = pet.ObjectID()
		send(serverpackets.FrameRelationChanged(info))
	}
}

// summonOf returns live's summon in the world, or nil.
func (l *GameClientLink) summonOf(live *livePlayer) world.Tracked {
	if l.world == nil {
		return nil
	}
	pet, ok := l.world.Summon(live.ObjectID())
	if !ok {
		return nil
	}
	return pet
}

// broadcastRelations sends live's owned summon a self-view RelationChanged,
// then sends every nearby player live's relation — and its owned summon's,
// if any — as that player sees it: the shared tail of a pvp-flag or karma
// change. The summon's own RelationChanged reports the owner's karma and
// PvP flag: a summon has none of its own.
// It is the RelationChanged event's arm on livePlayer.Emit.
func (l *GameClientLink) broadcastRelations(live *livePlayer) {
	if l.world == nil {
		return
	}
	pet := l.summonOf(live)
	if pet != nil {
		live.BroadcastFrame(serverpackets.FrameRelationChanged(serverpackets.RelationChangedInfo{
			ObjectID: pet.ObjectID(),
			Relation: l.relationTo(live, live),
			Karma:    int32(live.Karma()),
			PvPFlag:  int32(live.PvPFlagState()),
		}))
	}
	for o := range l.world.KnownPlayers(live) {
		if observer, ok := o.(*livePlayer); ok {
			receiver, _ := viewerOf(live, observer)
			l.sendRelations(live, pet, observer, receiver.BroadcastFrame)
		}
	}
}

// broadcastSummonSpawnRelation sends live a self-view RelationChanged for its
// just-spawned pet, then sends every nearby player the pet's relation as
// that player sees it, as a summon's spawn does. Unlike broadcastRelations
// (the pvp-flag/karma tail), a summon's spawn only sends the summon's own
// RelationChanged — the owner's relation hasn't changed, so it is not
// resent here. Each observer's auto-attackable flag is the summon's own
// AttackableWithoutForceBy, which reads the summon's own zone membership
// rather than its owner's. Call after the pet is registered in world state
// (world.AddSummon), since it must already be resolvable as live's summon.
func (l *GameClientLink) broadcastSummonSpawnRelation(live *livePlayer, pet *summon.Actor) {
	if l.world == nil || pet == nil {
		return
	}
	l.showSummonCrestToOwner(live, pet)
	karma := int32(live.Karma())
	pvpFlag := int32(live.PvPFlagState())
	live.BroadcastFrame(serverpackets.FrameRelationChanged(serverpackets.RelationChangedInfo{
		ObjectID: pet.ObjectID(),
		Relation: l.relationTo(live, live),
		Karma:    karma,
		PvPFlag:  pvpFlag,
	}))

	for o := range l.world.KnownPlayers(live) {
		observer, ok := o.(*livePlayer)
		if !ok {
			continue
		}
		receiver, _ := viewerOf(live, observer)
		receiver.BroadcastFrame(serverpackets.FrameRelationChanged(serverpackets.RelationChangedInfo{
			ObjectID: pet.ObjectID(), Relation: l.relationTo(live, observer),
			IsAutoAttackable: pet.AttackableWithoutForceBy(observer.Character),
			Karma:            karma, PvPFlag: pvpFlag,
		}))
	}
}
