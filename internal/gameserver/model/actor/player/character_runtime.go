package player

import (
	"math/rand/v2"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door/doorhit"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/geo/dynamic"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/rs/zerolog"
)

// LineOfSight is the geodata query CanSee needs to gate targeting on real
// terrain occlusion between two actors.
type LineOfSight interface {
	CanSeeActor(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64) bool
}

// LineOfSightIgnoring is the optional LineOfSight query that leaves one
// dynamic geodata object out, used when the target is such an object.
type LineOfSightIgnoring interface {
	CanSeeActorIgnoring(ox, oy, oz int, oCollisionHeight float64, tx, ty, tz int, tCollisionHeight float64, ignore dynamic.Object) bool
}

// MountBodies resolves a mount NPC template's collision footprint, which
// replaces a mounted player's own body for reach and line of sight.
type MountBodies interface {
	CollisionBody(npcID int32) (radius, height float64, ok bool)
}

// PeaceZoneQuery reports whether any point within effectRange of (x, y, z) —
// sampled at the point and its four axis-aligned range offsets — falls
// inside a peace-suspending zone attached to the region containing
// (regionX, regionY). Callers pass their own position as the region anchor:
// the zone lookup uses the caster's region only.
type PeaceZoneQuery interface {
	EffectRangeInPeaceZone(regionX, regionY, x, y, z, effectRange int) bool
}

// ZoneQuery answers the zone questions a character asks of its position.
type ZoneQuery interface {
	PeaceZoneQuery
	// MotherTreeBonus reports the flat HP and MP regeneration bonuses of
	// the first Mother Tree zone whose volume contains (x, y, z).
	MotherTreeBonus(x, y, z int) (hp, mp int, ok bool)
}

// ZoneStatus answers which zones the character stands in. The character's
// zone flag ledger implements it, so every answer is the ledger's own.
type ZoneStatus interface {
	InPvPZone() bool
	InPeaceZone() bool
	InSiegeZone() bool
	// NoSummonFriendZone reports a zone that blocks SUMMON_FRIEND and
	// SUMMON_PARTY.
	NoSummonFriendZone() bool
	// InDangerArea reports a damage or effect zone.
	InDangerArea() bool
	InWater() bool
	InBossZone() bool
	// InClanHallZone reports any clan's clan hall grounds.
	InClanHallZone() bool
	// InCastleZone reports a castle's grounds.
	InCastleZone() bool
	// InMotherTreeZone reports a Mother Tree zone whose race restriction
	// admits the character.
	InMotherTreeZone() bool
}

// zoneStatusRef boxes a ZoneStatus for atomic replacement.
type zoneStatusRef struct{ ZoneStatus }

// SetZoneStatus makes s the source of the character's zone answers; until
// it is set the character stands in no zone.
func (c *Character) SetZoneStatus(s ZoneStatus) {
	c.zoneStatus.Store(&zoneStatusRef{s})
}

// zonesNow returns the character's zone answers, nil before SetZoneStatus.
func (c *Character) zonesNow() ZoneStatus {
	if r := c.zoneStatus.Load(); r != nil {
		return r.ZoneStatus
	}
	return nil
}

// InPvPZone reports whether the character is currently in a PvP zone.
func (c *Character) InPvPZone() bool {
	z := c.zonesNow()
	return z != nil && z.InPvPZone()
}

// InPeaceZone reports whether the character is currently in a peace zone.
func (c *Character) InPeaceZone() bool {
	z := c.zonesNow()
	return z != nil && z.InPeaceZone()
}

// InSiegeZone reports whether the character is currently in a siege zone.
func (c *Character) InSiegeZone() bool {
	z := c.zonesNow()
	return z != nil && z.InSiegeZone()
}

// NoSummonFriendZone reports whether the character currently stands inside
// a zone that blocks SUMMON_FRIEND/SUMMON_PARTY (a no-summon-friend zone).
func (c *Character) NoSummonFriendZone() bool {
	z := c.zonesNow()
	return z != nil && z.NoSummonFriendZone()
}

// InDangerArea reports whether the character stands in a damage or effect
// zone. It takes no character lock, so status packets built under any
// other lock can read it.
func (c *Character) InDangerArea() bool {
	z := c.zonesNow()
	return z != nil && z.InDangerArea()
}

// InWater reports whether the character currently stands in a water zone.
func (c *Character) InWater() bool {
	z := c.zonesNow()
	return z != nil && z.InWater()
}

// WaterChanged switches the move speed to the swim speed or back after the
// character entered or left the water.
func (c *Character) WaterChanged() { c.refreshMoveSpeed() }

// SetSwampMoveBonus records the move bonus, in percent, of the swamp the
// character stands in, or 0 outside any swamp.
func (c *Character) SetSwampMoveBonus(bonus int) {
	if c.swampMoveBonus.Swap(int32(bonus)) != int32(bonus) {
		c.refreshMoveSpeed()
	}
}

// SetGroundTarget records the ground-click point the ground-targeted skill
// request being handled names, the point its approach walk and its
// can-cast checks read. It is reused by a later request that names no point
// of its own, until the next ground click overwrites it. A cast that is
// accepted keeps its own copy (AcceptGroundTarget), so a later request
// never moves it.
func (c *Character) SetGroundTarget(x, y, z int) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.groundTarget = location.Location{X: x, Y: y, Z: z}
}

// GroundTarget returns the last recorded ground-click point.
func (c *Character) GroundTarget() (x, y, z int) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.groundTarget.X, c.groundTarget.Y, c.groundTarget.Z
}

// AcceptGroundTarget copies the recorded ground-click point to the cast
// that has just been accepted. The cast reads the copy (CastGroundTarget)
// from then on, and only the next accepted ground cast replaces it: a
// deferred or refused request leaves it alone (#4991).
func (c *Character) AcceptGroundTarget() {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.castGroundTarget = c.groundTarget
}

// CastGroundTarget returns the ground point of the last accepted
// ground-targeted cast.
func (c *Character) CastGroundTarget() (x, y, z int) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.castGroundTarget.X, c.castGroundTarget.Y, c.castGroundTarget.Z
}

// SetCastModifiers records the Ctrl/Shift state the player's latest CAST
// intention was started with: a skill request's own modifiers, or an item
// use's force-use modifier and no shift. The attack a nextActionAttack cast
// hands on to once it ends is held with that shift.
func (c *Character) SetCastModifiers(ctrl, shift bool) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.castCtrl = ctrl
	c.castShift = shift
}

// CastModifiers returns the last recorded Ctrl/Shift cast-request state.
func (c *Character) CastModifiers() (ctrl, shift bool) {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.castCtrl, c.castShift
}

// CanSeePoint reports whether an arbitrary world point is visible to this
// player: a geodata line-of-sight query from this player's position and eye
// height to the raw point (no height offset on the point end, as for a
// ground-target LOS query), or permissive when no
// line-of-sight query is attached (e.g. in tests).
func (c *Character) CanSeePoint(x, y, z int) bool {
	if c.los == nil {
		return true
	}
	ox, oy, oz := c.Position()
	return c.los.CanSeeActor(ox, oy, oz, c.CollisionHeight(), x, y, z, 0)
}

// EffectRangeInPeaceZone reports whether the given point's effect range
// overlaps a peace-suspending zone attached to this player's own current
// region, or permissive (false) when no zone index is attached (e.g. in
// tests).
func (c *Character) EffectRangeInPeaceZone(x, y, z, effectRange int) bool {
	if c.zones == nil {
		return false
	}
	rx, ry, _ := c.Position()
	return c.zones.EffectRangeInPeaceZone(rx, ry, x, y, z, effectRange)
}

// AttachRuntime records the static template and restored inventory used by
// live combat and visibility code. Call it before exposing c to the world.
func (c *Character) AttachRuntime(tmpl *Template, inv *itemcontainer.Inventory) {
	c.runtimeTemplate.Store(tmpl)
	c.inventory = inv
	if inv != nil {
		inv.SetLimiter(c)
	}
	if c.roll == nil {
		c.roll = rand.IntN
	}
}

// Rules is the server-configuration slice a character's own rules read.
type Rules struct {
	RateKarmaExpLost       float64
	RespawnRestoreHP       float64
	WeightLimitMultiplier  float64
	InventorySlots         InventorySlots
	StorageSlots           StorageSlots
	PerfectShieldBlockRate int
	MaxBuffsAmount         int
	DeathPenaltyChance     int
	AllowDelevel           bool
	RaidCursesDisabled     bool
	AwardPKKillPVPPoint    bool
	DeathDrop              DeathDropRules
	// FakeDeathUpProtection is how long, after a Fake Death ends, hostile
	// NPCs do not aggro the character; 0 or less gives no grace.
	FakeDeathUpProtection time.Duration
	// Regen scales the base HP, MP and CP regeneration of the characters,
	// their summons, the NPCs that are not raid related and the doors.
	Regen creature.RegenMultipliers
}

// Runtime is everything a persisted Character needs to act in the live
// world besides its event sink. A nil dependency leaves the matching query
// permissive (e.g. in tests that don't exercise geodata or zones).
type Runtime struct {
	World *world.State
	LOS   LineOfSight
	Zones ZoneQuery
	// Social answers the party and clan standing the social rules read;
	// nil leaves the character in no party and its clan in no alliance,
	// war or leadership.
	Social SocialGraph
	// HallFunctions answers the functions a clan hall rents; nil rents
	// none, so no clan hall bonus applies.
	HallFunctions HallFunctions
	// Sieges answers the castle sieges under way; nil runs none.
	Sieges SiegeGround
	// Seals answers the Seven Signs seal rules; nil applies none.
	Seals SealRules
	// PartyLoot shares the items a partied character auto-loots or sweeps
	// by its party's loot rule; nil keeps every item with the character.
	PartyLoot PartyLoot
	// Tutorial takes the tutorial events the character raises; nil drops
	// them.
	Tutorial TutorialEvents
	// Deaths takes the deaths of the character and of its summon; nil
	// drops them.
	Deaths DeathEvents
	// ScriptRuns counts the script invocations in flight, for the
	// character's departure to wait out the ones that changed it; nil
	// counts only the script writes made to the character itself.
	ScriptRuns *ScriptRuns
	Mounts     MountBodies
	// MountData resolves a mount's pet data; nil leaves every mount unfed
	// and riding at its rider's own speeds.
	MountData MountDataSource
	Skills    skillDefinitions
	Levels    *LevelTable
	Log       zerolog.Logger
	// Rules holds the server rules the character reads, each time it needs
	// one; nil configures the zero Rules.
	Rules *RuleBook
	// ItemDrops answers, each time the character creates items, whether a
	// non-stackable counted above one arrives as that many instances; nil
	// always splits it.
	ItemDrops ItemDropRule
}

// ItemDropRule answers the multiple item drop rule in force, which the
// party loot, the kill rewards and the scripts read too.
type ItemDropRule interface {
	MultipleItemDrop() bool
}

// Configure installs rt. Call it before exposing c to the world.
func (c *Character) Configure(rt Runtime) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.world = rt.World
	c.los = rt.LOS
	c.zones = rt.Zones
	c.social = rt.Social
	c.hallFunctions = rt.HallFunctions
	c.sieges = rt.Sieges
	c.seals = rt.Seals
	c.partyLoot = rt.PartyLoot
	c.tutorial = rt.Tutorial
	c.deaths = rt.Deaths
	c.scriptRuns = rt.ScriptRuns
	c.mounts = rt.Mounts
	c.mountData = rt.MountData
	c.skillDefs = rt.Skills
	c.levelTable = rt.Levels
	c.log = rt.Log
	rules := rt.Rules
	if rules == nil {
		rules = NewRuleBook(Rules{})
	}
	c.ruleBook.Store(rules)
	c.itemDrops = rt.ItemDrops
}

// multipleItemDrop reports whether the multiple item drop rule is in force.
func (c *Character) multipleItemDrop() bool {
	return c.itemDrops == nil || c.itemDrops.MultipleItemDrop()
}

// Attach installs live as this character's crowd-control/movement runtime
// state and sink as the receiver of its events. Call it once, before the
// character is published into the world. Live is written under stateMu so a
// concurrent caller (e.g. a persisted-state assertion racing live setup)
// never observes a torn pointer.
func (c *Character) Attach(live *creature.Live, sink event.Sink) {
	c.stateMu.Lock()
	c.Live = live
	c.sink = sink
	c.stateMu.Unlock()
	c.refreshMoveSpeed()
}

// stopper is an armed one-shot timer.
type stopper interface{ Stop() bool }

// afterLocked arms fn to run once d has elapsed, as a task on the queue
// Attach installed. The caller holds stateMu.
func (c *Character) afterLocked(d time.Duration, fn func()) stopper {
	return c.Live.Queue().After(d, fn)
}

// DetachSession marks the owning session gone. Events the session alone
// delivered are dropped from then on, and a herb can no longer be applied.
func (c *Character) DetachSession() { c.sessionDetached.Store(true) }

// SessionDetached reports whether DetachSession has run.
func (c *Character) SessionDetached() bool { return c.sessionDetached.Load() }

// PlayerCharacter returns c. A wrapper embedding *Character inherits it, so
// a combatant reached through a summon's owner resolves to its model.
func (c *Character) PlayerCharacter() *Character { return c }

// CharacterHolder resolves to its underlying *Character: the model itself or
// a live wrapper embedding it. NPCs, summons, and doors are not holders, so
// an assertion to it legitimately fails for them.
type CharacterHolder interface {
	PlayerCharacter() *Character
}

func (c *Character) emit(e event.Event) {
	if c.sink != nil {
		c.sink.Emit(e)
	}
}

// RewardItemFits reports whether count units of itemID fit in this
// character's inventory slots, the check an auto-looted kill reward must
// pass before AddRewardItem.
func (c *Character) RewardItemFits(itemID int32, count int) bool {
	return c.inventory != nil && c.inventory.ValidateCapacityByItemID(itemID, count)
}

// AddRewardItem creates count units of itemID in this live character's
// inventory the way an auto-looted reward arrives, then runs ItemAdded's
// side effects for the whole count: adena names its amount, anything else
// its template and count. A stackable item joins the held stack or starts
// one; a non-stackable one arrives as count single instances when multiple
// (server.properties MultipleItemDrop), else as one. nextID allocates the
// object id of each instance actually created, so units joining a held
// stack take none. It reports whether anything was added. A character
// leaving the world takes nothing (see WhileAttached), so a reward paid
// from another queue is in its final saves or was never given.
func (c *Character) AddRewardItem(itemID int32, count int, multiple bool, nextID func() (int32, error)) (added bool) {
	c.WhileAttached(func() { added = c.addRewardItem(itemID, count, multiple, nextID) })
	return added
}

func (c *Character) addRewardItem(itemID int32, count int, multiple bool, nextID func() (int32, error)) bool {
	if c.inventory == nil || count < 1 || nextID == nil {
		return false
	}
	tmpl, ok := c.inventory.Templates().Get(itemID)
	if !ok || c.addByTemplate(tmpl, count, multiple, nextID) == 0 {
		return false
	}
	notice := event.ObtainCreated
	if itemID == item.AdenaID {
		notice = event.ObtainAdena
	}
	c.ItemAdded(event.ItemObtained{ItemID: itemID, Count: count, Notice: notice})
	return true
}

// ItemSlotsNeeded reports how many new inventory slots count units of
// itemID would take in this character's inventory: none for a held
// stackable, one for a new stack, one per unit of a non-stackable.
func (c *Character) ItemSlotsNeeded(itemID int32, count int) int {
	if c.inventory == nil {
		return count
	}
	return c.inventory.SlotsNeededForItemID(itemID, count)
}

// ItemSlotsFit reports whether slots more stacks fit within this
// character's inventory slot limit.
func (c *Character) ItemSlotsFit(slots int) bool {
	return c.inventory != nil && c.inventory.ValidateCapacity(slots)
}

// AddCreatedItem creates count units of itemID in this live character's
// inventory, named in chat as picked up, the way an opened capsule hands
// over its product. A non-stackable arrives as count instances, or as one
// when the multiple item drop rule is off. nextID allocates each new
// instance's object id. It reports whether anything was added or, for a herb, applied.
func (c *Character) AddCreatedItem(itemID int32, count int, nextID func() (int32, error)) bool {
	return c.createItem(itemID, count, nextID, event.ObtainCreated)
}

// AddEarnedItem creates count units of itemID in this live character's
// inventory, named in chat as earned, the way a sweep or a harvest pays
// out. A non-stackable arrives as count instances, or as one when the
// multiple item drop rule is off. nextID allocates each new instance's object id. It
// reports whether anything was added or, for a herb, applied. Like
// AddRewardItem, it gives a character leaving the world nothing.
func (c *Character) AddEarnedItem(itemID int32, count int, nextID func() (int32, error)) (added bool) {
	c.WhileAttached(func() { added = c.createItem(itemID, count, nextID, event.ObtainEarned) })
	return added
}

// createItem creates count units of itemID by template id: a herb is
// applied at once instead of carried, a stackable joins the held stack or
// starts one, and a non-stackable arrives as one instance per unit unless
// the multiple item drop rule is off. The whole count is then named in
// chat as notice says. Slot and weight limits are the caller's to check
// first.
func (c *Character) createItem(itemID int32, count int, nextID func() (int32, error), notice event.ObtainNotice) bool {
	if c.inventory == nil || count < 1 || nextID == nil {
		return false
	}
	tmpl, ok := c.inventory.Templates().Get(itemID)
	if !ok {
		return false
	}
	if tmpl.EtcItem != nil && tmpl.EtcItem.Type == item.EtcItemHerb {
		return c.ConsumeHerb(itemID)
	}
	if c.addByTemplate(tmpl, count, c.multipleItemDrop(), nextID) == 0 {
		return false
	}
	c.ItemAdded(event.ItemObtained{ItemID: itemID, Count: count, Notice: notice})
	return true
}

// AddCraftedItem puts count units of itemID into this character's
// inventory the way a finished craft hands over its product: straight into
// the inventory, with no chat line and no arrow auto-equip. A non-stackable
// arrives as count instances, or as one when the multiple item drop rule
// is off. nextID allocates each new instance's object id. It reports how many units
// were added.
func (c *Character) AddCraftedItem(itemID int32, count int, nextID func() (int32, error)) int {
	if c.inventory == nil || count < 1 || nextID == nil {
		return 0
	}
	tmpl, ok := c.inventory.Templates().Get(itemID)
	if !ok {
		return 0
	}
	return c.addByTemplate(tmpl, count, c.multipleItemDrop(), nextID)
}

// addByTemplate adds count units of tmpl: a stackable joins the held stack
// or starts one, and a non-stackable arrives as one instance per unit when
// multiple, else as one instance. nextID is asked for an id only for an
// instance actually created. It returns how many units were added.
func (c *Character) addByTemplate(tmpl *item.Template, count int, multiple bool, nextID func() (int32, error)) int {
	instances := 1
	if !tmpl.Stackable && multiple {
		instances = count
	}
	// The ids come from nextID, so the service needs no allocator.
	var items invops.Service
	added := 0
	for range instances {
		res, err := items.Give(c.inventory, tmpl.ID, count, nextID)
		if err != nil {
			c.log.Error().Err(err).Int32("item_id", tmpl.ID).Msg("allocate item id")
		}
		if res.Item == nil {
			break
		}
		added++
	}
	if tmpl.Stackable && added > 0 {
		return count
	}
	return added
}

// ItemAdded runs the side effects of items already added to this
// character's inventory, shared by every path that grants items: it names
// them in chat, then, for arrows reaching a bow user whose left hand is
// empty, puts the bow's matching arrows on.
func (c *Character) ItemAdded(obtained event.ItemObtained) {
	if obtained.Count < 1 {
		return
	}
	c.emit(obtained)
	if obtained.Notice == event.ObtainAdena || c.inventory == nil {
		return
	}
	tmpl, ok := c.inventory.Templates().Get(obtained.ItemID)
	if !ok || tmpl.EtcItem == nil || tmpl.EtcItem.Type != item.EtcItemArrow {
		return
	}
	if c.AttackType() != item.WeaponBow || c.inventory.ItemAt(itemcontainer.LHand) != nil {
		return
	}
	c.CheckAndEquipArrows()
}

// Inventory returns the carried item collection attached by AttachRuntime,
// or nil if the character has none yet.
func (c *Character) Inventory() *itemcontainer.Inventory {
	return c.inventory
}

// ForEachKnownCombatantInRadius visits nearby combatants through the world grid.
func (c *Character) ForEachKnownCombatantInRadius(radius int, fn func(attackable.Combatant)) {
	if c.world == nil {
		return
	}
	c.world.ForEachKnownInRadius(c, radius, func(candidate world.Tracked) {
		if combatant, ok := candidate.(attackable.Combatant); ok {
			fn(combatant)
		}
	})
}

// ForEachKnownHitTargetInRadius calls fn for every creature this player
// knows within radius, a door through its hit surface.
func (c *Character) ForEachKnownHitTargetInRadius(radius int, fn func(attackable.Combatant)) {
	if c.world == nil {
		return
	}
	doorhit.ForEachKnownInRadius(c.world, c, radius, fn)
}

// SyncPosition moves this player's live world-grid presence to position, a
// movement step.
func (c *Character) SyncPosition(position location.Location) {
	c.relocate(position, false)
}

// relocate moves this player's live world-grid presence to position; placed
// marks a position set outside movement.
func (c *Character) relocate(position location.Location, placed bool) {
	c.locMu.Lock()
	c.Location = position
	c.locMu.Unlock()
	if c.world == nil {
		return
	}
	_ = c.world.Move(c.tracked(), position.X, position.Y, position.Z)
	c.emit(event.Relocated{Placed: placed})
}

// SetWorldHandle names t, the object that embeds c, as the one the world
// registers c under. c's own moves relocate t: the grid places and removes
// objects by identity, and only t observes and is rendered to others. Call
// it before c enters the world.
func (c *Character) SetWorldHandle(t world.Tracked) {
	c.stateMu.Lock()
	c.worldHandle = t
	c.stateMu.Unlock()
}

// WorldHandle returns the object the world registers c under: the one
// SetWorldHandle named, else c.
func (c *Character) WorldHandle() world.Tracked { return c.tracked() }

// tracked returns the object the world registers c under.
func (c *Character) tracked() world.Tracked {
	if c.worldHandle != nil {
		return c.worldHandle
	}
	return c
}

// SetLastKnownPosition records position and heading as this player's last
// known world state. Call it whenever a client-reported move is accepted,
// alongside the world-grid presence and CreatureMove position it must
// stay consistent with.
func (c *Character) SetLastKnownPosition(position location.Location, heading int) {
	c.locMu.Lock()
	c.Location = position
	c.LastHeading = heading
	c.locMu.Unlock()
}

// ObjectID returns the persistent world object id assigned to this player.
func (c *Character) ObjectID() int32 {
	return c.ID
}

// Kind reports KindPlayer.
func (c *Character) Kind() actor.Kind { return actor.KindPlayer }

// LevelValue returns the player's current level for live-owned actors.
func (c *Character) LevelValue() int {
	return c.Level()
}

// Level satisfies the cast/target handler interfaces (cancelTarget,
// seedableTarget, spoilableTarget, sowCaster, harvestCaster, magicCaster)
// that require a Level() int method.
func (c *Character) Level() int {
	c.progressionMu.RLock()
	defer c.progressionMu.RUnlock()
	return c.CharLevel
}

// Karma satisfies the cross-package karma-gated target checks (e.g. a
// Guard's or friendly monster's attack-target rule) that type-assert for a
// Karma() int method.
func (c *Character) Karma() int {
	c.progressionMu.RLock()
	defer c.progressionMu.RUnlock()
	return c.KarmaPoints
}

// Position returns the live world position when c is spawned, otherwise the
// persisted last-known location.
func (c *Character) Position() (int, int, int) {
	if c.Visible() {
		return c.Presence.Position()
	}
	c.locMu.RLock()
	defer c.locMu.RUnlock()
	return c.Location.X, c.Location.Y, c.Location.Z
}

// Knows reports whether target is visible to this player.
// attackable stays a leaf, so a Combatant is not statically a world object;
// one that is not on the grid is never known. Only a game master knows an
// invisible player or its summon.
func (c *Character) Knows(target attackable.Combatant) bool {
	tracked, ok := target.(world.Tracked)
	if !ok || !world.Knows(c, tracked) {
		return false
	}
	return c.SeesInvisible() || !attackable.HiddenActingPlayer(target)
}

// CanSee reports whether target is visible to this player: a geodata
// line-of-sight query between the two actors' positions and eye heights, or
// permissive when no line-of-sight query is attached (e.g. in tests).
func (c *Character) CanSee(target attackable.Combatant) bool {
	tx, ty, tz := target.Position()
	return c.canSeeObject(target, tx, ty, tz, target.CollisionHeight())
}

// CanSeeTarget reports whether t is visible to this player for the cast
// pipeline's line-of-sight gates. Same geodata query as CanSee, keyed to
// t's own eye height.
func (c *Character) CanSeeTarget(t target.Actor) bool {
	tx, ty, tz := t.Position()
	return c.canSeeObject(t, tx, ty, tz, t.CollisionHeight())
}

// canSeeObject queries sight to obj standing at (tx, ty, tz). An obj that
// is itself a geodata object (a closed door) is left out of the query, so it
// never hides itself.
func (c *Character) canSeeObject(obj any, tx, ty, tz int, theight float64) bool {
	if c.los == nil {
		return true
	}
	ox, oy, oz := c.Position()
	if geoObj, ok := obj.(dynamic.Object); ok {
		if los, ok := c.los.(LineOfSightIgnoring); ok {
			return los.CanSeeActorIgnoring(ox, oy, oz, c.CollisionHeight(), tx, ty, tz, theight, geoObj)
		}
	}
	return c.los.CanSeeActor(ox, oy, oz, c.CollisionHeight(), tx, ty, tz, theight)
}
