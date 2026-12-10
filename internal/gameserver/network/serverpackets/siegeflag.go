package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Siege headquarters system message ids.
const (
	SystemMessageBaseUnderAttack        = wireconst.SystemMessageBaseUnderAttack        // no parameter
	SystemMessageNotAnotherHeadquarters = wireconst.SystemMessageNotAnotherHeadquarters // no parameter
	SystemMessageNotSetUpBaseHere       = wireconst.SystemMessageNotSetUpBaseHere       // no parameter
	SystemMessageHeadquartersTooClose   = wireconst.SystemMessageHeadquartersTooClose   // no parameter
)
