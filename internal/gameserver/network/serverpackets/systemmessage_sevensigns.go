package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages a Mammon NPC refuses a talker with.
const (
	SystemMessageCanBeUsedByDawn = wireconst.SystemMessageCanBeUsedByDawn
	SystemMessageCanBeUsedByDusk = wireconst.SystemMessageCanBeUsedByDusk
)

// System messages of the Seven Signs priests' dialog.
const (
	SystemMessageContribScoreIncreasedS1 = wireconst.SystemMessageContribScoreIncreasedS1 // item-number parameter
	SystemMessageSevenSignsJoinedDawn    = wireconst.SystemMessageSevenSignsJoinedDawn
	SystemMessageSevenSignsJoinedDusk    = wireconst.SystemMessageSevenSignsJoinedDusk
	SystemMessageFightForAvarice         = wireconst.SystemMessageFightForAvarice
	SystemMessageFightForGnosis          = wireconst.SystemMessageFightForGnosis
	SystemMessageFightForStrife          = wireconst.SystemMessageFightForStrife
	SystemMessageContribScoreExceeded    = wireconst.SystemMessageContribScoreExceeded
)

// SystemMessageFestivalHighestRankedParty tells a clan which member was in
// a festival's best-ever party (text) and the reputation it earned the clan
// (number).
const SystemMessageFestivalHighestRankedParty = wireconst.SystemMessageFestivalHighestRankedParty
