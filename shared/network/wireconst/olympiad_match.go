package wireconst

// Olympiad modes ExOlympiadMode switches the receiver's client to.
const (
	OlympiadModeNone  = 0
	OlympiadModeSide1 = 1
	OlympiadModeSide2 = 2
	// OlympiadModeObserver is a stadium's spectator.
	OlympiadModeObserver = 3
)

// Olympiad match system message ids.
const (
	SystemMessageEnterOlympiadStadiumInS1Seconds = 1492 // number: seconds
	SystemMessageOlympiadOpponentEndedTheGame    = 1493 // no parameter
	SystemMessageOlympiadOpponentUnfit           = 1494 // no parameter
	SystemMessageOlympiadGameStartsInS1Seconds   = 1495 // number: seconds
	SystemMessageOlympiadStartsTheGame           = 1496 // no parameter
	SystemMessageS1HasWonTheGame                 = 1497 // text: the winner
	SystemMessageOlympiadGameEndedInATie         = 1498 // no parameter
	SystemMessageMovedToTownInS1Seconds          = 1499 // number: seconds
	SystemMessageS1HasGainedS2OlympiadPoints     = 1657 // text then number
	SystemMessageS1HasLostS2OlympiadPoints       = 1658 // text then number
	SystemMessageSubJobCannotJoinOlympiad        = 1692 // no parameter
	SystemMessageWaitingListCannotWatchGame      = 1693 // no parameter
	SystemMessageCannotJoinOlympiadWhileDead     = 1858 // no parameter
	SystemMessageEnteredCombatZone               = 283  // no parameter
	SystemMessageLeftCombatZone                  = 284  // no parameter
)
