package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Subclass system messages (no parameter).
const (
	SystemMessageAddNewSubclass                   = wireconst.SystemMessageAddNewSubclass
	SystemMessageSubclassTransferCompleted        = wireconst.SystemMessageSubclassTransferCompleted
	SystemMessageSubclassNoChangeWhileSkillInUse  = wireconst.SystemMessageSubclassNoChangeWhileSkillInUse
	SystemMessageNotSubclassWhileOverweight       = wireconst.SystemMessageNotSubclassWhileOverweight
	SystemMessageCantSubclassWithSummonedServitor = wireconst.SystemMessageCantSubclassWithSummonedServitor
)
