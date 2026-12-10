package botclient

import (
	"fmt"

	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// chatAll is the Say2 channel everyone around hears.
const chatAll = 0

// readVersionCheck returns the full cipher key (the dynamic half the packet
// carries plus the static half) and whether the server enabled crypt.
func readVersionCheck(raw []byte) ([]byte, bool, error) {
	p, err := serverpackets.DecodeVersionCheck(raw)
	if err != nil {
		return nil, false, fmt.Errorf("first game packet is not VersionCheck: %w", err)
	}
	key := make([]byte, gamecipher.KeySize)
	n := copy(key, p.Key[:])
	copy(key[n:], gamecipher.StaticKey[:])
	return key, p.CipherEnabled, nil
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
