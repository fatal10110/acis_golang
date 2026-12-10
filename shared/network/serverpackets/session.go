package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// VersionCheckKeySize is the length of the key half VersionCheck carries.
const VersionCheckKeySize = 8

// VersionCheck answers a client's protocol version. It is sent in the clear,
// since it carries the connection's cipher key.
type VersionCheck struct {
	// Key is the random half of the XOR cipher key; the client appends the
	// fixed half itself.
	Key [VersionCheckKeySize]byte
	// CipherEnabled reports that every later packet is enciphered, in both
	// directions.
	CipherEnabled bool
}

// EncodeVersionCheck writes a VersionCheck payload.
func EncodeVersionCheck(w *wire.Writer, p VersionCheck) {
	w.WriteUint8(opcode.GameServerVersionCheck)
	w.WriteUint8(1)
	w.WriteBytes(p.Key[:])
	w.WriteInt32(wire.BoolInt32(p.CipherEnabled))
	w.WriteInt32(1)
}

// DecodeVersionCheck parses a VersionCheck payload.
func DecodeVersionCheck(payload []byte) (VersionCheck, error) {
	r := newReader("VersionCheck", opcode.GameServerVersionCheck, payload)
	if got := r.ReadUint8(); r.Err() == nil && got != 1 {
		r.fail("fixed byte holds %d, want 1", got)
	}
	var p VersionCheck
	copy(p.Key[:], r.ReadBytes(VersionCheckKeySize))
	p.CipherEnabled = r.flag()
	r.fixed(1)
	return decoded(&r, p)
}

// AuthLoginFail refuses a client's session keys; the connection closes right
// after.
type AuthLoginFail struct {
	Reason wireconst.LoginFailReason
}

// EncodeAuthLoginFail writes an AuthLoginFail payload.
func EncodeAuthLoginFail(w *wire.Writer, p AuthLoginFail) {
	w.WriteUint8(opcode.GameServerAuthLoginFail)
	w.WriteInt32(int32(p.Reason))
}

// DecodeAuthLoginFail parses an AuthLoginFail payload.
func DecodeAuthLoginFail(payload []byte) (AuthLoginFail, error) {
	r := newReader("AuthLoginFail", opcode.GameServerAuthLoginFail, payload)
	return decoded(&r, AuthLoginFail{Reason: wireconst.LoginFailReason(r.ReadInt32())})
}

// EncodeCharCreateOk writes a CharCreateOk payload: the character was
// created.
func EncodeCharCreateOk(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerCharCreateOk)
	w.WriteInt32(1)
}

// DecodeCharCreateOk checks a CharCreateOk payload.
func DecodeCharCreateOk(payload []byte) error {
	r := newReader("CharCreateOk", opcode.GameServerCharCreateOk, payload)
	r.fixed(1)
	return r.end()
}

// CharCreateFail reports why a character creation was refused.
type CharCreateFail struct {
	Reason wireconst.CharCreateFailReason
}

// EncodeCharCreateFail writes a CharCreateFail payload.
func EncodeCharCreateFail(w *wire.Writer, p CharCreateFail) {
	w.WriteUint8(opcode.GameServerCharCreateFail)
	w.WriteInt32(int32(p.Reason))
}

// DecodeCharCreateFail parses a CharCreateFail payload.
func DecodeCharCreateFail(payload []byte) (CharCreateFail, error) {
	r := newReader("CharCreateFail", opcode.GameServerCharCreateFail, payload)
	return decoded(&r, CharCreateFail{Reason: wireconst.CharCreateFailReason(r.ReadInt32())})
}

// EncodeServerClose writes a ServerClose payload, the last packet before the
// server closes the connection.
func EncodeServerClose(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerServerClose)
}

// DecodeServerClose checks a ServerClose payload.
func DecodeServerClose(payload []byte) error {
	return decodeBare("ServerClose", opcode.GameServerServerClose, payload)
}

// EncodeLeaveWorld writes a LeaveWorld payload, which ends the session in the
// world.
func EncodeLeaveWorld(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerLeaveWorld)
}

// DecodeLeaveWorld checks a LeaveWorld payload.
func DecodeLeaveWorld(payload []byte) error {
	return decodeBare("LeaveWorld", opcode.GameServerLeaveWorld, payload)
}

// EncodeActionFailed writes an ActionFailed payload: the requested action did
// not start.
func EncodeActionFailed(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerActionFailed)
}

// DecodeActionFailed checks an ActionFailed payload.
func DecodeActionFailed(payload []byte) error {
	return decodeBare("ActionFailed", opcode.GameServerActionFailed, payload)
}
