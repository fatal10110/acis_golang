package network

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/classchange"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc/dialog"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
)

// Plain chat lines of the subclass dialog.
const (
	noSubclassesText     = "There are no sub classes available at this time."
	subclassRevertedText = "The sub class could not be added, you have been reverted to your base class."
)

// classChange is one class change between its request, on the player's
// queue, and the switch, back on that queue once its rows are written and
// the new class's read.
type classChange struct {
	kind  playersave.ClassChangeKind
	index int
	// sub is the subclass an add or a replace puts in slot index.
	sub player.SubClass
	// replaced is the subclass a replace takes out of slot index, put back
	// when the replace's write fails.
	replaced player.SubClass
	folk     *npc.Folk
	done     <-chan playersave.ClassChangeResult
	queued   bool
}

// subclassBypass runs a village master's Subclass command for live: the
// subclass menus, and the add, change and replace actions. It reports false
// when it has started a class change, whose end sends the closing
// ActionFailed once the new class is in place.
func (l *GameClientLink) subclassBypass(live *livePlayer, f *npc.Folk, command string) bool {
	// A summon cast still resolving its pet holds the casting state.
	if live.CastingNow() || live.AllSkillsDisabled() || live.SummonSlot().Restoring() {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSubclassNoChangeWhileSkillInUse))
		return true
	}
	// A subclass command makes a registered noble ineligible to compete.
	l.leaveOlympiadOnSubclass(live)
	cmd := dialog.ParseSubclassCommand(command)
	subs := live.Subclasses()
	base := live.BaseClassID()
	master := speaker(f)
	pages := l.pages()
	var page string
	switch cmd.Choice {
	case 0:
		page = master.SubclassPage(pages, "SubClass", "")
	case 1:
		if !l.subclassMenuAllowed(live) {
			return true
		}
		if len(subs) >= player.MaxSubclasses {
			page = master.SubclassPage(pages, "SubClass_Fail", "")
			break
		}
		avail := master.AvailableSubclasses(base, subs)
		if len(avail) == 0 {
			live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, noSubclassesText))
			return true
		}
		page = master.SubclassPage(pages, "SubClass_Add", dialog.SubclassAddList(avail))
	case 2:
		if !l.subclassMenuAllowed(live) {
			return true
		}
		if len(subs) == 0 {
			page = master.SubclassPage(pages, "SubClass_ChangeNo", "")
			break
		}
		if list := master.SubclassChangeList(base, subs); list != "" {
			page = master.SubclassPage(pages, "SubClass_Change", list)
		} else {
			page = master.SubclassPage(pages, "SubClass_ChangeNotFound", "")
		}
	case 3:
		if len(subs) == 0 {
			page = master.SubclassPage(pages, "SubClass_ModifyEmpty", "")
			break
		}
		page = master.SubclassModifyPage(pages, subs)
	case 4:
		if !l.subclassActionAllowed(live) {
			return true
		}
		// every refusal reason answers the same page
		if live.AddSubclassRefusal(subs, l.playerConfig().SubclassWithoutQuests) != player.SubclassAddAllowed || !master.ValidNewSubclass(base, subs, cmd.One) {
			page = master.SubclassPage(pages, "SubClass_Fail", "")
			break
		}
		return l.beginClassChange(live, &classChange{kind: playersave.ClassChangeAdd, index: len(subs) + 1, sub: player.NewSubClass(cmd.One, len(subs)+1, l.levels), folk: f})
	case 5:
		if !l.subclassActionAllowed(live) {
			return true
		}
		if live.ClassIndex() == cmd.One {
			page = master.SubclassPage(pages, "SubClass_Current", "")
			break
		}
		classID := base
		if cmd.One != 0 {
			sub, ok := live.Subclass(cmd.One)
			if !ok {
				return true
			}
			classID = sub.ClassID
		}
		if !master.Teaches(classID) {
			return true
		}
		live.EffectList().StopAll()
		l.broadcastCharacterInfo(live)
		return l.beginClassChange(live, &classChange{kind: playersave.ClassChangeSwitch, index: cmd.One, folk: f})
	case 6:
		// Only a slot live holds may be replaced (#5063); the refusal gets
		// the bypass's closing ActionFailed.
		if _, held := live.Subclass(cmd.One); !held {
			return true
		}
		avail := master.AvailableSubclasses(base, subs)
		if len(avail) == 0 {
			live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, noSubclassesText))
			return true
		}
		page = master.SubclassPage(pages, "SubClass_ModifyChoice"+string(rune('0'+cmd.One)), dialog.SubclassReplaceList(cmd.One, avail))
	case 7:
		if !l.subclassActionAllowed(live) {
			return true
		}
		// The slot comes from a replace menu link and must be one live
		// holds (#5063): replacing an empty slot would add a subclass past
		// the add gates.
		if _, held := live.Subclass(cmd.One); !held || !master.ValidNewSubclass(base, subs, cmd.Two) {
			return true
		}
		return l.beginClassChange(live, &classChange{kind: playersave.ClassChangeReplace, index: cmd.One, sub: player.NewSubClass(cmd.Two, cmd.One, l.levels), folk: f})
	default:
		// Only choices 0 to 7 are ever offered, and a command must be one
		// of the links last sent.
		return true
	}
	l.sendFilePage(live, f.ObjectID(), pages.file, page, 0)
	return true
}

// subclassMenuAllowed applies the add and change menus' gates: no summon
// out and not overweight, each refused with its message.
func (l *GameClientLink) subclassMenuAllowed(live *livePlayer) bool {
	switch {
	case live.SummonSlot().Out():
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCantSubclassWithSummonedServitor))
		return false
	case live.Overweight():
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotSubclassWhileOverweight))
		return false
	}
	return true
}

// subclassActionAllowed is the reuse gate of the add, change and replace
// actions: one per SubclassDelay. The gate is the connection's, so a
// restart and a new selection keep it. A refused action answers nothing of
// its own. It runs in a bypass, which the connection's read loop waits on.
func (l *GameClientLink) subclassActionAllowed(live *livePlayer) bool {
	// a reuse gate on wall time, as the other client gates are
	return live.performFloodProtected(floodProtectorSubclass, l.playerConfig().SubclassDelay, time.Now())
}

// beginClassChange starts ch on live's queue: it takes the class-change
// lock, puts an added or replacing subclass in its slot, copies the state
// the change saves, and queues the subclass rows' writes, that save and the
// new class's reads on live's persistence lane. The connection then waits
// for them (finishPendingClassChange) before the switch runs on live's
// queue again. A lock already held, or a class with no template, ends the
// request as a refused change does.
func (l *GameClientLink) beginClassChange(live *livePlayer, ch *classChange) bool {
	classID := ch.sub.ClassID
	if ch.kind == playersave.ClassChangeSwitch {
		classID = live.BaseClassID()
		if ch.index != 0 {
			sub, _ := live.Subclass(ch.index)
			classID = sub.ClassID
		}
	}
	tmpl, ok := l.templates.Get(classID)
	if !ok {
		l.log.Error().Int32("object_id", live.ObjectID()).Int("class_id", classID).Msg("class change: no template loaded")
		return true
	}
	if !live.TryLockClassChange() {
		l.refusedClassChange(live, ch)
		return true
	}
	switch ch.kind {
	case playersave.ClassChangeAdd:
		if !live.AddSubclass(ch.sub) {
			live.UnlockClassChange()
			return true
		}
	case playersave.ClassChangeReplace:
		ch.replaced, _ = live.Subclass(ch.index)
		live.RemoveSubclass(ch.index)
		live.AddSubclass(ch.sub)
		if ch.index == live.ClassIndex() {
			// The slot played is replaced in place: from here on it plays
			// as the fresh subclass.
			live.ReplaceActiveProgression(ch.sub)
		}
	}
	// The change saves the class left, with its effects and reuse timers,
	// before the class switched to is read.
	l.abortFusionTargeting(live)
	ch.done, ch.queued = l.saves.ChangeClass(playersave.ClassChange{
		Player: live.forSave(), Kind: ch.kind, Index: ch.index, Sub: ch.sub, Template: tmpl,
	})
	live.pendingClassChange = ch
	return false
}

// refusedClassChange answers a change whose lock is already held, as a
// refused add, switch and replace are answered.
func (l *GameClientLink) refusedClassChange(live *livePlayer, ch *classChange) {
	switch ch.kind {
	case playersave.ClassChangeSwitch:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSubclassTransferCompleted))
	case playersave.ClassChangeReplace:
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, subclassRevertedText))
	}
}

// finishPendingClassChange waits, on the connection's goroutine, for the
// persistence of a class change the last request started, then completes it
// on live's queue. The connection reads nothing more from the client
// meanwhile, so the change ends before the player's next request runs.
func (l *GameClientLink) finishPendingClassChange(live *livePlayer) {
	if live == nil {
		return
	}
	ch := live.pendingClassChange
	if ch == nil {
		return
	}
	live.pendingClassChange = nil
	var res playersave.ClassChangeResult
	if ch.queued {
		res = <-ch.done
	}
	onLive(live, func() { l.completeClassChange(live, ch, res) })
}

// completeClassChange switches live to ch's class with the rows read for
// it, releases the class-change lock and answers the request: a subclass
// added or replaced is announced and the master's confirmation shown, a
// switch is announced alone. An add whose subclass could not be written
// takes it back and changes nothing; a replace that could not be written
// puts the replaced subclass back and falls back to the base class. A change
// whose persistence never ran, or aborted, takes back the slot it filled and
// releases the lock alone; one refused over a write still held also puts a
// replaced subclass back, so nothing has changed.
func (l *GameClientLink) completeClassChange(live *livePlayer, ch *classChange, res playersave.ClassChangeResult) {
	defer live.SendFrame(serverpackets.FrameActionFailed())
	if !ch.queued || res.Aborted {
		if ch.kind != playersave.ClassChangeSwitch {
			live.RemoveSubclass(ch.index)
		}
		if ch.kind == playersave.ClassChangeReplace && res.Refused {
			l.restoreReplacedSubclass(live, ch)
		}
		live.UnlockClassChange()
		return
	}
	index := ch.index
	if !res.Written {
		live.RemoveSubclass(ch.index)
		if ch.kind == playersave.ClassChangeAdd {
			live.UnlockClassChange()
			return
		}
		l.restoreReplacedSubclass(live, ch)
		index = 0
	}
	l.switchClass(live, index, res.Class)
	live.UnlockClassChange()
	switch {
	case !res.Written:
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, subclassRevertedText))
	case ch.kind == playersave.ClassChangeSwitch:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSubclassTransferCompleted))
	default:
		name := "SubClass_AddOk"
		if ch.kind == playersave.ClassChangeReplace {
			name = "SubClass_ModifyOk"
		}
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageAddNewSubclass))
		pages := l.pages()
		page := speaker(ch.folk).SubclassPage(pages, name, "")
		l.sendFilePage(live, ch.folk.ObjectID(), pages.file, page, 0)
	}
}

// restoreReplacedSubclass puts back in its emptied slot the subclass ch was to
// replace, still stored whole (#5074), at the progression it was taken out
// with.
func (l *GameClientLink) restoreReplacedSubclass(live *livePlayer, ch *classChange) {
	live.AddSubclass(ch.replaced)
	if ch.index == live.ClassIndex() {
		live.ReplaceActiveProgression(ch.replaced)
	}
}

// switchClass makes class index live's active class, with rows its saved
// state. The switch runs on live's queue and reports each part of live's view
// to it as it goes (classchange.Switcher.Switch); Emit turns the reports into
// their packets.
func (l *GameClientLink) switchClass(live *livePlayer, index int, rows classchange.Rows) {
	switcher := classchange.Switcher{
		Templates: l.templates,
		Skills:    l.skills,
		AutoLearn: l.playerConfig().AutoLearnSkills,
		Recipes:   l.craft,
		Hennas:    l.belongings.hennaTable,
		World:     l.world,
		Clans:     l.clanService(),
		Sieges:    l.sieges,
		Log:       l.log,
	}
	// A nil registry or journal stays a nil interface.
	if l.parties != nil {
		switcher.Parties = l.parties
	}
	if l.journals != nil {
		switcher.Journals = l.journals
	}
	switcher.Switch(live.Character, live.shortcuts, live, index, rows)
}
