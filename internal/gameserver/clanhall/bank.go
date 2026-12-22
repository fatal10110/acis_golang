package clanhall

import (
	"math"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/rs/zerolog"
)

// WarehouseItems is the item side a WarehouseBank moves adena through: the
// clan warehouses and the persistence of their rows.
type WarehouseItems interface {
	// Warehouse returns the warehouse of the clan clanID, reading it into
	// memory when no member has opened it yet.
	Warehouse(clanID int32) (*itemcontainer.Container, error)
	// BeginOperation opens an item operation on ownerID's rows; the
	// returned call ends it.
	BeginOperation(ownerID int32) (end func())
	// Destroyed queues the write of inst, which ownerID's warehouse
	// destroyed or updated, as every item operation's is.
	Destroyed(ownerID int32, inst *item.Instance)
	// Land returns the write that lands items' rows now, each in its place
	// in its row's write order, or nil without item persistence.
	Land(items ...*item.Instance) Landing
	// NextObjectID allocates a new world object id.
	NextObjectID() (int32, error)
}

// WarehouseBank is the Bank of the clan warehouses.
type WarehouseBank struct {
	items WarehouseItems
	log   zerolog.Logger
}

var _ Bank = (*WarehouseBank)(nil)

// NewWarehouseBank returns the Bank moving adena through items.
func NewWarehouseBank(items WarehouseItems, log zerolog.Logger) *WarehouseBank {
	return &WarehouseBank{items: items, log: log}
}

// RestoreWarehouse reads the warehouse of the clan clanID into memory when
// no member has opened it yet. A failed read is logged and reported false.
func (b *WarehouseBank) RestoreWarehouse(clanID int32) bool {
	if _, err := b.items.Warehouse(clanID); err != nil {
		b.log.Error().Err(err).Int32("clan_id", clanID).Msg("clan hall: restore clan warehouse ahead of a fee")
		return false
	}
	return true
}

// TakeAdena destroys adena from the warehouse of the clan clanID,
// restoring it first when no member opened it, and reports false, with
// nothing taken, when it holds less or cannot be read. A fee of nothing is
// covered by any warehouse and returns no write. Otherwise it returns the
// write that lands the warehouse's adena row as the fee left it. The fee's
// own row write is queued as every item operation's is; the landing writes
// the same row now, in its place in the row's write order, for a caller
// that has to know it is in the database before it stores what the fee
// paid for.
func (b *WarehouseBank) TakeAdena(clanID int32, adena int) (Landing, bool) {
	wh, err := b.items.Warehouse(clanID)
	if err != nil {
		b.log.Error().Err(err).Int32("clan_id", clanID).Msg("clan hall: restore clan warehouse for a fee")
		return nil, false
	}
	end := b.items.BeginOperation(clanID)
	defer end()
	paid, ok := wh.PayAdena(adena)
	if !ok {
		return nil, false
	}
	if paid == nil {
		return nil, true // A fee of nothing: no row changed to land.
	}
	b.items.Destroyed(clanID, paid)
	return b.items.Land(paid), true
}

// ReturnAdena adds adena to the warehouse of the clan clanID, restoring it
// first when no member opened it, as much of it as keeps the warehouse's
// adena within a 32-bit count, and returns the write that lands the
// warehouse's adena row now. A warehouse that cannot be read, or a new
// stack without an object id, gets nothing and is logged.
func (b *WarehouseBank) ReturnAdena(clanID int32, adena int) Landing {
	wh, err := b.items.Warehouse(clanID)
	if err != nil {
		b.log.Error().Err(err).Int32("clan_id", clanID).Int("adena", adena).Msg("clan hall: restore clan warehouse for a refund")
		return nil
	}
	end := b.items.BeginOperation(clanID)
	defer end()
	adena = min(adena, math.MaxInt32-wh.Adena())
	if adena <= 0 {
		return nil
	}
	stack, err := wh.AddCreated(item.AdenaID, adena, b.items.NextObjectID)
	if err != nil {
		b.log.Error().Err(err).Int32("clan_id", clanID).Int("adena", adena).Msg("clan hall: no object id for a refund")
	}
	if stack == nil {
		return nil
	}
	return b.items.Land(stack)
}
