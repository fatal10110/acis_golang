package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Siege packet opcodes.
const (
	OpcodeSiegeInfo         = opcode.GameServerSiegeInfo
	OpcodeSiegeAttackerList = opcode.GameServerSiegeAttackerList
	OpcodeSiegeDefenderList = opcode.GameServerSiegeDefenderList
)

// SiegeClan is one clan row of a siege list.
type SiegeClan = layout.SiegeClan

// The defender list's side codes.
const (
	SiegeDefenderOwner    = wireconst.SiegeDefenderOwner
	SiegeDefenderPending  = wireconst.SiegeDefenderPending
	SiegeDefenderApproved = wireconst.SiegeDefenderApproved
)

// SiegeDefender is one row of the defender list: its clan and side code.
type SiegeDefender = layout.SiegeDefender

// SiegeInfoView is the siege window of a castle: its owner (Owner false
// for a castle no clan holds), whether the viewer leads the owning clan,
// the time now and the siege date, both in Unix seconds.
type SiegeInfoView struct {
	CastleID int32
	IsLord   bool
	OwnerID  int32
	Owner    bool
	// OwnerName, LeaderName, AllyID and AllyName are the owning clan's.
	OwnerName  string
	LeaderName string
	AllyID     int32
	AllyName   string
	Now        int32
	SiegeDate  int32
}

// FrameSiegeInfo builds the siege window; a castle no clan holds shows the
// NPCs as its owner.
func FrameSiegeInfo(v SiegeInfoView) wire.Frame {
	info := layout.SiegeInfo{
		CastleID:  v.CastleID,
		IsLord:    v.IsLord,
		OwnerID:   v.OwnerID,
		Now:       v.Now,
		SiegeDate: v.SiegeDate,
	}
	if v.Owner {
		info.OwnerName = v.OwnerName
		info.LeaderName = v.LeaderName
		info.AllyID = v.AllyID
		info.AllyName = v.AllyName
	} else {
		info.OwnerName = "NPC"
	}
	w := newWriter()
	layout.EncodeSiegeInfo(w, info)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSiegeAttackerList builds the attacking clans of residence id.
func FrameSiegeAttackerList(id int32, attackers []SiegeClan) wire.Frame {
	w := newWriter()
	layout.EncodeSiegeAttackerList(w, layout.SiegeAttackerList{ID: id, Attackers: attackers})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSiegeDefenderList builds the defending clans of castle id, each
// with its side code: the owner and the approved defenders, then the clans
// waiting for approval.
func FrameSiegeDefenderList(id int32, defenders []SiegeDefender) wire.Frame {
	w := newWriter()
	layout.EncodeSiegeDefenderList(w, layout.SiegeDefenderList{ID: id, Defenders: defenders})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// Siege system message parameter: the castle's name, from its id.
const SystemMessageParamCastleName = wireconst.SystemMessageParamCastleName

// CastleNameParam is a castle-name parameter.
func CastleNameParam(castleID int32) SystemMessageParam {
	return SystemMessageParam{Type: SystemMessageParamCastleName, Value: castleID}
}

// SystemMessageCannotPortVillageInSiege refuses a teleport to a destination
// tied to a castle whose siege is being fought.
const SystemMessageCannotPortVillageInSiege = wireconst.SystemMessageCannotPortVillageInSiege
