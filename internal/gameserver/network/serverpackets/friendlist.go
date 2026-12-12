package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeFriendList is the wire opcode for FriendList.
const OpcodeFriendList = opcode.GameServerFriendList

// FriendListEntry is one friend row shown in the client's friend list.
type FriendListEntry = layout.FriendListEntry

// FrameFriendList builds the friend list packet.
func FrameFriendList(friends []FriendListEntry) wire.Frame {
	w := newWriter()
	layout.EncodeFriendList(w, layout.FriendList{Friends: friends})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
