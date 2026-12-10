package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Pet mount refusal system message ids, none with a parameter.
const (
	SystemMessageStriderCantBeRiddenWhileDead        = wireconst.SystemMessageStriderCantBeRiddenWhileDead
	SystemMessageDeadStriderCantBeRidden             = wireconst.SystemMessageDeadStriderCantBeRidden
	SystemMessageStriderInBattleCantBeRidden         = wireconst.SystemMessageStriderInBattleCantBeRidden
	SystemMessageStriderCantBeRiddenWhileInBattle    = wireconst.SystemMessageStriderCantBeRiddenWhileInBattle
	SystemMessageStriderCanBeRiddenOnlyWhileStanding = wireconst.SystemMessageStriderCanBeRiddenOnlyWhileStanding
	SystemMessageTooFarAwayFromStriderToMount        = wireconst.SystemMessageTooFarAwayFromStriderToMount
)

// SystemMessageNoWyvernArea warns a wyvern rider that the area it entered
// is closed to wyverns; no parameter.
const SystemMessageNoWyvernArea = wireconst.SystemMessageNoWyvernArea
