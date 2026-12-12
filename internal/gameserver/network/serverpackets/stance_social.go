package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeAutoAttackStart is the wire opcode for AutoAttackStart.
	OpcodeAutoAttackStart = opcode.GameServerAutoAttackStart
	// OpcodeSocialAction is the wire opcode for SocialAction.
	OpcodeSocialAction = opcode.GameServerSocialAction
	// OpcodeChangeMoveType is the wire opcode for ChangeMoveType.
	OpcodeChangeMoveType = opcode.GameServerChangeMoveType
	// OpcodeChangeWaitType is the wire opcode for ChangeWaitType.
	OpcodeChangeWaitType = opcode.GameServerChangeWaitType
)

// WaitType is the animation mode used by ChangeWaitType.
type WaitType = wireconst.WaitType

const (
	WaitSitting        = wireconst.WaitSitting
	WaitStanding       = wireconst.WaitStanding
	WaitFakeDeathStart = wireconst.WaitFakeDeathStart
	WaitFakeDeathStop  = wireconst.WaitFakeDeathStop
)

// FrameAutoAttackStart builds the attack-stance start broadcast packet.
func FrameAutoAttackStart(objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeAutoAttackStart(w, layout.AutoAttackStart{ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSocialAction builds a social animation broadcast packet.
func FrameSocialAction(objectID int32, actionID int32) wire.Frame {
	w := newWriter()
	layout.EncodeSocialAction(w, layout.SocialAction{ObjectID: objectID, ActionID: actionID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameChangeMoveType builds a walk/run stance broadcast packet.
func FrameChangeMoveType(objectID int32, running, swimming bool) wire.Frame {
	w := newWriter()
	layout.EncodeChangeMoveType(w, layout.ChangeMoveType{ObjectID: objectID, Running: running, Swimming: swimming})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameChangeWaitType builds a sit/stand stance broadcast packet.
func FrameChangeWaitType(objectID int32, waitType WaitType, at location.Location) wire.Frame {
	w := newWriter()
	layout.EncodeChangeWaitType(w, layout.ChangeWaitType{ObjectID: objectID, WaitType: waitType, At: at})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
