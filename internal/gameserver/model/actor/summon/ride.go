package summon

// Hungry reports whether this pet is fed below its hungry limit. A servitor
// is never hungry.
func (a *Actor) Hungry() bool { return a.hungryHalved() }
