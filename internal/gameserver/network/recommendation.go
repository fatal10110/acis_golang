package network

import (
	"context"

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
	Give(ctx context.Context, giverID, targetID int32, giverLeft int) error
	Receive(ctx context.Context, targetID int32, have int) error
	RefreshDaily(ctx context.Context, received map[int32]int) error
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

// restoreRecommended loads whom c recommended since the last daily refresh.
// A failed read leaves the record empty and is logged.
func (l *GameClientLink) restoreRecommended(ctx context.Context, c *player.Character) {
	if l.recommendations == nil {
		return
	}
	ids, err := l.recommendations.ListRecommended(ctx, c.ID)
	if err != nil {
		l.log.Error().Err(err).Int32("object_id", c.ID).Msg("enter world: list recommendations")
		return
	}
	c.RestoreRecommended(ids)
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
// on the target's lane, which the target's next login waits for. A write held
// past the daily refresh stores nothing (recommendLedger): the refresh has
// stored what is left of it.
func (l *GameClientLink) recommend(live, target *livePlayer) (left, msg int, refused bool) {
	l.recommendGate.RLock()
	defer l.recommendGate.RUnlock()
	if msg, refused := recommendRefusalMessage(live.CheckRecommend(target.Character)); refused {
		return 0, msg, true
	}
	have, left := live.Recommend(target.Character)
	if l.recommendations != nil {
		targetID := target.ObjectID()
		ledger := &l.unstoredRecommends
		day := ledger.receive(targetID, have)
		l.holdRowWrite(live.ObjectID(), "save recommendation", func(ctx context.Context, ownerID int32) error {
			if ledger.refreshedSince(day) {
				return nil
			}
			return l.recommendations.Give(ctx, ownerID, targetID, left)
		})
		l.holdRowWrite(targetID, "save received recommendation", func(ctx context.Context, ownerID int32) error {
			if ledger.refreshedSince(day) {
				return nil
			}
			if err := l.recommendations.Receive(ctx, ownerID, have); err != nil {
				return err
			}
			ledger.stored(ownerID, day, have)
			return nil
		})
	}
	return left, 0, false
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
// nothing once the refresh is stored. A refresh that fails changes no row
// and leaves those writes to land.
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
	var (
		paused *persist.Paused
		day    int
	)
	if l.recommendations != nil {
		day = l.unstoredRecommends.nextDay()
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
	return paused.Run(ctx, func() error {
		if err := l.recommendations.RefreshDaily(ctx, l.unstoredRecommends.unstoredBefore(day)); err != nil {
			return err
		}
		l.unstoredRecommends.refreshed(day)
		return nil
	})
}
