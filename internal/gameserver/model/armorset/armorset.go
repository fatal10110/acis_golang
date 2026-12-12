// Package armorset is shared/model/armorset under the server's import path.
package armorset

import "github.com/fatal10110/acis_golang/shared/model/armorset"

// The armor set model; see the shared package.
type (
	Set   = armorset.Set
	Table = armorset.Table
)

// Enchant6Level is armorset.Enchant6Level.
const Enchant6Level = armorset.Enchant6Level

// NewTable is armorset.NewTable.
func NewTable(sets []Set) *Table { return armorset.NewTable(sets) }
