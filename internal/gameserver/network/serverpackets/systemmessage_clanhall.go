package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Clan hall auction and lease system message ids.
const (
	SystemMessageAuctionOnlyClanLevel2Higher     = wireconst.SystemMessageAuctionOnlyClanLevel2Higher     // no parameter
	SystemMessageNoClanHallsUpForAuction         = wireconst.SystemMessageNoClanHallsUpForAuction         // no parameter
	SystemMessageAlreadySubmittedBid             = wireconst.SystemMessageAlreadySubmittedBid             // no parameter
	SystemMessageBidPriceMustBeHigher            = wireconst.SystemMessageBidPriceMustBeHigher            // no parameter
	SystemMessageCanceledBid                     = wireconst.SystemMessageCanceledBid                     // no parameter
	SystemMessageCannotParticipateInAuction      = wireconst.SystemMessageCannotParticipateInAuction      // no parameter
	SystemMessageClanHallAwardedToClanS1         = wireconst.SystemMessageClanHallAwardedToClanS1         // string: the winning clan
	SystemMessageClanHallNotSold                 = wireconst.SystemMessageClanHallNotSold                 // no parameter
	SystemMessageRegisteredForClanHall           = wireconst.SystemMessageRegisteredForClanHall           // no parameter
	SystemMessageNotEnoughAdenaInClanWarehouse   = wireconst.SystemMessageNotEnoughAdenaInClanWarehouse   // no parameter
	SystemMessageBidInClanHallAuction            = wireconst.SystemMessageBidInClanHallAuction            // no parameter
	SystemMessageClanHallPaymentDueTomorrowS1    = wireconst.SystemMessageClanHallPaymentDueTomorrowS1    // number: the lease
	SystemMessageClanHallFeeOverdueOwnershipLost = wireconst.SystemMessageClanHallFeeOverdueOwnershipLost // no parameter
	SystemMessageNoOfferingsOwnOrMadeBidFor      = wireconst.SystemMessageNoOfferingsOwnOrMadeBidFor      // no parameter
)
