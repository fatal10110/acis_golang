package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Occupation change system message ids, none with a parameter.
const (
	SystemMessageInventoryLessThan80Percent = wireconst.SystemMessageInventoryLessThan80Percent
	SystemMessageClassTransfer              = wireconst.SystemMessageClassTransfer
	SystemMessageThirdClassTransfer         = wireconst.SystemMessageThirdClassTransfer
)
