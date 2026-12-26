package network

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/henna"
)

// BelongingsConfig holds the collaborators of what characters own and carry:
// the item, shortcut, henna and recipe book rows, the henna templates, the
// items lying on the ground, and the tasks that report and persist item
// changes the server makes on its own.
type BelongingsConfig struct {
	Items       itemStore
	Shortcuts   shortcutStore
	Hennas      hennaStore
	HennaTable  *henna.Table
	RecipeBooks recipeBookStore
	GroundItems groundItemDropper
	// InventoryUpdates batches InventoryUpdate packets for inventory
	// changes the server makes on its own, outside a client request.
	InventoryUpdates *task.InventoryUpdates
	// ItemInstances lazily persists item rows whose live state changed.
	ItemInstances *task.ItemInstances
	// ItemEntries is the clock that stamps the items entering an inventory,
	// a warehouse or a freight; nil means time.Now.
	ItemEntries func() time.Time
}

// belongings is what characters own and carry: their item, shortcut, henna
// and recipe book rows, the henna templates, the items on the ground, and
// the tasks behind inventory changes the server makes on its own.
// NewGameClientLink builds it whole and nothing in it is replaced
// afterwards, so every client goroutine reads it without a lock.
type belongings struct {
	items       itemStore
	shortcuts   shortcutStore
	hennas      hennaStore
	hennaTable  *henna.Table
	recipeBooks recipeBookStore
	groundItems groundItemDropper
	// inventoryUpdates batches InventoryUpdate packets for inventory
	// changes the server makes on its own, outside a client request.
	inventoryUpdates *task.InventoryUpdates
	// itemInstances lazily persists item rows whose live state changed,
	// so a mutation made outside a client request still reaches the
	// items table.
	itemInstances *task.ItemInstances
	// itemEntries stamps the items entering a container; never nil.
	itemEntries func() time.Time
}

// newBelongings builds the belongings from cfg.
func newBelongings(cfg BelongingsConfig) belongings {
	if cfg.ItemEntries == nil {
		cfg.ItemEntries = time.Now
	}
	return belongings{
		items:            cfg.Items,
		shortcuts:        cfg.Shortcuts,
		hennas:           cfg.Hennas,
		hennaTable:       cfg.HennaTable,
		recipeBooks:      cfg.RecipeBooks,
		groundItems:      cfg.GroundItems,
		inventoryUpdates: cfg.InventoryUpdates,
		itemInstances:    cfg.ItemInstances,
		itemEntries:      cfg.ItemEntries,
	}
}
