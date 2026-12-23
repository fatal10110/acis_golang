package network

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"
	"unicode/utf16"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attack"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/model/henna"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/wire"
)

func (l *GameClientLink) authenticate(ctx context.Context, client *Client, req clientpackets.AuthLogin) (bool, error) {
	loginLink := l.loginLink()
	if loginLink == nil {
		// Deliberate divergence (issue #4742): with no login link the
		// specified flow sends nothing and leaves the client waiting; refusing at once
		// tells the player to retry later instead of hanging the client.
		// A link that drops mid-validation closes silently (Validate).
		client.Session.SendFrame(serverpackets.FrameAuthLoginFail(serverpackets.LoginFailSystemErrorTryLater))
		return false, nil
	}
	// The login server issues sessions only to names that fit its account
	// field, so a longer one is refused here, as the login server would
	// refuse it, without claiming the account or reaching the shared link.
	if !accountNameFits(req.LoginName) {
		client.Session.SendFrame(serverpackets.FrameAuthLoginFail(serverpackets.LoginFailSystemErrorTryLater))
		return false, nil
	}
	// The account is claimed only once the login server approves the keys
	// presented: a connection already holding it is closed then, never on
	// an AuthLogin whose keys may be wrong, so presenting an online
	// account's name cannot disconnect its player.
	ok, err := l.flow.validator.Validate(ctx, client, req, loginLink)
	if !ok || err != nil {
		return ok, err
	}
	if l.clients != nil {
		if evicted, replaced := l.clients.Take(req.LoginName, client); replaced {
			evicted.Session.Evict()
		}
	}
	return true, nil
}

// maxAccountNameUnits is the longest account name, in UTF-16 code units,
// the login server can issue a session for: its credential block holds 14
// name bytes.
const maxAccountNameUnits = 14

// accountNameFits reports whether name is short enough to name an account.
func accountNameFits(name string) bool {
	units := 0
	for _, r := range name {
		units += utf16.RuneLen(r)
		if units > maxAccountNameUnits {
			return false
		}
	}
	return true
}

// The slot a CharSelectInfo highlights: a delete or a restore answers with
// the first slot, every other list with the slot played most recently.
const (
	highlightLastPlayed int32 = -1
	highlightFirst      int32 = 0
)

// sendCharSelectInfo lists client's characters, sends the resulting
// CharSelectInfo highlighting slot active (highlightLastPlayed or
// highlightFirst), and returns the list so the caller can cache it for
// subsequent slot-addressed requests. A list that cannot be read is logged
// and goes out, and is cached, empty: the client stays at character select
// with nothing to pick, and a slot-addressed request is refused as for an
// unknown slot until a later list reads.
func (l *GameClientLink) sendCharSelectInfo(ctx context.Context, client *Client, active int32) []*player.Character {
	chars, slots, err := l.characterSlots(ctx, client.AccountName())
	if err != nil {
		l.log.Error().Err(err).Str("account", client.AccountName()).Msg("list characters")
		chars, slots = nil, nil
	}
	client.Session.SendFrame(serverpackets.FrameCharSelectInfo(client.AccountName(), client.SessionKey().PlayKey1, slots, active))
	return chars
}

// characterSlots reads account's characters and the slot each one shows.
func (l *GameClientLink) characterSlots(ctx context.Context, account string) ([]*player.Character, []serverpackets.CharacterSlot, error) {
	chars, err := l.roster.List(ctx, account)
	if err != nil {
		return nil, nil, err
	}
	slots := make([]serverpackets.CharacterSlot, len(chars))
	now := time.Now() // character select runs on the connection goroutine, off any actor queue
	for i, c := range chars {
		items, err := l.belongings.items.ListByOwner(ctx, c.ID)
		if err != nil {
			return nil, nil, err
		}
		slots[i] = characterSlot(c, items, now)
	}
	return chars, slots, nil
}

// characterSlot builds the character-list entry of a persisted character and
// its items, resolving the deletion countdown display as of now.
func characterSlot(c *player.Character, items []*item.Instance, now time.Time) serverpackets.CharacterSlot {
	x, y, z := c.Position()
	resources := c.ResourceValues()
	slot := serverpackets.CharacterSlot{
		Name: c.CharacterName(), ObjectID: c.ObjectID(), ClanID: c.ClanID(),
		Sex: int32(c.Sex()), Race: int32(c.Race), BaseClassID: int32(c.BaseClassID()), ClassID: int32(c.ClassID()),
		X: int32(x), Y: int32(y), Z: int32(z),
		CurHP: resources.CurrentHP, CurMP: resources.CurrentMP, MaxHP: resources.MaxHP, MaxMP: resources.MaxMP,
		SP: int32(c.SP), Exp: c.Exp, Level: int32(c.CharLevel),
		Karma: int32(c.Karma()), PKKills: int32(c.PKKills), PvPKills: int32(c.PvPKills),
		HairStyle: int32(c.HairStyle), HairColor: int32(c.HairColor), Face: int32(c.Face),
		AccessLevel: int32(c.AccessLevel),
		LastAccess:  c.LastAccess,
		Paperdoll:   item.Paperdoll(items),
	}

	switch {
	case c.AccessLevel < 0:
		slot.DeleteTimerSeconds = -1
	case c.DeleteAt > 0:
		remaining := (c.DeleteAt - now.UnixMilli()) / 1000
		if remaining < 0 {
			remaining = 0
		}
		slot.DeleteTimerSeconds = int32(remaining)
	}
	return slot
}

// restoreItemRows resolves the rows a login restores an inventory from
// against the changes the lazy item persistence task has not written yet, and
// returns the items the inventory is actually rebuilt from.
//
// The lazy task is what makes this necessary. Destroying a whole stack takes
// the instance out of its container in memory and leaves the row's delete to
// the next tick, and the detach flush only writes the items the container
// still holds — so a logout inside the tick window leaves the destroyed
// item's row in place. Without a check here the next login reads that row
// back and hands the player the stack again.
//
// The pending set outranks the table either way: an entry means the row is
// stale. What an entry does not say on its own is whether the item left the
// container or whether its write simply has not landed — the detach flush
// keeps a container pending when its write fails or times out, exactly so the
// next tick still has it — and those two need opposite answers here. The
// write's own state settles it, because that state is what the row will hold
// once the write lands, so the task resolves them and hands back the ones
// still owned (ItemInstances.ClaimRestoredItems): those are restored from that
// state rather than from the row, which is both the freshest description of
// the item and the one the failed write was carrying.
//
// Claiming hands the row's write over without cancelling it: the entry stays
// pending, retargeted at the instance restored here, so the state is still
// scheduled if this login goes no further and the row still has exactly one
// writer. Only rows this restore actually keeps are offered for claiming
// (restoredItemLocation), so a row the inventory would discard is never handed
// a writer that discards it.
//
// A row whose item template is no longer loaded is dropped so that a datapack
// downgrade costs the player that one item rather than the whole login.
//
// A departed row is logged because this is the one place in the login path
// that removes rows a player may still legitimately own. The normal case is a
// small count — one destroyed or traded stack — and a count covering the whole
// inventory would mean the pending set and the state it holds disagree about
// the same items, which is a bug here rather than a detach flush that never
// landed: those items are claimed and restored, not dropped.
func (l *GameClientLink) restoreItemRows(ownerID int32, items []*item.Instance) []*item.Instance {
	return l.restoreRows(ownerID, items, restoredItemLocation)
}

// restoreRows is restoreItemRows for a container that rebuilds itself from
// the rows at the locations restored reports.
func (l *GameClientLink) restoreRows(ownerID int32, items []*item.Instance, restored func(item.Location) bool) []*item.Instance {
	var claimed map[int32]*item.Instance
	if l.belongings.itemInstances != nil {
		ids := make([]int32, 0, len(items))
		for _, inst := range items {
			if inst != nil && restored(inst.Location) {
				ids = append(ids, inst.ObjectID)
			}
		}
		claimed = l.belongings.itemInstances.ClaimRestoredItems(ownerID, ids)
	}

	kept := items[:0]
	var stale, unknown int
	for _, inst := range items {
		if inst == nil {
			continue
		}
		if restored, ok := claimed[inst.ObjectID]; ok {
			inst = restored
		} else if l.belongings.itemInstances != nil && l.belongings.itemInstances.ContainsID(inst.ObjectID) {
			stale++
			continue
		}
		// A row whose item template is no longer loaded — what a datapack
		// downgrade leaves behind — is dropped from the restore and the
		// login carries on: a row without its template cannot be rebuilt
		// into an item, so the restore loop skips it. The row itself is left
		// alone, so the item returns when its template does.
		if l.itemTemplates != nil {
			if _, ok := l.itemTemplates.Get(inst.TemplateID); !ok {
				unknown++
				continue
			}
		}
		kept = append(kept, inst)
	}
	if stale > 0 {
		l.log.Warn().Int32("object_id", ownerID).Int("dropped", stale).Int("restored", len(kept)).
			Msg("restore inventory: skipped item rows with an unflushed change")
	}
	if len(claimed) > 0 {
		l.log.Warn().Int32("object_id", ownerID).Int("claimed", len(claimed)).Int("restored", len(kept)).
			Msg("restore inventory: restored item rows from an unflushed change")
	}
	if unknown > 0 {
		l.log.Error().Int32("object_id", ownerID).Int("dropped", unknown).Int("restored", len(kept)).
			Msg("restore inventory: skipped item rows with no loaded template")
	}
	return kept
}

// restoredItemLocation reports whether a row at loc is one a login rebuilds
// a container from: the inventory's base and equip locations, the private
// warehouse and the player's own freight. The row query is not
// location-filtered, so a row at any other location reaches here too;
// claiming one would hand its write to an instance nothing restores,
// leaving the row with no writer at all.
func restoredItemLocation(loc item.Location) bool {
	switch loc {
	case item.LocationInventory, item.LocationPaperdoll, item.LocationWarehouse, item.LocationFreight:
		return true
	}
	return false
}

// findHenna resolves a saved henna row's symbol.
func (l *GameClientLink) findHenna(symbolID int) (henna.Henna, bool) {
	if l.belongings.hennaTable == nil {
		return henna.Henna{}, false
	}
	return l.belongings.hennaTable.Find(symbolID)
}

// restoreSelected restores the character c a selection picked from chars,
// the account's characters as its character list read them: its items,
// skills, shortcuts, hennas, macros, recipes, recommendations and storage,
// attached as a live player with its own queue, and its row marked online.
// The player is neither spawned nor registered in the world here; the
// selection registers it and EnterWorld spawns it. Every failure returns
// nil: no live player is handed back, and none is registered.
func (l *GameClientLink) restoreSelected(ctx context.Context, client *Client, chars []*player.Character, c *player.Character) (*livePlayer, bool) {
	tmpl, ok := l.templates.Get(c.ClassID())
	if !ok {
		l.log.Error().Int("class_id", c.ClassID()).Msg("select character: no template loaded")
		return nil, false
	}
	items, err := l.belongings.items.ListByOwner(ctx, c.ID)
	if err != nil {
		l.log.Error().Err(err).Msg("select character: list items")
		return nil, false
	}
	items = l.restoreItemRows(c.ID, items)
	l.unwearHeroItems(c.ID, items)
	if l.skills != nil {
		if err := l.skills.RestoreKnownSkills(ctx, c); err != nil {
			l.log.Error().Err(err).Int32("object_id", c.ID).Msg("select character: restore known skills")
		}
		// Re-derive level-unlocked skills on every login, right after the
		// character data is restored, so a free grant
		// added by an in-session level-up — which lives in memory only —
		// comes back instead of vanishing on relog.
		if err := l.giveOrRewardSkills(c, tmpl); err != nil {
			l.log.Error().Err(err).Int32("object_id", c.ID).Msg("select character: give skills")
			return nil, false
		}
		l.giveNobleSkills(c)
		if level := c.DeathPenaltyLevel(); level > 0 {
			if err := l.skills.ApplyTransientPassiveSkill(c, 5076, 0, level); err != nil {
				l.log.Error().Err(err).Int32("object_id", c.ID).Msg("select character: restore death-penalty passive stats")
				return nil, false
			}
		}
	}
	l.restoreHeroStatus(c)
	l.restoreCursedWeapon(c)
	if c.ResourceValues().CurrentHP < 0.5 {
		c.MarkDead()
	}
	shortcuts := shortcut.Starter()
	if l.belongings.shortcuts != nil {
		restored, listErr := l.belongings.shortcuts.ListByOwner(ctx, c.ID, c.ClassIndex())
		if listErr != nil {
			l.log.Error().Err(listErr).Msg("select character: list shortcuts")
			shortcuts = nil
		} else {
			shortcuts = restored
		}
	}
	if l.belongings.hennas != nil {
		rows, listErr := l.belongings.hennas.ListByOwner(ctx, c.ID, c.ClassIndex())
		if listErr != nil {
			l.log.Error().Err(listErr).Msg("select character: list hennas")
		} else {
			c.RestoreHennas(rows, l.findHenna)
		}
	} else {
		c.RestoreHennas(nil, func(int) (henna.Henna, bool) { return henna.Henna{}, false })
	}
	macros := l.restoreMacros(ctx, c.ID)
	l.restoreRecipeBook(ctx, c)
	l.restoreRecommended(ctx, c)

	// Split off before the inventory restore below takes its rows: the
	// warehouse and freight rows are the rest of the same set.
	storage := l.restoreStorage(ctx, chars, c, items)
	live, err := l.attachLivePlayer(ctx, client, c, tmpl, items, shortcuts)
	if err != nil {
		l.log.Error().Err(err).Msg("select character: attach live player")
		return nil, false
	}
	live.storage = storage
	live.macros = macros
	if l.skills != nil {
		// Restored last, once nothing left in the selection can fail: the
		// restore consumes the saved rows, and only an attached player
		// saves them back when its session ends.
		if err := l.skills.RestoreSkillState(ctx, c); err != nil {
			l.log.Error().Err(err).Int32("object_id", c.ID).Msg("select character: restore skill state")
		}
	}
	if l.roster != nil {
		// The row is marked online at selection, so external DB consumers
		// see online=1 without waiting for the first periodic save.
		if err := l.roster.SaveOnlineRecency(ctx, c); err != nil {
			l.log.Error().Err(err).Int32("object_id", c.ID).Msg("select character: save player online recency")
		}
	}
	return live, true
}

// enterWorld spawns the selected, already registered live into the world
// and sends the EnterWorld packet burst. It reports false when the login
// cannot complete; live, attached at selection, stays the caller's to
// detach either way.
func (l *GameClientLink) enterWorld(ctx context.Context, client *Client, live *livePlayer) bool {
	// The friend list's names are read here, under ctx and off the queue,
	// where a slow database would hold a pool worker; the burst names the
	// friends it lists from them.
	friendNames := l.characterNames(ctx, l.friendIDs(live.ObjectID()))
	// The player has a queue: the login runs on it, and this goroutine
	// waits, so the burst keeps its order.
	entered := false
	onLive(live, func() { entered = l.finishEnterWorld(client, live.Character, live, friendNames) })
	return entered
}

// finishEnterWorld spawns the attached player live into the world and sends
// the EnterWorld burst, on live's queue. It reports false when the login
// cannot complete. friendNames names the characters on the friend list it
// sends.
func (l *GameClientLink) finishEnterWorld(client *Client, c *player.Character, live *livePlayer, friendNames map[int32]string) bool {
	sim.AssertOwner(live.Queue())
	// Same constructor RequestItemList uses, so the login snapshot comes from
	// the live inventory instead of the raw restored rows. Built before the
	// burst starts and before anything is published into the world, so a
	// missing item template aborts with nothing sent and nothing spawned;
	// enterWorld's caller detaches what attachLivePlayer registered.
	itemListFrame, err := live.buildItemList(l.itemTemplates, false)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", c.ID).Msg("enter world: build ItemList")
		return false
	}
	// An item's equip-delay reuse timer, armed when the selection restored
	// the worn equipment, is included in the login SkillCoolTime snapshot.
	now := c.Now()
	coolTimes := skillCoolTimeEntries(c.SkillReuseTimers(now), now)
	// Track this player for the in-game clock's activity reminder so the
	// PLAYING_FOR_LONG_TIME send reaches them every 720 game minutes.
	if l.flow.playerClock != nil {
		l.flow.playerClock.Add(live)
	}
	// Periodic autosave: first full-stat save 5 minutes after entering the
	// world, then every 15 minutes while still online. Deliberate
	// divergence (issue #4742): the schedule starts here and restarts on
	// every world entry, where the specified flow starts it when the
	// connection opens
	// and keeps it across a restart to the character list and the next
	// selection. Saves still come every 15 minutes in play; only the phase
	// of the first one after a reselect moves.
	if l.flow.autosave != nil {
		l.flow.autosave.Add(live)
	}

	l.applyGMLoginModes(live)
	l.registerGM(live)
	for _, frame := range macroListFrames(live.macros) {
		client.Session.SendFrame(frame)
	}
	client.Session.SendFrame(serverpackets.FrameExStorageMaxCount(c.StorageLimits()))
	client.Session.SendFrame(serverpackets.FrameHennaInfo(c.HennaSnapshot()))
	// Replay restored buffs into the live effect list here, at the effect
	// icon refresh's place in the enter-world sequence: the replay's one
	// icon refresh (List.Restore) fires the AbnormalStatusUpdate frame (if
	// any effect was restored) right where it belongs, ahead of
	// EtcStatusUpdate. Decide the restored load's penalty band only once
	// the replayed effects and the equipped items have set the weight
	// limit, and inside the silent replay window: the EtcStatusUpdate below
	// and every later login frame carry the band, and sendLoginWeight
	// reports the change between UserInfo and ItemList.
	if l.replaySavedEffects(live, c.RefreshWeightPenalty) {
		// A tick due on the loading screen killed the player, silently: its
		// icon refresh went with the death's frames, and the burst shows
		// what the death left. The Die frame follows ShortCutInit.
		l.updateEffectIcons(live)
	}
	client.Session.SendFrame(serverpackets.FrameEtcStatusUpdate(etcStatus(c)))
	l.enterWorldClan(client, live)
	// The Seal of Strife skill follows the clan block, ahead of the spawn.
	l.enterWorldStrifeSkills(live)
	// Spawn protection starts last before the spawn, its UserInfo behind
	// the clan block and the Seal of Strife skill.
	l.activateSpawnProtection(live)
	// Taken once the clan block has given the clan's skills and the Seal of
	// Strife skill is settled, so the login SkillList carries them.
	skillList := skillListEntries(c, l.skills)
	if l.world != nil {
		x, y, z := c.Position()
		l.world.Spawn(live, x, y, z, c.LastHeading)
		// Registered since its selection; from here on it is in the world
		// for the view refreshes its burst carried until now.
		live.entered.Store(true)
		// Vitals restored short regenerate one period from the entry.
		c.SettleEnteredRegen()
		if live.zoneActor != nil {
			// A zone that refuses live moves it out here, mid-burst.
			live.zoneActor.revalidateSpawn(l.zones)
		}
		x, y, _ = c.Position()
		live.drawingAnchor = location.Location{X: x, Y: y, Z: drawingAnchorZ}
	}
	client.Session.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageWelcomeToLineage))
	if l.sevenSigns != nil {
		client.Session.SendFrame(serverpackets.FrameSystemMessage(sevenSignsPeriodMessage(l.sevenSigns.CurrentPeriod())))
	}
	l.sendLoginAnnouncements(live)
	if l.flow.playerClock != nil && c.Race == player.RaceDarkElf {
		l.flow.playerClock.NotifyShadowSenseState(live)
	}
	client.Session.SendFrame(questListFrame(c))
	client.Session.SendFrame(serverpackets.FrameSkillList(skillList))
	client.Session.SendFrame(serverpackets.FrameFriendList(l.friendEntries(l.friendIDs(c.ID), friendNames)))
	// From the UserInfo on, the client knows the maxima, and a change
	// to one is reported.
	c.AdoptMaxima()
	client.Session.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))
	l.sendLoginWeight(live)
	client.Session.SendFrame(itemListFrame)
	client.Session.SendFrame(serverpackets.FrameShortCutInit(l.serverShortcutList(live, live.shortcuts.All())))
	if c.Dead() {
		client.Session.SendFrame(serverpackets.FrameDie(c.ObjectID(), l.dieOptions(live)))
		// A death on the loading screen offered its resurrection and told the
		// tutorial; the client hears both after the death they follow.
		live.releaseHeldForEnterWorld()
	}
	l.sendLoginBoardPages(client, live)
	// The chat of a petition still active is replayed after the login
	// board pages, before the friends hear of the entry.
	l.enterWorldPetition(client, live)
	// A cursed weapon's holder is announced as it enters.
	l.enterWorldCursedWeapon(live)
	// A player in a Seven Signs dungeon it is no longer allowed in is sent
	// to town.
	l.enterWorldSevenSignsDungeon(live)
	// A punishment served resumes its timer, and a jailed player outside
	// the jail is taken back.
	l.enterWorldPunishment(live)
	// A game master hears which login modes it is in.
	sendGMLoginModes(live)
	// Friends hear of the entry last, just ahead of the reuse timers.
	l.notifyFriends(live, true)
	client.Session.SendFrame(serverpackets.FrameSkillCoolTime(coolTimes))
	// A player back in a stadium is sent to town, a game master too.
	if l.inStadium(c) {
		if dest, ok := l.restartDestination(live); ok {
			l.teleportLivePlayer(live, dest, restartTeleportOffset)
		}
	}
	// A character still serving a clan join penalty is reminded it was
	// expelled or left.
	if c.ClanJoinExpiryTime() > time.Now().UnixMilli() {
		client.Session.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageClanMembershipTerminated))
	}
	// An attacker or a spectator (siege state below the defender's) logging
	// in on a battlefield under siege is sent to town.
	if live.zoneActor != nil && live.zoneActor.ZoneFlags().Has(zone.FlagSiege) && c.SiegeState() < player.SiegeStateDefender {
		if dest, ok := l.restartDestination(live); ok {
			l.teleportLivePlayer(live, dest, restartTeleportOffset)
		}
	}

	// The tutorial quest hears of the entry last, ahead of the closing
	// ActionFailed, as a hook on live's queue, which runs the entry.
	live.NotifyTutorialOnQueue(player.TutorialEnterWorld)
	client.Session.SendFrame(serverpackets.FrameActionFailed())
	return true
}

// sendLoginWeight reports the restored load between the login burst's
// UserInfo and its ItemList: StatusUpdate(CUR_LOAD) for any carried weight,
// then the penalty band's refresh (UserInfo, EtcStatusUpdate, CharInfo to
// every player that already sees live) when that load sits in a band.
// Both were decided silently earlier in the login, so every earlier login
// frame already carries them and this is the client's first report of the
// change.
func (l *GameClientLink) sendLoginWeight(live *livePlayer) {
	weight := live.CurrentWeight()
	if weight == 0 {
		return
	}
	live.SendFrame(serverpackets.FrameStatusUpdate(live.ObjectID(), []serverpackets.StatusAttribute{{
		Type: serverpackets.StatusCurrentLoad, Value: weight,
	}}))
	if live.WeightPenalty() != 0 {
		l.sendLiveWeightPenalty(live)
	}
}

// sevenSignsPeriodMessage maps a Seven Signs period onto the system message
// announcing that it has begun.
func sevenSignsPeriodMessage(p sevensigns.Period) int {
	switch p {
	case sevensigns.Recruiting:
		return serverpackets.SystemMessagePreparationsPeriodBegun
	case sevensigns.Competition:
		return serverpackets.SystemMessageCompetitionPeriodBegun
	case sevensigns.Results:
		return serverpackets.SystemMessageResultsPeriodBegun
	default:
		return serverpackets.SystemMessageValidationPeriodBegun
	}
}

// socialActionLevelUp is the social animation id played for everyone who can
// see a character that just gained a level.
const socialActionLevelUp = wireconst.SocialActionLevelUp

// expSpGainMessage picks the single system message that reports one
// experience/SP gain. The amounts pick the message: SP alone, experience
// alone, or the combined one, which also covers a gain of nothing.
func expSpGainMessage(exp int64, sp int) wire.Frame {
	switch {
	case exp == 0 && sp > 0:
		return serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageAcquiredS1SP, int32(sp))
	case exp > 0 && sp == 0:
		return serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageEarnedS1Experience, int32(exp))
	default:
		return serverpackets.FrameSystemMessageTwoNumbers(serverpackets.SystemMessageYouEarnedS1ExpAndS2SP, int32(exp), int32(sp))
	}
}

// sendExpSpLossFrames tells live's own client how much experience and SP a
// removal took. Setting SP sends StatusUpdate(SP) synchronously during the
// removal, before the removal's own system messages go out, so a combined
// removal orders StatusUpdate(SP) ahead of EXP_DECREASED_BY_S1.
func sendExpSpLossFrames(live *livePlayer, e event.ExpSPLost) {
	exp, sp := e.Exp, e.SP
	if sp > 0 {
		live.SendFrame(serverpackets.FrameStatusUpdate(live.ObjectID(), []serverpackets.StatusAttribute{
			{Type: serverpackets.StatusSP, Value: e.SPLeft},
		}))
	}
	if exp > 0 {
		live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageExpDecreasedByS1, int32(exp)))
	}
	if sp > 0 {
		live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageSPDecreasedS1, int32(sp)))
	}
}

// sendKarmaChangeFrames tells live's own client its new karma total:
// SystemMessage(YOUR_KARMA_HAS_BEEN_CHANGED_TO_S1) followed by
// StatusUpdate(KARMA), in that order.
func sendKarmaChangeFrames(live *livePlayer, karma int) {
	live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageYourKarmaHasBeenChangedToS1, int32(karma)))
	live.SendFrame(serverpackets.FrameStatusUpdate(live.ObjectID(), []serverpackets.StatusAttribute{
		{Type: serverpackets.StatusKarma, Value: karma},
	}))
}

// giveOrRewardSkills re-derives c's level-unlocked skills, calling
// RewardSkills instead of GiveSkills whenever the server grants every
// available skill automatically.
func (l *GameClientLink) giveOrRewardSkills(c *player.Character, tmpl *player.Template) error {
	refresh := l.skills.GiveSkills
	if l.playerConfig().AutoLearnSkills {
		refresh = l.skills.RewardSkills
	}
	return refresh(c, tmpl)
}

// refreshLiveLevelSkills re-derives the skills live's new level entitles it
// to and hands the client the resulting list. It runs on every level change,
// up or down, as the level refresher attachLivePlayer registers.
//
// The skill list goes out even when the refresh failed part-way: the
// character's in-memory skills have already moved, so the client's copy is
// stale either way, and resending is what makes the two agree again.
func (l *GameClientLink) refreshLiveLevelSkills(live *livePlayer) {
	if l.skills == nil || live == nil {
		return
	}
	before := live.SkillLevels()
	if err := l.giveOrRewardSkills(live.Character, live.Template()); err != nil {
		l.log.Error().Err(err).Int32("object_id", live.ObjectID()).Msg("level change: refresh level skills")
	}

	// RewardSkills' grant loop refreshes shortcuts only for skills its own
	// filter (known level below the granted level) restricts to level
	// increases; GiveSkills never refreshes them, and RewardSkills' own
	// pull-back correction (correctInvalidSkills) does not either. So only
	// an actual level increase refreshes shortcuts — ahead of the skill
	// list, as the grant does — and a pull-back's level decrease must not.
	var refresh func(old, level int) bool
	if l.playerConfig().AutoLearnSkills {
		refresh = raisedSkill
	}
	l.sendSkillChanges(live, before, refresh)
}

// userInfoSnapshot builds the UserInfo snapshot for live, deriving the
// spawn-protection team byte the client sees while protection holds.
func (l *GameClientLink) userInfoSnapshot(live *livePlayer) serverpackets.UserInfoSnapshot {
	u := live.Character.UserInfo()
	fields, out := l.clanFields(live, &u.Body)
	if out {
		u.SiegeAttacker, u.SiegeDefender = false, false
	}
	return serverpackets.UserInfoSnapshot{
		Items:              live.inventoryItems(),
		IsGM:               live.accessLevel().IsGM,
		SpawnProtectedTeam: l.spawnProtectedTeam(live),
		Clan:               fields,
		HeroAura:           l.heroAura(live),
		Player:             u,
	}
}

// gameTime returns the game clock's current minute of day, 0 when no clock
// is wired (tests without the gameclock task).
func (l *GameClientLink) gameTime() int32 {
	if l.gameClock == nil {
		return 0
	}
	return int32(l.gameClock.TimeOfDay())
}

func skillCoolTimeEntries(timers []effect.ReuseTimer, now time.Time) []serverpackets.SkillCoolTimeEntry {
	if len(timers) == 0 {
		return nil
	}
	nowMillis := now.UnixMilli()
	entries := make([]serverpackets.SkillCoolTimeEntry, 0, len(timers))
	for _, timer := range timers {
		remaining := timer.ExpiresAt - nowMillis
		if remaining <= 0 {
			continue
		}
		// The client's seconds are the int-narrowed milliseconds divided by 1000.
		entries = append(entries, serverpackets.SkillCoolTimeEntry{
			SkillID:          int32(timer.Skill.ID),
			Level:            int32(timer.Skill.Level),
			ReuseSeconds:     int32(timer.Delay) / 1000,
			RemainingSeconds: int32(remaining) / 1000,
		})
	}
	return entries
}

func skillListEntries(c *player.Character, skills *skillstate.Persistence) []serverpackets.SkillListEntry {
	if c == nil {
		return nil
	}
	return skillListEntriesGreyed(c, skills, c.WearingFormalWear())
}

// skillListEntriesGreyed is skillListEntries with the formal wear flag
// given, for a SkillList sent while the paperdoll is still between two
// states.
func skillListEntriesGreyed(c *player.Character, skills *skillstate.Persistence, formalWear bool) []serverpackets.SkillListEntry {
	if c == nil {
		return nil
	}
	levels := c.SkillLevels()
	if len(levels) == 0 {
		return nil
	}
	ids := make([]int, 0, len(levels))
	for id := range levels {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	// Worn formal wear greys out every skill. A clan skill would also grey
	// out while the clan's reputation is negative, but no member holds its
	// clan's skills at 0 reputation or below, so that never shows.
	disabled := formalWear
	entries := make([]serverpackets.SkillListEntry, 0, len(ids))
	for _, id := range ids {
		level := levels[id]
		if level <= 0 {
			continue
		}
		entry := serverpackets.SkillListEntry{ID: int32(id), Level: int32(level), Disabled: disabled}
		if skills != nil {
			if def, ok := skills.Definition(modelskill.Ref{ID: modelskill.ID(id), Level: level}); ok {
				entry.Passive = def.Activation == modelskill.ActivationPassive
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// The production movement geo answers the sight queries a player takes from
// it; a double without them leaves the player seeing everything.
var (
	_ player.LineOfSight         = move.EngineGeo{}
	_ player.LineOfSightIgnoring = move.EngineGeo{}
)

// waterSurface is the water query a mover over zones takes: the surface
// level of the water zone at a position, and whether the position lies in
// one. No zones give no query, which keeps the mover on the ground.
func waterSurface(zones *zone.Index) func(location.Location) (int, bool) {
	if zones == nil {
		return nil
	}
	return func(position location.Location) (int, bool) {
		water, ok := zone.FindAt[*zone.Water](zones, position.X, position.Y, position.Z)
		if !ok {
			return 0, false
		}
		return water.WaterLevel(), true
	}
}

func (l *GameClientLink) attachLivePlayer(ctx context.Context, client *Client, c *player.Character, tmpl *player.Template, items []*item.Instance, shortcuts []shortcut.Shortcut) (*livePlayer, error) {
	delivery := &playerInventoryDelivery{updates: l.belongings.inventoryUpdates, character: c}
	inv := itemcontainer.NewPlayerInventoryWithDelivery(c.ID, l.itemTemplates, delivery, l.itemPersister(c.ID))
	inv.SetItemLog(l.itemLog, func() string { return c.CharacterName() })
	inv.Restore(items)
	c.AttachRuntime(tmpl, inv)
	// The body stays the base class's while a subclass is played.
	if base, ok := l.templates.Get(c.BaseClassID()); ok {
		c.SetBaseTemplate(base)
	}
	// The characters row stores finalized max snapshots (Save writes
	// ResourceValues), but the vitals fields are raw calculator bases once a
	// template is attached — re-seed them from the class tables so the CON/MEN
	// finalize applies exactly once per login instead of compounding across
	// save→load cycles. Current HP/MP/CP stay as restored from the row.
	c.RestoreVitals(tmpl)
	// Filter/populate ITEM shortcuts against the live inventory just attached
	// above: a stale ITEM shortcut (its item consumed/traded/destroyed since last
	// logout) is dropped, and every surviving one gets SharedReuseGroup from
	// its item's etc-item data.
	shortcuts = l.restoreItemShortcuts(c, shortcuts)
	rt := player.Runtime{
		World:  l.world,
		Social: socialGraph{parties: l.parties, clans: l.clans},
		// HallFunctions gives the clan hall recovery bonuses.
		HallFunctions: l.hallFunctions,
		// PartyLoot hands a partied character's auto-loot and sweep to its
		// party's loot rule.
		PartyLoot: l,
		// Tutorial hands the tutorial events to the player's tutorial
		// quest.
		Tutorial: l.scripts,
		// Deaths hands the deaths of the player and its summon to the
		// player's quests.
		Deaths: l.scripts,
		Skills: l.skills,
		Levels: l.levels,
		Log:    l.log,
		Rules:  l.playerRules,
		// ItemDrops answers the multiple item drop rule party loot, the
		// kill rewards and the scripts read too.
		ItemDrops: l.killRewards,
	}
	if l.scripts != nil {
		// A script invocation that wrote the player holds its departure
		// until it ends.
		rt.ScriptRuns = l.scripts.ScriptRuns()
	}
	if los, ok := l.geo.(player.LineOfSight); ok {
		rt.LOS = los
	}
	if l.zones != nil {
		rt.Zones = l.zones
	}
	if l.sieges != nil {
		rt.Sieges = l.sieges
	}
	if l.sevenSigns != nil {
		rt.Seals = l.sevenSigns
	}
	if l.npcs != nil {
		rt.Mounts = l.npcs
		rt.MountData = mountDataTable{npcs: l.npcs}
	}
	c.Configure(rt)
	// Restored rows leave the carried weight at 0. Compute it here, while the
	// inventory has no live delivery target, so it stays silent: every login
	// frame carries the real load, and finishEnterWorld reports it between
	// UserInfo and ItemList. The penalty band waits for the restored stats
	// that move the weight limit (finishEnterWorld, after the effect replay).
	if inv := c.Inventory(); inv != nil {
		inv.UpdateWeight()
	}
	c.RefreshExpertisePenalty()
	// The worn equipment's stat functions, item skills and set bonuses apply
	// with the restore, still silent before anything reports c, so the
	// selection already carries the stats they move.
	if l.skills != nil {
		if err := l.skills.RestoreEquippedItemStats(c, c.Inventory()); err != nil {
			return nil, fmt.Errorf("attach live player: restore equipped item stats: %w", err)
		}
	}

	x, y, z := c.Position()
	// A player swims while its zones hold it in water, not wherever the
	// water query finds it.
	creatureLive, err := creature.NewLive(location.Location{X: x, Y: y, Z: z}, c.MoveSpeed(), l.geo, c,
		creature.WithEffects(effect.WithEnv(l.effects)),
		creature.WithMovement(move.WithWaterSurface(waterSurface(l.zones)), move.WithZoneSwim()))
	if err != nil {
		return nil, fmt.Errorf("attach live player: %w", err)
	}
	creatureLive.SetQueue(l.queues.NewQueue(fmt.Sprintf("player-%d", c.ObjectID())))
	access := l.admin.Resolve(c.AccessLevel)
	live := &livePlayer{Character: c, link: l, session: client.Session.SendFrame, npcs: l.npcs, items: items, shortcuts: shortcut.NewList(shortcuts), visibilitySend: client.Session.SendFrame, log: l.log}
	live.publishAccess(access, access.Level)
	live.remoteIP = client.Session.remoteIP()
	delivery.live = live
	// The restored HP raises its low-HP tutorial event once the restored
	// equipment and effects make its maximum (noteRestoredHP).
	live.restoredHP.Store(math.Float64bits(c.ResourceValues().CurrentHP))
	live.restoredHPPending.Store(true)
	c.Attach(creatureLive, live)
	c.SetWorldHandle(live)
	// The controllers act as live, the object the world registers: the
	// creatures a swing or a follow reaches see the same player the world,
	// the AI and every known list hold.
	moveCtl, err := move.NewController(c.Move(), live, live, l.positions)
	if err != nil {
		return nil, fmt.Errorf("attach live player: %w", err)
	}
	moveCtl.SetLogger(&l.log)
	attackCtl := attack.NewPlayer(live, live, creatureLive.Queue())
	combat := ai.NewPlayerAttack(live, moveCtl, attackCtl)
	combat.SetLogger(l.log)

	c.SetCanGiveDamage(access.GiveDamage)
	c.SetSeesInvisible(access.IsGM)
	live.attack, live.move, live.combat = attackCtl, moveCtl, combat
	live.kick = client.Session.Evict
	live.performFloodProtected = client.performFloodProtected
	var scripts zoneScripts
	if l.scripts != nil {
		scripts = l.scripts
	}
	live.zoneActor = newPlayerZones(live, scripts)
	// Build cast here, like attackCtl above: pickup-lock's timer goroutine
	// reads live.cast unguarded, so a later write from the read-loop
	// goroutine would race it (issue #1183).
	attachCastController(live)
	// The intention source reads cast, combat and move, all built above.
	c.SetIntentionSource(live)
	c.SetCubicHost(cubicHost{live})
	c.SetScriptRules(newScriptRules(live))
	if l.festival != nil {
		c.SetFestivalRoster(l.festival)
	}
	return live, nil
}

// takeOverSelected finishes a selection once its player live is registered
// in the world, on live's queue: a pet its character left behind is its pet
// again, and its equipped shadow items start decaying. Both wait for the
// registration, since each reaches live by its object id from then on: a
// shadow item running dry has its expiry carried out on the registered
// player, and a corpse decaying meanwhile hands its items to live's
// inventory. It reports false when the work did not complete.
func (l *GameClientLink) takeOverSelected(live *livePlayer) bool {
	return onLive(live, func() {
		l.reclaimPetCorpse(live)
		l.trackShadowItems(live)
	})
}

// trackShadowItems starts the mana decay of every shadow item live wears.
func (l *GameClientLink) trackShadowItems(live *livePlayer) {
	inv := live.Inventory()
	if inv == nil || l.shadowItems == nil {
		return
	}
	for _, inst := range inv.PaperdollItems() {
		if tmpl, ok := inv.Templates().Get(inst.TemplateID); ok {
			l.shadowItems.Track(live, inst, tmpl)
		}
	}
}

// restoreItemShortcuts keeps the ITEM shortcuts of shortcuts whose item c
// still holds, each with its item's shared reuse group.
func (l *GameClientLink) restoreItemShortcuts(c *player.Character, shortcuts []shortcut.Shortcut) []shortcut.Shortcut {
	return shortcut.RestoreItemShortcuts(shortcuts, func(objectID int32) (int32, bool) {
		return l.itemSharedReuseGroup(c.Inventory(), objectID)
	})
}

func slotCharacter(chars []*player.Character, slot int32) (*player.Character, bool) {
	if slot < 0 || int(slot) >= len(chars) {
		return nil, false
	}
	return chars[slot], true
}

func createFailReason(outcome manager.CreateOutcome) serverpackets.CharCreateFailReason {
	switch outcome {
	case manager.CreateTooManyCharacters:
		return serverpackets.CharCreateFailReasonTooManyCharacters
	case manager.CreateNameTaken:
		return serverpackets.CharCreateFailReasonNameAlreadyExists
	case manager.CreateInvalidName:
		return serverpackets.CharCreateFailReasonIncorrectName
	default:
		return serverpackets.CharCreateFailReasonCreationFailed
	}
}
