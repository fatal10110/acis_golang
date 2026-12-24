package skill

import modelskill "github.com/fatal10110/acis_golang/shared/model/skill"

// Message is one outcome of a skill use that someone is told about. The set
// is closed: every kind is declared in this package and marked below. Whoever
// sends messages to clients handles each kind and reports one it does not
// know, so a new kind is never dropped unnoticed.
type Message interface{ skillMessage() }

// ChanceConditionFailed is a triggered cast refused by one of its skill's
// <cond> clauses. Its message goes to the owner, as a failed cast's does.
type ChanceConditionFailed struct {
	Skill  *modelskill.Definition
	Clause modelskill.ConditionClause
}

// ChanceWeaponNotAllowed is a triggered cast refused because its skill
// needs a weapon or shield type the owner does not hold. Its message goes
// to the owner, as a failed cast's does.
type ChanceWeaponNotAllowed struct {
	Skill *modelskill.Definition
}

// WeaponSkillActivated is a weapon's on-magic skill about to run for a
// player caster. Its message goes to that player before the skill's own
// results.
type WeaponSkillActivated struct {
	Skill *modelskill.Definition
}

func (AttackFailedMessage) skillMessage()        {}
func (CasterVitalsChanged) skillMessage()        {}
func (ChanceConditionFailed) skillMessage()      {}
func (ChanceWeaponNotAllowed) skillMessage()     {}
func (Counterattack) skillMessage()              {}
func (CraftWhileOperatingMessage) skillMessage() {}
func (CropHarvested) skillMessage()              {}
func (Damage) skillMessage()                     {}
func (DamageReceived) skillMessage()             {}
func (Dodge) skillMessage()                      {}
func (DoorUnlockFailedMessage) skillMessage()    {}
func (DoorUnlockUnableMessage) skillMessage()    {}
func (DrainHalfSucceededMessage) skillMessage()  {}
func (FishingAction) skillMessage()              {}
func (FishingCast) skillMessage()                {}
func (InvalidTargetMessage) skillMessage()       {}
func (Lethal) skillMessage()                     {}
func (MagicResist) skillMessage()                {}
func (ManaDamageMissedMessage) skillMessage()    {}
func (ManaDrain) skillMessage()                  {}
func (ManorMessage) skillMessage()               {}
func (NothingInsideMessage) skillMessage()       {}
func (OpponentMPReducedMessage) skillMessage()   {}
func (PreparedForReuseMessage) skillMessage()    {}
func (RecipeBookOpened) skillMessage()           {}
func (Resisted) skillMessage()                   {}
func (SlotsFullMessage) skillMessage()           {}
func (SummonFriendRefused) skillMessage()        {}
func (WeaponSkillActivated) skillMessage()       {}
