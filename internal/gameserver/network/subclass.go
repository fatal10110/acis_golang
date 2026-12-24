package network

import (
	"context"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/classchange"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
)

// classChangeTimeout bounds the persistence work of one class change.
const classChangeTimeout = 5 * time.Second

// Plain chat lines of the subclass dialog.
const (
	noSubclassesText     = "There are no sub classes available at this time."
	subclassRevertedText = "The sub class could not be added, you have been reverted to your base class."
)

// classChangeKind is what a class change does before it switches class.
type classChangeKind int

const (
	// classChangeSwitch switches to a class already held.
	classChangeSwitch classChangeKind = iota
	// classChangeAdd adds a subclass in a new slot, then switches to it.
	classChangeAdd
	// classChangeReplace replaces the subclass of a slot, then switches to
	// it.
	classChangeReplace
)

// classChange is one class change between its request, on the player's
// queue, and the switch, back on that queue once its rows are written and
// the new class's read.
type classChange struct {
	kind  classChangeKind
	index int
	// sub is the subclass an add or a replace puts in slot index.
	sub player.SubClass
	// replaced is the subclass a replace takes out of slot index, put back
	// when the replace's write fails.
	replaced player.SubClass
	folk     *npc.Folk
	done     chan classChangeRows
	queued   bool
}

// classChangeRows is what the persistence lane hands back: whether an add
// or a replace wrote its subclass, and the rows of the class switched to.
type classChangeRows struct {
	// aborted is set when the persistence job ended without returning,
	// having panicked: what it wrote is unknown, so the change is undone
	// as one that never ran.
	aborted bool
	// refused is set with aborted when the job wrote nothing, over an older
	// write of the character that has not landed.
	refused bool
	written bool
	class   classchange.Rows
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
	cmd := npc.ParseSubclassCommand(command)
	subs := live.Subclasses()
	base := live.BaseClassID()
	pages := l.pages()
	var page string
	switch cmd.Choice {
	case 0:
		page = f.SubclassPage(pages, "SubClass", "")
	case 1:
		if !l.subclassMenuAllowed(live) {
			return true
		}
		if len(subs) >= player.MaxSubclasses {
			page = f.SubclassPage(pages, "SubClass_Fail", "")
			break
		}
		avail := f.AvailableSubclasses(base, subs)
		if len(avail) == 0 {
			live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, noSubclassesText))
			return true
		}
		page = f.SubclassPage(pages, "SubClass_Add", npc.SubclassAddList(avail))
	case 2:
		if !l.subclassMenuAllowed(live) {
			return true
		}
		if len(subs) == 0 {
			page = f.SubclassPage(pages, "SubClass_ChangeNo", "")
			break
		}
		if list := f.SubclassChangeList(base, subs); list != "" {
			page = f.SubclassPage(pages, "SubClass_Change", list)
		} else {
			page = f.SubclassPage(pages, "SubClass_ChangeNotFound", "")
		}
	case 3:
		if len(subs) == 0 {
			page = f.SubclassPage(pages, "SubClass_ModifyEmpty", "")
			break
		}
		page = f.SubclassModifyPage(pages, subs)
	case 4:
		if !l.subclassActionAllowed(live) {
			return true
		}
		// every refusal reason answers the same page
		if live.AddSubclassRefusal(subs, l.playerConfig().SubclassWithoutQuests) != player.SubclassAddAllowed || !f.ValidNewSubclass(base, subs, cmd.One) {
			page = f.SubclassPage(pages, "SubClass_Fail", "")
			break
		}
		return l.beginClassChange(live, &classChange{kind: classChangeAdd, index: len(subs) + 1, sub: player.NewSubClass(cmd.One, len(subs)+1, l.levels), folk: f})
	case 5:
		if !l.subclassActionAllowed(live) {
			return true
		}
		if live.ClassIndex() == cmd.One {
			page = f.SubclassPage(pages, "SubClass_Current", "")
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
		if !f.Teaches(classID) {
			return true
		}
		live.EffectList().StopAll()
		l.broadcastCharacterInfo(live)
		return l.beginClassChange(live, &classChange{kind: classChangeSwitch, index: cmd.One, folk: f})
	case 6:
		// Only a slot live holds may be replaced (#5063); the refusal gets
		// the bypass's closing ActionFailed.
		if _, held := live.Subclass(cmd.One); !held {
			return true
		}
		avail := f.AvailableSubclasses(base, subs)
		if len(avail) == 0 {
			live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, noSubclassesText))
			return true
		}
		page = f.SubclassPage(pages, "SubClass_ModifyChoice"+string(rune('0'+cmd.One)), npc.SubclassReplaceList(cmd.One, avail))
	case 7:
		if !l.subclassActionAllowed(live) {
			return true
		}
		// The slot comes from a replace menu link and must be one live
		// holds (#5063): replacing an empty slot would add a subclass past
		// the add gates.
		if _, held := live.Subclass(cmd.One); !held || !f.ValidNewSubclass(base, subs, cmd.Two) {
			return true
		}
		return l.beginClassChange(live, &classChange{kind: classChangeReplace, index: cmd.One, sub: player.NewSubClass(cmd.Two, cmd.One, l.levels), folk: f})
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
	if ch.kind == classChangeSwitch {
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
	case classChangeAdd:
		if !live.AddSubclass(ch.sub) {
			live.UnlockClassChange()
			return true
		}
	case classChangeReplace:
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
	charState := live.forSave().Row()
	var skillState skillstate.SaveState
	if l.skills != nil {
		skillState = l.skills.SaveState(live.Character)
	}
	ch.done = make(chan classChangeRows, 1)
	ch.queued = l.persist.Enqueue(live.ObjectID(), func() {
		// The lane recovers a panicking job, so the answer is sent from a
		// defer: a job that never returns its rows still ends the change,
		// as aborted, and the connection waiting on done goes on.
		rows := classChangeRows{aborted: true}
		defer func() { ch.done <- rows }()
		// The change clears and reads rows by class index, so every older
		// write of the character has to land first: a shortcut or skill of a
		// replaced subclass written later would turn up in the class that
		// took its slot, and one of the class switched to would be missing
		// from what is read. While one keeps failing nothing changes.
		l.persist.WriteHeld(live.ObjectID())
		if l.persist.Holds(live.ObjectID()) {
			l.log.Error().Err(persist.ErrWritesHeld).Int32("object_id", live.ObjectID()).Msg("class change refused")
			rows.refused = true
			return
		}
		rows = l.writeClassChange(live.ObjectID(), ch, tmpl, charState, skillState)
	})
	live.pendingClassChange = ch
	return false
}

// refusedClassChange answers a change whose lock is already held, as a
// refused add, switch and replace are answered.
func (l *GameClientLink) refusedClassChange(live *livePlayer, ch *classChange) {
	switch ch.kind {
	case classChangeSwitch:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSubclassTransferCompleted))
	case classChangeReplace:
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, subclassRevertedText))
	}
}

// writeClassChange runs ch's persistence on charID's lane: an added
// subclass's row and starting skills, or a replaced slot's rows cleared and
// the new subclass's written; then the save of the class left; then the
// reads of the class switched to. A replace that fails reads the base
// class instead, which the change then falls back to.
func (l *GameClientLink) writeClassChange(charID int32, ch *classChange, tmpl *player.Template, charState player.SaveState, skillState skillstate.SaveState) classChangeRows {
	ctx, cancel := context.WithTimeout(context.Background(), classChangeTimeout)
	defer cancel()
	rows := classChangeRows{written: true}
	if ch.kind != classChangeSwitch && l.subclasses != nil {
		var err error
		if ch.kind == classChangeReplace {
			err = l.subclasses.Replace(ctx, charID, ch.sub)
		} else {
			err = l.subclasses.Insert(ctx, charID, ch.sub)
		}
		if err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Int("class_index", ch.index).Msg("class change: write subclass")
			rows.written = false
		} else if l.skills != nil {
			if err := l.skills.StoreClassSkills(ctx, charID, int32(ch.index), tmpl.StartingSubclassSkills()); err != nil {
				l.log.Error().Err(err).Int32("object_id", charID).Int("class_index", ch.index).Msg("class change: store starting skills")
			}
		}
	}
	if ch.kind == classChangeReplace && rows.written {
		// The slot's SP is the new subclass's from here on.
		l.charSaves.PaidWritten(charID)
	}
	if !rows.written {
		if ch.kind == classChangeAdd {
			return rows
		}
		// The failed replace left the slot's stored subclass whole (#5074):
		// the replacing one must not be written over its row.
		kept := charState.Subclasses[:0]
		for _, sub := range charState.Subclasses {
			if sub.Index != ch.index {
				kept = append(kept, sub)
			}
		}
		charState.Subclasses = kept
	}
	if l.roster != nil {
		if err := l.roster.Save(ctx, charState); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: save player")
		}
	}
	if l.skills != nil {
		if err := l.skills.Save(ctx, skillState); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: save skill state")
		}
	}
	index := ch.index
	if !rows.written {
		index = 0
	}
	l.readClassRows(ctx, charID, index, &rows)
	return rows
}

// readClassRows reads into rows what class index keeps: its learned skills
// and saved skill state, its shortcuts and hennas, and, for the base class,
// the recipe book. A failed read leaves that part empty; it is logged.
func (l *GameClientLink) readClassRows(ctx context.Context, charID int32, index int, rows *classChangeRows) {
	var err error
	if l.skills != nil {
		if rows.class.Skills, err = l.skills.LoadClassSkills(ctx, charID, int32(index)); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: load skills")
		}
	}
	if l.belongings.shortcuts != nil {
		if rows.class.Shortcuts, err = l.belongings.shortcuts.ListByOwner(ctx, charID, index); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: list shortcuts")
		}
	}
	if l.belongings.hennas != nil {
		if rows.class.Hennas, err = l.belongings.hennas.ListByOwner(ctx, charID, index); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: list hennas")
		}
	}
	if index == 0 && l.belongings.recipeBooks != nil {
		if rows.class.Recipes, err = l.belongings.recipeBooks.ListByOwner(ctx, charID); err != nil {
			l.log.Error().Err(err).Int32("object_id", charID).Msg("class change: list recipe book")
		}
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
	var rows classChangeRows
	if ch.queued {
		rows = <-ch.done
	}
	onLive(live, func() { l.completeClassChange(live, ch, rows) })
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
func (l *GameClientLink) completeClassChange(live *livePlayer, ch *classChange, rows classChangeRows) {
	defer live.SendFrame(serverpackets.FrameActionFailed())
	if !ch.queued || rows.aborted {
		if ch.kind != classChangeSwitch {
			live.RemoveSubclass(ch.index)
		}
		if ch.kind == classChangeReplace && rows.refused {
			l.restoreReplacedSubclass(live, ch)
		}
		live.UnlockClassChange()
		return
	}
	index := ch.index
	if !rows.written {
		live.RemoveSubclass(ch.index)
		if ch.kind == classChangeAdd {
			live.UnlockClassChange()
			return
		}
		l.restoreReplacedSubclass(live, ch)
		index = 0
	}
	l.switchClass(live, index, rows)
	live.UnlockClassChange()
	switch {
	case !rows.written:
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, subclassRevertedText))
	case ch.kind == classChangeSwitch:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageSubclassTransferCompleted))
	default:
		name := "SubClass_AddOk"
		if ch.kind == classChangeReplace {
			name = "SubClass_ModifyOk"
		}
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageAddNewSubclass))
		pages := l.pages()
		page := ch.folk.SubclassPage(pages, name, "")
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
func (l *GameClientLink) switchClass(live *livePlayer, index int, rows classChangeRows) {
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
	switcher.Switch(live.Character, live.shortcuts, live, index, rows.class)
}
