package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Title system message ids (RequestGiveNickName).
const (
	SystemMessageNotWorkingPleaseTryAgainLater = wireconst.SystemMessageNotWorkingPleaseTryAgainLater // no parameter
	SystemMessageTitleChanged                  = wireconst.SystemMessageTitleChanged                  // no parameter
	SystemMessageClanLvl3NeededToEndowTitle    = wireconst.SystemMessageClanLvl3NeededToEndowTitle    // no parameter
	SystemMessageClanMemberS1TitleChangedToS2  = wireconst.SystemMessageClanMemberS1TitleChangedToS2  // text: the member's name, then the title
)
