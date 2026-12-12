package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeExGetBossRecord is the extended sub-opcode of ExGetBossRecord.
const OpcodeExGetBossRecord = opcode.GameServerExGetBossRecord

// SystemMessageRaidWasSuccessful is shown around a raid boss killed by a
// player.
const SystemMessageRaidWasSuccessful = wireconst.SystemMessageRaidWasSuccessful

// SystemMessageS1DiedDroppedS3S2 names one item a raid boss's kill dropped
// or auto-looted: text (the boss), item-name, number parameters.
const SystemMessageS1DiedDroppedS3S2 = wireconst.SystemMessageS1DiedDroppedS3S2

// SoundRaidWasSuccessful is the sound played with
// SystemMessageRaidWasSuccessful.
const SoundRaidWasSuccessful = "systemmsg_e.1209"

// BossRecordEntry is one boss in a player's raid point record.
type BossRecordEntry = layout.BossRecordEntry

// FrameExGetBossRecord builds a player's raid point record: its rank, its
// total points and its points per boss. hasRecord false means the player
// has no record.
func FrameExGetBossRecord(rank, total int32, entries []BossRecordEntry, hasRecord bool) wire.Frame {
	w := newWriter()
	layout.EncodeExGetBossRecord(w, layout.ExGetBossRecord{Rank: rank, Total: total, HasRecord: hasRecord, Entries: entries})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
