package npc

import "strconv"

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

// BoughtPage is the page f shows after a purchase, data/html/<dir>/<npcId>-bought.htm
// in its fisherman or merchant folder, and whether f has such a folder: a
// mercenary manager has none.
func (f *Folk) BoughtPage() (string, bool) {
	dir := "merchant"
	switch {
	case hostileKind(f.Instance) == KindFisherman:
		dir = "fisherman"
	case !f.Merchant():
		return "", false
	}
	return "data/html/" + dir + "/" + strconv.Itoa(f.NpcID()) + "-bought.htm", true
}
