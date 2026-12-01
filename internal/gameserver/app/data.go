package app

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/engine"
	"github.com/fatal10110/acis_golang/internal/gameserver/geo/pathfind"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/armorset"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/augmentation"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/buylist"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/fish"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/henna"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/manor"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/multisell"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/observer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/recipe"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/restart"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/route"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/staticobject"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/travel"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
)

// Data is the datapack the server boots from: every table it reads at
// startup, and the geodata.
type Data struct {
	Players       *player.TemplateTable
	Levels        *player.LevelTable
	Items         *item.Table
	Skills        *skill.Table
	Trees         *skill.Trees
	Spellbooks    *skill.SpellbookTable
	CursedWeapons *entity.CursedWeaponTable
	Zones         *zone.Index
	Routes        route.WalkerRoutes
	RoutesLoaded  []route.WalkerKey // the order Routes were loaded in
	NPCs          *npc.Table
	SummonItems   *item.SummonItemTable
	Doors         *door.Table
	Statics       *staticobject.Table
	Restarts      *restart.Table
	// Teleports and InstantTeleports are the destinations civilian NPCs
	// offer.
	Teleports        travel.TeleportTable
	InstantTeleports travel.InstantTable
	Admin            *admin.Data
	Geo              *engine.Engine
	Finder           *pathfind.Finder
	GeoBugs          *engine.BugLog
	Hennas           *henna.Table
	HealSps          *skill.HealSpsTable
	Recipes          *recipe.Table
	BuyLists         *buylist.Table
	Multisells       *multisell.Table
	Augmentations    *augmentation.Table
	ArmorSets        *armorset.Table
	// Fish is the fish a cast fishing line draws from.
	Fish *fish.Table
	// ClanHalls are the clan halls a clan can own.
	ClanHalls *clanhall.Table
	// ClanHallDecos are the levels, fees and decorations of the functions
	// a clan hall can rent.
	ClanHallDecos *clanhall.DecoTable
	// Castles are the castles a clan can own.
	Castles *castledata.Table
	// Manors are the manor seed rows; ManorAreas the areas monsters are
	// sown in.
	Manors     *manor.Table
	ManorAreas *manor.AreaIndex
	// Observers are the broadcasting towers and the viewpoints they offer.
	Observers *observer.Table
	// SoulCrystals are the soul crystals and the monsters that charge
	// them.
	SoulCrystals *item.SoulCrystalTable
	// NewbieBuffs are the buffs the newbie guides cast.
	NewbieBuffs *skill.NewbieBuffTable
}
