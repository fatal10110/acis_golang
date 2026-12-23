package event

// ClanInfoBroadcast reports a script showing every online member of the
// character's clan the clan's header.
type ClanInfoBroadcast struct{}

func (ClanInfoBroadcast) event() {}
