package network

import (
	"context"
	"errors"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/wire"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// respawnAllTimeout bounds the spawn data save and load of //respawnall.
const respawnAllTimeout = 30 * time.Second

// adminUnspawnAll answers //unspawnall: every player is told the NPC server
// is not operating, every NPC leaves the world for good, and every game
// master online, hidden ones too, is told the unspawn is complete. It runs
// on gm's connection goroutine, off gm's queue (deferLookup), since it may
// wait for a //respawnall under way.
func (l *GameClientLink) adminUnspawnAll(gm *livePlayer, _ string) {
	gm.deferLookup(func(context.Context) { l.unspawnAll() })
}

// unspawnAll runs //unspawnall.
func (l *GameClientLink) unspawnAll() {
	l.spawnAll.Lock()
	defer l.spawnAll.Unlock()
	l.toAllPlayers(func() wire.Frame {
		return serverpackets.FrameSystemMessage(serverpackets.SystemMessageNpcServerNotOperating)
	})
	if npcs := l.npcSpawns.Load(); npcs != nil {
		npcs.DespawnAll()
	}
	l.messageGMs("NPCs' unspawn is now complete.")
}

// adminRespawnAll answers //respawnall: every NPC leaves the world as for
// //unspawnall, with nothing told to the players; the NPC templates and the
// spawn list are read again; every on-start maker spawns anew; and every
// game master online, hidden ones too, is told the respawn is complete. The
// standalone spawns are gone afterwards. When the templates or the spawn
// list cannot be read, the failure is logged, the NPCs stay despawned and
// no game master is told anything. One
// //respawnall or //unspawnall runs at a time: a second one waits for the
// first to finish, so it despawns what the first placed.
//
// It runs on gm's connection goroutine, off gm's queue (deferLookup): the
// reads and the wait take long. A game master leaving meanwhile does not cut
// it short, so the NPCs are not left despawned.
func (l *GameClientLink) adminRespawnAll(gm *livePlayer, _ string) {
	gm.deferLookup(func(ctx context.Context) { l.respawnAll(context.WithoutCancel(ctx)) })
}

// respawnAll runs //respawnall under ctx.
func (l *GameClientLink) respawnAll(ctx context.Context) {
	l.spawnAll.Lock()
	defer l.spawnAll.Unlock()
	npcs := l.npcSpawns.Load()
	if npcs != nil {
		npcs.DespawnAll()
	}
	if err := l.reloads["npc"].reload(ctx); err != nil && !errors.Is(err, errNoReloadHook) {
		l.log.Error().Err(err).Msg("admin: //respawnall could not reload the npc templates")
		return
	}
	switch err := l.reloads[spawnListReload].reload(ctx); {
	case errors.Is(err, errNoReloadHook):
		if npcs != nil {
			npcs.RespawnAll(npcs.Spawns())
		}
	case err != nil:
		l.log.Error().Err(err).Msg("admin: //respawnall could not reload the spawn list")
		return
	}
	l.messageGMs("NPCs' respawn is now complete.")
}

// messageGMs tells every game master online, hidden ones too, text.
func (l *GameClientLink) messageGMs(text string) {
	broadcastFrame(func() wire.Frame {
		return serverpackets.FrameSystemMessageString(serverpackets.SystemMessageS1, text)
	}, func(send func(frameReceiver)) {
		for _, entry := range l.gms.Entries(true) {
			send(gmPlayer(entry))
		}
	})
}
