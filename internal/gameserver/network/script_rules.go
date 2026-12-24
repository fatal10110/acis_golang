package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// scriptRules carries out the writes a script asks of live
// (player.ScriptRules): the same rules a class master, a GM or an equip runs,
// each on the script's goroutine before the script's call returns, but for the
// skill call.
type scriptRules struct{ live *livePlayer }

// newScriptRules returns the rules of the scripts' writes to live.
func newScriptRules(live *livePlayer) player.ScriptRules {
	r := scriptRules{live: live}
	return player.ScriptRules{Class: r, Clan: r, Gear: r, Skills: r}
}

// ChangeClass runs the occupation change every class change makes. A class
// with no template loaded changes nothing and is logged: every class's
// template is expected to load.
func (r scriptRules) ChangeClass(classID int) {
	l := r.live.link
	if tmpl, ok := l.scriptClassTemplate(r.live, classID); ok {
		l.promoter(r.live).ChangeOccupation(r.live.Character, r.live, classID, tmpl)
	}
}

// SetBaseClass moves the base class, and the base body with it, under the
// template rule of ChangeClass.
func (r scriptRules) SetBaseClass(classID int) {
	l := r.live.link
	if tmpl, ok := l.scriptClassTemplate(r.live, classID); ok {
		l.setLiveBaseClass(r.live, classID, tmpl)
	}
}

func (r scriptRules) MakeNoble() {
	r.live.link.promoter(r.live).MakeNoble(r.live.Character, r.live)
}

func (r scriptRules) AddReputation(points int) { r.live.link.addScriptClanReputation(r.live, points) }

func (r scriptRules) TakeOff(objectID int32) { r.live.link.unequipTakenItem(r.live, objectID) }

// CallSkill runs the cast on live's own queue, which owns the caster state the
// skill's handlers touch: a script calls it from any queue (an NPC hook, a
// dying hook). From a hook on that queue it runs inside the call.
func (r scriptRules) CallSkill(targetID int32, ref modelskill.Ref) {
	onOwnQueue(r.live, r.live.OnOwnQueue(), func() { r.live.link.callSkill(r.live, targetID, ref) })
}

// scriptClassTemplate returns the template of classID, logging its
// absence.
func (l *GameClientLink) scriptClassTemplate(live *livePlayer, classID int) (*player.Template, bool) {
	if l.templates != nil {
		if tmpl, ok := l.templates.Get(classID); ok {
			return tmpl, true
		}
	}
	l.log.Error().Int32("object_id", live.ObjectID()).Int("class_id", classID).Msg("script class change: no template loaded")
	return nil, false
}
