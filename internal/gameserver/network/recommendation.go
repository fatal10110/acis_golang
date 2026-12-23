package network

import (
	"context"
	"fmt"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// recommendationStore reads and writes who recommended whom and the
// characters' recommendation counters.
type recommendationStore interface {
	ListRecommended(ctx context.Context, charID int32) ([]int32, error)
	Counts(ctx context.Context, charID int32) (have, left, refreshedDay int, err error)
	Give(ctx context.Context, giverID, targetID int32, giverLeft int) error
	Receive(ctx context.Context, targetID int32, have int) error
	RefreshDaily(ctx context.Context, day int, received map[int32]int) error
}

// Recommendation messages.
const (
	systemMessageSelectTarget                = wireconst.SystemMessageSelectTarget                // Select target.
	systemMessageCannotRecommendYourself     = wireconst.SystemMessageCannotRecommendYourself     // You cannot recommend yourself.
	systemMessageRecommendedS1LeftS2         = wireconst.SystemMessageRecommendedS1LeftS2         // You have recommended $s1. You have $s2 recommendations left.
	systemMessageRecommendedByS1             = wireconst.SystemMessageRecommendedByS1             // You have been recommended by $s1.
	systemMessageAlreadyRecommended          = wireconst.SystemMessageAlreadyRecommended          // That character has already been recommended.
	systemMessageNoRecommendationsLeft       = wireconst.SystemMessageNoRecommendationsLeft       // You are not authorized to make further recommendations at this time.
	systemMessageRecommendLevelTooLow        = wireconst.SystemMessageRecommendLevelTooLow        // Only characters of level 10 or above are authorized to make recommendations.
	systemMessageTargetRecommendationsCapped = wireconst.SystemMessageTargetRecommendationsCapped // Your target cannot receive any more recommendations.
)

// restoreRecommended loads whom c recommended since the last daily refresh
// and its counters, refreshed as far as its row still lacks it: a refresh the
// database refused is held (RefreshDailyRecommendations), and c is to hold
// what the row will. A failed read leaves the counters as they were loaded and
// the record empty, and is logged.
func (l *GameClientLink) restoreRecommended(ctx context.Context, c *player.Character) {
	if l.recommendations == nil {
		return
	}
	today := l.recommendDays.today()
	have, left, refreshedDay, err := l.recommendations.Counts(ctx, c.ID)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", c.ID).Msg("enter world: read recommendation counts")
		return
	}
	ids, err := l.recommendations.ListRecommended(ctx, c.ID)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", c.ID).Msg("enter world: list recommendations")
	}
	c.SetRecommendationCounts(have, left)
	c.RestoreRecommended(ids)
	for range today - refreshedDay {
		c.RefreshDailyRecommendations()
	}
}

// evaluate answers RequestEvaluate: live recommends the online player it
// has selected. A target that is not live's current selection is ignored
// without an answer on purpose: the request comes from a chat
// command or the target window's button, which registers no pending client
// action, and nothing about the selection changed.
func (l *GameClientLink) evaluate(live *livePlayer, req clientpackets.RequestEvaluate) {
	if live == nil {
		return
	}
	target, ok := l.livePlayerByID(req.TargetID)
	if !ok {
		live.SendFrame(serverpackets.FrameSystemMessage(systemMessageSelectTarget))
		return
	}
	if live.Target() != world.Tracked(target) {
		return
	}
	left, msg, refused := l.recommend(live, target)
	if refused {
		live.SendFrame(serverpackets.FrameSystemMessage(msg))
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessageParams(systemMessageRecommendedS1LeftS2,
		serverpackets.TextParam(target.CharacterName()), serverpackets.NumberParam(int32(left))))
	live.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))

	// The target's own view and its observers' are refreshed on the
	// target's queue, which owns what UserInfo and CharInfo read.
	giver := live.CharacterName()
	postLive(target, func() {
		target.SendFrame(serverpackets.FrameSystemMessageString(systemMessageRecommendedByS1, giver))
		if l.liveInWorld(target) {
			l.broadcastCharacterInfo(target)
		}
	})
}

// recommend checks and gives live's recommendation to target and queues its
// writes, all under the read side of recommendGate, so the daily refresh
// sees it either wholly before or wholly after. The giver's record and
// remaining count go on the giver's persistence lane; the target's count goes
// on the target's lane, which the target's next login waits for.
func (l *GameClientLink) recommend(live, target *livePlayer) (left, msg int, refused bool) {
	l.recommendGate.RLock()
	defer l.recommendGate.RUnlock()
	if msg, refused := recommendRefusalMessage(live.CheckRecommend(target.Character)); refused {
		return 0, msg, true
	}
	have, left := live.Recommend(target.Character)
	if l.recommendations != nil {
		targetID := target.ObjectID()
		day := l.recommendDays.receive(targetID, have)
		l.holdRecommendationWrite(live.ObjectID(), "save recommendation", day, func(ctx context.Context, ownerID int32) error {
			return l.recommendations.Give(ctx, ownerID, targetID, left)
		})
		l.holdRecommendationWrite(targetID, "save received recommendation", day, func(ctx context.Context, ownerID int32) error {
			if err := l.recommendations.Receive(ctx, ownerID, have); err != nil {
				return err
			}
			l.recommendDays.stored(ownerID, day, have)
			return nil
		})
	}
	return left, 0, false
}

// holdRecommendationWrite is holdRowWrite for one half of a recommendation
// made on day. A write held past the next daily refresh stores nothing: the
// refresh has stored what is left of it. One made after a refresh that is
// itself held stores that refresh first, and is held with it while it fails.
func (l *GameClientLink) holdRecommendationWrite(ownerID int32, op string, day int, write func(ctx context.Context, ownerID int32) error) {
	days := &l.recommendDays
	l.holdRowWrite(ownerID, op, func(ctx context.Context, ownerID int32) error {
		days.landing.RLock()
		// Asked again under every new hold: another refresh may have been
		// tried while landing was free.
		for days.awaitsRefresh(day) {
			days.landing.RUnlock()
			if err := l.storeRecommendationRefreshes(ctx); err != nil {
				return err
			}
			days.landing.RLock()
		}
		defer days.landing.RUnlock()
		if days.refreshedSince(day) {
			return nil
		}
		return write(ctx, ownerID)
	})
}

// storeRecommendationRefreshes stores every daily refresh begun and not
// stored, oldest first, until one fails.
func (l *GameClientLink) storeRecommendationRefreshes(ctx context.Context) error {
	days := &l.recommendDays
	days.landing.Lock()
	defer days.landing.Unlock()
	for {
		day, received, ok := days.owed()
		if !ok {
			return nil
		}
		if err := l.recommendations.RefreshDaily(ctx, day, received); err != nil {
			return err
		}
		days.refreshed(day)
	}
}

func recommendRefusalMessage(r player.RecommendRefusal) (int, bool) {
	switch r {
	case player.RecommendSelf:
		return systemMessageCannotRecommendYourself, true
	case player.RecommendLevelTooLow:
		return systemMessageRecommendLevelTooLow, true
	case player.RecommendNoneLeft:
		return systemMessageNoRecommendationsLeft, true
	case player.RecommendTargetFull:
		return systemMessageTargetRecommendationsCapped, true
	case player.RecommendAlreadyGiven:
		return systemMessageAlreadyRecommended, true
	}
	return 0, false
}

// RefreshDailyRecommendations runs the daily recommendation refresh: every
// online player forgets whom it recommended, gets its recommendations to
// give back by level, loses part of those it holds, and is sent its
// UserInfo; then every stored character gets the same refresh from its
// stored level. It is the body of the daily recommendation job, whose
// schedule belongs to the scheduled-script runtime.
//
// The online refresh and a pause of every persistence lane are taken under
// recommendGate's write side, so each recommendation falls wholly on one
// side of the refresh: one given before it has its writes queued ahead of
// the pause and stored before the table-wide reset, and one given after it
// has them queued behind the pause and stored after the reset. A write from
// before it that is still held (persist.QueueWrite) does not run in the
// pause: the refresh counts it in from the ledger, and the write stores
// nothing once the refresh is stored.
//
// A refresh that fails is returned as an error and held in turn, outside the
// pause: it is run again until it lands, stored once however often it runs
// (recommendationStore.RefreshDaily), and ahead of every recommendation made
// after it (holdRecommendationWrite).
func (l *GameClientLink) RefreshDailyRecommendations(ctx context.Context) error {
	var refreshed []*livePlayer
	l.recommendGate.Lock()
	if l.world != nil {
		for _, p := range l.world.Players() {
			live, ok := p.(*livePlayer)
			if !ok {
				continue
			}
			live.RefreshDailyRecommendations()
			refreshed = append(refreshed, live)
		}
	}
	var paused *persist.Paused
	if l.recommendations != nil {
		l.recommendDays.nextDay()
		paused = l.persist.Pause()
	}
	l.recommendGate.Unlock()

	for _, live := range refreshed {
		postLive(live, func() {
			live.SendFrame(serverpackets.FrameUserInfo(l.userInfoSnapshot(live)))
		})
	}
	if paused == nil {
		return nil
	}
	if err := paused.Run(ctx, func() error { return l.storeRecommendationRefreshes(ctx) }); err != nil {
		persist.RetryWrite(l.persist, persist.RecommendationsOwner, l.log, "store recommendation refresh", l.storeRecommendationRefreshes)
		return fmt.Errorf("stored refresh, to be run again: %w", err)
	}
	return nil
}
