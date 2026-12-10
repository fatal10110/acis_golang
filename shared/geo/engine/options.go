package engine

const (
	defaultMaxObstacleHeight     = 32
	defaultPartOfCharacterHeight = 75
)

// Options controls engine behavior.
type Options struct {
	MaxObstacleHeight int

	// PartOfCharacterHeight is the percentage of an actor's full body
	// height (collision height * 2) used as its line-of-sight eye level.
	PartOfCharacterHeight int
}

// DefaultOptions returns the shipped geo-engine defaults.
func DefaultOptions() Options {
	return Options{MaxObstacleHeight: defaultMaxObstacleHeight, PartOfCharacterHeight: defaultPartOfCharacterHeight}
}
