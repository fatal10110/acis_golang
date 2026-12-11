package modbuild

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
)

// Owner is the plain owner type, for a holder that only needs to know what
// attached a modifier, such as a client: a skill level, an equipped item, or
// the augmentation an equipped item carries. It is comparable, and the zero
// Owner never equals one of those.
type Owner struct {
	skill   modelskill.Ref
	item    ItemOwner
	augment *item.Instance
}

var _ AttachOwner[Owner] = Owner{}

// OwnerSkill identifies a Mod attached by a skill level.
func OwnerSkill(ref modelskill.Ref) Owner { return Owner{skill: ref} }

// OwnerItem identifies a Mod attached by an equipped item instance.
func OwnerItem(src ItemOwner) Owner { return Owner{item: src} }

// OwnerAugmentation identifies a Mod attached by the augmentation an
// equipped item instance carries: its bonuses are attached and removed
// apart from the item's own functions.
func OwnerAugmentation(inst *item.Instance) Owner { return Owner{augment: inst} }

// Is reports whether o is other. An item owner is its instance alone (see
// ItemOwner).
func (o Owner) Is(other Owner) bool {
	if o.item.Inst != nil || other.item.Inst != nil {
		return o.item.Inst == other.item.Inst
	}
	return o == other
}

// EnchantedItem reads the item of an item owner for an enchant op. Any other
// owner has no item and reads as level zero.
func (o Owner) EnchantedItem() modifier.EnchantedItem { return o.item.EnchantedItem() }

// OfItem reports whether o is an item with a template.
func (o Owner) OfItem() bool { return o.item.Tmpl != nil }
