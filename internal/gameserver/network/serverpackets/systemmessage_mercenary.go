package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Mercenary ticket system message ids.
const (
	SystemMessagePlaceS1InCurrentLocationAndDirection           = wireconst.SystemMessagePlaceS1InCurrentLocationAndDirection           // item name: the ticket placed
	SystemMessageNoAuthorityToPositionMercenaries               = wireconst.SystemMessageNoAuthorityToPositionMercenaries               // no parameter
	SystemMessageMercenariesCannotBePositionedHere              = wireconst.SystemMessageMercenariesCannotBePositionedHere              // no parameter
	SystemMessageMercenaryCannotBePositionedAnymore             = wireconst.SystemMessageMercenaryCannotBePositionedAnymore             // no parameter
	SystemMessageMercenariesTooCloseToPosition                  = wireconst.SystemMessageMercenariesTooCloseToPosition                  // no parameter
	SystemMessageNotMercenaryOfOwnCastleCannotCancelPositioning = wireconst.SystemMessageNotMercenaryOfOwnCastleCannotCancelPositioning // no parameter
	SystemMessageMercCanBeAssigned                              = wireconst.SystemMessageMercCanBeAssigned                              // no parameter
	SystemMessageMercCantBeAssignedUsingStrife                  = wireconst.SystemMessageMercCantBeAssignedUsingStrife                  // no parameter
)
