package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeGMViewPledgeInfo is the wire opcode for a game master's view of a
// player's clan.
const OpcodeGMViewPledgeInfo = opcode.GameServerGMViewPledgeInfo

// FrameGMViewPledgeInfo builds a game master's view of player's clan: the
// header of list, then every member of list whatever its sub-unit; a
// member's last field reports a sponsor. list.PledgeType is not used.
func FrameGMViewPledgeInfo(player string, list PledgeMemberList) wire.Frame {
	w := newWriter()
	layout.EncodeGMViewPledgeInfoHead(w, layout.GMViewPledgeInfo{
		Player:             player,
		ClanID:             list.ClanID,
		PledgeRosterHeader: pledgeRosterHeader(list),
	}, len(list.Members))
	for _, member := range list.Members {
		layout.EncodePledgeRosterRow(w, pledgeRosterRow(member))
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
