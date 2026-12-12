package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SocialAction plays a creature's social animation.
type SocialAction struct {
	ObjectID int32
	ActionID int32
}

// EncodeSocialAction writes a SocialAction payload.
func EncodeSocialAction(w *wire.Writer, p SocialAction) {
	w.WriteUint8(opcode.GameServerSocialAction)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.ActionID)
}

// DecodeSocialAction parses a SocialAction payload.
func DecodeSocialAction(payload []byte) (SocialAction, error) {
	r := newReader("SocialAction", opcode.GameServerSocialAction, payload)
	return decoded(&r, SocialAction{ObjectID: r.ReadInt32(), ActionID: r.ReadInt32()})
}
