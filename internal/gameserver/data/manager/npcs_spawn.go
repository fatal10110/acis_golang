package manager

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/location"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// fullMP tells instantiate to seed the spawned Hostile at its own calculated
// Max MP rather than a persisted CurrentMP value.
const fullMP = -1

// registerSlot declares the spawn slot key of entry i of g, backed by the
// persisted row dbName when non-empty, with its first spawn under way: the
// caller ends it with endSpawn.
func (n *Npcs) registerSlot(key task.SlotID, g *makerGroup, i int, dbName string, tmpl *npc.Template) {
	entry := &g.def.Entries[i]
	// A database-tracked slot has a serial of its own; any other is its
	// key.
	serial := key
	if dbName != "" {
		serial = n.newSlotID()
	}
	n.mu.Lock()
	seq := int32(g.seq[i])
	g.seq[i]++
	n.slot[key] = slotInfo{key: key, maker: g.def, group: g, spawnIdx: i, seq: seq, entry: entry, dbName: dbName, tmpl: tmpl, memory: newSlotMemory(entry, g.rows[i]), spawning: true, first: true, epoch: n.despawns, serial: serial}
	g.keys[i] = append(g.keys[i], key)
	n.mu.Unlock()
}

// spawnPersistedSlot declares the database-tracked slot key of entry i of
// g and restores or freshly spawns its NPC. A spawn still dead with a
// pending respawn deadline is not instantiated: only its respawn timer is
// armed, matching the persisted-state restore rule.
func (n *Npcs) spawnPersistedSlot(g *makerGroup, i int, key task.SlotID, tmpl *npc.Template) {
	entry := g.def.Entries[i]
	dbName := entry.DBName
	n.registerSlot(key, g, i, dbName, tmpl)

	rows := n.currentSpawns()
	now := n.now()
	if deadline, dead := rows.RespawnDeadline(dbName, now); dead {
		g.rows[i].loaded.Store(false)
		n.respawn.Add(key, deadline)
		n.restoredDeadCount.Add(1)
		return
	}

	n.spawnPersisted(key, g.def, entry, tmpl, rows, dbName, g.rows[i])
}

// spawnPersisted places one instance of a database-tracked entry, reusing
// persisted HP and position when the row was still alive, or a freshly
// rolled position at full HP otherwise (CheckAlive's own restore rule). A
// live row restored marks row loaded before the NPC's created hooks run;
// a fresh or expired one leaves the mark as it was.
func (n *Npcs) spawnPersisted(key task.SlotID, maker *spawn.Maker, entry spawn.Entry, tmpl *npc.Template, rows *Spawns, dbName string, row *dbRow) {
	now := n.now()
	pos, ok := n.pickSpawnPosition(maker, entry)
	if !ok {
		n.deferredCount.Add(1)
		return
	}

	loc, heading, hp, mp := pos.Location, pos.Heading, fullHP, fullMP
	if state, alive := rows.Restore(dbName, pos.Location, pos.Heading, int(tmpl.HPMax), int(tmpl.MPMax), now); alive {
		loc, heading, hp, mp = state.Location, state.Heading, state.CurrentHP, state.CurrentMP
		if row != nil {
			row.loaded.Store(true)
		}
	}
	n.spawnMaster(key, entry, tmpl, loc, heading, hp, mp)
}

// fullHP tells instantiate to seed the spawned Hostile at its own calculated
// Max HP rather than a persisted CurrentHP value.
const fullHP = -1

// spawnFresh places one non-persisted instance of entry at a freshly rolled
// position, always alive at full HP/MP — HP/MP/position are never restored
// across restarts for a spawn without a database name.
func (n *Npcs) spawnFresh(key task.SlotID, entry spawn.Entry, tmpl *npc.Template, pos spawn.Position) {
	n.spawnMaster(key, entry, tmpl, pos.Location, pos.Heading, fullHP, fullMP)
}

// spawnMaster places the NPC of the maker slot key and its spawn-list
// privates, then runs its npcmaker's hook: after the NPC's own created
// hooks, which instantiate runs.
func (n *Npcs) spawnMaster(key task.SlotID, entry spawn.Entry, tmpl *npc.Template, loc location.Location, heading, hp, mp int) {
	n.mu.Lock()
	slot := n.slot[key]
	n.mu.Unlock()
	live := n.instantiate(key, entry, tmpl, loc, heading, hp, mp, nil)
	if live == nil {
		return
	}
	if g := slot.group; g != nil {
		if slot.orphan {
			n.mu.Lock()
			g.orphansAlive++
			n.mu.Unlock()
		}
		n.created(slot)
	}
}

// instantiate places one NPC, as place does, then runs its created hooks
// with no lock held. It returns the NPC placed, nil when none was; a
// created hook may have deleted it again.
func (n *Npcs) instantiate(key task.SlotID, entry spawn.Entry, tmpl *npc.Template, loc location.Location, heading, hp, mp int, master npc.PartyMember) attackable.Combatant {
	live := n.place(key, entry, tmpl, loc, heading, hp, mp, master)
	if n.scripts != nil {
		switch o := live.(type) {
		case *npc.Hostile:
			n.scripts.HostileCreated(o)
		case *npc.Folk:
			n.scripts.FolkCreated(o)
		}
	}
	return live
}

// place builds one live NPC from tmpl, a Hostile or a civilian one, and
// places it in the world at (loc, heading) with hp current HP and mp
// current MP (or fullHP/fullMP, its calculated Max HP/MP), registering it
// for AI ticks and corpse decay/respawn. A non-nil master makes it one of
// master's privates before it enters the world. It read-holds the gate: a
// placement never lands halfway through DespawnAll.
func (n *Npcs) place(key task.SlotID, entry spawn.Entry, tmpl *npc.Template, loc location.Location, heading, hp, mp int, master npc.PartyMember) (live attackable.Combatant) {
	n.gate.RLock()
	defer n.gate.RUnlock()
	id, err := n.ids.NextID()
	if err != nil {
		n.log.Warn().Err(err).Int32("npc_id", entry.NPCID).Msg("spawn: id space exhausted")
		return nil
	}

	inst, info, err := n.slotInstance(key, id, tmpl, loc, heading)
	if err != nil {
		n.log.Warn().Err(err).Int32("npc_id", entry.NPCID).Msg("spawn: cannot build npc instance")
		return nil
	}
	// The NPC comes back heading for the route node its last life headed
	// for, the same way, until its route takes it on from the node nearest
	// to it.
	if info.left.index != 0 || info.left.reverse {
		n.walker.Carry(id, info.left.index, info.left.reverse)
		defer func() {
			if live == nil {
				n.walker.StopRouteByID(id)
			}
		}()
	}
	// Each life of the slot starts with the script value cleared; its
	// other script memory carries over.
	var slot npc.SpawnSlot
	if info.memory != nil {
		info.memory.scratch.Respawned()
		slot = info.memory
	}
	inst.Slot = slot

	if npc.FolkKind(inst) {
		if f := n.spawnFolk(key, inst, loc, heading, slot, master); f != nil {
			return f
		}
		return nil
	}
	if !npc.Attackable(inst) {
		n.skippedNonCombatCount.Add(1)
		return nil
	}

	hostile, err := n.buildHostile(inst, hp, mp, master)
	if err != nil {
		n.log.Warn().Err(err).Int32("npc_id", entry.NPCID).Msg("spawn: cannot build live npc")
		return nil
	}
	if !n.publishHostile(key, hostile, loc, heading) {
		return nil
	}
	return hostile
}

// slotInstance builds NPC id from tmpl for the spawn slot key, at home at
// (loc, heading) with the slot's maker, summoner, residence and form, and
// returns it with the slot as it reads now.
func (n *Npcs) slotInstance(key task.SlotID, id int32, tmpl *npc.Template, loc location.Location, heading int) (*npc.Instance, slotInfo, error) {
	inst, err := npc.NewInstance(id, tmpl)
	if err != nil {
		return nil, slotInfo{}, err
	}
	inst.Home = loc
	inst.HasHome = true
	inst.Limits = n.limits
	inst.SpawnHeading = heading
	n.mu.Lock()
	info := n.slot[key]
	n.mu.Unlock()
	inst.Maker = info.maker
	inst.Summoner = info.summoner
	inst.CastleID = info.castleID
	inst.ClanID = info.clanID
	inst.ResidenceOwner = n.owners
	inst.SetPolymorph(info.form)
	return inst, info, nil
}

// buildHostile builds the live hostile NPC of inst, fully wired but not yet
// in the world: its AI settings, mp current MP and then hp current HP (or
// fullMP/fullHP), its runtime, and, for a non-nil master, its place among
// master's privates.
func (n *Npcs) buildHostile(inst *npc.Instance, hp, mp int, master npc.PartyMember) (*npc.Hostile, error) {
	tmpl := inst.Template
	queue := n.queues.NewQueue("npc").Serial(inst.ObjectID)
	hostile, _, err := newLiveHostile(inst, tmpl.RunSpeed, n.geo, n.positions, &n.log, n.castDefs, &n.castEffects, n.walker, n.maxGeoPathFailCount, n.zones, n.effectOpts, queue)
	if err != nil {
		return nil, err
	}
	hostile.AI().SetRandomWalkRate(n.randomWalkRate)
	hostile.UseSettings(n.settings)

	// MP goes first: a saved HP of zero leaves the NPC dead, and a dead
	// NPC's MP no longer changes.
	if mp == fullMP {
		mp = hostile.CurrentMP()
	}
	hostile.SetCurrentMP(mp)
	if hp == fullHP {
		hp = hostile.MaxHP()
	}
	hostile.SetCurrentHP(hp)
	hostile.Attach(n.hostileRuntime(hostile, inst, tmpl))
	if master != nil {
		// A respawned private is still the private it was: its slot kept
		// its master link and its place among master's privates.
		if hostile.SpawnMaster() == nil {
			hostile.SetMaster(master)
			master.AddMinion(hostile)
		}
		// A Monster-family private of a raid boss joins the raid (no
		// lethal strikes, raid curse, see-through).
		if boss, ok := master.(*npc.Hostile); ok && boss.RaidBoss() && hostile.MonsterKind() {
			hostile.SetRaidRelated(true)
		}
	}
	return hostile, nil
}

// hostileRuntime is the runtime hostile, built from inst and tmpl, takes
// part in the world with.
func (n *Npcs) hostileRuntime(hostile *npc.Hostile, inst *npc.Instance, tmpl *npc.Template) npc.Runtime {
	rt := npc.Runtime{
		World: n.state, Log: &n.log, Items: n.items, Remover: n, Spawns: n, Scripts: n.scripts, Ground: n.pickUps, Regen: n.regen,
		Drops: groundDrops{config: n.rewards, ids: n.ids, items: n.items, ground: n.ground, geo: n.geo}, Decay: n.decay,
	}
	if n.rewards.Settings != nil {
		rt.Party = n.rewards.Settings
	}
	if hostile.RaidBoss() {
		// A raid or grand boss's rewards hold its command channel loot
		// rights, which watch its hits from the first one.
		rewards := n.rewarderFor(hostile, tmpl)
		rt.Rewards = rewards
		if rewards.rights != nil {
			rt.Hits = rewards.rights
		}
	} else {
		rt.RewardsFor = spawnRewards{n}
	}
	if los, ok := n.geo.(npc.LineOfSight); ok {
		rt.LOS = los
	}
	if n.newSink != nil {
		rt.Sink = n.newSink(hostile)
	}
	if n.guarded != nil && hostile.SiegeGuard() {
		rt.Guarded = n.guarded(inst)
	}
	return rt
}

// publishHostile puts the built hostile in the world at (loc, heading), on
// the AI task, and records it as the live NPC of the slot key. It reports
// false, the NPC deleted again, when the slot was dropped meanwhile.
func (n *Npcs) publishHostile(key task.SlotID, hostile *npc.Hostile, loc location.Location, heading int) bool {
	// An NPC enters the world walking, so the players who see it appear
	// are shown it so, then enters the zones at its position (water shows
	// it swimming), and then takes its run stance (ChangeMoveType, then its
	// info again).
	hostile.SetRunning(false)
	n.state.Spawn(hostile, loc.X, loc.Y, loc.Z, heading)
	hostile.EnterZones()
	hostile.ForceRunStance()
	// A saved HP or MP below max regenerates one period from the spawn.
	hostile.SettleRegen()
	n.ai.Add(hostile)

	if !n.trackLive(key, hostile.ObjectID()) {
		n.deleteNpc(hostile)
		return false
	}
	return true
}

// spawnFolk places a civilian NPC built from inst in the world at (loc,
// heading) and tracks it under its spawn slot key, like a hostile: a mortal
// one that dies decays and respawns through the slot. A route walker walks
// its route while it lives. A non-nil master makes it one of master's
// privates. It returns the NPC, nil when none stays placed.
func (n *Npcs) spawnFolk(key task.SlotID, inst *npc.Instance, loc location.Location, heading int, slot npc.SpawnSlot, master npc.PartyMember) *npc.Folk {
	f, err := n.folk.spawn(inst, loc, heading, slot, master, n.towerRuntime(inst))
	if err != nil {
		n.log.Warn().Err(err).Int("npc_id", inst.Template.ID).Msg("spawn: cannot build folk npc")
		return nil
	}
	n.folkCount.Add(1)
	if !n.trackLive(key, inst.ObjectID) {
		n.deleteNpc(f)
		return nil
	}
	return f
}

// endSpawn marks the spawn of the slot key done.
func (n *Npcs) endSpawn(key task.SlotID) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if slot, ok := n.slot[key]; ok {
		slot.spawning, slot.first = false, false
		n.slot[key] = slot
	}
}

// trackLive records id as the live NPC of the slot key. It reports false,
// recording nothing, when the slot was dropped while the NPC was being
// placed (its group deleted meanwhile); the caller then deletes the NPC.
func (n *Npcs) trackLive(key task.SlotID, id int32) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	slot, ok := n.slot[key]
	if !ok {
		return false
	}
	n.live[id] = key
	n.liveCount++
	slot.liveID, slot.hidden, slot.left = id, false, leftNPC{}
	n.slot[key] = slot
	return true
}

func (n *Npcs) privateSpawnLocation(master npc.PartyMember, tmpl *npc.Template) location.Location {
	x, y, z := master.Position()
	minOffset := int(master.Template().CollisionRadius + 30)
	maxOffset := int(100 + master.Template().CollisionRadius + tmpl.CollisionRadius)
	dest := location.Location{X: x, Y: y, Z: z}.AddRandomOffsetBetween(minOffset, maxOffset)
	return n.geo.ValidLocation(x, y, z, dest.X, dest.Y, dest.Z)
}

// rewarderFor returns the kill-reward hook for a newly spawned hostile.
func (n *Npcs) rewarderFor(hostile *npc.Hostile, tmpl *npc.Template) *deathRewards {
	return &deathRewards{
		hostile:    hostile,
		state:      n.state,
		tmpl:       tmpl,
		categories: tmpl.Drops,
		config:     n.rewards,
		raid:       hostile.RaidBoss(),
		ids:        n.ids,
		items:      n.items,
		ground:     n.ground,
		geo:        n.geo,
		rights:     raidLootRights(hostile, tmpl, n.rewards.Channels),
	}
}

// spawnRewards builds the death rewards of a hostile spawned by n other
// than a raid or grand boss each time it needs them: they hold nothing but
// what n and the NPC's template give them.
type spawnRewards struct{ n *Npcs }

func (s spawnRewards) RewardsFor(h *npc.Hostile) npc.Rewards {
	return s.n.rewarderFor(h, h.Instance.Template)
}

// raidLootRights returns the command channel loot rights of a raid or
// grand boss, or nil for any other NPC or without channels.
func raidLootRights(hostile *npc.Hostile, tmpl *npc.Template, channels LootChannels) *ccLootRights {
	if channels == nil || !hostile.RaidBoss() {
		return nil
	}
	return newCCLootRights(hostile, tmpl.ID, channels)
}

// NewHostileRewarder builds the production kill-reward hook for a hostile
// spawned outside the spawn table — the behavior-test boot uses it so kills
// pay real experience/SP through the same death chain. Drop categories come
// from the template, placed through ids and ground. The hit observer, nil for anything but a raid or grand boss with
// channels configured, watches the hits that win a command channel the
// boss's loot rights.
func NewHostileRewarder(hostile *npc.Hostile, tmpl *npc.Template, state *world.State, config KillRewardConfig, items *item.Table, ids idAllocator, ground groundPlacer) (npc.Rewards, npc.HitObserver) {
	rights := raidLootRights(hostile, tmpl, config.Channels)
	rewards := &deathRewards{
		hostile:    hostile,
		state:      state,
		tmpl:       tmpl,
		categories: tmpl.Drops,
		config:     config,
		raid:       hostile.RaidBoss(),
		items:      items,
		ids:        ids,
		ground:     ground,
		rights:     rights,
	}
	if rights == nil {
		return rewards, nil
	}
	return rewards, rights
}

// RespawnHook implements the decay task's per-actor respawn resolution: it
// unregisters actorID from AI ticks and live tracking, and — when its slot
// has a positive respawn delay — returns the closure that arms the next
// respawn. It reports nil when actorID isn't a tracked spawn slot, or when
// the slot's entry has no respawn delay (a permanent, one-shot spawn), or
// when its maker's spawn event is not listed.
