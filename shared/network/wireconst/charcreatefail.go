package wireconst

// CharCreateFailReason is a client-facing character-creation rejection
// reason.
type CharCreateFailReason int32

const (
	CharCreateFailReasonCreationFailed CharCreateFailReason = iota
	CharCreateFailReasonTooManyCharacters
	CharCreateFailReasonNameAlreadyExists
	CharCreateFailReason16EngChars
	CharCreateFailReasonIncorrectName
	CharCreateFailReasonCreateNotAllowed
	CharCreateFailReasonChooseAnotherServer
)
