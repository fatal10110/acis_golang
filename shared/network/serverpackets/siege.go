package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SiegeInfo is the siege window of a castle.
type SiegeInfo struct {
	CastleID int32
	// IsLord is whether the viewer leads the owning clan.
	IsLord  bool
	OwnerID int32
	// OwnerName, LeaderName, AllyID and AllyName are the owning clan's.
	OwnerName  string
	LeaderName string
	AllyID     int32
	AllyName   string
	// Now and SiegeDate are in Unix seconds.
	Now       int32
	SiegeDate int32
}

// EncodeSiegeInfo writes a SiegeInfo payload.
func EncodeSiegeInfo(w *wire.Writer, p SiegeInfo) {
	w.WriteUint8(opcode.GameServerSiegeInfo)
	w.WriteInt32(p.CastleID)
	w.WriteInt32(wire.BoolInt32(p.IsLord))
	w.WriteInt32(p.OwnerID)
	w.WriteString(p.OwnerName)
	w.WriteString(p.LeaderName)
	w.WriteInt32(p.AllyID)
	w.WriteString(p.AllyName)
	w.WriteInt32(p.Now)
	w.WriteInt32(p.SiegeDate)
	w.WriteInt32(0)
}

// DecodeSiegeInfo parses a SiegeInfo payload.
func DecodeSiegeInfo(payload []byte) (SiegeInfo, error) {
	r := newReader("SiegeInfo", opcode.GameServerSiegeInfo, payload)
	p := SiegeInfo{CastleID: r.ReadInt32(), IsLord: r.flag(), OwnerID: r.ReadInt32()}
	p.OwnerName = r.ReadString()
	p.LeaderName = r.ReadString()
	p.AllyID = r.ReadInt32()
	p.AllyName = r.ReadString()
	p.Now = r.ReadInt32()
	p.SiegeDate = r.ReadInt32()
	r.fixed(0)
	return decoded(&r, p)
}

// SiegeClan is one clan row of a siege list.
type SiegeClan struct {
	ClanID      int32
	Name        string
	LeaderName  string
	CrestID     int32
	AllyID      int32
	AllyName    string
	AllyCrestID int32
}

// SiegeDefender is one row of the defender list: its clan and side code.
type SiegeDefender struct {
	SiegeClan
	Side int32
}

// Smallest rows of the siege lists: every string empty.
const (
	siegeAttackerMinSize = 28
	siegeDefenderMinSize = 32
)

func writeSiegeListHeader(w *wire.Writer, id int32, n int) {
	w.WriteInt32(id)
	w.WriteInt32(0)
	w.WriteInt32(1)
	w.WriteInt32(0)
	w.WriteInt32(int32(n))
	w.WriteInt32(int32(n))
}

// siegeListHeader reads the header of a siege list and returns the id and
// the row count, which the header carries twice.
func (r *reader) siegeListHeader(rowSize int) (id int32, n int) {
	id = r.ReadInt32()
	r.fixed(0)
	r.fixed(1)
	r.fixed(0)
	rows := r.ReadInt32()
	n = r.count(rowSize)
	if r.Err() == nil && rows != int32(n) {
		r.fail("row count %d repeated as %d", n, rows)
	}
	return id, n
}

func writeSiegeClan(w *wire.Writer, c SiegeClan, side *int32) {
	w.WriteInt32(c.ClanID)
	w.WriteString(c.Name)
	w.WriteString(c.LeaderName)
	w.WriteInt32(c.CrestID)
	w.WriteInt32(0)
	if side != nil {
		w.WriteInt32(*side)
	}
	w.WriteInt32(c.AllyID)
	w.WriteString(c.AllyName)
	w.WriteString("")
	w.WriteInt32(c.AllyCrestID)
}

// siegeClan reads a row written by writeSiegeClan; a non-nil side receives the
// row's side code.
func (r *reader) siegeClan(side *int32) SiegeClan {
	c := SiegeClan{ClanID: r.ReadInt32(), Name: r.ReadString(), LeaderName: r.ReadString(), CrestID: r.ReadInt32()}
	r.fixed(0)
	if side != nil {
		*side = r.ReadInt32()
	}
	c.AllyID = r.ReadInt32()
	c.AllyName = r.ReadString()
	r.fixedString()
	c.AllyCrestID = r.ReadInt32()
	return c
}

// SiegeAttackerList is the attacking clans of a residence.
type SiegeAttackerList struct {
	ID        int32
	Attackers []SiegeClan
}

// EncodeSiegeAttackerList writes a SiegeAttackerList payload.
func EncodeSiegeAttackerList(w *wire.Writer, p SiegeAttackerList) {
	w.WriteUint8(opcode.GameServerSiegeAttackerList)
	writeSiegeListHeader(w, p.ID, len(p.Attackers))
	for _, c := range p.Attackers {
		writeSiegeClan(w, c, nil)
	}
}

// DecodeSiegeAttackerList parses a SiegeAttackerList payload.
func DecodeSiegeAttackerList(payload []byte) (SiegeAttackerList, error) {
	r := newReader("SiegeAttackerList", opcode.GameServerSiegeAttackerList, payload)
	var p SiegeAttackerList
	var n int
	p.ID, n = r.siegeListHeader(siegeAttackerMinSize)
	if n > 0 {
		p.Attackers = make([]SiegeClan, n)
		for i := range p.Attackers {
			p.Attackers[i] = r.siegeClan(nil)
		}
	}
	return decoded(&r, p)
}

// SiegeDefenderList is the defending clans of a castle, each with its side
// code.
type SiegeDefenderList struct {
	ID        int32
	Defenders []SiegeDefender
}

// EncodeSiegeDefenderList writes a SiegeDefenderList payload.
func EncodeSiegeDefenderList(w *wire.Writer, p SiegeDefenderList) {
	w.WriteUint8(opcode.GameServerSiegeDefenderList)
	writeSiegeListHeader(w, p.ID, len(p.Defenders))
	for _, d := range p.Defenders {
		side := d.Side
		writeSiegeClan(w, d.SiegeClan, &side)
	}
}

// DecodeSiegeDefenderList parses a SiegeDefenderList payload.
func DecodeSiegeDefenderList(payload []byte) (SiegeDefenderList, error) {
	r := newReader("SiegeDefenderList", opcode.GameServerSiegeDefenderList, payload)
	var p SiegeDefenderList
	var n int
	p.ID, n = r.siegeListHeader(siegeDefenderMinSize)
	if n > 0 {
		p.Defenders = make([]SiegeDefender, n)
		for i := range p.Defenders {
			d := &p.Defenders[i]
			d.SiegeClan = r.siegeClan(&d.Side)
		}
	}
	return decoded(&r, p)
}
