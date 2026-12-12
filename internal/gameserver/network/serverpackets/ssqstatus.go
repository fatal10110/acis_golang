package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSSQStatus is the wire opcode for SSQStatus, one page of the Record
// of Seven Signs.
const OpcodeSSQStatus = opcode.GameServerSSQStatus

// System messages the Record of Seven Signs and the Seven Signs period
// changes show.
const (
	SystemMessageQuestEventPeriod             = wireconst.SystemMessageQuestEventPeriod
	SystemMessageValidationPeriod             = wireconst.SystemMessageValidationPeriod
	SystemMessageInitialPeriod                = wireconst.SystemMessageInitialPeriod
	SystemMessageResultsPeriod                = wireconst.SystemMessageResultsPeriod
	SystemMessageQuestEventPeriodBegun        = wireconst.SystemMessageQuestEventPeriodBegun
	SystemMessageQuestEventPeriodEnded        = wireconst.SystemMessageQuestEventPeriodEnded
	SystemMessageDawnObtainedAvarice          = wireconst.SystemMessageDawnObtainedAvarice
	SystemMessageDawnObtainedGnosis           = wireconst.SystemMessageDawnObtainedGnosis
	SystemMessageDawnObtainedStrife           = wireconst.SystemMessageDawnObtainedStrife
	SystemMessageDuskObtainedAvarice          = wireconst.SystemMessageDuskObtainedAvarice
	SystemMessageDuskObtainedGnosis           = wireconst.SystemMessageDuskObtainedGnosis
	SystemMessageDuskObtainedStrife           = wireconst.SystemMessageDuskObtainedStrife
	SystemMessageSealValidationPeriodBegun    = wireconst.SystemMessageSealValidationPeriodBegun
	SystemMessageSealValidationPeriodEnded    = wireconst.SystemMessageSealValidationPeriodEnded
	SystemMessageDuskWon                      = wireconst.SystemMessageDuskWon
	SystemMessageDawnWon                      = wireconst.SystemMessageDawnWon
	SystemMessageUntilMonday6PM               = wireconst.SystemMessageUntilMonday6PM
	SystemMessageUntilToday6PM                = wireconst.SystemMessageUntilToday6PM
	SystemMessageSealOwned10MoreVoted         = wireconst.SystemMessageSealOwned10MoreVoted
	SystemMessageSealNotOwned35MoreVoted      = wireconst.SystemMessageSealNotOwned35MoreVoted
	SystemMessageSealOwned10LessVoted         = wireconst.SystemMessageSealOwned10LessVoted
	SystemMessageSealNotOwned35LessVoted      = wireconst.SystemMessageSealNotOwned35LessVoted
	SystemMessageCompetitionTieSealNotAwarded = wireconst.SystemMessageCompetitionTieSealNotAwarded
)

// Record of Seven Signs pages.
const (
	SSQPageRecord     = wireconst.SSQPageRecord
	SSQPageFestival   = wireconst.SSQPageFestival
	SSQPageSeals      = wireconst.SSQPageSeals
	SSQPagePrediction = wireconst.SSQPagePrediction
)

// FrameSSQStatus builds page of the Record of Seven Signs r: the calendar,
// the player's sign-up and both cabals' scores (SSQPageRecord), the seals'
// owners and votes (SSQPageSeals) or their predicted owners
// (SSQPagePrediction). Any other page carries only the page number and the
// active period; the festival page is FrameSSQStatusFestival.
func FrameSSQStatus(page byte, r sevensigns.Record) wire.Frame {
	p := layout.SSQStatus{Page: page, Period: byte(r.Period)}
	var seals [len(r.Seals)]layout.SSQSeal
	var predictions [len(r.Seals)]layout.SSQPrediction
	switch page {
	case SSQPageRecord:
		periodMsg, untilMsg := ssqPeriodMessages(r.Period)
		p.Record = layout.SSQRecordPage{
			Cycle:              int32(r.Cycle),
			PeriodMessage:      periodMsg,
			UntilMessage:       untilMsg,
			PlayerCabal:        byte(r.PlayerCabal),
			PlayerSeal:         byte(r.PlayerSeal),
			PlayerStones:       int32(r.PlayerStones),
			PlayerAncientAdena: int32(r.PlayerAncientAdena),
			Dusk:               ssqCabalScore(r.Dusk),
			Dawn:               ssqCabalScore(r.Dawn),
		}
	case SSQPageSeals:
		for i, s := range r.Seals {
			seals[i] = layout.SSQSeal{Seal: byte(s.Seal), Owner: byte(s.Owner), DuskPercent: byte(s.DuskPercent), DawnPercent: byte(s.DawnPercent)}
		}
		p.Seals = seals[:]
	case SSQPagePrediction:
		p.Winner = byte(r.Winner)
		for i, s := range r.Seals {
			predictions[i] = layout.SSQPrediction{Owner: byte(s.Owner), Predicted: byte(s.Predicted), Message: ssqPredictionMessage(s.Prediction)}
		}
		p.Predictions = predictions[:]
	}
	w := newWriter()
	layout.EncodeSSQStatus(w, p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func ssqCabalScore(c sevensigns.CabalStanding) layout.SSQCabalScore {
	return layout.SSQCabalScore{
		StoneProportion: int32(c.StoneProportion),
		FestivalScore:   int32(c.FestivalScore),
		TotalScore:      int32(c.TotalScore),
		Percent:         byte(c.Percent),
	}
}

// ssqPeriodMessages names the active period and when it ends on the
// record's first page.
func ssqPeriodMessages(p sevensigns.Period) (period, until int32) {
	switch p {
	case sevensigns.Recruiting:
		return SystemMessageInitialPeriod, SystemMessageUntilToday6PM
	case sevensigns.Competition:
		return SystemMessageQuestEventPeriod, SystemMessageUntilMonday6PM
	case sevensigns.Results:
		return SystemMessageResultsPeriod, SystemMessageUntilToday6PM
	default:
		return SystemMessageValidationPeriod, SystemMessageUntilMonday6PM
	}
}

func ssqPredictionMessage(p sevensigns.Prediction) uint16 {
	switch p {
	case sevensigns.PredictionOwnedRetained:
		return SystemMessageSealOwned10MoreVoted
	case sevensigns.PredictionOwnedLost:
		return SystemMessageSealOwned10LessVoted
	case sevensigns.PredictionClaimed:
		return SystemMessageSealNotOwned35MoreVoted
	case sevensigns.PredictionNotClaimed:
		return SystemMessageSealNotOwned35LessVoted
	default:
		return SystemMessageCompetitionTieSealNotAwarded
	}
}
