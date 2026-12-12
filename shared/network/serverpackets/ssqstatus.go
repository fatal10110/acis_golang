package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Seal-ownership thresholds the record's seals page states, in percent.
const (
	ssqRetainPercent = 10
	ssqClaimPercent  = 35
)

// The wire sizes of one row of the record's seals and prediction pages.
const (
	ssqSealSize       = 4
	ssqPredictionSize = 6
)

// SSQCabalScore is one cabal's standing on the record's first page.
type SSQCabalScore struct {
	StoneProportion int32
	FestivalScore   int32
	TotalScore      int32
	Percent         uint8
}

// SSQRecordPage is the record's first page: the calendar, the player's
// sign-up and both cabals' scores. The two messages are system message ids
// naming the active period and when it ends.
type SSQRecordPage struct {
	Cycle              int32
	PeriodMessage      int32
	UntilMessage       int32
	PlayerCabal        uint8
	PlayerSeal         uint8
	PlayerStones       int32
	PlayerAncientAdena int32
	Dusk, Dawn         SSQCabalScore
}

// SSQSeal is one seal's owner and votes on the record's seals page.
type SSQSeal struct {
	Seal, Owner              uint8
	DuskPercent, DawnPercent uint8
}

// SSQPrediction is one seal's owner on the record's prediction page: the
// cabal that owns it, the one that would and the system message saying why.
type SSQPrediction struct {
	Owner, Predicted uint8
	Message          uint16
}

// SSQStatus is one page of the Record of Seven Signs other than the festival
// one, which is SSQStatusFestival. Page picks the fields the wire carries:
// Record for wireconst.SSQPageRecord, Seals for SSQPageSeals, Winner and
// Predictions for SSQPagePrediction, and nothing for any other page.
type SSQStatus struct {
	Page, Period uint8
	Record       SSQRecordPage
	Seals        []SSQSeal
	Winner       uint8
	Predictions  []SSQPrediction
}

// EncodeSSQStatus writes an SSQStatus payload.
func EncodeSSQStatus(w *wire.Writer, p SSQStatus) {
	w.WriteUint8(opcode.GameServerSSQStatus)
	w.WriteUint8(p.Page)
	w.WriteUint8(p.Period)
	switch p.Page {
	case wireconst.SSQPageRecord:
		rec := &p.Record
		w.WriteInt32(rec.Cycle)
		w.WriteInt32(rec.PeriodMessage)
		w.WriteInt32(rec.UntilMessage)
		w.WriteUint8(rec.PlayerCabal)
		w.WriteUint8(rec.PlayerSeal)
		w.WriteInt32(rec.PlayerStones)
		w.WriteInt32(rec.PlayerAncientAdena)
		writeSSQCabalScore(w, rec.Dusk)
		writeSSQCabalScore(w, rec.Dawn)
	case wireconst.SSQPageSeals:
		w.WriteUint8(ssqRetainPercent)
		w.WriteUint8(ssqClaimPercent)
		w.WriteUint8(uint8(len(p.Seals)))
		for _, s := range p.Seals {
			w.WriteUint8(s.Seal)
			w.WriteUint8(s.Owner)
			w.WriteUint8(s.DuskPercent)
			w.WriteUint8(s.DawnPercent)
		}
	case wireconst.SSQPagePrediction:
		w.WriteUint8(p.Winner)
		w.WriteUint8(uint8(len(p.Predictions)))
		for _, s := range p.Predictions {
			w.WriteUint8(s.Owner)
			w.WriteUint8(s.Predicted)
			w.WriteUint16(s.Message)
			w.WriteUint16(0)
		}
	}
}

func writeSSQCabalScore(w *wire.Writer, s SSQCabalScore) {
	w.WriteInt32(s.StoneProportion)
	w.WriteInt32(s.FestivalScore)
	w.WriteInt32(s.TotalScore)
	w.WriteUint8(s.Percent)
}

func (r *reader) ssqCabalScore() SSQCabalScore {
	return SSQCabalScore{StoneProportion: r.ReadInt32(), FestivalScore: r.ReadInt32(), TotalScore: r.ReadInt32(), Percent: r.ReadUint8()}
}

// DecodeSSQStatus parses an SSQStatus payload of any page but the festival
// one.
func DecodeSSQStatus(payload []byte) (SSQStatus, error) {
	r := newReader("SSQStatus", opcode.GameServerSSQStatus, payload)
	p := SSQStatus{Page: r.ReadUint8(), Period: r.ReadUint8()}
	switch p.Page {
	case wireconst.SSQPageRecord:
		p.Record = SSQRecordPage{
			Cycle: r.ReadInt32(), PeriodMessage: r.ReadInt32(), UntilMessage: r.ReadInt32(),
			PlayerCabal: r.ReadUint8(), PlayerSeal: r.ReadUint8(),
			PlayerStones: r.ReadInt32(), PlayerAncientAdena: r.ReadInt32(),
			Dusk: r.ssqCabalScore(), Dawn: r.ssqCabalScore(),
		}
	case wireconst.SSQPageSeals:
		r.fixedByte(ssqRetainPercent)
		r.fixedByte(ssqClaimPercent)
		if n := r.count8(ssqSealSize); n > 0 {
			p.Seals = make([]SSQSeal, n)
			for i := range p.Seals {
				p.Seals[i] = SSQSeal{Seal: r.ReadUint8(), Owner: r.ReadUint8(), DuskPercent: r.ReadUint8(), DawnPercent: r.ReadUint8()}
			}
		}
	case wireconst.SSQPagePrediction:
		p.Winner = r.ReadUint8()
		if n := r.count8(ssqPredictionSize); n > 0 {
			p.Predictions = make([]SSQPrediction, n)
			for i := range p.Predictions {
				p.Predictions[i] = SSQPrediction{Owner: r.ReadUint8(), Predicted: r.ReadUint8(), Message: r.ReadUint16()}
				r.fixed16(0)
			}
		}
	}
	return decoded(&r, p)
}
