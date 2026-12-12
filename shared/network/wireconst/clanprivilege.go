package wireconst

// ClanPrivilege is one clan rank privilege bit, or a mask of them, as the
// privilege window carries it.
type ClanPrivilege int32

// The clan rank privileges.
const (
	ClanPrivNone ClanPrivilege = 0

	ClanPrivInvite          ClanPrivilege = 2
	ClanPrivManageTitles    ClanPrivilege = 4
	ClanPrivWarehouseSearch ClanPrivilege = 8
	ClanPrivManageRanks     ClanPrivilege = 16
	ClanPrivClanWar         ClanPrivilege = 32
	ClanPrivDismiss         ClanPrivilege = 64
	ClanPrivEditCrest       ClanPrivilege = 128
	ClanPrivMasterRights    ClanPrivilege = 256
	ClanPrivManageLevels    ClanPrivilege = 512

	ClanPrivHallEntryExit ClanPrivilege = 1024
	ClanPrivHallFunctions ClanPrivilege = 2048
	ClanPrivHallAuction   ClanPrivilege = 4096
	ClanPrivHallDismiss   ClanPrivilege = 8192
	ClanPrivHallSetFuncs  ClanPrivilege = 16384

	ClanPrivCastleEntryExit ClanPrivilege = 32768
	ClanPrivCastleManor     ClanPrivilege = 65536
	ClanPrivCastleSiege     ClanPrivilege = 131072
	ClanPrivCastleFunctions ClanPrivilege = 262144
	ClanPrivCastleDismiss   ClanPrivilege = 524288
	ClanPrivCastleTaxes     ClanPrivilege = 1048576
	ClanPrivCastleMercenary ClanPrivilege = 2097152
	ClanPrivCastleSetFuncs  ClanPrivilege = 4194304
	ClanPrivAll             ClanPrivilege = 8388606
)
