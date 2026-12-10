package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Clan crest system message ids; none takes a parameter.
const (
	SystemMessageClanLevel3NeededToSetCrest       = wireconst.SystemMessageClanLevel3NeededToSetCrest
	SystemMessageCannotSetCrestWhileDissolving    = wireconst.SystemMessageCannotSetCrestWhileDissolving
	SystemMessageClanEmblemSuccessfullyRegistered = wireconst.SystemMessageClanEmblemSuccessfullyRegistered
	SystemMessageClanCrestHasBeenDeleted          = wireconst.SystemMessageClanCrestHasBeenDeleted
)
