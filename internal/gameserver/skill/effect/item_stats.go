package effect

import "github.com/fatal10110/acis_golang/shared/skill/modbuild"

// ItemOwner is the owner and item enchant-data source for the stat
// functions one equipped item instance's Modifiers contribute. As a
// ModOwner it is Inst alone (see ModOwner.Is).
type ItemOwner = modbuild.ItemOwner

// ItemModifierFuncs builds the stat functions owner.Tmpl.Modifiers
// contributes while equipped, attributed to owner.
func ItemModifierFuncs(owner ItemOwner) ([]Mod, error) {
	return modbuild.ItemModifierFuncs(owner, ModOwnerItem)
}

// OfItem reports whether o is an item with a template (see
// modbuild.AttachOwner).
func (o ModOwner) OfItem() bool { return o.item.Tmpl != nil }
