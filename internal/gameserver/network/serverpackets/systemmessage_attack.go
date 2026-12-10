package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages a player's attack refused by its active weapon sends.
const (
	SystemMessageNotEnoughArrows             = wireconst.SystemMessageNotEnoughArrows
	SystemMessageCannotAttackWithFishingPole = wireconst.SystemMessageCannotAttackWithFishingPole
)
