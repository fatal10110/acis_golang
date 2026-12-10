package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Clan war and sub-unit system message ids.
const (
	SystemMessageYouHaveSurrenderedToS1Clan     = wireconst.SystemMessageYouHaveSurrenderedToS1Clan     // text parameter
	SystemMessageWarProclamationRefused         = wireconst.SystemMessageWarProclamationRefused         // no parameter
	SystemMessageAlreadyAtWarWithS1Wait5Days    = wireconst.SystemMessageAlreadyAtWarWithS1Wait5Days    // text parameter
	SystemMessageNotInvolvedInWar               = wireconst.SystemMessageNotInvolvedInWar               // no parameter
	SystemMessageClanS1DeclaredWar              = wireconst.SystemMessageClanS1DeclaredWar              // text parameter
	SystemMessageWarDeclaredAgainstS1           = wireconst.SystemMessageWarDeclaredAgainstS1           // text parameter
	SystemMessageS1ClanCannotDeclareWarTooWeak  = wireconst.SystemMessageS1ClanCannotDeclareWarTooWeak  // text parameter
	SystemMessageWarNeedsLevel3Or15Members      = wireconst.SystemMessageWarNeedsLevel3Or15Members      // no parameter
	SystemMessageWarClanDoesNotExist            = wireconst.SystemMessageWarClanDoesNotExist            // no parameter
	SystemMessageClanS1DecidedToStopWar         = wireconst.SystemMessageClanS1DecidedToStopWar         // text parameter
	SystemMessageWarAgainstS1Stopped            = wireconst.SystemMessageWarAgainstS1Stopped            // text parameter
	SystemMessageWarAgainstAlliedClan           = wireconst.SystemMessageWarAgainstAlliedClan           // no parameter
	SystemMessageTooManyClanWars                = wireconst.SystemMessageTooManyClanWars                // no parameter
	SystemMessageWarAlreadyDeclared             = wireconst.SystemMessageWarAlreadyDeclared             // no parameter
	SystemMessageCannotDeclareAgainstOwnClan    = wireconst.SystemMessageCannotDeclareAgainstOwnClan    // no parameter
	SystemMessageCannotStopWarInCombat          = wireconst.SystemMessageCannotStopWarInCombat          // no parameter
	SystemMessageNoWarAgainstDissolvingClan     = wireconst.SystemMessageNoWarAgainstDissolvingClan     // no parameter
	SystemMessageNotMeetCriteriaForAcademy      = wireconst.SystemMessageNotMeetCriteriaForAcademy      // no parameter
	SystemMessageAcademyRequirements            = wireconst.SystemMessageAcademyRequirements            // no parameter
	SystemMessageS1NotMeetAcademyRequirements   = wireconst.SystemMessageS1NotMeetAcademyRequirements   // text parameter
	SystemMessageClanAlreadyHasAcademy          = wireconst.SystemMessageClanAlreadyHasAcademy          // no parameter
	SystemMessageS1ClanAcademyCreated           = wireconst.SystemMessageS1ClanAcademyCreated           // text parameter
	SystemMessageClanMemberGraduatedFromAcademy = wireconst.SystemMessageClanMemberGraduatedFromAcademy // text then number parameter
	SystemMessageAcademyMembershipTerminated    = wireconst.SystemMessageAcademyMembershipTerminated    // no parameter
	SystemMessageS2DesignatedApprenticeOfS1     = wireconst.SystemMessageS2DesignatedApprenticeOfS1     // two text parameters
	SystemMessageYourApprenticeS1HasLoggedIn    = wireconst.SystemMessageYourApprenticeS1HasLoggedIn    // text parameter
	SystemMessageYourSponsorS1HasLoggedIn       = wireconst.SystemMessageYourSponsorS1HasLoggedIn       // text parameter
	SystemMessageNoRightToDismissApprentice     = wireconst.SystemMessageNoRightToDismissApprentice     // no parameter
	SystemMessageS2ApprenticeOfS1Removed        = wireconst.SystemMessageS2ApprenticeOfS1Removed        // two text parameters
	SystemMessageNotMeetCriteriaForMilitaryUnit = wireconst.SystemMessageNotMeetCriteriaForMilitaryUnit // no parameter
	SystemMessageS1SelectedAsCaptainOfS2        = wireconst.SystemMessageS1SelectedAsCaptainOfS2        // two text parameters
	SystemMessageKnightsOfS1Created             = wireconst.SystemMessageKnightsOfS1Created             // text parameter
	SystemMessageRoyalGuardOfS1Created          = wireconst.SystemMessageRoyalGuardOfS1Created          // text parameter
	SystemMessageKnightCaptainCannotBeAppointed = wireconst.SystemMessageKnightCaptainCannotBeAppointed // no parameter
	SystemMessageRoyalCaptainCannotBeAppointed  = wireconst.SystemMessageRoyalCaptainCannotBeAppointed  // no parameter
	SystemMessageMilitaryUnitNameTaken          = wireconst.SystemMessageMilitaryUnitNameTaken          // no parameter
)
