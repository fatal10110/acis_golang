package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages of the manor cycle.
const (
	// SystemMessageManorInformationUpdated tells a castle owner's clan
	// leader the manor period rolled over.
	SystemMessageManorInformationUpdated = wireconst.SystemMessageManorInformationUpdated
)

// System messages of the manor windows.
const (
	// SystemMessageManorUnderMaintenance turns a player away from the
	// manor windows while the period rolls over.
	SystemMessageManorUnderMaintenance = wireconst.SystemMessageManorUnderMaintenance
	// SystemMessageManorCannotBeSetUp refuses the seed and crop setting
	// windows while the next period's lists are approved.
	SystemMessageManorCannotBeSetUp = wireconst.SystemMessageManorCannotBeSetUp
)

// System messages of the manor trade windows.
const (
	// SystemMessageFailedInTradingS2OfCropS1 names a crop row a sale
	// skipped: the crop (item name) and its count (item number).
	SystemMessageFailedInTradingS2OfCropS1 = wireconst.SystemMessageFailedInTradingS2OfCropS1
	// SystemMessageHereYouCanBuyOnlySeedsOfS1Manor refuses another castle's
	// seed purchase window, naming the manor manager's castle (text).
	SystemMessageHereYouCanBuyOnlySeedsOfS1Manor = wireconst.SystemMessageHereYouCanBuyOnlySeedsOfS1Manor
)
