package wireconst

// Party and command channel system message ids.
const (
	SystemMessageYouInvitedS1ToParty                  = 105
	SystemMessageYouJoinedS1Party                     = 106
	SystemMessageS1JoinedParty                        = 107
	SystemMessageS1LeftParty                          = 108
	SystemMessageYouHaveInvitedTheWrongTarget         = 152
	SystemMessageOnlyLeaderCanInvite                  = 154
	SystemMessagePartyFull                            = 155
	SystemMessageS1IsAlreadyInParty                   = 160
	SystemMessageWaitingForAnotherReply               = 164
	SystemMessageFirstSelectUserToInviteToParty       = 185
	SystemMessageYouLeftParty                         = 200
	SystemMessageS1WasExpelledFromParty               = 201
	SystemMessageHaveBeenExpelledFromParty            = 202
	SystemMessagePartyDispersed                       = 203
	SystemMessageS1HasBecomeAPartyLeader              = 1384
	SystemMessageOnlyPartyLeaderCanTransferRights     = 1399
	SystemMessageYouCannotTransferRightsToYourself    = 1401
	SystemMessageCommandChannelConfirmFromS1          = 1529
	SystemMessageCommandChannelOnlyByLevel5ClanLeader = 1575
	SystemMessageCommandChannelFormed                 = 1580
	SystemMessageCommandChannelDisbanded              = 1581
	SystemMessageJoinedCommandChannel                 = 1582
	SystemMessageDismissedFromCommandChannel          = 1583
	SystemMessageS1PartyDismissedFromCommandChannel   = 1584
	SystemMessageCommandChannelLeaderNowS1            = 1589
	SystemMessageCannotLongerSetupCommandChannel      = 1592
	SystemMessageCannotInviteToCommandChannel         = 1593
	SystemMessageS1AlreadyMemberOfCommandChannel      = 1594
	SystemMessageS1DeclinedChannelInvitation          = 1680
	SystemMessageTargetCantFound                      = 50
)

// LootRule is a party's item distribution rule, as the party invitation and
// the party window number it.
type LootRule int32

// Loot rules.
const (
	LootFindersKeepers LootRule = iota
	LootRandom
	LootRandomIncludingSpoil
	LootByTurn
	LootByTurnIncludingSpoil
)
