package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages of the community board and its mail.
const (
	SystemMessageOnlyClanLeaderEnabled  = wireconst.SystemMessageOnlyClanLeaderEnabled  // no parameter
	SystemMessageCommunityBoardOffline  = wireconst.SystemMessageCommunityBoardOffline  // no parameter
	SystemMessageNoCommunityBoardInClan = wireconst.SystemMessageNoCommunityBoardInClan // no parameter
	SystemMessageMailboxFull            = wireconst.SystemMessageMailboxFull            // no parameter
	SystemMessageS1BlockedYouCannotMail = wireconst.SystemMessageS1BlockedYouCannotMail // text parameter
	SystemMessageNoMoreMessagesToday    = wireconst.SystemMessageNoMoreMessagesToday    // no parameter
	SystemMessageOnlyFiveRecipients     = wireconst.SystemMessageOnlyFiveRecipients     // no parameter
	SystemMessageSentMail               = wireconst.SystemMessageSentMail               // no parameter
	SystemMessageMessageNotSent         = wireconst.SystemMessageMessageNotSent         // no parameter
	SystemMessageNewMail                = wireconst.SystemMessageNewMail                // no parameter
	SystemMessageCannotMailGMS1         = wireconst.SystemMessageCannotMailGMS1         // text parameter
)

// SoundNewMail is the sound a new mail plays.
const SoundNewMail = "systemmsg_e.1233"
