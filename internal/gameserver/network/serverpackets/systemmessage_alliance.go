package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Alliance system message ids.
const (
	SystemMessageS1IsNotAClanLeader               = wireconst.SystemMessageS1IsNotAClanLeader               // text: the player's name
	SystemMessageTargetMustBeInClan               = wireconst.SystemMessageTargetMustBeInClan               // no parameter
	SystemMessageFeatureOnlyForAllianceLeader     = wireconst.SystemMessageFeatureOnlyForAllianceLeader     // no parameter
	SystemMessageNoCurrentAlliances               = wireconst.SystemMessageNoCurrentAlliances               // no parameter
	SystemMessageYouHaveExceededTheLimit          = wireconst.SystemMessageYouHaveExceededTheLimit          // no parameter
	SystemMessageCantInviteClanWithin1Day         = wireconst.SystemMessageCantInviteClanWithin1Day         // no parameter
	SystemMessageCantEnterAllianceWithin1Day      = wireconst.SystemMessageCantEnterAllianceWithin1Day      // no parameter
	SystemMessageMayNotAllyClanBattle             = wireconst.SystemMessageMayNotAllyClanBattle             // no parameter
	SystemMessageOnlyClanLeaderWithdrawAlly       = wireconst.SystemMessageOnlyClanLeaderWithdrawAlly       // no parameter
	SystemMessageAllianceLeaderCantWithdraw       = wireconst.SystemMessageAllianceLeaderCantWithdraw       // no parameter
	SystemMessageDifferentAlliance                = wireconst.SystemMessageDifferentAlliance                // no parameter
	SystemMessageClanDoesntExist                  = wireconst.SystemMessageClanDoesntExist                  // no parameter
	SystemMessageNoResponseToAllyInvitation       = wireconst.SystemMessageNoResponseToAllyInvitation       // no parameter
	SystemMessageYouDidNotRespondToAllyInvitation = wireconst.SystemMessageYouDidNotRespondToAllyInvitation // no parameter
	SystemMessageAllianceInfoHead                 = wireconst.SystemMessageAllianceInfoHead                 // no parameter
	SystemMessageAllianceNameS1                   = wireconst.SystemMessageAllianceNameS1                   // text: the alliance's name
	SystemMessageConnectionS1TotalS2              = wireconst.SystemMessageConnectionS1TotalS2              // numbers: online, total
	SystemMessageAllianceLeaderS2OfS1             = wireconst.SystemMessageAllianceLeaderS2OfS1             // text: the leading clan, its leader
	SystemMessageAllianceClanTotalS1              = wireconst.SystemMessageAllianceClanTotalS1              // number: clans
	SystemMessageClanInfoHead                     = wireconst.SystemMessageClanInfoHead                     // no parameter
	SystemMessageClanInfoNameS1                   = wireconst.SystemMessageClanInfoNameS1                   // text: the clan's name
	SystemMessageClanInfoLeaderS1                 = wireconst.SystemMessageClanInfoLeaderS1                 // text: the clan leader's name
	SystemMessageClanInfoLevelS1                  = wireconst.SystemMessageClanInfoLevelS1                  // number: the clan's level
	SystemMessageClanInfoSeparator                = wireconst.SystemMessageClanInfoSeparator                // no parameter
	SystemMessageClanInfoFoot                     = wireconst.SystemMessageClanInfoFoot                     // no parameter
	SystemMessageAlreadyJoinedAlliance            = wireconst.SystemMessageAlreadyJoinedAlliance            // no parameter
	SystemMessageOnlyClanLeaderCreateAlliance     = wireconst.SystemMessageOnlyClanLeaderCreateAlliance     // no parameter
	SystemMessageCantCreateAlliance10DaysDissolve = wireconst.SystemMessageCantCreateAlliance10DaysDissolve // no parameter
	SystemMessageIncorrectAllianceName            = wireconst.SystemMessageIncorrectAllianceName            // no parameter
	SystemMessageIncorrectAllianceNameLength      = wireconst.SystemMessageIncorrectAllianceNameLength      // no parameter
	SystemMessageAllianceAlreadyExists            = wireconst.SystemMessageAllianceAlreadyExists            // no parameter
	SystemMessageYouAcceptedAlliance              = wireconst.SystemMessageYouAcceptedAlliance              // no parameter
	SystemMessageYouHaveWithdrawnFromAlliance     = wireconst.SystemMessageYouHaveWithdrawnFromAlliance     // no parameter
	SystemMessageYouHaveExpelledAClan             = wireconst.SystemMessageYouHaveExpelledAClan             // no parameter
	SystemMessageAllianceDissolved                = wireconst.SystemMessageAllianceDissolved                // no parameter
	SystemMessageS2AllianceLeaderOfS1Requested    = wireconst.SystemMessageS2AllianceLeaderOfS1Requested    // text: the alliance's name, the inviter's name
	SystemMessageCreateAllyClanLevel5Needed       = wireconst.SystemMessageCreateAllyClanLevel5Needed       // no parameter
	SystemMessageCannotCreateAllyWhileDissolving  = wireconst.SystemMessageCannotCreateAllyWhileDissolving  // no parameter
	SystemMessageS1ClanAlreadyMemberOfS2Alliance  = wireconst.SystemMessageS1ClanAlreadyMemberOfS2Alliance  // text: the clan's name, its alliance's name
	SystemMessageNoAllyCreationInSiege            = wireconst.SystemMessageNoAllyCreationInSiege            // no parameter
	SystemMessageCannotDissolveAllyInSiege        = wireconst.SystemMessageCannotDissolveAllyInSiege        // no parameter
	SystemMessageOpposingClanInSiege              = wireconst.SystemMessageOpposingClanInSiege              // no parameter
	SystemMessageS1CantEnterAllianceWithin1Day    = wireconst.SystemMessageS1CantEnterAllianceWithin1Day    // text: the clan's name
)
