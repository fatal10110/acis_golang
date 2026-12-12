package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Clan war and sub-unit extended opcodes.
const (
	OpcodeExPledgeReceiveWarList         = opcode.GameServerExPledgeReceiveWarList
	OpcodeExPledgeReceiveSubPledgeCreate = opcode.GameServerExPledgeReceiveSubPledgeCreate
)

// warListPageSize is how many clans one page of the attacker tab lists.
const warListPageSize = 13

// FramePledgeReceiveWarList builds one tab of the clan war window: tab 0
// the clans the clan declared war on, any other tab one page of the clans
// that declared war on it. size is the stored list's length, names the
// names of its clans that still exist, in order. The count field follows
// the stored list's length, not the names written.
func FramePledgeReceiveWarList(tab, page int32, size int, names []string) wire.Frame {
	var count int
	switch {
	case tab == 0:
		count = size
	case page == 0:
		count = min(size, warListPageSize)
	default:
		count = size % (warListPageSize * int(page))
	}
	w := newWriter()
	layout.EncodePledgeReceiveWarList(w, layout.PledgeReceiveWarList{
		Tab: tab, Page: page, Count: int32(count), Clans: warListPage(tab, page, names),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// warListPage returns the names tab carries: all of them on tab 0, else
// those from page's first up to the next page's first. A page whose end
// lies before the list's start, as a page below -1 does, runs to the end.
func warListPage(tab, page int32, names []string) []string {
	if tab == 0 {
		return names
	}
	from := max(int(page)*warListPageSize, 0)
	if from >= len(names) {
		return nil
	}
	if to := int(page+1) * warListPageSize; to >= from && to < len(names) {
		return names[from:to]
	}
	return names[from:]
}

// FramePledgeReceiveSubPledgeCreated builds the notice of a new sub-unit:
// its pledge type, name and captain's name ("" for none).
func FramePledgeReceiveSubPledgeCreated(pledgeType int32, name, leaderName string) wire.Frame {
	w := newWriter()
	layout.EncodePledgeReceiveSubPledgeCreated(w, layout.PledgeReceiveSubPledgeCreated{PledgeType: pledgeType, Name: name, LeaderName: leaderName})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
