package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// ConfirmDlg is a yes-or-no dialog: the message the client shows, the values
// its text names, a countdown and the id the client's answer echoes back.
//
// A dialog with no parameter carries Time and RequesterID whatever they hold.
// One with parameters leaves each out when zero and does not say which it
// carries, so a lone trailing value reads as Time: a RequesterID sent without
// a Time comes back as one. No sender writes that.
type ConfirmDlg struct {
	ID int32
	// Params are text and zone-name parameters; no dialog carries another
	// type.
	Params []SystemMessageParam
	// Time is the client's countdown in milliseconds, zero for none.
	Time int32
	// RequesterID is the object id of who asks, zero for none.
	RequesterID int32
}

// EncodeConfirmDlg writes a ConfirmDlg payload.
func EncodeConfirmDlg(w *wire.Writer, p ConfirmDlg) {
	w.WriteUint8(opcode.GameServerConfirmDlg)
	w.WriteInt32(p.ID)
	w.WriteInt32(int32(len(p.Params)))
	if len(p.Params) == 0 {
		w.WriteInt32(p.Time)
		w.WriteInt32(p.RequesterID)
		return
	}
	for i := range p.Params {
		param := &p.Params[i]
		w.WriteInt32(param.Type)
		switch param.Type {
		case wireconst.SystemMessageParamText:
			w.WriteString(param.Text)
		case wireconst.SystemMessageParamZoneName:
			w.WriteInt32(param.X)
			w.WriteInt32(param.Y)
			w.WriteInt32(param.Z)
		}
	}
	if p.Time != 0 {
		w.WriteInt32(p.Time)
	}
	if p.RequesterID != 0 {
		w.WriteInt32(p.RequesterID)
	}
}

// DecodeConfirmDlg parses a ConfirmDlg payload.
func DecodeConfirmDlg(payload []byte) (ConfirmDlg, error) {
	r := newReader("ConfirmDlg", opcode.GameServerConfirmDlg, payload)
	p := ConfirmDlg{ID: r.ReadInt32()}
	n := r.count(systemMessageParamMinSize)
	if n == 0 {
		p.Time = r.ReadInt32()
		p.RequesterID = r.ReadInt32()
		return decoded(&r, p)
	}
	p.Params = make([]SystemMessageParam, n)
	for i := range p.Params {
		param := &p.Params[i]
		param.Type = r.ReadInt32()
		switch param.Type {
		case wireconst.SystemMessageParamText:
			param.Text = r.ReadString()
		case wireconst.SystemMessageParamZoneName:
			param.X = r.ReadInt32()
			param.Y = r.ReadInt32()
			param.Z = r.ReadInt32()
		default:
			r.fail("parameter %d has type %d, which no dialog carries", i, param.Type)
		}
	}
	p.Time = r.trailing()
	p.RequesterID = r.trailing()
	return decoded(&r, p)
}

// trailing reads an int32 the layout puts at its end and leaves out when
// zero. It is zero when the payload has ended.
func (r *reader) trailing() int32 {
	if r.Err() != nil || r.Remaining() == 0 {
		return 0
	}
	v := r.ReadInt32()
	if r.Err() == nil && v == 0 {
		r.fail("trailing field holds 0, which is left out")
	}
	return v
}
