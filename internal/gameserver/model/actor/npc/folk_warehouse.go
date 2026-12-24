package npc

// Warehouse reports whether f keeps warehouses: a deposit or withdrawal
// needs one selected and in reach.
func (f *Folk) Warehouse() bool {
	return kindIn(hostileKind(f.Instance), familyWarehouse)
}
