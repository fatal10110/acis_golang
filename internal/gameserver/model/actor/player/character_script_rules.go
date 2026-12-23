package player

import modelskill "github.com/fatal10110/acis_golang/shared/model/skill"

// ScriptRules carry out the writes a script asks of one character that reach
// past the character itself. Every write but CallSkill is done, its frames
// sent, when the call returns. A write asked of a character without them
// panics: the script's invocation aborts and is logged, and the write is not
// lost unseen.
type ScriptRules struct {
	Class  ScriptClassRules
	Clan   ScriptClanRules
	Gear   ScriptGearRules
	Skills ScriptSkillRules
}

// ScriptClassRules change what the character is.
type ScriptClassRules interface {
	// ChangeClass moves the character to classID as every occupation change
	// does: the change's visual, the new class and its template, the transfer
	// message, the party and clan rows, and the automatic skills. It does
	// nothing while another class change of the character is in progress.
	ChangeClass(classID int)
	// SetBaseClass makes classID the character's base class, with that
	// class's template as the base body.
	SetBaseClass(classID int)
	// MakeNoble makes the character a noblesse: the noble skills, its skill
	// list and UserInfo showing them, the status stored at once.
	MakeNoble()
}

// ScriptClanRules change the character's clan.
type ScriptClanRules interface {
	// AddReputation adds points to the clan's reputation and shows the
	// members in the world the change.
	AddReputation(points int)
}

// ScriptGearRules change what the character wears.
type ScriptGearRules interface {
	// TakeOff takes the worn item objectID off with no chat line: its slot is
	// cleared, the equipment's effects are recomputed and the character's
	// look is resent.
	TakeOff(objectID int32)
}

// ScriptSkillRules make the character use skills.
type ScriptSkillRules interface {
	// CallSkill makes the character use ref on the creature targetID at once:
	// the cast animation shows, and the skill's effects land with no cast
	// time, cost, reuse or target check. It runs inside the call when the
	// caller is on the character's own queue (OnOwnQueue), else on that queue
	// later, unless the character has begun leaving the world by then.
	CallSkill(targetID int32, ref modelskill.Ref)
}

// SetScriptRules wires what carries out the scripts' writes to c, called once
// when c is attached, before c is published into the world.
func (c *Character) SetScriptRules(r ScriptRules) { c.scriptRules = r }
