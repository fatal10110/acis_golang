package wireconst

// Monster race track system message ids.
const (
	SystemMessageRaceTicketsAvailable    = 816 // S1 is the race number
	SystemMessageRaceTicketsNowAvailable = 817 // S1 is the race number
	SystemMessageRaceTicketsStopIn       = 818 // S1 is minutes
	SystemMessageRaceTicketSalesClosed   = 819 // no parameter
	SystemMessageRaceBeginsInMinutes     = 820 // S1 is minutes
	SystemMessageRaceBeginsIn30Seconds   = 821 // no parameter
	SystemMessageRaceCountdownInFive     = 822 // no parameter
	SystemMessageRaceBeginsInSeconds     = 823 // S1 is seconds
	SystemMessageRaceStart               = 824
	SystemMessageRaceEnd                 = 825 // S1 is the race number
	SystemMessageRaceFirstPlaceSecond    = 826 // S1 and S2 are lanes
	SystemMessageRaceNoPayoutInfo        = 1044
	SystemMessageRaceTicketsNotAvailable = 1046
)
