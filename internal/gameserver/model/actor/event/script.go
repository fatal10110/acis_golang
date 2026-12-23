package event

// ItemsTaken reports units of ItemID a script or a summon-friend teleport
// took from the character, with the chat line naming them; Short reports a take that found too few units
// and removed nothing.
type ItemsTaken struct {
	ItemID int32
	Count  int
	Short  bool
}

func (ItemsTaken) event() {}

// SoundPlayed reports a sound File played for the character alone, bound to
// nothing and at no location.
type SoundPlayed struct{ File string }

func (SoundPlayed) event() {}

// HennaListShown asks for the character's dye list to be shown to it, its
// dyes' stat bonuses just recomputed.
type HennaListShown struct{}

func (HennaListShown) event() {}

// ScreenMessageShown reports Text shown at the top center of the
// character's screen for DurationMs milliseconds.
type ScreenMessageShown struct {
	Text       string
	DurationMs int32
}

func (ScreenMessageShown) event() {}

// GroupScreenMessageShown reports Text shown at the top center of the
// screen of every member of the character's party, or of the command
// channel that party is in when Channel is set, for DurationMs
// milliseconds. The members are the group's as the event is handled.
type GroupScreenMessageShown struct {
	Text       string
	DurationMs int32
	Channel    bool
}

func (GroupScreenMessageShown) event() {}

// MultisellRequested asks for the multisell list List to be shown to the
// character as the civilian NPC ObjectID offers it.
type MultisellRequested struct {
	ObjectID int32
	List     string
}

func (MultisellRequested) event() {}

// WarehouseWithdrawOpened asks for the character's private warehouse to
// become its active one and for its withdrawal window to open, after its
// client is released.
type WarehouseWithdrawOpened struct{}

func (WarehouseWithdrawOpened) event() {}
