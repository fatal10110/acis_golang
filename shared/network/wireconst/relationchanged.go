package wireconst

// Relation bitmask flags carried by RelationChanged.
const (
	RelationPvPFlag     = 0x00002
	RelationHasKarma    = 0x00004
	RelationLeader      = 0x00080
	RelationInSiege     = 0x00200
	RelationAttacker    = 0x00400
	RelationAlly        = 0x00800
	RelationEnemy       = 0x01000
	RelationMutualWar   = 0x08000
	RelationOneSidedWar = 0x10000
)
