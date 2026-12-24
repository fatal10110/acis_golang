package event

import "github.com/fatal10110/acis_golang/shared/model/location"

// ChatBanStarted reports that the character's chat ban started for Minutes,
// without end when Minutes is not positive.
type ChatBanStarted struct{ Minutes int32 }

// ChatBanLifted reports that the character's chat ban ended.
type ChatBanLifted struct{}

// JailTermStarted reports that a jail term of Minutes started; one without end
// is not reported.
type JailTermStarted struct{ Minutes int32 }

// JailEntered reports that the character is being put in jail.
type JailEntered struct{}

// JailLeft reports that the character is being let out of jail.
type JailLeft struct{}

// PunishmentResumed reports, at login, the punishment the character still
// serves, named as messages name it, and the minutes left of it.
type PunishmentResumed struct {
	Punishment  string
	MinutesLeft int32
}

// ObservationInterrupted asks that a character watching from a viewpoint or a
// stadium stop watching where it stands, forgetting the position it left.
type ObservationInterrupted struct{}

// JailMoveRequested asks to teleport the character within Radius of Dest: out
// of jail when Release is set, else into it. A move refused because another
// teleport is landing is made once that one lands, when it is still due.
type JailMoveRequested struct {
	Dest    location.Location
	Radius  int
	Release bool
}

func (ChatBanStarted) event()         {}
func (ChatBanLifted) event()          {}
func (JailTermStarted) event()        {}
func (JailEntered) event()            {}
func (JailLeft) event()               {}
func (PunishmentResumed) event()      {}
func (ObservationInterrupted) event() {}
func (JailMoveRequested) event()      {}
