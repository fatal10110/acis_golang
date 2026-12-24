package event

// AccessRestored reports that the character got back the access level it gave
// up for a while.
type AccessRestored struct{}

func (AccessRestored) event() {}
