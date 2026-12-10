package npc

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
	// attack, at most once every headquartersWarnHold. Its clan holds it until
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

// kindFamily is a set of the behavior families an instance kind belongs to.
type kindFamily uint8

const (
	// familyHostile are the attackable NPC types a live Hostile is built
	// for.
	familyHostile kindFamily = 1 << iota
	// familyMonster are the Monster-family hostile types, as opposed to a
	// Guard, SiegeGuard or FriendlyMonster, which are hostile but not
	// Monster-family: hostility-redirect effects only accept one as their
	// target.
	familyMonster
	// familyFolk are the civilian service NPC types: shopkeepers, trainers,
	// gatekeepers, warehouse keepers, village masters, the castle holy
	// artifacts and control towers, and the like. A Christmas tree is left
	// out and skipped at spawn: its click only releases the client (no
	// selection, no talk), and it spawns only from event makers or as a
	// summoned Decoration.
	familyFolk
	// familyMerchant are the civilian types built on the merchant: a buylist
	// purchase or try-on may target any of them.
	familyMerchant
	// familyWarehouse are the NPCs a warehouse deposit or withdrawal may be
	// made at.
	familyWarehouse
)

// kindDefs holds, for every instance kind NewInstance builds, the template
// type naming it and the families it belongs to.
var kindDefs = [kindCount]struct {
	name     string
	families kindFamily
}{
	KindAdventurer:            {"Adventurer", familyFolk},
	KindAuctioneer:            {"Auctioneer", familyFolk},
	KindBabyPet:               {"BabyPet", 0},
	KindCastleBlacksmith:      {"CastleBlacksmith", familyFolk},
	KindCastleChamberlain:     {"CastleChamberlain", familyFolk | familyMerchant},
	KindCastleDoorman:         {"CastleDoorman", familyFolk},
	KindCastleGatekeeper:      {"CastleGatekeeper", familyFolk},
	KindCastleMagician:        {"CastleMagician", familyFolk},
	KindCastleWarehouseKeeper: {"CastleWarehouseKeeper", familyFolk | familyWarehouse},
	KindChest:                 {"Chest", familyHostile | familyMonster},
	KindChristmasTree:         {"ChristmasTree", 0},
	KindClanHallDoorman:       {"ClanHallDoorman", familyFolk},
	KindClanHallManagerNpc:    {"ClanHallManagerNpc", familyFolk | familyMerchant | familyWarehouse},
	KindClassMaster:           {"ClassMaster", familyFolk},
	KindCubic:                 {"Cubic", 0},
	KindDawnPriest:            {"DawnPriest", familyFolk},
	KindDerbyTrackManagerNpc:  {"DerbyTrackManagerNpc", familyFolk},
	KindDoor:                  {"Door", 0},
	KindDoorman:               {"Doorman", familyFolk},
	KindDungeonGatekeeper:     {"DungeonGatekeeper", familyFolk},
	KindDuskPriest:            {"DuskPriest", familyFolk},
	KindEffectPoint:           {"EffectPoint", 0},
	KindFeedableBeast:         {"FeedableBeast", familyHostile | familyMonster},
	KindFence:                 {"Fence", 0},
	KindFestivalGuide:         {"FestivalGuide", familyFolk},
	KindFestivalMonster:       {"FestivalMonster", familyHostile | familyMonster},
	KindFisherman:             {"Fisherman", familyFolk | familyMerchant},
	KindFlameTower:            {"FlameTower", familyFolk},
	KindFolk:                  {"Folk", familyFolk},
	KindFriendlyMonster:       {"FriendlyMonster", familyHostile},
	KindGatekeeper:            {"Gatekeeper", familyFolk},
	KindGrandBoss:             {"GrandBoss", familyHostile | familyMonster},
	KindGuard:                 {"Guard", familyHostile},
	KindHalishaChest:          {"HalishaChest", familyHostile | familyMonster},
	KindHolyThing:             {"HolyThing", familyFolk},
	KindLifeTower:             {"LifeTower", familyFolk},
	KindManorManagerNpc:       {"ManorManagerNpc", familyFolk | familyMerchant},
	KindMercenaryManagerNpc:   {"MercenaryManagerNpc", familyFolk},
	KindMerchant:              {"Merchant", familyFolk | familyMerchant},
	KindMonster:               {"Monster", familyHostile | familyMonster},
	KindMutedFolk:             {"MutedFolk", familyFolk},
	KindOlympiadManagerNpc:    {"OlympiadManagerNpc", familyFolk},
	KindPet:                   {"Pet", 0},
	KindRaidBoss:              {"RaidBoss", familyHostile | familyMonster},
	KindSchemeBuffer:          {"SchemeBuffer", familyFolk},
	KindServitor:              {"Servitor", 0},
	KindSiegeFlag:             {"SiegeFlag", familyFolk},
	KindSiegeGuard:            {"SiegeGuard", familyHostile},
	KindSiegeNpc:              {"SiegeNpc", familyFolk},
	KindSiegeSummon:           {"SiegeSummon", 0},
	KindSignsPriest:           {"SignsPriest", familyFolk},
	KindStaticObject:          {"StaticObject", 0},
	KindSymbolMaker:           {"SymbolMaker", familyFolk},
	KindTamedBeast:            {"TamedBeast", 0},
	KindTrainer:               {"Trainer", familyFolk},
	KindVillageMaster:         {"VillageMaster", familyFolk},
	KindVillageMasterDElf:     {"VillageMasterDElf", familyFolk},
	KindVillageMasterDwarf:    {"VillageMasterDwarf", familyFolk},
	KindVillageMasterFighter:  {"VillageMasterFighter", familyFolk},
	KindVillageMasterMystic:   {"VillageMasterMystic", familyFolk},
	KindVillageMasterOrc:      {"VillageMasterOrc", familyFolk},
	KindVillageMasterPriest:   {"VillageMasterPriest", familyFolk},
	KindWarehouseKeeper:       {"WarehouseKeeper", familyFolk | familyWarehouse},
	KindWeddingManagerNpc:     {"WeddingManagerNpc", familyFolk},
	KindWyvernManagerNpc:      {"WyvernManagerNpc", familyFolk | familyMerchant},
}

// kindsByName maps a template type to the kind it names.
var kindsByName = func() map[string]InstanceKind {
	m := make(map[string]InstanceKind, kindCount)
	for k := KindUnknown + 1; k < kindCount; k++ {
		m[kindDefs[k].name] = k
	}
	return m
}()

// ParseInstanceKind returns the kind the template type name names, matching
// case exactly, or KindUnknown when it names none.
func ParseInstanceKind(name string) InstanceKind { return kindsByName[name] }

// String returns the template type naming k, empty for KindUnknown.
func (k InstanceKind) String() string {
	if !k.supported() {
		return ""
	}
	return kindDefs[k].name
}

// supported reports whether NewInstance builds an NPC of kind k.
func (k InstanceKind) supported() bool { return k > KindUnknown && k < kindCount }

// in reports whether kind k belongs to family f.
func (k InstanceKind) in(f kindFamily) bool { return k.supported() && kindDefs[k].families&f != 0 }
