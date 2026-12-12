package npc

// InstanceKind identifies the behavior category selected by an NPC template.
// It is wider than a byte so that vet rejects a string(kind) conversion; String
// returns the type name.
type InstanceKind uint16

// The instance kinds a template's type names, one per NPC behavior
// category.
const (
	// KindUnknown is the zero InstanceKind: no kind, as for a template
	// type that names none.
	KindUnknown InstanceKind = iota
	KindAdventurer
	// KindAuctioneer is the clan hall auctioneer's type.
	KindAuctioneer
	KindBabyPet
	KindCastleBlacksmith
	KindCastleChamberlain
	KindCastleDoorman
	KindCastleGatekeeper
	KindCastleMagician
	KindCastleWarehouseKeeper
	KindChest
	// KindChristmasTree is the kind of the decoration a Christmas tree item
	// places and an administrator spawns. A click on one is answered
	// ActionFailed and never selects it.
	KindChristmasTree
	KindClanHallDoorman
	// KindClanHallManagerNpc is the clan hall manager's type.
	KindClanHallManagerNpc
	KindClassMaster
	KindCubic
	KindDawnPriest
	KindDerbyTrackManagerNpc
	KindDoor
	KindDoorman
	KindDungeonGatekeeper
	KindDuskPriest
	KindEffectPoint
	KindFeedableBeast
	KindFence
	KindFestivalGuide
	KindFestivalMonster
	KindFisherman
	// KindFlameTower and KindLifeTower are the control tower types. A castle's
	// control towers stand where its castles.xml entry places them from boot
	// on, for the castle's whole life: dead outside a siege, shown with
	// ServerObjectInfo as their own template, and working while a siege is
	// fought, shown with NpcInfo as their working form. Only a player, or a
	// player's summon, of a clan attacking the castle's siege may attack a
	// working tower; brought down to 1 HP, it falls dead again. A player's
	// interact does nothing on a tower.
	KindFlameTower
	KindFolk
	KindFriendlyMonster
	KindGatekeeper
	KindGrandBoss
	KindGuard
	KindHalishaChest
	// KindHolyThing is the castle holy artifact's type: a civilian NPC no
	// creature may attack or damage and a player's interact does nothing on,
	// shown with ServerObjectInfo, and the only target a HOLY skill accepts.
	KindHolyThing
	KindLifeTower
	KindManorManagerNpc
	KindMercenaryManagerNpc
	KindMerchant
	KindMonster
	KindMutedFolk
	KindOlympiadManagerNpc
	KindPet
	KindRaidBoss
	KindSchemeBuffer
	KindServitor
	// KindSiegeFlag is a siege headquarters' type: a civilian NPC a clan leader
	// puts up for the clan during a siege. A player's interact does nothing on
	// it, no effect lands on it, it can be neither healed nor struck by a
	// lethal blow, and its stats are its template's own, with none of a
	// creature's built-in stat bonuses. A hit warns its clan the base is under
	// attack, at most once per warning hold. Its clan holds it until
	// it dies, which takes it out of the world at once. The anti-infantry Swoop
	// Cannon siege summon neither hurts it nor sets off the warning.
	KindSiegeFlag
	KindSiegeGuard
	KindSiegeNpc
	KindSiegeSummon
	KindSignsPriest
	KindStaticObject
	KindSymbolMaker
	KindTamedBeast
	KindTrainer
	KindVillageMaster
	KindVillageMasterDElf
	KindVillageMasterDwarf
	KindVillageMasterFighter
	KindVillageMasterMystic
	KindVillageMasterOrc
	KindVillageMasterPriest
	KindWarehouseKeeper
	// KindWeddingManagerNpc is the wedding manager's type.
	KindWeddingManagerNpc
	KindWyvernManagerNpc

	// kindCount is one past the last kind.
	kindCount
)

// kindNames holds, for every supported instance kind, the template type
// naming it.
var kindNames = [kindCount]string{
	KindAdventurer:            "Adventurer",
	KindAuctioneer:            "Auctioneer",
	KindBabyPet:               "BabyPet",
	KindCastleBlacksmith:      "CastleBlacksmith",
	KindCastleChamberlain:     "CastleChamberlain",
	KindCastleDoorman:         "CastleDoorman",
	KindCastleGatekeeper:      "CastleGatekeeper",
	KindCastleMagician:        "CastleMagician",
	KindCastleWarehouseKeeper: "CastleWarehouseKeeper",
	KindChest:                 "Chest",
	KindChristmasTree:         "ChristmasTree",
	KindClanHallDoorman:       "ClanHallDoorman",
	KindClanHallManagerNpc:    "ClanHallManagerNpc",
	KindClassMaster:           "ClassMaster",
	KindCubic:                 "Cubic",
	KindDawnPriest:            "DawnPriest",
	KindDerbyTrackManagerNpc:  "DerbyTrackManagerNpc",
	KindDoor:                  "Door",
	KindDoorman:               "Doorman",
	KindDungeonGatekeeper:     "DungeonGatekeeper",
	KindDuskPriest:            "DuskPriest",
	KindEffectPoint:           "EffectPoint",
	KindFeedableBeast:         "FeedableBeast",
	KindFence:                 "Fence",
	KindFestivalGuide:         "FestivalGuide",
	KindFestivalMonster:       "FestivalMonster",
	KindFisherman:             "Fisherman",
	KindFlameTower:            "FlameTower",
	KindFolk:                  "Folk",
	KindFriendlyMonster:       "FriendlyMonster",
	KindGatekeeper:            "Gatekeeper",
	KindGrandBoss:             "GrandBoss",
	KindGuard:                 "Guard",
	KindHalishaChest:          "HalishaChest",
	KindHolyThing:             "HolyThing",
	KindLifeTower:             "LifeTower",
	KindManorManagerNpc:       "ManorManagerNpc",
	KindMercenaryManagerNpc:   "MercenaryManagerNpc",
	KindMerchant:              "Merchant",
	KindMonster:               "Monster",
	KindMutedFolk:             "MutedFolk",
	KindOlympiadManagerNpc:    "OlympiadManagerNpc",
	KindPet:                   "Pet",
	KindRaidBoss:              "RaidBoss",
	KindSchemeBuffer:          "SchemeBuffer",
	KindServitor:              "Servitor",
	KindSiegeFlag:             "SiegeFlag",
	KindSiegeGuard:            "SiegeGuard",
	KindSiegeNpc:              "SiegeNpc",
	KindSiegeSummon:           "SiegeSummon",
	KindSignsPriest:           "SignsPriest",
	KindStaticObject:          "StaticObject",
	KindSymbolMaker:           "SymbolMaker",
	KindTamedBeast:            "TamedBeast",
	KindTrainer:               "Trainer",
	KindVillageMaster:         "VillageMaster",
	KindVillageMasterDElf:     "VillageMasterDElf",
	KindVillageMasterDwarf:    "VillageMasterDwarf",
	KindVillageMasterFighter:  "VillageMasterFighter",
	KindVillageMasterMystic:   "VillageMasterMystic",
	KindVillageMasterOrc:      "VillageMasterOrc",
	KindVillageMasterPriest:   "VillageMasterPriest",
	KindWarehouseKeeper:       "WarehouseKeeper",
	KindWeddingManagerNpc:     "WeddingManagerNpc",
	KindWyvernManagerNpc:      "WyvernManagerNpc",
}

// kindsByName maps a template type to the kind it names.
var kindsByName = func() map[string]InstanceKind {
	m := make(map[string]InstanceKind, kindCount)
	for k := KindUnknown + 1; k < kindCount; k++ {
		m[kindNames[k]] = k
	}
	return m
}()

// ParseInstanceKind returns the kind the template type name names, matching
// case exactly, or KindUnknown when it names none.
func ParseInstanceKind(name string) InstanceKind { return kindsByName[name] }

// String returns the template type naming k, empty for KindUnknown.
func (k InstanceKind) String() string {
	if !k.Supported() {
		return ""
	}
	return kindNames[k]
}

// Supported reports whether k is one of the kinds an NPC can be built of.
func (k InstanceKind) Supported() bool { return k > KindUnknown && k < kindCount }
