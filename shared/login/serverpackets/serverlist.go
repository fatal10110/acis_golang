package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeServerList is the wire opcode for ServerList, listing the game
// servers a client may choose from.
const OpcodeServerList = opcode.LoginServerServerList

const (
	serverListHeadSize = 1 + 1 + 1
	serverEntrySize    = 1 + 4 + 4 + 1 + 1 + 2 + 2 + 1 + 4 + 1

	testServerBit = 0x04
	showClockBit  = 0x02
)

// ServerEntry is one game server row of a ServerList packet. The server
// resolves every field from the game server registry and the requesting
// account.
type ServerEntry struct {
	ID             byte
	IP             [4]byte
	Port           int32
	AgeLimit       byte
	PvP            bool
	CurrentPlayers uint16
	MaxPlayers     uint16
	Online         bool
	TestServer     bool
	ShowClock      bool
	ShowBrackets   bool
}

// ServerList lists the game servers a client may choose from.
type ServerList struct {
	// LastServer marks the entry the client last played on.
	LastServer byte
	Servers    []ServerEntry
}

// EncodeServerList appends the ServerList payload to w.
func EncodeServerList(w *wire.Writer, v ServerList) {
	w.WriteUint8(OpcodeServerList)
	w.WriteUint8(byte(len(v.Servers)))
	w.WriteUint8(v.LastServer)
	for _, s := range v.Servers {
		w.WriteUint8(s.ID)
		w.WriteBytes(s.IP[:])
		w.WriteInt32(s.Port)
		w.WriteUint8(s.AgeLimit)
		w.WriteUint8(wire.BoolByte(s.PvP))
		w.WriteUint16(s.CurrentPlayers)
		w.WriteUint16(s.MaxPlayers)
		w.WriteUint8(wire.BoolByte(s.Online))

		var bits int32
		if s.TestServer {
			bits |= testServerBit
		}
		if s.ShowClock {
			bits |= showClockBit
		}
		w.WriteInt32(bits)
		w.WriteUint8(wire.BoolByte(s.ShowBrackets))
	}
}

// DecodeServerList reads a ServerList payload; no rows read as nil.
func DecodeServerList(payload []byte) (ServerList, error) {
	r := newReader("ServerList", OpcodeServerList, payload)
	n := int(r.ReadUint8())
	p := ServerList{LastServer: r.ReadUint8()}
	if n > r.Remaining()/serverEntrySize {
		r.fail("count %d does not fit the %d bytes left", n, r.Remaining())
		n = 0
	}
	if n > 0 {
		p.Servers = make([]ServerEntry, n)
	}
	for i := range p.Servers {
		s := &p.Servers[i]
		s.ID = r.ReadUint8()
		copy(s.IP[:], r.ReadBytes(len(s.IP)))
		s.Port = r.ReadInt32()
		s.AgeLimit = r.ReadUint8()
		s.PvP = r.byteFlag()
		s.CurrentPlayers = r.ReadUint16()
		s.MaxPlayers = r.ReadUint16()
		s.Online = r.byteFlag()
		bits := r.ReadInt32()
		if bits&^(testServerBit|showClockBit) != 0 {
			r.fail("server type bits %#x", bits)
		}
		s.TestServer = bits&testServerBit != 0
		s.ShowClock = bits&showClockBit != 0
		s.ShowBrackets = r.byteFlag()
	}
	return decoded(&r, p)
}
