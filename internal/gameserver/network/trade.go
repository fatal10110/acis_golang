package network

import (
	"context"
	"slices"
	"time"

	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/request"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

const tradeInteractionDistance = 150

// tradeOlympiadRefusal answers a trade request refused because either side
// competes in an Olympiad match.
const tradeOlympiadRefusal = "You cannot trade during Olympiad."

// tradeChaoticRefusal answers a trade request refused because either side
// carries karma while KarmaPlayerCanTrade is off.
const tradeChaoticRefusal = "You cannot trade in a chaotic state."

// boundItems reports which of live's items may not leave its inventory by
// drop, trade or hand-over to its pet: the collar of its pet that is out or
// of its mount, the enchant scroll it has selected, and any cursed weapon.
// Each call reads them as they stand then, resolving items through items:
// live's inventory, or the held view of it while an exchange locks it.
func (l *GameClientLink) boundItems(live *livePlayer, items itemLookup) request.BoundItems {
	return func(objectID int32) bool {
		return live.ControlItemInUse(objectID) || objectID == l.enchanting.scrolls.Active(live.ObjectID()) ||
			l.cursedItem(items, objectID)
	}
}

// boundOffer reads which items of live's offer are bound (boundItems) as
// they stand now, for a check that runs under the inventory locks of an
// exchange and may read data only. The caller holds live's item operation.
func (l *GameClientLink) boundOffer(live *livePlayer, offer request.Offer) request.BoundItems {
	bound := l.boundItems(live, live.Inventory())
	var ids []int32
	for _, row := range offer.Items {
		if bound(row.Snapshot.ObjectID) {
			ids = append(ids, row.Snapshot.ObjectID)
		}
	}
	return func(objectID int32) bool { return slices.Contains(ids, objectID) }
}

func (l *GameClientLink) tradeBook() *request.Book {
	if l.trades == nil {
		l.trades = request.NewBook(time.Now)
	}
	return l.trades
}

func (l *GameClientLink) handleTradeRequest(live *livePlayer, req clientpackets.TradeRequest) {
	if live == nil || l.world == nil {
		return
	}
	// The access refusal answers before the target is even looked up;
	// RequestUnless refuses the same rights again.
	if !request.MayTrade(live.accessLevel()) {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		return
	}
	target, ok := l.livePlayerByID(req.ObjectID)
	if !ok {
		return
	}
	if target.ObjectID() == live.ObjectID() || !live.Knows(target) {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetIncorrect))
		return
	}
	if target.OlympiadMode() || live.OlympiadMode() {
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, tradeOlympiadRefusal))
		return
	}
	if !l.playerConfig().KarmaPlayerCanTrade && (live.Karma() > 0 || target.Karma() > 0) {
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, tradeChaoticRefusal))
		return
	}
	// Neither side may be setting up a store, nor running one.
	if live.InManageStoreMode() || target.InManageStoreMode() {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessagePrivateStoreUnderWay))
		return
	}
	if live.InStoreMode() || target.InStoreMode() {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCannotTradeDiscardDropInShopMode))
		return
	}

	// The target's block settings refuse only once neither side is busy.
	blocked := l.blockRefusal(live, target)
	switch l.tradeBook().RequestUnless(live.ObjectID(), target.ObjectID(), blocked != 0, live.accessLevel()).Status {
	case request.RequestNotAuthorized:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		return
	case request.RequestRequesterBusy:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageAlreadyTrading))
		return
	case request.RequestTargetBusy:
		live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1IsBusyTryLater, target.CharacterName()))
		return
	case request.RequestRefused:
		live.SendFrame(serverpackets.FrameSystemMessageString(blocked, target.CharacterName()))
		return
	}

	target.SendFrame(serverpackets.FrameSendTradeRequest(live.ObjectID()))
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageRequestS1ForTrade, target.CharacterName()))
}

// blockRefusal is the system message refusing live's trade or party
// request because target blocks everything or has live on its block list,
// or 0 when target's block settings let the request through.
func (l *GameClientLink) blockRefusal(live, target *livePlayer) int {
	switch l.relations.BlockCause(target.ObjectID(), live.ObjectID(), target.BlockingAll()) {
	case relation.BlocksEverything:
		return serverpackets.SystemMessageS1BlockedEverything
	case relation.BlocksSender:
		return serverpackets.SystemMessageS1HasAddedYouToIgnoreList
	default:
		return 0
	}
}

func (l *GameClientLink) handleAnswerTradeRequest(live *livePlayer, req clientpackets.AnswerTradeRequest) {
	if live == nil {
		return
	}
	result := l.tradeBook().Answer(live.ObjectID(), req.Response == 1, live.accessLevel())
	if result.Status == request.AnswerNotAuthorized {
		// A refused answer leaves the request pending: the requester stays
		// busy until the request expires, exactly as when the answer never
		// came.
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		return
	}
	if result.Status == request.AnswerMissing {
		live.SendFrame(serverpackets.FrameSendTradeDone(false))
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		return
	}

	requester, requesterOnline := l.livePlayerByID(result.RequesterID)
	if !requesterOnline {
		if result.Status == request.AnswerAccepted {
			l.tradeBook().Cancel(live.ObjectID())
		}
		live.SendFrame(serverpackets.FrameSendTradeDone(false))
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		return
	}
	// A requester that left after asking is not this login under its id:
	// the denial is the asker's, and it is gone.
	if result.Status == request.AnswerDenied {
		if !result.RequesterLeft {
			requester.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1DeniedTradeRequest, live.CharacterName()))
		}
		return
	}
	// Accepting opens the trade at any distance; the interaction radius is
	// enforced on confirm and at settlement only.
	if !l.tradePartnerLive(requester, live) {
		l.tradeBook().Cancel(live.ObjectID())
		live.SendFrame(serverpackets.FrameSendTradeDone(false))
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		return
	}

	// Against a requester that left after asking, the window opens on the
	// answering side alone: its partner is the departed login, which the
	// book already marks as left, so the session plays out as one whose
	// partner left with the window open.
	if result.RequesterLeft {
		if !l.sendTradeStart(live, requester) {
			l.cancelTradeByID(live.ObjectID())
		}
		return
	}

	if !l.sendTradeStart(requester, live) || !l.sendTradeStart(live, requester) {
		l.cancelTradeByID(requester.ObjectID())
	}
}

func (l *GameClientLink) handleAddTradeItem(live *livePlayer, req clientpackets.AddTradeItem) {
	if live == nil {
		return
	}
	session, ok := l.tradeBook().Session(live.ObjectID())
	if !ok {
		return
	}
	partnerID, ok := session.PartnerID(live.ObjectID())
	if !ok {
		// The session exists but has no partner recorded — a missing
		// partner, which is answered with TARGET_IS_NOT_FOUND and a trade
		// cancel. The race
		// is rare (partner logged off between the two packets) but a
		// silent return would leave the trader's add-item click pending
		// forever.
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		l.cancelTradeByID(live.ObjectID())
		return
	}
	partner, ok := l.livePlayerByID(partnerID)
	switch {
	case session.PartnerLeft(live.ObjectID()):
		if !ok {
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
			l.cancelTradeByID(live.ObjectID())
			return
		}
		// The partner left the world with the window open and is back
		// under the same id. The presence check looks the id up, finds the
		// new login and lets the add through; the offer only
		// ever reaches the departed session, so the new login is told
		// nothing.
		partner = nil
	case !ok || !l.tradePartnerLive(live, partner):
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		l.cancelTradeByID(live.ObjectID())
		return
	}
	result := l.tradeBook().AddItem(live.ObjectID(), live.Inventory(), l.boundItems(live, live.Inventory()), req.ObjectID, int(req.Count), live.accessLevel())
	switch result.Status {
	case request.AddNotAuthorized:
		// The access refusal follows the presence check and cancels the
		// whole trade.
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		l.cancelTradeByID(live.ObjectID())
		return
	case request.AddNoSession:
		return
	case request.AddSelfConfirmed:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageOnceTradeConfirmedCannotMove))
		return
	case request.AddPartnerConfirmed:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageCannotAdjustItemsAfterConfirm))
		return
	case request.AddInvalidItem:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNothingHappened))
		return
	case request.AddNotOffered:
		// An item the trader may move but not offer as asked (a bad count,
		// an item that cannot change hands) is dropped without an answer;
		// the trade window holds no pending state for an add, so the
		// client is left waiting on nothing.
		return
	}

	snapshot := tradeItemSnapshot(result.Item)
	if frame, err := serverpackets.FrameTradeOwnAdd(snapshot, result.AddedCount, live.Inventory().Templates()); err == nil {
		live.SendFrame(frame)
	} else {
		l.log.Error().Err(err).Msg("build TradeOwnAdd")
		return
	}
	if frame, err := serverpackets.FrameTradeUpdate(snapshot, result.AvailableCount, live.Inventory().Templates()); err == nil {
		live.SendFrame(frame)
	} else {
		l.log.Error().Err(err).Msg("build TradeUpdate")
		return
	}
	if frame, err := serverpackets.FrameTradeItemUpdate(tradeItemUpdateEntries(result.Entries), live.Inventory().Templates()); err == nil {
		live.SendFrame(frame)
	} else {
		l.log.Error().Err(err).Msg("build TradeItemUpdate")
		return
	}
	if partner == nil {
		return
	}
	if frame, err := serverpackets.FrameTradeOtherAdd(snapshot, result.AddedCount, partner.Inventory().Templates()); err == nil {
		partner.SendFrame(frame)
	} else {
		l.log.Error().Err(err).Msg("build TradeOtherAdd")
	}
}

func (l *GameClientLink) handleTradeDone(ctx context.Context, live *livePlayer, req clientpackets.TradeDone) {
	if live == nil {
		return
	}
	if req.Response != 1 {
		l.cancelTradeByID(live.ObjectID())
		return
	}

	session, ok := l.tradeBook().Session(live.ObjectID())
	if !ok {
		return
	}
	// A confirm drops both traders' scroll-of-enchant selections: the
	// confirmer's first, the partner's once the partner is found.
	l.cancelActiveEnchant(live)
	partnerID, ok := session.PartnerID(live.ObjectID())
	if !ok {
		// Same race shape as handleAddTradeItem: the session is here but
		// its partner is gone, which is answered with
		// TARGET_IS_NOT_FOUND. Answer the same instead of dropping the
		// confirm packet silently.
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		return
	}
	partner, ok := l.livePlayerByID(partnerID)
	partnerLeft := session.PartnerLeft(live.ObjectID())
	switch {
	case partnerLeft:
		// A partner who left with the window open is answered like any
		// absent partner. Once the id is back online the flow
		// goes on to confirm, whose re-check of the departed partner then fails:
		// Confirm reports that below.
		if !ok {
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
			return
		}
	case !ok || !l.tradePartnerLive(live, partner):
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTargetNotFound))
		return
	}
	// The access check follows the presence check on both paths, the
	// departed-partner one included, comes before the first-confirm range
	// check, and keeps the trade open; Confirm refuses the same rights
	// again.
	if !request.MayTrade(live.accessLevel()) {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		return
	}
	// A trader who already confirmed only repeats a confirm that changes
	// nothing, wherever the partner stands: the range check belongs to a
	// first confirm.
	if !partnerLeft && !session.Confirmed(live.ObjectID()) && !livePlayersInRange(live, partner, tradeInteractionDistance) {
		l.cancelActiveEnchant(partner)
		// An out-of-range first confirm is answered by cancelling the
		// whole trade for both players, not with a per-player error
		// message.
		l.cancelTradeByID(live.ObjectID())
		return
	}
	// The partner's scroll-of-enchant selection is dropped before
	// confirming. A partner who left and is back online is a new login that
	// cancel never reaches: it acts on the departed player the trade still
	// names, so the new login keeps its selection.
	if !session.PartnerLeft(live.ObjectID()) {
		l.cancelActiveEnchant(partner)
	}

	result := l.tradeBook().Confirm(live.ObjectID(), live.accessLevel())
	switch result.Status {
	case request.DoneNotAuthorized:
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageNotAuthorizedToDoThat))
		return
	case request.DoneNoSession, request.DoneAlreadyConfirmed:
		return
	case request.DonePartnerLeft:
		// The confirm's re-check found the partner gone: the whole trade
		// is cancelled, naming the confirmer.
		l.cancelTradeByID(live.ObjectID())
		return
	case request.DoneConfirmed:
		l.sendTradeConfirmed(live, partner)
		return
	}

	l.settleConfirmedTrade(result.Session, live.ObjectID())
}

// settleConfirmedTrade exchanges the offers of a session both sides have
// confirmed. Settlement re-validates too, once both sides have confirmed,
// and answers a failed re-check by cancelling
// the whole trade for both players — the same cancel broadcast as everywhere
// else — not with the exchange-ended finish of a failed transfer.
//
// The partner's own queue keeps running while this settles on the
// confirmer's, so the check and every move happen inside one exchange that
// holds both inventories: nothing the partner does can slip between them and
// leave the trade half done. The item operation holds both owners from the
// exchange until both legs are bound and placed, so an item operation the
// partner runs meanwhile on a leg it receives waits for the trade's write
// and then carries both legs. Both inventories' updates and weight reach
// their owners through the inventory-update tick, on each owner's own queue.
func (l *GameClientLink) settleConfirmedTrade(session request.Session, confirmerID int32) {
	// Confirm already took the ready session out of the book, so a failed
	// re-check cancels straight to the participants: a book cancel would
	// reach no one. The confirmer is the canceller, and a participant who
	// left the world after Confirm gets nothing.
	first, second, _ := l.tradeParticipants(session)
	if !l.validTradeParticipants(first, second) {
		l.sendTradeCanceled(session, confirmerID)
		return
	}

	status := request.SettlementEmpty
	if !session.Empty() {
		end := l.belongings.itemInstances.BeginOperation(first.Inventory().OwnerID(), second.Inventory().OwnerID())
		defer end()
		// The bound items are read before the exchange locks the
		// inventories, so its check reads data only.
		firstBound, secondBound := l.boundOffer(first, session.FirstOffer), l.boundOffer(second, session.SecondOffer)
		res, moved, err := l.inventory.Exchange(first.Inventory(), second.Inventory(),
			tradeMoves(session.FirstOffer), tradeMoves(session.SecondOffer),
			func(firstHeld, secondHeld itemcontainer.Held) bool {
				status = session.Check(firstHeld, secondHeld, firstBound, secondBound)
				return status == request.SettlementOK
			})
		switch {
		case err != nil:
			l.log.Error().Err(err).Msg("allocate trade item id")
			status = request.SettlementTransferFailed
		case !moved && status == request.SettlementOK:
			status = request.SettlementTransferFailed
		}
		l.applyPersistActions(res.Persist)
		end()
	}
	if status == request.SettlementInvalidItems {
		l.sendTradeCanceled(session, confirmerID)
		return
	}
	failMessage := tradeSettlementMessage(status)
	if failMessage != 0 {
		first.SendFrame(serverpackets.FrameSystemMessage(failMessage))
		second.SendFrame(serverpackets.FrameSystemMessage(failMessage))
	}
	l.finishTrade(first, second, status == request.SettlementOK)
}

func tradeMoves(offer request.Offer) []invops.Move {
	moves := make([]invops.Move, 0, len(offer.Items))
	for _, row := range offer.Items {
		moves = append(moves, invops.Move{ObjectID: row.Snapshot.ObjectID, Count: row.Count})
	}
	return moves
}

func (l *GameClientLink) cancelActiveTrade(live *livePlayer) {
	if live == nil || l.trades == nil {
		return
	}
	l.cancelTradeByID(live.ObjectID())
}

// leaveActiveTrade takes a player leaving the world out of its open trade
// without cancelling it. A trade is cancelled on exit only while a request
// answer is still pending, and the answer clears that, so an open window
// stays open on the partner's side with nothing sent; the partner finds out
// on its own next trade action.
func (l *GameClientLink) leaveActiveTrade(live *livePlayer) {
	if live == nil || l.trades == nil {
		return
	}
	l.trades.Leave(live.ObjectID())
}

// holdsActiveRequester reports whether live holds a request of any kind it
// has not answered yet (its active requester). A request that
// timed out still counts while live has a trade window open.
func (l *GameClientLink) holdsActiveRequester(live *livePlayer) bool {
	return l.trades != nil && l.trades.HoldsRequest(live.ObjectID())
}

func (l *GameClientLink) cancelTradeByID(playerID int32) {
	result := l.tradeBook().Cancel(playerID)
	if result.Status != request.CancelDone {
		return
	}
	l.sendTradeCanceled(result.Session, playerID)
}

// sendTradeCanceled closes the trade window on both clients, partner first,
// naming the canceller to each: the canceller reads its own name. A
// participant no longer in the world gets nothing, so a canceller whose
// partner is gone still hears its own cancel. Neither does a partner who
// left with the window open, even when a new login holds its id.
func (l *GameClientLink) sendTradeCanceled(session request.Session, cancellerID int32) {
	if canceller, ok := l.livePlayerByID(cancellerID); ok {
		l.announceTradeCanceled(session, canceller)
	}
}

// announceTradeCanceled is sendTradeCanceled for a canceller already in
// hand, which need no longer be listed in the world.
func (l *GameClientLink) announceTradeCanceled(session request.Session, canceller *livePlayer) {
	cancellerID := canceller.ObjectID()
	if partnerID, ok := session.PartnerID(cancellerID); ok && !session.PartnerLeft(cancellerID) {
		if partner, ok := l.livePlayerByID(partnerID); ok {
			sendTradeCancel(partner, canceller.CharacterName())
		}
	}
	sendTradeCancel(canceller, canceller.CharacterName())
}

func sendTradeCancel(live *livePlayer, cancellerName string) {
	live.SendFrame(serverpackets.FrameSendTradeDone(false))
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1CanceledTrade, cancellerName))
}

func (l *GameClientLink) finishTrade(first, second *livePlayer, success bool) {
	for _, live := range []*livePlayer{first, second} {
		if live == nil {
			continue
		}
		live.SendFrame(serverpackets.FrameSendTradeDone(success))
		if success {
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageTradeSuccessful))
		} else {
			live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageExchangeHasEnded))
		}
	}
}

func (l *GameClientLink) sendTradeStart(live, partner *livePlayer) bool {
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageBeginTradeWithS1, partner.CharacterName()))
	frame, err := serverpackets.FrameTradeStart(partner.ObjectID(), l.inventory.SendableItems(live.Inventory(), l.itemHolder(live)), live.Inventory().Templates())
	if err != nil {
		l.log.Error().Err(err).Msg("build TradeStart")
		return false
	}
	live.SendFrame(frame)
	return true
}

func (l *GameClientLink) sendTradeConfirmed(confirmer, partner *livePlayer) {
	partner.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1ConfirmedTrade, confirmer.CharacterName()))
	confirmer.SendFrame(serverpackets.FrameTradePressOwnOk())
	partner.SendFrame(serverpackets.FrameTradePressOtherOk())
}

func (l *GameClientLink) livePlayerByID(objectID int32) (*livePlayer, bool) {
	if l.world == nil {
		return nil, false
	}
	obj, ok := l.world.Player(objectID)
	if !ok {
		return nil, false
	}
	live, ok := obj.(*livePlayer)
	return live, ok
}

func (l *GameClientLink) validTradeParticipants(first, second *livePlayer) bool {
	return l.tradePartnerLive(first, second) && livePlayersInRange(first, second, tradeInteractionDistance)
}

// tradePartnerLive reports whether both players are still online in the
// world, without the 150-unit interaction-distance check. Adding a trade
// item gates on partner liveness only (a partner, still in the world, with
// an active trade list) — the interaction distance is enforced solely by
// trade validation at confirm, i.e. only at TradeDone.
func (l *GameClientLink) tradePartnerLive(first, second *livePlayer) bool {
	if first == nil || second == nil || first.Inventory() == nil || second.Inventory() == nil {
		return false
	}
	if current, ok := l.livePlayerByID(first.ObjectID()); !ok || current != first {
		return false
	}
	if current, ok := l.livePlayerByID(second.ObjectID()); !ok || current != second {
		return false
	}
	return true
}

func livePlayersInRange(first, second *livePlayer, radius int) bool {
	ax, ay, az := first.Position()
	bx, by, bz := second.Position()
	return location.In3DRadius(ax, ay, az, bx, by, bz, radius)
}

func (l *GameClientLink) tradeParticipants(session request.Session) (*livePlayer, *livePlayer, bool) {
	first, firstOK := l.livePlayerByID(session.FirstID)
	second, secondOK := l.livePlayerByID(session.SecondID)
	return first, second, firstOK && secondOK
}

func tradeSettlementMessage(status request.SettlementStatus) int {
	switch status {
	case request.SettlementWeightExceeded:
		return serverpackets.SystemMessageWeightLimitExceeded
	case request.SettlementSlotsFull:
		return serverpackets.SystemMessageSlotsFull
	default:
		return 0
	}
}

func tradeItemSnapshot(item request.ItemSnapshot) serverpackets.TradeItemSnapshot {
	return serverpackets.TradeItemSnapshot{
		ObjectID:     item.ObjectID,
		TemplateID:   item.TemplateID,
		Count:        item.Count,
		EnchantLevel: item.EnchantLevel,
	}
}

func tradeItemUpdateEntries(entries []request.ItemUpdateEntry) []serverpackets.TradeItemUpdateEntry {
	out := make([]serverpackets.TradeItemUpdateEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, serverpackets.TradeItemUpdateEntry{
			Item:           tradeItemSnapshot(entry.Item),
			AvailableCount: entry.AvailableCount,
		})
	}
	return out
}
