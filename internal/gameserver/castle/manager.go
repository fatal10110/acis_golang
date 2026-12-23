package castle

import (
	"context"
	"slices"
	"sync"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/rs/zerolog"
)

// Finances is the castle row's money and tax columns, written together.
type Finances struct {
	Treasury, TaxRevenue, SeedIncome  int64
	CurrentTaxPercent, NextTaxPercent int
}

// Store writes the castle rows and the rows a change of owner touches.
type Store interface {
	UpdateTreasury(ctx context.Context, castleID int32, treasury int64) error
	UpdateTaxRevenue(ctx context.Context, castleID int32, revenue int64) error
	UpdateSeedIncome(ctx context.Context, castleID int32, income int64) error
	UpdateCertificates(ctx context.Context, castleID int32, n int) error
	UpdateCurrentTax(ctx context.Context, castleID int32, percent int) error
	UpdateNextTax(ctx context.Context, castleID int32, percent int) error
	UpdateFinances(ctx context.Context, castleID int32, f Finances) error
	// UpdateSiegeInfo stores the siege date, in Unix milliseconds, and
	// whether it is no longer open to change.
	UpdateSiegeInfo(ctx context.Context, castleID int32, date int64, regTimeOver bool) error
	// UpdateOwner clears the castle from every clan_data row holding it,
	// then gives it to clanID's row; 0 gives it to none.
	UpdateOwner(ctx context.Context, castleID, clanID int32) error
	// SaveDoorUpgrade replaces the stored upgrade of u's gate.
	SaveDoorUpgrade(ctx context.Context, u DoorUpgrade) error
	// DeleteDoorUpgrades deletes every stored gate upgrade of castleID.
	DeleteDoorUpgrades(ctx context.Context, castleID int32) error
	// SaveTrapUpgrade replaces the stored upgrade of u's tower trap.
	SaveTrapUpgrade(ctx context.Context, u TrapUpgrade) error
	// DeleteTrapUpgrades deletes every stored trap upgrade of castleID.
	DeleteTrapUpgrades(ctx context.Context, castleID int32) error
	// UnequipCirclets moves an offline character's equipped circlet
	// circletID and Lord's Crown back to its inventory.
	UnequipCirclets(ctx context.Context, circletID, ownerID int32) error
}

// Writer runs a write job on ownerID's lane, in the order queued.
type Writer interface {
	Enqueue(ownerID int32, job func()) bool
}

// Clans resolves a clan by id.
type Clans interface {
	Get(id int32) (*clan.Clan, bool)
}

// Owner is one clan_data row holding a castle.
type Owner struct {
	ClanID, CastleID int32
}

// Manager holds every castle's live state.
//
// owners serializes the changes of owner, so a clan never ends up owning
// two castles.
type Manager struct {
	byID  map[int]*Castle
	order []*Castle
	data  *castledata.Table
	clans Clans

	store  Store
	writes Writer
	log    zerolog.Logger
	// doors are the world's doors the gate upgrades reach, set once at
	// boot (SetDoors); nil reaches none.
	doors Doors

	owners sync.Mutex
}

// NewManager builds the castles of data, each free with nothing stored;
// Restore then sets them from the database. A nil store writes nothing; a
// nil writes runs each write on the caller.
func NewManager(data *castledata.Table, clans Clans, store Store, writes Writer, log zerolog.Logger) *Manager {
	m := &Manager{byID: map[int]*Castle{}, data: data, clans: clans, store: store, writes: writes, log: log}
	for _, d := range data.All() {
		c := &Castle{Castle: d, m: m, trapLevels: make([]int, len(d.ControlTowers))}
		m.byID[d.ID] = c
		m.order = append(m.order, c)
	}
	for _, c := range m.order {
		c.parent = m.byID[c.ParentID]
	}
	return m
}

// Restore sets each castle from its stored row and gives it its owner,
// once at boot before any player connects. A row of a castle not loaded is
// skipped, and so is an owner row whose clan is not in clans; when two
// rows name one castle, the later one wins.
func (m *Manager) Restore(rows []Row, owners []Owner) {
	for _, r := range rows {
		if c, ok := m.byID[int(r.ID)]; ok {
			c.restore(r)
		}
	}
	for _, o := range owners {
		c, ok := m.byID[int(o.CastleID)]
		if !ok || o.ClanID <= 0 {
			continue
		}
		if _, ok := m.clans.Get(o.ClanID); !ok {
			continue
		}
		c.mu.Lock()
		c.ownerID = o.ClanID
		c.mu.Unlock()
	}
}

// Get returns the castle with id.
func (m *Manager) Get(id int) (*Castle, bool) {
	if m == nil {
		return nil, false
	}
	c, ok := m.byID[id]
	return c, ok
}

// ByAlias returns the castle with alias, matched case-insensitively.
func (m *Manager) ByAlias(alias string) (*Castle, bool) {
	if m == nil {
		return nil, false
	}
	d, ok := m.data.ByAlias(alias)
	if !ok {
		return nil, false
	}
	return m.Get(d.ID)
}

// ByOwner returns the castle clanID owns.
func (m *Manager) ByOwner(clanID int32) (*Castle, bool) {
	if m == nil {
		return nil, false
	}
	for _, c := range m.order {
		if c.OwnerID() == clanID {
			return c, true
		}
	}
	return nil, false
}

// All returns the castles in castles.xml order.
func (m *Manager) All() []*Castle {
	if m == nil {
		return nil
	}
	return append([]*Castle(nil), m.order...)
}

// ByNPC returns the castle whose residence NPCs include npcID.
func (m *Manager) ByNPC(npcID int) (*Castle, bool) {
	if m == nil {
		return nil, false
	}
	for _, c := range m.order {
		if slices.Contains(c.NPCs, npcID) {
			return c, true
		}
	}
	return nil, false
}

// ForNPC returns the castle the NPC objectID, of template npcID, belongs
// to when maker (nil for none) placed it: the castle spawnCastle when a
// siege gave the NPC one as it spawned (0 for none), else the castle that
// placed it as one of its holy artifacts, else the castle the residence id
// of the maker's spawn time names, none when that id names a siegable clan
// hall instead (as siegableHall, nil for none, reports), else the castle
// whose residence NPCs include npcID.
func (m *Manager) ForNPC(objectID int32, npcID, spawnCastle int, maker *spawn.Maker, siegableHall func(id int) bool) (*Castle, bool) {
	if spawnCastle > 0 {
		if c, ok := m.Get(spawnCastle); ok {
			return c, true
		}
	}
	if c, ok := m.ByArtifact(objectID); ok {
		return c, true
	}
	if id, ok := maker.ResidenceParam(); ok {
		if c, ok := m.Get(id); ok {
			return c, true
		}
		if siegableHall != nil && siegableHall(id) {
			return nil, false
		}
	}
	return m.ByNPC(npcID)
}

// SetOwner gives c to cl, unless cl already owns a castle, which it
// reports false for. The clan that owned c loses it and is returned, nil
// for none; telling the clans is the caller's, as is dismounting the
// former owner's leader from a wyvern. Every clan_data row holding c is
// cleared and cl's given it.
func (m *Manager) SetOwner(c *Castle, cl *clan.Clan) (former *clan.Clan, ok bool) {
	m.owners.Lock()
	defer m.owners.Unlock()
	if cl.CastleID() > 0 {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if old := c.ownerID; old > 0 && old != cl.ID() {
		if oc, found := m.clans.Get(old); found {
			oc.SetCastleID(0)
			former = oc
		}
	}
	c.ownerID = cl.ID()
	cl.SetCastleID(int32(c.ID))
	c.writeOwnerLocked()
	return former, true
}

// RemoveOwner takes c from the clan owning it and returns that clan,
// reporting false when c has no owner. The castle's finances are reset
// (treasury, revenue and income to 0, both tax rates to the default) and
// every clan_data row holding it is cleared. An owner id naming no clan,
// one destroyed while it held c, is cleared the same way and the clan
// returned is nil. Telling the clan, and taking the castle's circlets off
// its members, is the caller's.
func (m *Manager) RemoveOwner(c *Castle) (*clan.Clan, bool) {
	m.owners.Lock()
	defer m.owners.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ownerID <= 0 {
		return nil, false
	}
	cl, found := m.clans.Get(c.ownerID)
	if found {
		cl.SetCastleID(0)
	}
	c.clearOwnerLocked(c.Tax.Rate)
	return cl, true
}

// ReleaseOwner takes c from clanID, a clan destroyed while it held c,
// reporting false when clanID no longer owns c. The finances are reset and
// the owner stored as RemoveOwner does, except that both stored tax rates
// end at 0; the destroyed clan keeps its castle id, which its leaving
// members' items are still checked against.
func (m *Manager) ReleaseOwner(c *Castle, clanID int32) bool {
	m.owners.Lock()
	defer m.owners.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if clanID <= 0 || c.ownerID != clanID {
		return false
	}
	// A destroyed clan's castle is stored with no tax, while the rate in
	// force goes back to the default.
	c.clearOwnerLocked(0)
	return true
}

// clearOwnerLocked leaves c with no owner, its finances reset, and stores
// both, storedTax as both tax rates; c.mu is held. Both writes are queued
// before a later owner can be given c, so on the castle's lane they land
// ahead of anything it stores, however long the database refuses them.
func (c *Castle) clearOwnerLocked(storedTax int) {
	c.ownerID = 0
	c.resetFinancesLocked(storedTax)
	c.writeOwnerLocked()
}

// UnequipCirclets queues the move of an offline member's equipped circlet
// of c and Lord's Crown back to its inventory, on the member's lane.
func (m *Manager) UnequipCirclets(c *Castle, memberID int32) {
	circlet := int32(c.CircletID)
	m.write(memberID, "unequip circlets", func(ctx context.Context, st Store) error {
		return st.UnequipCirclets(ctx, circlet, memberID)
	})
}

// writeOwnerLocked stores c's owner; c.mu is held. The write stores the owner
// c has as it runs: a clan's row holds one castle, so a held write naming a
// clan that has since moved on to another castle would take that one from its
// row.
func (c *Castle) writeOwnerLocked() {
	c.storedOwner.Store(c.ownerID)
	c.write("update owner", func(ctx context.Context, st Store) error {
		return st.UpdateOwner(ctx, c.id(), c.storedOwner.Load())
	})
}

// write runs fn against the store on ownerID's lane. A castle change shows in
// memory before its row is written, so a write that keeps failing is held and
// run again until it lands (persist.RetryWrite). fn may therefore run more than
// once, so running it again after it failed, or after it landed unreported,
// must leave the same rows.
func (m *Manager) write(ownerID int32, what string, fn func(context.Context, Store) error) {
	if m.store == nil {
		return
	}
	store, log := m.store, m.log.With().Int32("owner_id", ownerID).Logger()
	persist.RetryWrite(m.writes, ownerID, log, "castle: "+what, func(ctx context.Context) error { return fn(ctx, store) })
}
