package network

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// hiddenFrom reports whether viewer must draw live invisible: live is
// invisible and viewer is no game master.
func hiddenFrom(live *livePlayer, viewer any) bool {
	if !live.Invisible() {
		return false
	}
	p, ok := viewer.(*livePlayer)
	return !ok || !p.accessLevel().IsGM
}

// broadcastCharInfo sends live's CharInfo, wearing items, to every client
// that knows live. An invisible live is drawn invisible to everyone but game
// masters, so a viewer gets one of two frames, each built on first use. Each
// player among them then gets live's relation to it, and its summon's
// (sendRelations).
func (l *GameClientLink) broadcastCharInfo(live *livePlayer, items []*item.Instance) {
	if l.world == nil {
		return
	}
	info := serverpackets.CharInfoSnapshot{Items: items, HeroAura: l.heroAura(live), SpawnProtectedTeam: l.spawnProtectedTeam(live)}
	pet := l.summonOf(live)
	frames := [2]fanout{
		newFanout(func() wire.Frame {
			info.Hidden, info.Revealed = false, live.Invisible()
			info.Player = live.Character.CharInfo()
			info.Clan, _ = l.clanFields(live, &info.Player.Body)
			return serverpackets.FrameCharInfo(info)
		}),
		newFanout(func() wire.Frame {
			info.Hidden, info.Revealed = true, false
			info.Player = live.Character.CharInfo()
			info.Clan, _ = l.clanFields(live, &info.Player.Body)
			return serverpackets.FrameCharInfo(info)
		}),
	}
	defer frames[0].release()
	defer frames[1].release()
	for o := range l.world.KnownPlayers(live) {
		receiver, ok := o.(frameReceiver)
		if !ok {
			continue
		}
		hidden := 0
		if hiddenFrom(live, o) {
			hidden = 1
		}
		frames[hidden].send(receiver)
		if observer, ok := o.(*livePlayer); ok {
			l.sendRelations(live, pet, observer.Character, observer.BroadcastFrame)
		}
	}
}

// petAbnormalEffect is a's abnormal visual as its owner's pet window shows
// it: an invisible owner sees its summon drawn in stealth.
func petAbnormalEffect(a *summon.Actor, owner *livePlayer) int {
	abnormal := a.AbnormalEffect()
	if owner.Invisible() {
		abnormal |= modelskill.AbnormalStealth
	}
	return abnormal
}
