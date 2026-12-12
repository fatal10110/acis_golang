package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// AskJoinAlly is the alliance invitation dialog.
type AskJoinAlly struct {
	RequesterID int32
	AllyName    string
}

// EncodeAskJoinAlly writes an AskJoinAlly payload.
func EncodeAskJoinAlly(w *wire.Writer, p AskJoinAlly) {
	w.WriteUint8(opcode.GameServerAskJoinAlly)
	w.WriteInt32(p.RequesterID)
	w.WriteString(p.AllyName)
}

// DecodeAskJoinAlly parses an AskJoinAlly payload.
func DecodeAskJoinAlly(payload []byte) (AskJoinAlly, error) {
	r := newReader("AskJoinAlly", opcode.GameServerAskJoinAlly, payload)
	return decoded(&r, AskJoinAlly{RequesterID: r.ReadInt32(), AllyName: r.ReadString()})
}

// AllianceClan is one clan of an AllianceInfo window.
type AllianceClan struct {
	Name       string
	Level      int32
	LeaderName string
	Total      int32
	Online     int32
}

// allianceClanMinSize is the wire size of a row with empty names.
const allianceClanMinSize = 20

// AllianceInfo is the alliance information window: the alliance's name,
// member totals, leading clan and leader, then each clan.
type AllianceInfo struct {
	Name       string
	Total      int32
	Online     int32
	LeaderClan string
	LeaderName string
	Clans      []AllianceClan
}

// EncodeAllianceInfo writes an AllianceInfo payload.
func EncodeAllianceInfo(w *wire.Writer, p AllianceInfo) {
	w.WriteUint8(opcode.GameServerAllianceInfo)
	w.WriteString(p.Name)
	w.WriteInt32(p.Total)
	w.WriteInt32(p.Online)
	w.WriteString(p.LeaderClan)
	w.WriteString(p.LeaderName)
	w.WriteInt32(int32(len(p.Clans)))
	for _, c := range p.Clans {
		w.WriteString(c.Name)
		w.WriteInt32(0)
		w.WriteInt32(c.Level)
		w.WriteString(c.LeaderName)
		w.WriteInt32(c.Total)
		w.WriteInt32(c.Online)
	}
}

// DecodeAllianceInfo parses an AllianceInfo payload.
func DecodeAllianceInfo(payload []byte) (AllianceInfo, error) {
	r := newReader("AllianceInfo", opcode.GameServerAllianceInfo, payload)
	p := AllianceInfo{
		Name:       r.ReadString(),
		Total:      r.ReadInt32(),
		Online:     r.ReadInt32(),
		LeaderClan: r.ReadString(),
		LeaderName: r.ReadString(),
	}
	p.Clans = rows(&r, allianceClanMinSize, func() AllianceClan {
		c := AllianceClan{Name: r.ReadString()}
		r.fixed(0)
		c.Level = r.ReadInt32()
		c.LeaderName = r.ReadString()
		c.Total = r.ReadInt32()
		c.Online = r.ReadInt32()
		return c
	})
	return decoded(&r, p)
}
