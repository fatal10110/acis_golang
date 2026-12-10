package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeVersionCheck is the wire opcode for VersionCheck, the first packet
// this server sends after a client connects: cleartext, since it carries
// the connection's XOR cipher key itself, arming encryption for every
// packet after it in both directions.
const OpcodeVersionCheck = opcode.GameServerVersionCheck

// versionCheckKeySize is the random half of the XOR cipher key VersionCheck
// carries. The client appends the fixed static half itself.
const versionCheckKeySize = 8

// FrameVersionCheck builds the VersionCheck packet as an owned frame,
// carrying the random half of key to the client. key must contain at least
// versionCheckKeySize bytes.
func FrameVersionCheck(key []byte, cipherEnabled bool) wire.Frame {
	w := newFrameWriter(OpcodeVersionCheck)
	w.WriteUint8(0x01)
	w.WriteBytes(key[:versionCheckKeySize])
	if cipherEnabled {
		w.WriteInt32(1)
	} else {
		w.WriteInt32(0)
	}
	w.WriteInt32(1)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
