package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeRelationChanged is the wire opcode for RelationChanged.
const OpcodeRelationChanged = opcode.GameServerRelationChanged

// Relation bitmask flags carried by RelationChanged.
const (
	RelationPvPFlag     = wireconst.RelationPvPFlag
	RelationHasKarma    = wireconst.RelationHasKarma
	RelationLeader      = wireconst.RelationLeader
	RelationInSiege     = wireconst.RelationInSiege
	RelationAttacker    = wireconst.RelationAttacker
	RelationAlly        = wireconst.RelationAlly
	RelationEnemy       = wireconst.RelationEnemy
	RelationMutualWar   = wireconst.RelationMutualWar
	RelationOneSidedWar = wireconst.RelationOneSidedWar
)

// RelationChangedInfo carries a single playable's relation state as seen by
// one recipient: its relation bits, whether the recipient may auto-attack
// it, and its karma and PvP flag.
type RelationChangedInfo = layout.RelationChanged

// FrameRelationChanged builds the packet the client uses to recolor a
// playable's name and relation icon.
func FrameRelationChanged(info RelationChangedInfo) wire.Frame {
	w := newWriter()
	layout.EncodeRelationChanged(w, info)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
