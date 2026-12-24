package player

// FestivalRoster tells who is signed up for a Festival of Darkness. Any
// goroutine may call it.
type FestivalRoster interface {
	IsParticipant(objectID int32) bool
}

// FestivalParticipant reports whether c is signed up for a Festival of
// Darkness. A character with no roster attached is not.
func (c *Character) FestivalParticipant() bool {
	p := c.festival.Load()
	return p != nil && *p != nil && (*p).IsParticipant(c.ObjectID())
}
