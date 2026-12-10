package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Clan dissolution system message ids.
const (
	SystemMessageCannotDissolveSiegeRegistered = wireconst.SystemMessageCannotDissolveSiegeRegistered // no parameter
	SystemMessageClanHasDispersed              = wireconst.SystemMessageClanHasDispersed              // no parameter
	SystemMessageDissolutionInProgress         = wireconst.SystemMessageDissolutionInProgress         // no parameter
	SystemMessageCannotDissolveWhileInWar      = wireconst.SystemMessageCannotDissolveWhileInWar      // no parameter
	SystemMessageCannotDissolveWhileInSiege    = wireconst.SystemMessageCannotDissolveWhileInSiege    // no parameter
	SystemMessageCannotDissolveOwningResidence = wireconst.SystemMessageCannotDissolveOwningResidence // no parameter
	SystemMessageNoRequestsToDisperse          = wireconst.SystemMessageNoRequestsToDisperse          // no parameter
	SystemMessageCannotDisperseClansInAlly     = wireconst.SystemMessageCannotDisperseClansInAlly     // no parameter
)
