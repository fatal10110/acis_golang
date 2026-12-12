package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExHeroList is the extended sub-opcode of ExHeroList.
const OpcodeExHeroList = opcode.GameServerExHeroList

// SystemMessageClanMemberS1BecameHeroAndGainedS2ReputationPoints tells a
// clan its member became a hero: string parameter the hero's name, number
// parameter the reputation the clan gained.
const SystemMessageClanMemberS1BecameHeroAndGainedS2ReputationPoints = wireconst.SystemMessageClanMemberS1BecameHeroAndGainedS2ReputationPoints

// HeroListEntry is one hero in ExHeroList.
type HeroListEntry = layout.HeroListEntry

// FrameExHeroList lists the heroes of the running era.
func FrameExHeroList(heroes []HeroListEntry) wire.Frame {
	w := newWriter()
	layout.EncodeExHeroList(w, layout.ExHeroList{Heroes: heroes})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
