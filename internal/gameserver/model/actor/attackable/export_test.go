package attackable

// ReduceAllHate subtracts amount from every entry's hate, uncapped in
// either direction. Entries are kept even once negative.
func (h *HateTable) ReduceAllHate(amount float64) { h.t.reduceAll(amount) }

// Hate returns the owner's hate against target, or 0 if target is not in
// the table.
func (h *HateTable) Hate(target Combatant) float64 {
	if h == nil {
		return 0
	}
	return h.t.hate(target)
}
