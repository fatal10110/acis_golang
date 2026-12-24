package spawn

// Locator is a spawn as the points it places its NPC at.
type Locator interface {
	// DrawSpawnLocation returns a point the spawn would place its NPC at
	// now and the way it would face there: its one declared point, a
	// weighted pick of its points with a random heading, or a new random
	// point of its territory on every call. ok is false when the territory
	// has no point to draw.
	DrawSpawnLocation() (at Position, ok bool)
}
