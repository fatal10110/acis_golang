package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

const requestMagicSkillUseSize = 4 + 4 + 1

// RequestMagicSkillUse asks the server to cast one known active skill.
type RequestMagicSkillUse struct {
	SkillID      int32
	CtrlPressed  bool
	ShiftPressed bool
}

// DecodeRequestMagicSkillUse parses a raw RequestMagicSkillUse payload
// (opcode byte included).
func DecodeRequestMagicSkillUse(payload []byte) (RequestMagicSkillUse, error) {
	r := newReader(payload)
	if r.Remaining() < requestMagicSkillUseSize {
		return RequestMagicSkillUse{}, fmt.Errorf("clientpackets: RequestMagicSkillUse: need %d bytes, got %d: %w", requestMagicSkillUseSize, r.Remaining(), wire.ErrShortPacket)
	}
	req := RequestMagicSkillUse{
		SkillID:      r.ReadInt32(),
		CtrlPressed:  r.ReadInt32() != 0,
		ShiftPressed: r.ReadUint8() != 0,
	}
	if err := r.Err(); err != nil {
		return RequestMagicSkillUse{}, fmt.Errorf("clientpackets: RequestMagicSkillUse: %w", err)
	}
	return req, nil
}

// EncodeRequestMagicSkillUse writes the payload
// DecodeRequestMagicSkillUse parses.
func EncodeRequestMagicSkillUse(w *wire.Writer, req RequestMagicSkillUse) {
	w.WriteUint8(OpcodeRequestMagicSkillUse)
	writeInt32s(w, req.SkillID, wire.BoolInt32(req.CtrlPressed))
	w.WriteUint8(wire.BoolByte(req.ShiftPressed))
}
