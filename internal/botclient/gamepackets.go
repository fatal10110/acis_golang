package botclient

import (
	"fmt"

	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// versionCheckSize is VersionCheck's payload length, opcode included.
const versionCheckSize = 18

// chatAll is the Say2 channel everyone around hears.
const chatAll = 0

// decodeVersionCheck returns the full cipher key (the dynamic half the
// packet carries plus the static half) and whether the server enabled crypt.
func decodeVersionCheck(raw []byte) ([]byte, bool, error) {
	if raw[0] != opcode.GameServerVersionCheck || len(raw) != versionCheckSize {
		return nil, false, fmt.Errorf("first game packet is not VersionCheck (%d bytes, opcode %#x)", len(raw), raw[0])
	}
	key := make([]byte, gamecipher.KeySize)
	copy(key[:8], raw[2:10])
	copy(key[8:], gamecipher.StaticKey[:])
	return key, wire.NewReader(raw[10:14]).ReadInt32() != 0, nil
}

// decodeUserInfo reads the leading position and object id of UserInfo.
func decodeUserInfo(raw []byte) Self {
	r := wire.NewReader(raw[1:])
	var s Self
	s.X, s.Y, s.Z = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	s.Heading = r.ReadInt32()
	s.ObjectID = r.ReadInt32()
	return s
}

// npcSighting is the leading part of NPCInfo.
type npcSighting struct {
	objectID   int32
	attackable bool
	x, y, z    int32
}

func decodeNPCInfo(raw []byte) npcSighting {
	r := wire.NewReader(raw[1:])
	n := npcSighting{objectID: r.ReadInt32()}
	_ = r.ReadInt32() // template id
	n.attackable = r.ReadInt32() != 0
	n.x, n.y, n.z = r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
	return n
}

// decodeObjectPosition reads the object id and the first position of a
// packet laid out as objectId, x, y, z (MoveToLocation's destination,
// StopMove, ValidateLocation, TeleportToLocation).
func decodeObjectPosition(raw []byte) (objectID, x, y, z int32) {
	r := wire.NewReader(raw[1:])
	return r.ReadInt32(), r.ReadInt32(), r.ReadInt32(), r.ReadInt32()
}

// decodeObjectID reads the leading object id of Die, Revive or DeleteObject.
func decodeObjectID(raw []byte) int32 {
	return wire.NewReader(raw[1:]).ReadInt32()
}

// payload is one client packet as its encoder lays it out.
func payload[T any](encode func(*wire.Writer, T), req T) []byte {
	var w wire.Writer
	encode(&w, req)
	return w.Bytes()
}

// opcodeOnly is the payload of a client packet that carries nothing else.
func opcodeOnly(encode func(*wire.Writer)) []byte {
	var w wire.Writer
	encode(&w)
	return w.Bytes()
}
