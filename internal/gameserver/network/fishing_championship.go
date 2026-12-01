package network

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/commons/textfmt"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// measureCatch measures the fish live just caught on lure for the fishing
// championship and tells live its length, then whether it entered the
// running ranking. A disabled championship measures nothing.
func measureCatch(live *livePlayer, champ *fishchamp.Championship, lure int32) {
	catch, ok := champ.NewFish(live.CharacterName(), lure)
	if !ok {
		return
	}
	live.SendFrame(serverpackets.FrameSystemMessageString(serverpackets.SystemMessageCaughtFishS1Length, textfmt.FormatDouble(catch.Length)))
	if catch.Registered {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageRegisteredInFishSizeRanking))
	}
}

// requestFishRanking answers the fishing window's ranking button with the
// running week's ranking, or, when it is due to be taken anew, with the
// notice that it is being taken. A disabled championship answers nothing,
// on purpose: the fishing window then shows no ranking button,
// so no client action waits on an answer.
func (l *GameClientLink) requestFishRanking(live *livePlayer) {
	champ := l.fishChamp
	if !champ.Enabled() {
		return
	}
	places, refreshing := champ.Running()
	if refreshing {
		l.sendFilePage(live, 0, fishchamp.PageRefreshing, l.setPage(fishchamp.PageRefreshing), 0)
		return
	}
	prize, ok := l.fishChampPrizeName()
	if !ok {
		return
	}
	l.sendFilePage(live, 0, fishchamp.PageRunning, champ.FillRunning(l.setPage(fishchamp.PageRunning), places, prize), 0)
}

// fishermanChampionship opens fisherman f's championship page: the last
// week's winners, the prizes and the minutes left in the running week.
func (l *GameClientLink) fishermanChampionship(live *livePlayer, f *npc.Folk) {
	champ := l.fishChamp
	if !champ.Enabled() {
		l.sendFilePage(live, f.ObjectID(), fishchamp.PageDisabled, l.setPage(fishchamp.PageDisabled), 0)
		return
	}
	prize, ok := l.fishChampPrizeName()
	if !ok {
		return
	}
	l.sendFilePage(live, f.ObjectID(), fishchamp.PageWinners, champ.FillWinners(l.setPage(fishchamp.PageWinners), f.ObjectID(), prize), 0)
}

// fishermanReward pays live its fishing championship prize at fisherman f:
// the prize item, then the thanks page. A player not among the last week's
// winners is told so; a winner who already claimed, or who placed past
// fifth, gets nothing and no page.
//
// The claim is stored before the prize is created (fishchamp Claim), so
// the prize's row, written later by the item persistence, can never land
// ahead of it. A claim that cannot be stored pays nothing and stays open.
func (l *GameClientLink) fishermanReward(live *livePlayer, f *npc.Folk) {
	champ := l.fishChamp
	switch {
	case !champ.Enabled():
		l.sendFilePage(live, f.ObjectID(), fishchamp.PageDisabled, l.setPage(fishchamp.PageDisabled), 0)
		return
	case !champ.IsWinner(live.CharacterName()):
		l.sendFilePage(live, f.ObjectID(), fishchamp.PageNotWinner, l.setPage(fishchamp.PageNotWinner), 0)
		return
	}
	// The claim is stored off the queue (deferLookup); the prizes are paid
	// back on it.
	name, objectID := live.CharacterName(), live.ObjectID()
	live.deferLookup(func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, fishchamp.TaskTimeout)
		paid, err := champ.Claim(ctx, name)
		cancel()
		if err != nil {
			l.log.Error().Err(err).Int32("object_id", objectID).Msg("fishing championship: store the claim")
			return
		}
		onLive(live, func() {
			for _, count := range paid {
				if count <= 0 {
					continue
				}
				live.AddCreatedItem(champ.Config().RewardItemID, int(count), l.nextObjectID)
				l.sendFilePage(live, 0, fishchamp.PageRewarded, l.setPage(fishchamp.PageRewarded), 0)
			}
		})
	})
}

// fishChampPrizeName returns the name of the item the championship pays
// its prizes in. A configured item with no template is logged and opens
// no page.
func (l *GameClientLink) fishChampPrizeName() (string, bool) {
	id := l.fishChamp.Config().RewardItemID
	if l.itemTemplates != nil {
		if tmpl, ok := l.itemTemplates.Get(id); ok {
			return tmpl.Name, true
		}
	}
	l.log.Warn().Int32("item_id", id).Msg("fishing championship: prize item has no template")
	return "", false
}
