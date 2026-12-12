package npc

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

// kindFamilies holds, for every supported instance kind, the families it
// belongs to.
var kindFamilies = [...]kindFamily{
	KindAdventurer:            familyFolk,
	KindAuctioneer:            familyFolk,
	KindBabyPet:               0,
	KindCastleBlacksmith:      familyFolk,
	KindCastleChamberlain:     familyFolk | familyMerchant,
	KindCastleDoorman:         familyFolk,
	KindCastleGatekeeper:      familyFolk,
	KindCastleMagician:        familyFolk,
	KindCastleWarehouseKeeper: familyFolk | familyWarehouse,
	KindChest:                 familyHostile | familyMonster,
	KindChristmasTree:         0,
	KindClanHallDoorman:       familyFolk,
	KindClanHallManagerNpc:    familyFolk | familyMerchant | familyWarehouse,
	KindClassMaster:           familyFolk,
	KindCubic:                 0,
	KindDawnPriest:            familyFolk,
	KindDerbyTrackManagerNpc:  familyFolk,
	KindDoor:                  0,
	KindDoorman:               familyFolk,
	KindDungeonGatekeeper:     familyFolk,
	KindDuskPriest:            familyFolk,
	KindEffectPoint:           0,
	KindFeedableBeast:         familyHostile | familyMonster,
	KindFence:                 0,
	KindFestivalGuide:         familyFolk,
	KindFestivalMonster:       familyHostile | familyMonster,
	KindFisherman:             familyFolk | familyMerchant,
	KindFlameTower:            familyFolk,
	KindFolk:                  familyFolk,
	KindFriendlyMonster:       familyHostile,
	KindGatekeeper:            familyFolk,
	KindGrandBoss:             familyHostile | familyMonster,
	KindGuard:                 familyHostile,
	KindHalishaChest:          familyHostile | familyMonster,
	KindHolyThing:             familyFolk,
	KindLifeTower:             familyFolk,
	KindManorManagerNpc:       familyFolk | familyMerchant,
	KindMercenaryManagerNpc:   familyFolk,
	KindMerchant:              familyFolk | familyMerchant,
	KindMonster:               familyHostile | familyMonster,
	KindMutedFolk:             familyFolk,
	KindOlympiadManagerNpc:    familyFolk,
	KindPet:                   0,
	KindRaidBoss:              familyHostile | familyMonster,
	KindSchemeBuffer:          familyFolk,
	KindServitor:              0,
	KindSiegeFlag:             familyFolk,
	KindSiegeGuard:            familyHostile,
	KindSiegeNpc:              familyFolk,
	KindSiegeSummon:           0,
	KindSignsPriest:           familyFolk,
	KindStaticObject:          0,
	KindSymbolMaker:           familyFolk,
	KindTamedBeast:            0,
	KindTrainer:               familyFolk,
	KindVillageMaster:         familyFolk,
	KindVillageMasterDElf:     familyFolk,
	KindVillageMasterDwarf:    familyFolk,
	KindVillageMasterFighter:  familyFolk,
	KindVillageMasterMystic:   familyFolk,
	KindVillageMasterOrc:      familyFolk,
	KindVillageMasterPriest:   familyFolk,
	KindWarehouseKeeper:       familyFolk | familyWarehouse,
	KindWeddingManagerNpc:     familyFolk,
	KindWyvernManagerNpc:      familyFolk | familyMerchant,
}

// kindIn reports whether kind k belongs to family f.
func kindIn(k InstanceKind, f kindFamily) bool {
	return int(k) < len(kindFamilies) && kindFamilies[k]&f != 0
}
