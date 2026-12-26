package npc

// Merchant reports whether f is a merchant type, one a buylist purchase or
// try-on may target.
func (f *Folk) Merchant() bool {
	return kindIn(hostileKind(f.Instance), familyMerchant)
}

// MercenaryManager reports whether f is a castle mercenary manager, which
// a buylist purchase may also target.
func (f *Folk) MercenaryManager() bool {
	return hostileKind(f.Instance) == KindMercenaryManagerNpc
}

// BuysItems reports whether players may sell items to f: a merchant-type
// NPC or a mercenary manager.
func (f *Folk) BuysItems() bool { return f.Merchant() || f.MercenaryManager() }
