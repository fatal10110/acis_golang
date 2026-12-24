package cast

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"

// SummonActor adapts a live summon to PlayableActor.
type SummonActor struct{ *summon.Actor }

// MagicAttackSpeed is the summon's casting speed in whole points.
func (a SummonActor) MagicAttackSpeed() int { return int(a.MAtkSpd()) }

// ConsumeMP pays one of the summon's own skill MP costs.
func (a SummonActor) ConsumeMP(amount float64) { a.ReduceMP(amount) }

// SkillItemCount reads the owner's inventory: a summon's skill item cost is
// checked against the stack its owner carries.
func (a SummonActor) SkillItemCount(itemID int) int { return a.OwnerItemCount(int32(itemID)) }

// ActingPlayerInOlympiad reports whether the summon's owner is in Olympiad
// mode; an ownerless summon never is.
func (a SummonActor) ActingPlayerInOlympiad() bool {
	owner := a.SummonOwner()
	return owner != nil && owner.OlympiadMode()
}
