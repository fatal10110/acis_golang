package wireconst

// Party-matching system message ids.
const (
	SystemMessagePartyRoomCreated               = 1388
	SystemMessagePartyRoomRevised               = 1389
	SystemMessagePartyRoomExited                = 1391
	SystemMessageS1LeftPartyRoom                = 1392
	SystemMessageOustedFromPartyRoom            = 1393
	SystemMessagePartyRoomDisbanded             = 1395
	SystemMessageCantViewPartyRooms             = 1396
	SystemMessagePartyRoomLeaderChanged         = 1397
	SystemMessageCantEnterPartyRoom             = 1413
	SystemMessageCannotDismissPartyMember       = 1699
	SystemMessagePartyMatchingRequestNoResponse = 1728
	SystemMessageS1EnteredPartyRoom             = 1900
)

// PartyRoomListMode is how a party matching room's member list is shown.
type PartyRoomListMode int32

// Member list modes.
const (
	PartyRoomListEntered PartyRoomListMode = iota
	PartyRoomListOpened
	PartyRoomListRevised
)

// PartyRoomChangeMode is what happened to one row of a room's member list.
type PartyRoomChangeMode int32

// Member row changes.
const (
	PartyRoomChangeAdded PartyRoomChangeMode = iota
	PartyRoomChangeUpdated
	PartyRoomChangeRemoved
)
