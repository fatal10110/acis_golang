package wireconst

// MoveType is how a mover travels: on the ground, swimming or flying.
type MoveType uint8

// Move types.
const (
	MoveTypeGround MoveType = iota
	MoveTypeSwim
	MoveTypeFly
)
