package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages of the manor items and the sow and harvest skills.
// SystemMessageHarvestFailedSeedNotSown (893) is declared with the corpse
// target failures.
const (
	// SystemMessageSeedHasBeenSown: the target was already sown.
	SystemMessageSeedHasBeenSown = wireconst.SystemMessageSeedHasBeenSown
	// SystemMessageSeedMayNotBeSownHere: the seed belongs to another
	// castle's manor than the target's area.
	SystemMessageSeedMayNotBeSownHere = wireconst.SystemMessageSeedMayNotBeSownHere
	// SystemMessageSeedSuccessfullySown: the seed took.
	SystemMessageSeedSuccessfullySown = wireconst.SystemMessageSeedSuccessfullySown
	// SystemMessageSeedNotSown: the sow roll failed.
	SystemMessageSeedNotSown = wireconst.SystemMessageSeedNotSown
	// SystemMessageNotAuthorizedToHarvest: the harvester is neither the
	// sower nor in the sower's party.
	SystemMessageNotAuthorizedToHarvest = wireconst.SystemMessageNotAuthorizedToHarvest
	// SystemMessageHarvestHasFailed: the crop was already taken, or the
	// harvest roll failed.
	SystemMessageHarvestHasFailed = wireconst.SystemMessageHarvestHasFailed
	// SystemMessageS1HarvestedS3S2 names the harvesting member, the crop
	// and its count.
	SystemMessageS1HarvestedS3S2 = wireconst.SystemMessageS1HarvestedS3S2
	// SystemMessageS1HarvestedS2 names the harvesting member and the crop.
	SystemMessageS1HarvestedS2 = wireconst.SystemMessageS1HarvestedS2
	// SystemMessageTargetUnavailableForSeeding: the target is no seedable
	// monster spawned in a manor area.
	SystemMessageTargetUnavailableForSeeding = wireconst.SystemMessageTargetUnavailableForSeeding
)
