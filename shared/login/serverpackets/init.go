package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeInit is the wire opcode for Init, the first packet the server sends
// after a client connects.
const OpcodeInit = opcode.LoginServerInit

// protocolVersion is the Interlude client protocol revision Init advertises.
const protocolVersion = 0x0000c621

const (
	modulusSize     = 128
	gameGuardSize   = 16
	blowfishKeySize = 16
	initSize        = 1 + 4 + 4 + modulusSize + gameGuardSize + blowfishKeySize + 1
)

// gameGuardPlaceholder is sent in place of a real GameGuard seed; the login
// server never issues one.
var gameGuardPlaceholder [gameGuardSize]byte

// Init opens a login session.
type Init struct {
	SessionID int32
	// ScrambledModulus is the session's 128-byte RSA modulus, scrambled.
	ScrambledModulus []byte
	// BlowfishKey is the 16-byte key of every later packet.
	BlowfishKey []byte
}

// EncodeInit appends the Init payload to w: the session id, protocol revision,
// the session's scrambled RSA modulus, a GameGuard placeholder, and the
// session's Blowfish key.
func EncodeInit(w *wire.Writer, v Init) {
	w.WriteUint8(OpcodeInit)
	w.WriteInt32(v.SessionID)
	w.WriteInt32(protocolVersion)
	w.WriteBytes(v.ScrambledModulus)
	w.WriteBytes(gameGuardPlaceholder[:])
	w.WriteBytes(v.BlowfishKey)
	w.WriteUint8(0x00)
}

// DecodeInit reads an Init payload.
func DecodeInit(payload []byte) (Init, error) {
	r := newReader("Init", OpcodeInit, payload)
	var p Init
	p.SessionID = r.ReadInt32()
	r.fixed(protocolVersion)
	p.ScrambledModulus = r.ReadBytes(modulusSize)
	r.zeros(gameGuardSize)
	p.BlowfishKey = r.ReadBytes(blowfishKeySize)
	r.zeros(1)
	return decoded(&r, p)
}
