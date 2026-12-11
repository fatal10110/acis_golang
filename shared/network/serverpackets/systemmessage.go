package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SystemMessageParam is one typed SystemMessage parameter: Text for a text
// parameter, Value for the others.
type SystemMessageParam struct {
	Type  int32
	Text  string
	Value int32
	// Level is a skill-name parameter's skill level; Value is its skill id.
	Level int32
	// X, Y and Z are a zone-name parameter's point.
	X, Y, Z int32
}

// systemMessageParamMinSize is the smallest wire size of a parameter: the
// type and an empty text.
const systemMessageParamMinSize = 6

// SystemMessage is a client message by id with the values its text names.
type SystemMessage struct {
	ID     int32
	Params []SystemMessageParam
}

// EncodeSystemMessage writes a SystemMessage payload. A parameter of a type
// other than text, zone name or skill name carries its Value alone.
func EncodeSystemMessage(w *wire.Writer, p SystemMessage) {
	w.WriteUint8(opcode.GameServerSystemMessage)
	w.WriteInt32(p.ID)
	w.WriteInt32(int32(len(p.Params)))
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
		case wireconst.SystemMessageParamSkillName:
			w.WriteInt32(param.Value)
			w.WriteInt32(param.Level)
		default:
			w.WriteInt32(param.Value)
		}
	}
}

// DecodeSystemMessage parses a SystemMessage payload.
func DecodeSystemMessage(payload []byte) (SystemMessage, error) {
	r := newReader("SystemMessage", opcode.GameServerSystemMessage, payload)
	p := SystemMessage{ID: r.ReadInt32()}
	if n := r.count(systemMessageParamMinSize); n > 0 {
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
			case wireconst.SystemMessageParamSkillName:
				param.Value = r.ReadInt32()
				param.Level = r.ReadInt32()
			default:
				param.Value = r.ReadInt32()
			}
		}
	}
	return decoded(&r, p)
}
