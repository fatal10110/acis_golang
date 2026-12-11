package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// User command system message ids.
const (
	SystemMessageHungryStriderNotMount          = wireconst.SystemMessageHungryStriderNotMount          // no parameter
	SystemMessageStuckTransportInFiveMinutes    = wireconst.SystemMessageStuckTransportInFiveMinutes    // no parameter
	SystemMessageTimeS1S2InTheDay               = wireconst.SystemMessageTimeS1S2InTheDay               // number, text
	SystemMessageTimeS1S2InTheNight             = wireconst.SystemMessageTimeS1S2InTheNight             // number, text
	SystemMessagePartyInformation               = wireconst.SystemMessagePartyInformation               // no parameter
	SystemMessageLootingFindersKeepers          = wireconst.SystemMessageLootingFindersKeepers          // no parameter
	SystemMessageNoUnstuckPleaseSendPetition    = wireconst.SystemMessageNoUnstuckPleaseSendPetition    // no parameter
	SystemMessageCannotDismountFromElevation    = wireconst.SystemMessageCannotDismountFromElevation    // no parameter
	SystemMessageS1S2Alliance                   = wireconst.SystemMessageS1S2Alliance                   // two text parameters
	SystemMessageS1NoAllianceExists             = wireconst.SystemMessageS1NoAllianceExists             // text parameter
	SystemMessageNoDismountHere                 = wireconst.SystemMessageNoDismountHere                 // no parameter
	SystemMessageClansYouDeclaredWarOn          = wireconst.SystemMessageClansYouDeclaredWarOn          // no parameter
	SystemMessageClansThatHaveDeclaredWarOnYou  = wireconst.SystemMessageClansThatHaveDeclaredWarOnYou  // no parameter
	SystemMessageYouArentInClanWars             = wireconst.SystemMessageYouArentInClanWars             // no parameter
	SystemMessageNoClanWarsVsYou                = wireconst.SystemMessageNoClanWarsVsYou                // no parameter
	SystemMessageLeftCommandChannel             = wireconst.SystemMessageLeftCommandChannel             // no parameter
	SystemMessageS1PartyLeftCommandChannel      = wireconst.SystemMessageS1PartyLeftCommandChannel      // text parameter
	SystemMessagePartyLeaderS1                  = wireconst.SystemMessagePartyLeaderS1                  // text parameter
	SystemMessageWarList                        = wireconst.SystemMessageWarList                        // no parameter
	SystemMessageOnlyClanLeaderCanIssueCommands = wireconst.SystemMessageOnlyClanLeaderCanIssueCommands // no parameter
)

// SystemMessageLooting returns the message naming the party loot rule
// rule, numbered as the client numbers loot rules: 0 finders keepers, 1
// random, 2 random including spoil, 3 by turn, 4 by turn including spoil
// (1031 to 1035).
func SystemMessageLooting(rule int32) int {
	return SystemMessageLootingFindersKeepers + int(rule)
}

// OpcodeExMultiPartyCommandChannelInfo is the extended opcode of the
// command channel overview.
const OpcodeExMultiPartyCommandChannelInfo = opcode.GameServerExMultiPartyCommandChannelInfo

// ChannelParty is one party row of the command channel overview.
type ChannelParty struct {
	LeaderName string
	LeaderID   int32
	Members    int32
}

// FrameExMultiPartyCommandChannelInfo is the command channel overview: its
// leader, its member count over every party, and each party. The channel
// loot field is always 0.
func FrameExMultiPartyCommandChannelInfo(leaderName string, members int32, parties []ChannelParty) wire.Frame {
	w := newFrameWriter(OpcodeExtended)
	w.WriteUint16(OpcodeExMultiPartyCommandChannelInfo)
	w.WriteString(leaderName)
	w.WriteInt32(0)
	w.WriteInt32(members)
	w.WriteInt32(int32(len(parties)))
	for _, p := range parties {
		w.WriteString(p.LeaderName)
		w.WriteInt32(p.LeaderID)
		w.WriteInt32(p.Members)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
