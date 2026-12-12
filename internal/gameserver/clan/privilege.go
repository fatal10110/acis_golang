package clan

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Privilege is one clan rank privilege bit, as the clan_privs privs column
// and the client's privilege window encode it.
type Privilege = wireconst.ClanPrivilege

// The clan rank privileges.
const (
	PrivNone = wireconst.ClanPrivNone

	PrivInvite          = wireconst.ClanPrivInvite
	PrivManageTitles    = wireconst.ClanPrivManageTitles
	PrivWarehouseSearch = wireconst.ClanPrivWarehouseSearch
	PrivManageRanks     = wireconst.ClanPrivManageRanks
	PrivClanWar         = wireconst.ClanPrivClanWar
	PrivDismiss         = wireconst.ClanPrivDismiss
	PrivEditCrest       = wireconst.ClanPrivEditCrest
	PrivMasterRights    = wireconst.ClanPrivMasterRights
	PrivManageLevels    = wireconst.ClanPrivManageLevels

	PrivHallEntryExit = wireconst.ClanPrivHallEntryExit
	PrivHallFunctions = wireconst.ClanPrivHallFunctions
	PrivHallAuction   = wireconst.ClanPrivHallAuction
	PrivHallDismiss   = wireconst.ClanPrivHallDismiss
	PrivHallSetFuncs  = wireconst.ClanPrivHallSetFuncs

	PrivCastleEntryExit  = wireconst.ClanPrivCastleEntryExit
	PrivCastleManor      = wireconst.ClanPrivCastleManor
	PrivCastleSiege      = wireconst.ClanPrivCastleSiege
	PrivCastleFunctions  = wireconst.ClanPrivCastleFunctions
	PrivCastleDismiss    = wireconst.ClanPrivCastleDismiss
	PrivCastleTaxes      = wireconst.ClanPrivCastleTaxes
	PrivCastleMercenary  = wireconst.ClanPrivCastleMercenary
	PrivCastleSetFuncs   = wireconst.ClanPrivCastleSetFuncs
	PrivAll              = wireconst.ClanPrivAll
	academyPrivilegeMask = PrivWarehouseSearch | PrivHallEntryExit | PrivHallFunctions | PrivCastleEntryExit | PrivCastleFunctions
)

// The power grades a rank privilege can be set on; 9 is the academy's.
const (
	minPrivilegeRank = 1
	academyRank      = 9
)
