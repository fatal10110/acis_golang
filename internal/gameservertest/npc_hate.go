package gameservertest

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"

// HateOf returns the hate table holds against c, 0 when c is not listed or
// table is nil (attackable.HateTable.Snapshot).
func HateOf(table *attackable.HateTable, c attackable.Combatant) float64 {
	for _, e := range table.Snapshot() {
		if e.Attacker.ObjectID() == c.ObjectID() {
			return e.Hate
		}
	}
	return 0
}
