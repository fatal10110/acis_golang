package npc

// WyvernRules are the npcs.properties wyvern ride settings: the strider
// level RequiredStriderLevel and the B-grade crystal count
// RequiredCrystalsNumber a ride asks for.
type WyvernRules struct {
	StriderLevel int
	Crystals     int
}

// DefaultWyvernRules are the wyvern ride settings npcs.properties reads
// when it names none: a level 55 strider and 10 crystals.
func DefaultWyvernRules() WyvernRules { return WyvernRules{StriderLevel: 55, Crystals: 10} }
