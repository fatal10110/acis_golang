package wireconst

// StatusType is the numeric id used by StatusUpdate attributes.
type StatusType int32

const (
	StatusCurrentHP   StatusType = 9
	StatusMaxHP       StatusType = 10
	StatusCurrentMP   StatusType = 11
	StatusMaxMP       StatusType = 12
	StatusSP          StatusType = 13
	StatusCurrentLoad StatusType = 14
	StatusMaxLoad     StatusType = 15
	StatusAttackSpeed StatusType = 18
	StatusCastSpeed   StatusType = 24
	StatusKarma       StatusType = 27
	StatusCurrentCP   StatusType = 33
	StatusMaxCP       StatusType = 34
)
