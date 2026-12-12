package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SSQFestivalBest is one cabal's best result in a festival this cycle: the
// score and the names of the party that set it.
type SSQFestivalBest struct {
	Score   int32
	Members []string
}

// SSQFestival is one festival's line on the record's festival page: what the
// festival is worth and each cabal's best result in it.
type SSQFestival struct {
	MaxScore int32
	Dusk     SSQFestivalBest
	Dawn     SSQFestivalBest
}

// ssqFestivalMinSize is the wire size of a row with no members.
const ssqFestivalMinSize = 15

// SSQStatusFestival is the festival page of the Record of Seven Signs. It
// shares the opcode of the other pages and is told apart by the page byte.
// The wire numbers the festivals from 1 in order.
type SSQStatusFestival struct {
	Period    uint8
	Festivals []SSQFestival
}

// EncodeSSQStatusFestival writes an SSQStatusFestival payload.
func EncodeSSQStatusFestival(w *wire.Writer, p SSQStatusFestival) {
	w.WriteUint8(opcode.GameServerSSQStatus)
	w.WriteUint8(wireconst.SSQPageFestival)
	w.WriteUint8(p.Period)
	w.WriteUint16(1)
	w.WriteUint8(uint8(len(p.Festivals)))
	for i, f := range p.Festivals {
		w.WriteUint8(uint8(i + 1))
		w.WriteInt32(f.MaxScore)
		writeSSQFestivalBest(w, f.Dusk)
		writeSSQFestivalBest(w, f.Dawn)
	}
}

func writeSSQFestivalBest(w *wire.Writer, best SSQFestivalBest) {
	w.WriteInt32(best.Score)
	w.WriteUint8(uint8(len(best.Members)))
	for _, name := range best.Members {
		w.WriteString(name)
	}
}

func (r *reader) ssqFestivalBest() SSQFestivalBest {
	best := SSQFestivalBest{Score: r.ReadInt32()}
	// An empty name takes its two-byte terminator.
	if n := r.count8(2); n > 0 {
		best.Members = make([]string, n)
		for i := range best.Members {
			best.Members[i] = r.ReadString()
		}
	}
	return best
}

// DecodeSSQStatusFestival parses an SSQStatusFestival payload.
func DecodeSSQStatusFestival(payload []byte) (SSQStatusFestival, error) {
	r := newReader("SSQStatusFestival", opcode.GameServerSSQStatus, payload)
	r.fixedByte(wireconst.SSQPageFestival)
	p := SSQStatusFestival{Period: r.ReadUint8()}
	r.fixed16(1)
	if n := r.count8(ssqFestivalMinSize); n > 0 {
		p.Festivals = make([]SSQFestival, n)
		for i := range p.Festivals {
			r.fixedByte(uint8(i + 1))
			f := &p.Festivals[i]
			f.MaxScore = r.ReadInt32()
			f.Dusk = r.ssqFestivalBest()
			f.Dawn = r.ssqFestivalBest()
		}
	}
	return decoded(&r, p)
}
