package wireconst

// The chat types an NPC line is sent as.
const (
	SayTypeAll   int32 = 0
	SayTypeShout int32 = 1
)

// The other chat channels of Say2 and CreatureSay, numbered with SayTypeAll,
// SayTypeShout and SayTypeBoat.
const (
	SayTypeTell               int32 = 2
	SayTypeParty              int32 = 3
	SayTypeClan               int32 = 4
	SayTypeGM                 int32 = 5
	SayTypePetitionPlayer     int32 = 6
	SayTypePetitionGM         int32 = 7
	SayTypeTrade              int32 = 8
	SayTypeAlliance           int32 = 9
	SayTypeAnnouncement       int32 = 10
	SayTypeL2Friend           int32 = 12
	SayTypeMSNChat            int32 = 13
	SayTypePartyMatchRoom     int32 = 14
	SayTypePartyRoomCommander int32 = 15
	SayTypePartyRoomAll       int32 = 16
	SayTypeHeroVoice          int32 = 17
	SayTypeCriticalAnnounce   int32 = 18
)
