package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// DieOptions controls which death-window restart choices the client enables.
type DieOptions struct {
	ClanHall bool
	Castle   bool
	SiegeHQ  bool
	Sweep    bool
	FixedRes bool
}

// Die reports a creature that is dead.
type Die struct {
	ObjectID int32
	Options  DieOptions
}

// EncodeDie writes a Die payload.
func EncodeDie(w *wire.Writer, p Die) {
	w.WriteUint8(opcode.GameServerDie)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(1)
	w.WriteInt32(wire.BoolInt32(p.Options.ClanHall))
	w.WriteInt32(wire.BoolInt32(p.Options.Castle))
	w.WriteInt32(wire.BoolInt32(p.Options.SiegeHQ))
	w.WriteInt32(wire.BoolInt32(p.Options.Sweep))
	w.WriteInt32(wire.BoolInt32(p.Options.FixedRes))
}

// DecodeDie parses a Die payload.
func DecodeDie(payload []byte) (Die, error) {
	r := newReader("Die", opcode.GameServerDie, payload)
	p := Die{ObjectID: r.ReadInt32()}
	r.fixed(1)
	p.Options = DieOptions{
		ClanHall: r.flag(),
		Castle:   r.flag(),
		SiegeHQ:  r.flag(),
		Sweep:    r.flag(),
		FixedRes: r.flag(),
	}
	return decoded(&r, p)
}

// Revive reports a creature brought back to life.
type Revive struct {
	ObjectID int32
}

// EncodeRevive writes a Revive payload.
func EncodeRevive(w *wire.Writer, p Revive) {
	encodeObjectID(w, opcode.GameServerRevive, p.ObjectID)
}

// DecodeRevive parses a Revive payload.
func DecodeRevive(payload []byte) (Revive, error) {
	id, err := decodeObjectID("Revive", opcode.GameServerRevive, payload)
	return Revive{ObjectID: id}, err
}

// DeleteObject removes an object from the receiving client's screen.
type DeleteObject struct {
	ObjectID int32
	// Seated stands a sitting character up before removing it. The wire
	// field is 0 then, and 1 otherwise.
	Seated bool
}

// EncodeDeleteObject writes a DeleteObject payload.
func EncodeDeleteObject(w *wire.Writer, p DeleteObject) {
	w.WriteUint8(opcode.GameServerDeleteObject)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(wire.BoolInt32(!p.Seated))
}

// DecodeDeleteObject parses a DeleteObject payload.
func DecodeDeleteObject(payload []byte) (DeleteObject, error) {
	r := newReader("DeleteObject", opcode.GameServerDeleteObject, payload)
	p := DeleteObject{ObjectID: r.ReadInt32()}
	p.Seated = !r.flag()
	return decoded(&r, p)
}

// RestartResponse answers a request to return to character selection.
type RestartResponse struct {
	OK bool
}

// EncodeRestartResponse writes a RestartResponse payload.
func EncodeRestartResponse(w *wire.Writer, p RestartResponse) {
	w.WriteUint8(opcode.GameServerRestartResponse)
	w.WriteInt32(wire.BoolInt32(p.OK))
}

// DecodeRestartResponse parses a RestartResponse payload.
func DecodeRestartResponse(payload []byte) (RestartResponse, error) {
	r := newReader("RestartResponse", opcode.GameServerRestartResponse, payload)
	return decoded(&r, RestartResponse{OK: r.flag()})
}
