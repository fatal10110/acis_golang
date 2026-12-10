package wireconst

// User command system message ids.
const (
	SystemMessageHungryStriderNotMount          = 1008 // no parameter
	SystemMessageStuckTransportInFiveMinutes    = 809  // no parameter
	SystemMessageTimeS1S2InTheDay               = 927  // number, text
	SystemMessageTimeS1S2InTheNight             = 928  // number, text
	SystemMessagePartyInformation               = 1030 // no parameter
	SystemMessageLootingFindersKeepers          = 1031 // no parameter
	SystemMessageNoUnstuckPleaseSendPetition    = 1043 // no parameter
	SystemMessageCannotDismountFromElevation    = 1158 // no parameter
	SystemMessageS1S2Alliance                   = 1200 // two text parameters
	SystemMessageS1NoAllianceExists             = 1202 // text parameter
	SystemMessageNoDismountHere                 = 1385 // no parameter
	SystemMessageClansYouDeclaredWarOn          = 1571 // no parameter
	SystemMessageClansThatHaveDeclaredWarOnYou  = 1572 // no parameter
	SystemMessageYouArentInClanWars             = 1573 // no parameter
	SystemMessageNoClanWarsVsYou                = 1574 // no parameter
	SystemMessageLeftCommandChannel             = 1586 // no parameter
	SystemMessageS1PartyLeftCommandChannel      = 1587 // text parameter
	SystemMessagePartyLeaderS1                  = 1611 // text parameter
	SystemMessageWarList                        = 1612 // no parameter
	SystemMessageOnlyClanLeaderCanIssueCommands = 1966 // no parameter
)
