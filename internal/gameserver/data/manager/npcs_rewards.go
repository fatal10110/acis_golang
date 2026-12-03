package manager

import (
	"math"
	"slices"

	"github.com/fatal10110/acis_golang/internal/commons"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

type deathRewards struct {
	hostile    *npc.Hostile
	state      *world.State
	tmpl       *npc.Template
	categories []item.DropCategory
	config     KillRewardConfig
	raid       bool
	ids        idAllocator
	items      *item.Table
	ground     groundPlacer
	geo        move.Geo
	// rights are a raid or grand boss's command channel loot rights; nil
	// for any other NPC.
	rights *ccLootRights
}

// playerRewardEntry is one acting player's reward share: its own damage
// plus every summon's it controls.
type playerRewardEntry struct {
	actor  *player.Character
	damage float64
}

// CalculateRewards implements creature.Rewarder.
func (d *deathRewards) CalculateRewards(killer attackable.Combatant) {
	d.creditRaidKill(killer)

	// A corpse nobody fought pays nothing: no loot, no spoil, no exp.
	if d.hostile.AI().ThreatsIfBuilt().IsEmpty() {
		return
	}
	// The death reads the settings in force once, so a reload under way
	// never splits one kill between two of them.
	s := d.config.Settings.Settings()
	threats := d.hostile.AI().ThreatsIfBuilt().Snapshot()
	entries, summonDamage, totalDamage, maxDealer := d.rewardEntries(s, threats)
	// A command channel holding the loot rights takes the drops through its
	// leader, whatever damage anyone dealt.
	if leader, ok := d.rights.holderLeader(); ok {
		maxDealer = leader
	}
	// A top dealer who logged out forfeits the drops to the killer.
	if maxDealer != nil && maxDealer.SessionDetached() {
		maxDealer = nil
	}
	if receiver := dropReceiver(killer, maxDealer); receiver != nil && d.payOfferings(receiver) {
		d.rollCursedWeapon(receiver)
		d.rollDrops(s, receiver, d.hostile.HighestAttackerLevel(receiver.Level()))
	}
	d.grantExpAndSp(s, entries, summonDamage, totalDamage)
}

// creditRaidKill credits a raid or grand boss kill to the player its
// killer acts for, whether or not anyone fought it.
func (d *deathRewards) creditRaidKill(killer attackable.Combatant) {
	if d.config.RaidKills == nil || killer == nil || !d.hostile.RaidBoss() {
		return
	}
	if p, ok := actingCharacter(killer); ok {
		d.config.RaidKills.RecordRaidKill(p, int32(d.tmpl.ID), d.tmpl.Level)
	}
}

// bloodOfferingID is the blood offering a festival monster's kill pays.
const bloodOfferingID = 5901

// payOfferings pays a festival monster's kill, credited to receiver: the
// leader of the party of the player receiver acts for gets the blood
// offerings the kill is worth, told so. A festival monster's kill pays
// nothing else, not even its drops, unless it pays that; any other NPC's
// kill goes on to its drops.
func (d *deathRewards) payOfferings(receiver attackable.Combatant) bool {
	if !d.hostile.FestivalMonster() {
		return true
	}
	p, ok := actingCharacter(receiver)
	if !ok {
		return false
	}
	pt, ok := p.Party()
	if !ok {
		return false
	}
	if leader := pt.Leader(); leader != nil {
		leader.AddRewardItem(bloodOfferingID, d.hostile.OfferingBonus(), false, d.ids.NextID)
	}
	return true
}

// rollCursedWeapon rolls, ahead of the drops, whether a Monster-family
// death credited to receiver drops a cursed weapon. A grand boss or a
// feedable beast never drops one.
func (d *deathRewards) rollCursedWeapon(receiver attackable.Combatant) {
	if d.config.CursedWeapons == nil || !d.hostile.MonsterKind() || d.hostile.FeedableBeast() || d.tmpl.Kind() == npc.KindGrandBoss {
		return
	}
	p, ok := actingCharacter(receiver)
	if !ok {
		return
	}
	x, y, z := d.hostile.Position()
	d.config.CursedWeapons.DropCursedWeapon(p, d.hostile.ObjectID(), x, y, z)
}

// dropReceiver returns the player credited with the drops: the top damage
// dealer, else the killer's acting player (a summon's owner). Nil means no
// player earned the kill — an NPC, the victim itself, or no killer at all —
// and nothing drops.
func dropReceiver(killer attackable.Combatant, maxDealer *player.Character) attackable.Combatant {
	if maxDealer != nil {
		return maxDealer
	}
	if killer == nil {
		return nil
	}
	switch killer.Kind() {
	case actor.KindPlayer:
		return killer
	case actor.KindSummon:
		if owner, ok := killer.Owner(); ok {
			return owner
		}
	}
	return nil
}

// rewardEntries credits each playable attacker's damage to its acting
// player; a summon's damage is also kept under the summon's id for its
// owner's pet share. The top dealer is the first player whose combined
// damage exceeds every earlier total.
func (d *deathRewards) rewardEntries(s *KillRewardSettings, threats []attackable.Threat) ([]playerRewardEntry, map[int32]float64, float64, *player.Character) {
	var entries []playerRewardEntry
	summonDamage := map[int32]float64{}
	var totalDamage, maxDamage float64
	var maxDealer *player.Character

	for _, threat := range threats {
		// An attacker the victim no longer knows (logged out, unsummoned,
		// gone out of sight) has left the fight; its entry only lingers
		// until the next AI refresh.
		if threat.Damage <= 1 || !d.hostile.Knows(threat.Attacker) || !d.inPartyRange(s, threat.Attacker) {
			continue
		}
		attacker, ok := actingCharacter(threat.Attacker)
		if !ok {
			continue
		}
		totalDamage += threat.Damage
		if threat.Attacker.Kind() == actor.KindSummon {
			summonDamage[threat.Attacker.ObjectID()] += threat.Damage
		}
		entry := slices.IndexFunc(entries, func(e playerRewardEntry) bool { return e.actor.ObjectID() == attacker.ObjectID() })
		if entry < 0 {
			entries = append(entries, playerRewardEntry{actor: attacker})
			entry = len(entries) - 1
		}
		entries[entry].damage += threat.Damage
		if entries[entry].damage > maxDamage {
			maxDealer = attacker
			maxDamage = entries[entry].damage
		}
	}
	return entries, summonDamage, totalDamage, maxDealer
}

// actingCharacter resolves a player or summon attacker to its acting
// player's model. Owners and online players reach here as network wrappers
// around *player.Character, so the model is reached through its promoted
// accessor instead of a concrete type assertion.
func actingCharacter(c attackable.Combatant) (*player.Character, bool) {
	switch c.Kind() {
	case actor.KindPlayer:
	case actor.KindSummon:
		owner, ok := c.Owner()
		if !ok {
			return nil, false
		}
		c = owner
	default:
		return nil, false
	}
	holder, ok := c.(player.CharacterHolder)
	if !ok {
		return nil, false
	}
	return holder.PlayerCharacter(), true
}

// inPartyRange reports whether c is within the party range of the victim,
// body to body in 3D, under s. A range of -1 is unlimited.
func (d *deathRewards) inPartyRange(s *KillRewardSettings, c attackable.Combatant) bool {
	return party.InRange(s.PartyRange, d.hostile, c)
}

func (d *deathRewards) rollDrops(s *KillRewardSettings, receiver attackable.Combatant, attackerLevel int) {
	if len(d.categories) == 0 {
		return
	}
	x, y, z := d.hostile.Position()
	heading := d.hostile.Heading()

	levelMultiplier := item.LevelPenaltyMultiplier(int32(attackerLevel), int32(d.tmpl.Level), d.raid, s.DeepBlueDropRules)
	autoLootItems := s.AutoLoot
	if d.raid {
		autoLootItems = s.AutoLootRaid
	}

	NewKillReward(d.droppingCategories(), d.hostile.ExistingSpoilPool(), levelMultiplier, d.raid, s.Rates, autoLootItems, s.AutoLootHerbs, d.ids, d.items, d.ground, d.geo, x, y, z, heading, d.hostile.ObjectID()).
		LogTo(d.hostile.Logger(), d.tmpl.ID).
		From(d.hostile).
		MultipleItemDrop(s.MultipleItemDrop).
		AnnounceTo(d.hostile).
		CalculateRewards(receiver)
}

// droppingCategories are the drop categories this death rolls: all of
// them, except that a seed other than an alternative one blocks the
// ordinary item drops (currency, spoil and herbs still roll).
func (d *deathRewards) droppingCategories() []item.DropCategory {
	if !d.hostile.SeedBlocksDrops() {
		return d.categories
	}
	kept := make([]item.DropCategory, 0, len(d.categories))
	for _, c := range d.categories {
		if c.Kind != item.DropNormal {
			kept = append(kept, c)
		}
	}
	return kept
}

func (d *deathRewards) grantExpAndSp(s *KillRewardSettings, entries []playerRewardEntry, summonDamage map[int32]float64, totalDamage float64) {
	if d.config.PlayerLevels == nil || totalDamage <= 0 {
		return
	}
	// A party shares the kill through the first of its members the loop
	// reaches, which spends every living member's own entry.
	spent := map[int32]bool{}
	for _, entry := range entries {
		// A player leaving the world is out of the kill, as if already out
		// of its party.
		if spent[entry.actor.ObjectID()] || entry.actor.Detaching() {
			continue
		}
		if group, ok := d.rewardGroup(entry.actor); ok {
			d.grantParty(s, entry.actor, group, entries, spent, summonDamage, totalDamage)
			continue
		}
		d.grantSolo(s, entry, summonDamage, totalDamage)
	}
}

// ratedReward is the victim's full exp and sp reward at the server rates,
// each narrowed to the 32-bit reward the kill is split from.
func (d *deathRewards) ratedReward(s *KillRewardSettings) (exp, sp float64) {
	return float64(commons.TruncInt32Sat(d.tmpl.RewardExp * s.RateXP)), float64(commons.TruncInt32Sat(d.tmpl.RewardSp * s.RateSP))
}

// grantSolo pays a partyless attacker its own damage share.
func (d *deathRewards) grantSolo(s *KillRewardSettings, entry playerRewardEntry, summonDamage map[int32]float64, totalDamage float64) {
	// Only real death forfeits the exp; Fake Death keeps it.
	if entry.actor.Dead() || !entry.actor.Knows(d.hostile) {
		return
	}
	own := d.summonOf(entry.actor)
	rewardExp, rewardSp := d.ratedReward(s)
	exp, sp := player.KillRewardExpAndSp(rewardExp, rewardSp, entry.damage, totalDamage, entry.actor.Level()-d.tmpl.Level, s.KillFalloff)
	var penalty float32
	if own != nil && !own.IsPet() {
		penalty = own.ExpPenalty()
	}
	// Scaled in single precision even without a servitor, so a large
	// reward loses its low bits the same way.
	exp = int64(float32(float32(exp) * (1 - penalty)))
	if d.hostile.OverhitValid(entry.actor) {
		entry.actor.NotifyOverHit()
		exp += d.hostile.OverhitBonus(exp)
	}
	// Karma drops by the whole kill exp, before any pet takes its share.
	// Paid in the player's final saves, or not at all once it is leaving.
	entry.actor.WhileAttached(func() {
		entry.actor.UpdateKarmaLoss(d.config.PlayerLevels, exp)
		d.pay(s, entry.actor, own, exp, sp, entry.damage, summonDamage)
	})
}

// summonOf returns p's live summon, or nil.
func (d *deathRewards) summonOf(p *player.Character) *summon.Actor {
	if d.state == nil {
		return nil
	}
	obj, ok := d.state.Summon(p.ObjectID())
	if !ok {
		return nil
	}
	own, _ := obj.(*summon.Actor)
	return own
}

// pay gives p its exp and sp, less the part its pet takes when the pet may
// share the kill: a fixed part by the pet's exp type, or the pet's damage
// over ownerDamage, p's own combined damage.
func (d *deathRewards) pay(s *KillRewardSettings, p *player.Character, own *summon.Actor, exp int64, sp int, ownerDamage float64, summonDamage map[int32]float64) {
	if own != nil && own.CanReceiveKillReward(s.PartyRange) {
		petExp, petSp := petReward(own.ExpType(), summonDamage[own.ObjectID()], ownerDamage, exp, sp)
		exp -= petExp
		sp -= petSp
		own.AddExpAndSp(petExp, petSp)
	}
	p.RewardExpAndSp(d.config.PlayerLevels, exp, sp)
}

func petReward(expType int, petDamage, totalDamage float64, exp int64, sp int) (int64, int) {
	if expType == -1 {
		if totalDamage <= 0 {
			return 0, 0
		}
		share := petDamage / totalDamage
		return int64(float64(exp) * share), int(float64(sp) * share)
	}
	if expType > 100 {
		expType = 100
	}
	share := 1 - float64(expType)/100
	return int64(math.Round(float64(exp) * share)), int(math.Round(float64(sp) * share))
}

// groundDrops places the items a script drops around a live NPC, as its
// death drops fall.
type groundDrops struct {
	config KillRewardConfig
	ids    idAllocator
	items  *item.Table
	ground groundPlacer
	geo    move.Geo
}

// NewGroundDrops returns the production script item drop for a hostile
// spawned outside the spawn table, placing through ids and ground with no
// geodata scatter check.
func NewGroundDrops(config KillRewardConfig, items *item.Table, ids idAllocator, ground groundPlacer) npc.ItemDropper {
	return groundDrops{config: config, ids: ids, items: items, ground: ground}
}

// DropItem drops count units of itemID around h, as its death drops fall:
// a stackable as one stack, a non-stackable as count items under
// MultipleItemDrop, else one. The drop is reserved for to when to acts for
// a player, for as long as a drop of h's death is.
func (g groundDrops) DropItem(h *npc.Hostile, to attackable.Combatant, itemID int32, count int) {
	s := g.config.Settings.Settings()
	x, y, z := h.Position()
	k := NewKillReward(nil, nil, 1, h.RaidBoss(), s.Rates, false, false, g.ids, g.items, g.ground, g.geo, x, y, z, h.Heading(), h.ObjectID()).
		LogTo(h.Logger(), h.Instance.Template.ID).
		MultipleItemDrop(s.MultipleItemDrop)
	if to != nil {
		if _, acting := actingCharacter(to); acting {
			k.protectOwnerID = to.ObjectID()
		}
	}
	k.drop(itemID, count)
}
