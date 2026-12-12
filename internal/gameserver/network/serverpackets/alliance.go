package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Alliance packet opcodes.
const (
	OpcodeAskJoinAlly  = opcode.GameServerAskJoinAlly
	OpcodeAllianceInfo = opcode.GameServerAllianceInfo
)

// FrameAskJoinAlly builds the alliance invitation dialog: the inviter's
// object id and the alliance's name.
func FrameAskJoinAlly(requesterID int32, allyName string) wire.Frame {
	w := newWriter()
	layout.EncodeAskJoinAlly(w, layout.AskJoinAlly{RequesterID: requesterID, AllyName: allyName})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// AllianceClan is one clan of an AllianceInfo window.
type AllianceClan = layout.AllianceClan

// Alliance is an alliance as AllianceInfo carries it: its name, member
// totals, leading clan and leader, then each clan.
type Alliance = layout.AllianceInfo

// FrameAllianceInfo builds the alliance information window.
func FrameAllianceInfo(a Alliance) wire.Frame {
	w := newWriter()
	layout.EncodeAllianceInfo(w, a)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
