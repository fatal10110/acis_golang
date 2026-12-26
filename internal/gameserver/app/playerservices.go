package app

import (
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/craft"
	"github.com/fatal10110/acis_golang/internal/gameserver/gatekeeper"
	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/symbolmaker"
)

// playerServices provides what the players' requests run on: their items,
// the requests between them, their parties and duels, and the crafting,
// symbol, teleport and exchange rules. Each is one instance, fully set up
// here and shared by the client link and its other readers, so none needs
// the link to reach it.
var playerServices = fx.Provide(
	NewPlayerServiceOptions,
	NewInventory,
	NewTrades,
	NewParties,
	network.NewDuels,
	NewCraft,
	NewSymbolMaker,
	NewGatekeeper,
	NewMultisell,
)

// PlayerServiceOptions adjust the player services; the test harness replaces
// them.
type PlayerServiceOptions struct {
	// IDs numbers the objects the services create.
	IDs inventory.IDAllocator
	// CraftRoll supplies craft success rolls in [0,n); nil uses the random
	// source.
	CraftRoll func(n int) int
}

// NewPlayerServiceOptions numbers objects from the server's allocator and
// rolls from the random source.
func NewPlayerServiceOptions(ids ObjectIDs) PlayerServiceOptions {
	return PlayerServiceOptions{IDs: ids}
}

// NewInventory returns the item moves, numbering split stacks from opts.
func NewInventory(opts PlayerServiceOptions) *inventory.Service {
	return inventory.NewService(opts.IDs)
}

// NewTrades returns the direct trades and the pending requests between two
// players, timed out on the requests clock.
func NewTrades(clocks Clocks) *request.Book { return request.NewBook(clocks.Requests) }

// NewParties returns the players' parties and command channels, inviting on
// the requests clock.
func NewParties(clocks Clocks) *network.Parties { return network.NewParties(clocks.Requests) }

// NewCraft returns the recipe rules over the loaded recipes.
func NewCraft(data *Data, inv *inventory.Service, gameplay GameplayConfig, opts PlayerServiceOptions) *craft.Service {
	return craft.NewService(data.Recipes, inv, gameplay.CraftingEnabled, opts.IDs.NextID, opts.CraftRoll)
}

// NewSymbolMaker returns the symbol rules over the loaded hennas.
func NewSymbolMaker(data *Data, inv *inventory.Service, opts PlayerServiceOptions) *symbolmaker.Service {
	return symbolmaker.NewService(data.Hennas, inv, opts.IDs.NextID)
}

// NewGatekeeper returns the teleport rules over the loaded destinations,
// closing those of a besieged castle and pricing by the Seven Signs.
func NewGatekeeper(data *Data, inv *inventory.Service, gameplay GameplayConfig, clocks Clocks, sieges *siege.Engine, sevenSigns *sevensigns.State) *gatekeeper.Service {
	s := gatekeeper.NewService(data.Teleports, data.InstantTeleports, inv, gameplay.FreeTeleport, clocks.Teleports)
	s.SetCastleSieges(sieges.Besieged)
	s.SetGnosisFollower(sevenSigns.GnosisFollower)
	return s
}

// NewMultisell returns the exchange rules over the loaded lists.
func NewMultisell(data *Data, inv *inventory.Service, gameplay GameplayConfig, clans *clan.Service, opts PlayerServiceOptions) *multisell.Service {
	return multisell.NewService(data.Multisells, inv, !gameplay.BlacksmithUseRecipes, opts.IDs.NextID, clans)
}
