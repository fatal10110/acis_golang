package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// PledgeReceiveWarList is one tab of the clan war window.
type PledgeReceiveWarList struct {
	Tab  int32
	Page int32
	// Count is the count field as sent. It follows the sender's stored list,
	// not the rows carried.
	Count int32
	// Clans names the rows. The packet counts none of them: they run to its
	// end.
	Clans []string
}

// EncodePledgeReceiveWarList writes a PledgeReceiveWarList payload.
func EncodePledgeReceiveWarList(w *wire.Writer, p PledgeReceiveWarList) {
	writeExtended(w, opcode.GameServerExPledgeReceiveWarList)
	w.WriteInt32(p.Tab)
	w.WriteInt32(p.Page)
	w.WriteInt32(p.Count)
	for _, name := range p.Clans {
		w.WriteString(name)
		w.WriteInt32(p.Tab)
		w.WriteInt32(p.Page)
	}
}

// DecodePledgeReceiveWarList parses a PledgeReceiveWarList payload.
func DecodePledgeReceiveWarList(payload []byte) (PledgeReceiveWarList, error) {
	r := newExtendedReader("PledgeReceiveWarList", opcode.GameServerExPledgeReceiveWarList, payload)
	p := PledgeReceiveWarList{Tab: r.ReadInt32(), Page: r.ReadInt32(), Count: r.ReadInt32()}
	for r.invalid == nil && r.Err() == nil && r.Remaining() > 0 {
		p.Clans = append(p.Clans, r.ReadString())
		r.fixed(p.Tab)
		r.fixed(p.Page)
	}
	return decoded(&r, p)
}

// PledgeReceiveSubPledgeCreated is the notice of a new sub-unit.
type PledgeReceiveSubPledgeCreated struct {
	PledgeType int32
	Name       string
	// LeaderName is the captain's name, "" for none.
	LeaderName string
}

// EncodePledgeReceiveSubPledgeCreated writes a PledgeReceiveSubPledgeCreated payload.
func EncodePledgeReceiveSubPledgeCreated(w *wire.Writer, p PledgeReceiveSubPledgeCreated) {
	writeExtended(w, opcode.GameServerExPledgeReceiveSubPledgeCreate)
	w.WriteInt32(1)
	w.WriteInt32(p.PledgeType)
	w.WriteString(p.Name)
	w.WriteString(p.LeaderName)
}

// DecodePledgeReceiveSubPledgeCreated parses a PledgeReceiveSubPledgeCreated payload.
func DecodePledgeReceiveSubPledgeCreated(payload []byte) (PledgeReceiveSubPledgeCreated, error) {
	r := newExtendedReader("PledgeReceiveSubPledgeCreated", opcode.GameServerExPledgeReceiveSubPledgeCreate, payload)
	r.fixed(1)
	return decoded(&r, PledgeReceiveSubPledgeCreated{PledgeType: r.ReadInt32(), Name: r.ReadString(), LeaderName: r.ReadString()})
}
