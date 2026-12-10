package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// Lottery system message ids.
const (
	SystemMessageLotteryTicketSalesTempSuspended               = wireconst.SystemMessageLotteryTicketSalesTempSuspended               // no parameter
	SystemMessageNoLotteryTicketsAvailable                     = wireconst.SystemMessageNoLotteryTicketsAvailable                     // no parameter
	SystemMessageNoLotteryTicketsCurrentSold                   = wireconst.SystemMessageNoLotteryTicketsCurrentSold                   // no parameter
	SystemMessageAmountForWinnerS1IsS2AdenaWeHaveS3PrizeWinner = wireconst.SystemMessageAmountForWinnerS1IsS2AdenaWeHaveS3PrizeWinner // numbers: round, jackpot, first-place winners
	SystemMessageAmountForLotteryS1IsS2AdenaNoWinner           = wireconst.SystemMessageAmountForLotteryS1IsS2AdenaNoWinner           // numbers: round, jackpot
)
