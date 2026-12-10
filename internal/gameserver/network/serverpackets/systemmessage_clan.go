package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Clan system message ids.
const (
	SystemMessageS1DoesNotExist                     = wireconst.SystemMessageS1DoesNotExist                     // text parameter
	SystemMessageCannotInviteYourself               = wireconst.SystemMessageCannotInviteYourself               // no parameter
	SystemMessageS1AlreadyExists                    = wireconst.SystemMessageS1AlreadyExists                    // text parameter
	SystemMessageS1WorkingWithAnotherClan           = wireconst.SystemMessageS1WorkingWithAnotherClan           // text parameter
	SystemMessageS1HasInvitedYouToJoinTheClanS2     = wireconst.SystemMessageS1HasInvitedYouToJoinTheClanS2     // two text parameters
	SystemMessageInvitedUserNotOnline               = wireconst.SystemMessageInvitedUserNotOnline               // no parameter
	SystemMessageClanCreated                        = wireconst.SystemMessageClanCreated                        // no parameter
	SystemMessageFailedToCreateClan                 = wireconst.SystemMessageFailedToCreateClan                 // no parameter
	SystemMessageClanMemberS1Expelled               = wireconst.SystemMessageClanMemberS1Expelled               // text parameter
	SystemMessageEnteredTheClan                     = wireconst.SystemMessageEnteredTheClan                     // no parameter
	SystemMessageYouHaveWithdrawnFromClan           = wireconst.SystemMessageYouHaveWithdrawnFromClan           // no parameter
	SystemMessageClanMembershipTerminated           = wireconst.SystemMessageClanMembershipTerminated           // no parameter
	SystemMessageS1HasJoinedClan                    = wireconst.SystemMessageS1HasJoinedClan                    // text parameter
	SystemMessageS1HasWithdrawnFromTheClan          = wireconst.SystemMessageS1HasWithdrawnFromTheClan          // text parameter
	SystemMessageS1DidNotRespondToClanInvitation    = wireconst.SystemMessageS1DidNotRespondToClanInvitation    // text parameter
	SystemMessageYouDidNotRespondToS1ClanInvitation = wireconst.SystemMessageYouDidNotRespondToS1ClanInvitation // text parameter
	SystemMessageNotMeetCriteriaToCreateClan        = wireconst.SystemMessageNotMeetCriteriaToCreateClan        // no parameter
	SystemMessageMustWaitBeforeCreatingClan         = wireconst.SystemMessageMustWaitBeforeCreatingClan         // no parameter
	SystemMessageMustWaitBeforeAcceptingNewMember   = wireconst.SystemMessageMustWaitBeforeAcceptingNewMember   // no parameter
	SystemMessageMustWaitBeforeJoiningAnotherClan   = wireconst.SystemMessageMustWaitBeforeJoiningAnotherClan   // no parameter
	SystemMessageSubclanIsFull                      = wireconst.SystemMessageSubclanIsFull                      // no parameter
	SystemMessageClanLeaderCannotWithdraw           = wireconst.SystemMessageClanLeaderCannotWithdraw           // no parameter
	SystemMessageClanNameInvalid                    = wireconst.SystemMessageClanNameInvalid                    // no parameter
	SystemMessageClanNameLengthIncorrect            = wireconst.SystemMessageClanNameLengthIncorrect            // no parameter
	SystemMessageCannotDismissYourself              = wireconst.SystemMessageCannotDismissYourself              // no parameter
	SystemMessageClanLevelIncreased                 = wireconst.SystemMessageClanLevelIncreased                 // no parameter
	SystemMessageClanMemberS1LoggedIn               = wireconst.SystemMessageClanMemberS1LoggedIn               // text parameter
	SystemMessageSucceededInExpellingClanMember     = wireconst.SystemMessageSucceededInExpellingClanMember     // no parameter
	SystemMessageCannotRiseLevelWhileDissolving     = wireconst.SystemMessageCannotRiseLevelWhileDissolving     // no parameter
	SystemMessageS1MustWaitBeforeJoiningAnotherClan = wireconst.SystemMessageS1MustWaitBeforeJoiningAnotherClan // text parameter
	SystemMessageCannotLeaveDuringCombat            = wireconst.SystemMessageCannotLeaveDuringCombat            // no parameter
	SystemMessageClanMemberCannotBeDismissedCombat  = wireconst.SystemMessageClanMemberCannotBeDismissedCombat  // no parameter
	SystemMessageClanMemberS1PrivilegeChangedToS2   = wireconst.SystemMessageClanMemberS1PrivilegeChangedToS2   // text then number parameter
	SystemMessageClanCanAccumulateReputation        = wireconst.SystemMessageClanCanAccumulateReputation        // no parameter
	SystemMessageS1DeductedFromClanRep              = wireconst.SystemMessageS1DeductedFromClanRep              // number parameter
	SystemMessageClanSkillS1Added                   = wireconst.SystemMessageClanSkillS1Added                   // skill name parameter
	SystemMessageReputationLowClanSkillsDeactivated = wireconst.SystemMessageReputationLowClanSkillsDeactivated // no parameter
	SystemMessageFailedToIncreaseClanLevel          = wireconst.SystemMessageFailedToIncreaseClanLevel          // no parameter
	SystemMessageS1ClanIsFull                       = wireconst.SystemMessageS1ClanIsFull                       // text parameter
	SystemMessageAcquireSkillFailedBadClanRepScore  = wireconst.SystemMessageAcquireSkillFailedBadClanRepScore  // no parameter
	SystemMessageClanSkillsActivatedReputation      = wireconst.SystemMessageClanSkillsActivatedReputation      // no parameter
	SystemMessageCourtMagicianCreatedPortal         = wireconst.SystemMessageCourtMagicianCreatedPortal         // no parameter
)
