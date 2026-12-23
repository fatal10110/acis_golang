package killreward

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// IDAllocator numbers the item instances a reward creates.
type IDAllocator interface {
	NextID() (int32, error)
}

// GroundPlacer drops a rolled item into the visible world. Satisfied by
// *task.GroundItems.
type GroundPlacer interface {
	Drop(ground *grounditem.Item, opts task.DropOptions)
}

// Env is the world the rewards are paid into.
type Env struct {
	// World finds a rewarded player's summon; nil finds none.
	World  *world.State
	IDs    IDAllocator
	Items  *item.Table
	Ground GroundPlacer
	// Geo scatters each placed item around the corpse; nil places every
	// one at the corpse itself.
	Geo move.Geo
}

// Rewarder pays the kills of the hostile NPCs wired to it, and places the
// items their scripts drop. It never changes once built, so any NPC's queue
// may use it.
type Rewarder struct {
	config Config
	env    Env
}

// New returns a Rewarder paying by config into env.
func New(config Config, env Env) *Rewarder {
	return &Rewarder{config: config, env: env}
}

// Rates returns the drop-rate multipliers in force.
func (r *Rewarder) Rates() item.Rates { return r.config.Settings.Settings().Rates }

// Wire sets the parts of h's runtime the rewards own: its death rewards,
// its scripts' item drops, the party range its scripts read and, for a raid
// or grand boss, the watch on its hits.
func (r *Rewarder) Wire(h *npc.Hostile, rt *npc.Runtime) {
	rt.Drops = r
	if r.config.Settings != nil {
		rt.Party = r.config.Settings
	}
	if !h.RaidBoss() {
		rt.RewardsFor = r
		return
	}
	// A raid or grand boss's rewards hold its command channel loot rights,
	// which watch its hits from the first one.
	rewards := r.deathRewards(h)
	rt.Rewards = rewards
	if rewards.rights != nil {
		rt.Hits = rewards.rights
	}
}

// RewardsFor implements npc.RewardsSource. The rewards of a hostile other
// than a raid or grand boss are built each time it needs them: they hold
// nothing but what r and the NPC's template give them.
func (r *Rewarder) RewardsFor(h *npc.Hostile) npc.Rewards { return r.deathRewards(h) }

func (r *Rewarder) deathRewards(h *npc.Hostile) *deathRewards {
	d := &deathRewards{config: r.config, env: r.env, hostile: h, tmpl: h.Instance.Template, raid: h.RaidBoss()}
	if d.raid && r.config.Channels != nil {
		d.rights = newCCLootRights(h, d.tmpl.ID, r.config.Channels)
	}
	return d
}

// DropItem implements npc.ItemDropper: it drops count units of itemID
// around h, as its death drops fall: a stackable as one stack, a
// non-stackable as count items under MultipleItemDrop, else one. The drop
// is reserved for to when to acts for a player, for as long as a drop of
// h's death is.
func (r *Rewarder) DropItem(h *npc.Hostile, to attackable.Combatant, itemID int32, count int) {
	s := r.config.Settings.Settings()
	x, y, z := h.Position()
	k := newDropRoll(nil, nil, 1, h.RaidBoss(), s.Rates, false, false, r.env.IDs, r.env.Items, r.env.Ground, r.env.Geo, x, y, z, h.Heading(), h.ObjectID()).
		LogTo(h.Logger(), h.Instance.Template.ID).
		MultipleItemDrop(s.MultipleItemDrop)
	if to != nil {
		if _, acting := actingCharacter(to); acting {
			k.protectOwnerID = to.ObjectID()
		}
	}
	k.drop(itemID, count)
}
