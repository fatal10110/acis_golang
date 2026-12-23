package event

// DoorStatusChanged reports a door's open state, HP and visual damage stage
// as one of its changes left them. It carries the values because it is
// emitted after the change's lock is released, when the door may already
// have changed again.
type DoorStatusChanged struct {
	Opened    bool
	Damage    int
	MaxHP, HP int
}

func (DoorStatusChanged) event() {}
