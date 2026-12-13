package player

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// SummonFriendRequester is the caster of a summon-friend request. Its
// identity feeds the client-facing dialog and the requesterId anti-spoof
// check, its position the eventual teleport, and its state the accept
// path's re-validation: the teleport re-runs the summoner and summoned
// checks at accept time, and a request whose caster has left the world is
// dropped.
type SummonFriendRequester interface {
	ObjectID() int32
	CharacterName() string
	Position() (int, int, int)
	AlikeDead() bool
	Operating() bool
	Rooted() bool
	InCombat() bool
	OlympiadMode() bool
	FestivalParticipant() bool
	Mounted() bool
	ObserverMode() bool
	NoSummonFriendZone() bool
	SessionDetached() bool
}

// TeleportTo moves the character to (x, y, z), scattered within radius. It
// may be called from any queue: the teleport runs on the character's own
// queue, after the calling task on a single loop and possibly beside it on a
// pool, so the caller may still read the old position. NPCs stop knowing the
// character inside the call (see Depart).
func (c *Character) TeleportTo(x, y, z, radius int) {
	c.emit(event.TeleportRequested{X: x, Y: y, Z: z, Radius: radius})
}

// TeleportOnQueue is TeleportTo for a caller running on the character's own
// queue: the teleport runs inside the call.
func (c *Character) TeleportOnQueue(x, y, z, radius int) {
	c.emit(event.TeleportRequested{X: x, Y: y, Z: z, Radius: radius, OwnQueue: true})
}

// ForceTeleport is TeleportTo, or TeleportOnQueue when ownQueue, for a
// move that must happen: one refused while the character's own teleport is
// still landing is made once that landing completes.
func (c *Character) ForceTeleport(x, y, z, radius int, ownQueue bool) {
	c.emit(event.TeleportRequested{X: x, Y: y, Z: z, Radius: radius, OwnQueue: ownQueue, Forced: true})
}

// Depart marks the character as gone from where it stands while a teleport
// asked of it from another queue is still to be made on its own: NPCs stop
// knowing it at once. arrive ends the mark; call it once, when that move has
// been made or given up.
func (c *Character) Depart() (arrive func()) {
	c.departures.Add(1)
	return func() { c.departures.Add(-1) }
}

// Departing reports whether such a teleport is still to be made.
func (c *Character) Departing() bool {
	return c.departures.Load() > 0
}

// ItemCount is the held count of itemID, for the summon teleport's
// item-requirement check.
func (c *Character) ItemCount(itemID int) int {
	if c.Inventory() == nil {
		return 0
	}
	return c.Inventory().ItemCount(int32(itemID), -1, true)
}

// ConsumeItem destroys count units of itemID, the summon teleport's item
// cost.
func (c *Character) ConsumeItem(itemID, count int) bool {
	if c.Inventory() == nil {
		return false
	}
	return c.Inventory().DestroyByTemplateID(int32(itemID), count) != nil
}

// TeleportRequest is summonFriendRequester's entry point
// (handler/skill/summon.go): while a live request is pending a second one is
// refused (the caller sends S1_ALREADY_SUMMONED and skips this target),
// while every other call records the request. A request whose confirm
// dialog has lapsed or whose caster has left the world no longer counts as
// pending (#5062).
func (c *Character) TeleportRequest(caster SummonFriendRequester, skill modelskill.Definition) bool {
	now := c.Now()
	c.summonFriendMu.Lock()
	defer c.summonFriendMu.Unlock()
	if caster != nil && c.summonPendingLocked(now) {
		return false
	}
	c.summonRequester = caster
	c.summonSkill = skill
	c.summonRequesterID = 0
	c.summonDeadline = time.Time{}
	if caster != nil {
		c.summonRequesterID = caster.ObjectID()
	}
	return true
}

// summonPendingLocked reports whether the recorded request is still live at
// now: recorded, its confirm dialog not lapsed and its caster still in the
// world. summonFriendMu must be held.
func (c *Character) summonPendingLocked(now time.Time) bool {
	switch {
	case c.summonRequester == nil:
		return false
	case !c.summonDeadline.IsZero() && !now.Before(c.summonDeadline):
		return false
	}
	return !c.summonRequester.SessionDetached()
}

// ClearTeleportRequest resets pending summon-confirm state, as a
// state-clearing call after the plain (non-1403) path's immediate,
// synchronous teleport.
func (c *Character) ClearTeleportRequest() {
	c.summonFriendMu.Lock()
	defer c.summonFriendMu.Unlock()
	c.clearSummonLocked()
}

func (c *Character) clearSummonLocked() {
	c.summonRequester = nil
	c.summonRequesterID = 0
	c.summonSkill = modelskill.Definition{}
	c.summonDeadline = time.Time{}
}

// ConfirmSummon is summonFriendRequester's entry point for skill 1403: it
// sends the accept/decline dialog to this character. The request
// TeleportRequest recorded for caster lapses once the dialog's timeout has
// passed (#5062); until then TeleportAnswer resolves it or another cast
// overwrites or clears it.
func (c *Character) ConfirmSummon(caster SummonFriendRequester, skill modelskill.Definition, timeout time.Duration) {
	if caster == nil {
		return
	}
	deadline := c.Now().Add(timeout)
	c.summonFriendMu.Lock()
	if c.summonRequester != nil && c.summonRequesterID == caster.ObjectID() {
		c.summonDeadline = deadline
	}
	c.summonFriendMu.Unlock()
	x, y, z := caster.Position()
	c.emit(event.SummonConfirmRequested{CasterName: caster.CharacterName(), CasterID: caster.ObjectID(), X: x, Y: y, Z: z, Timeout: timeout})
}

// TeleportAnswer handles the client's DlgAnswer response to ConfirmSummon:
// pending state is cleared unconditionally, and the summon only completes on
// accept (answer == 1) of a still-live request with requesterID matching
// the stored requester's object id. Either side's eligibility may have
// changed while the dialog sat open, so the accept runs SummonTo's full
// re-check, which also re-runs the summoned player's checks on c, refused
// silently (#5062). It returns the refusal to tell c, the answering player.
func (c *Character) TeleportAnswer(answer, requesterID int32) SummonRefusal {
	now := c.Now()
	c.summonFriendMu.Lock()
	requester := c.summonRequester
	storedID := c.summonRequesterID
	skill := c.summonSkill
	live := c.summonPendingLocked(now)
	c.clearSummonLocked()
	c.summonFriendMu.Unlock()

	if !live || answer != 1 || storedID != requesterID {
		return SummonRefusal{}
	}
	return c.summonTo(requester, skill, c.TeleportOnQueue)
}

// summonedBusy reports whether the summoned player's own state keeps it
// from being pulled: dead, trading or running a store, rooted or fighting,
// or signed up for the festival.
func summonedBusy(p SummonFriendRequester) bool {
	return p.AlikeDead() || p.Operating() || p.Rooted() || p.InCombat() || p.FestivalParticipant()
}

// SummonTo moves c to caster for caster's summon-friend skill. The summon
// re-runs both gates with the roles swapped, c as the summoner and caster as
// the summoned, after refusing silently a c whose own state bars a summoned
// player (summonedBusy), then takes the skill's consume item from c, naming it to c
// ahead of the teleport; the returned
// refusal is told to c. It may be called from any queue: the teleport runs
// on c's own queue.
func (c *Character) SummonTo(caster SummonFriendRequester, skill modelskill.Definition) SummonRefusal {
	return c.summonTo(caster, skill, c.TeleportTo)
}

func (c *Character) summonTo(caster SummonFriendRequester, skill modelskill.Definition, teleport func(x, y, z, radius int)) SummonRefusal {
	if r := SummonerRefusal(c); r.Refused() {
		return r
	}
	// c's own summoned-side state: the direct paths checked it on c just
	// before, the accept path checks it here once the dialog was open.
	if summonedBusy(c) {
		return SummonRefusal{Reason: SummonRefusedSilently}
	}
	if r := SummonedRefusal(c, caster); r.Refused() {
		return r
	}
	if skill.Extra().TargetConsumeID > 0 && skill.Extra().TargetConsumeCount > 0 {
		if c.ItemCount(skill.Extra().TargetConsumeID) < skill.Extra().TargetConsumeCount {
			return SummonRefusal{Reason: SummonRefusedItem, ItemID: skill.Extra().TargetConsumeID}
		}
		if !c.ConsumeItem(skill.Extra().TargetConsumeID, skill.Extra().TargetConsumeCount) {
			// The count check just passed, so only a concurrent removal
			// lands here: the summon stops rather than going on unpaid.
			return SummonRefusal{Reason: SummonRefusedSilently}
		}
		c.emit(event.ItemsTaken{ItemID: int32(skill.Extra().TargetConsumeID), Count: skill.Extra().TargetConsumeCount})
	}
	x, y, z := caster.Position()
	teleport(x, y, z, 20)
	return SummonRefusal{}
}

// SummonRefusalReason is why a summon-friend gate refused.
type SummonRefusalReason uint8

const (
	// SummonAllowed lets the summon go on.
	SummonAllowed SummonRefusalReason = iota
	// SummonRefusedSilently stops the summon with nothing told: a mounted
	// summoner or a target that is no player.
	SummonRefusedSilently
	// SummonRefusedLocation: the summoner is in the olympiad, observing or
	// inside a no-summon-friend zone.
	SummonRefusedLocation
	// SummonRefusedSelf: the target is the summoner.
	SummonRefusedSelf
	// SummonRefusedDead names a target that is dead or feigning death.
	SummonRefusedDead
	// SummonRefusedOperating names a target trading or running a private
	// store.
	SummonRefusedOperating
	// SummonRefusedCombat names a target that is rooted or in combat.
	SummonRefusedCombat
	// SummonRefusedOlympiad: the target is in the olympiad.
	SummonRefusedOlympiad
	// SummonRefusedBlocked: the target takes part in the festival or is
	// mounted.
	SummonRefusedBlocked
	// SummonRefusedBlockingArea names a target observing or inside a
	// no-summon-friend zone.
	SummonRefusedBlockingArea
	// SummonRefusedPending names a target that already has a summon
	// request pending.
	SummonRefusedPending
	// SummonRefusedItem: the summoned player lacks the skill's consume item.
	SummonRefusedItem
)

// SummonRefusal is a summon-friend gate's answer: Name is the player the
// reason names, ItemID the missing consume item.
type SummonRefusal struct {
	Reason SummonRefusalReason
	Name   string
	ItemID int
}

// Refused reports whether the summon stops.
func (r SummonRefusal) Refused() bool { return r.Reason != SummonAllowed }

// SummonerRefusal checks whether summoner may summon from where it stands.
func SummonerRefusal(summoner SummonFriendRequester) SummonRefusal {
	switch {
	case summoner.Mounted():
		return SummonRefusal{Reason: SummonRefusedSilently}
	case summoner.OlympiadMode() || summoner.ObserverMode() || summoner.NoSummonFriendZone():
		return SummonRefusal{Reason: SummonRefusedLocation}
	}
	return SummonRefusal{}
}

// SummonedRefusal checks whether summoner may summon the player target,
// reasons taken in the order the first one found is told.
func SummonedRefusal(summoner, target SummonFriendRequester) SummonRefusal {
	var reason SummonRefusalReason
	switch {
	case target.ObjectID() == summoner.ObjectID():
		reason = SummonRefusedSelf
	case target.AlikeDead():
		reason = SummonRefusedDead
	case target.Operating():
		reason = SummonRefusedOperating
	case target.Rooted() || target.InCombat():
		reason = SummonRefusedCombat
	case target.OlympiadMode():
		reason = SummonRefusedOlympiad
	case target.FestivalParticipant() || target.Mounted():
		reason = SummonRefusedBlocked
	case target.ObserverMode() || target.NoSummonFriendZone():
		reason = SummonRefusedBlockingArea
	default:
		return SummonRefusal{}
	}
	return SummonRefusal{Reason: reason, Name: target.CharacterName()}
}
