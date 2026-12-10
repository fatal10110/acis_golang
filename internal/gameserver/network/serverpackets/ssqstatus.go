package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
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

// Seal-ownership thresholds the record's third page states, in percent.
const (
	ssqRetainPercent = 10
	ssqClaimPercent  = 35
)

func newSSQStatusWriter(page, period byte) *wire.Writer {
	w := newFrameWriter(OpcodeSSQStatus)
	w.WriteUint8(page)
	w.WriteUint8(period)
	return w
}

// FrameSSQStatus builds page of the Record of Seven Signs r: the calendar,
// the player's sign-up and both cabals' scores (SSQPageRecord), the seals'
// owners and votes (SSQPageSeals) or their predicted owners
// (SSQPagePrediction). Any other page carries only the page number and the
// active period; the festival page is FrameSSQStatusFestival.
func FrameSSQStatus(page byte, r sevensigns.Record) wire.Frame {
	w := newSSQStatusWriter(page, byte(r.Period))
	switch page {
	case SSQPageRecord:
		periodMsg, untilMsg := ssqPeriodMessages(r.Period)
		w.WriteInt32(int32(r.Cycle))
		w.WriteInt32(periodMsg)
		w.WriteInt32(untilMsg)
		w.WriteUint8(byte(r.PlayerCabal))
		w.WriteUint8(byte(r.PlayerSeal))
		w.WriteInt32(int32(r.PlayerStones))
		w.WriteInt32(int32(r.PlayerAncientAdena))
		for _, c := range [...]sevensigns.CabalStanding{r.Dusk, r.Dawn} {
			w.WriteInt32(int32(c.StoneProportion))
			w.WriteInt32(int32(c.FestivalScore))
			w.WriteInt32(int32(c.TotalScore))
			w.WriteUint8(byte(c.Percent))
		}
	case SSQPageSeals:
		w.WriteUint8(ssqRetainPercent)
		w.WriteUint8(ssqClaimPercent)
		w.WriteUint8(byte(len(r.Seals)))
		for _, s := range r.Seals {
			w.WriteUint8(byte(s.Seal))
			w.WriteUint8(byte(s.Owner))
			w.WriteUint8(byte(s.DuskPercent))
			w.WriteUint8(byte(s.DawnPercent))
		}
	case SSQPagePrediction:
		w.WriteUint8(byte(r.Winner))
		w.WriteUint8(byte(len(r.Seals)))
		for _, s := range r.Seals {
			w.WriteUint8(byte(s.Owner))
			w.WriteUint8(byte(s.Predicted))
			w.WriteUint16(ssqPredictionMessage(s.Prediction))
			w.WriteUint16(0)
		}
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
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
