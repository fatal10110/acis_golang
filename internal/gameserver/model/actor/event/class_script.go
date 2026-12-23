package event

// UserInfoBroadcast reports a script showing the character anew: its own full
// view to itself, its public view to every player around it.
type UserInfoBroadcast struct{}

func (UserInfoBroadcast) event() {}
