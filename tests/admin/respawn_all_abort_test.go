package admin

import (
	"context"
	"errors"
	"testing"

	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestAdminRespawnAllAbortsOnUnreadableSpawnList pins //respawnall when the
// spawn list cannot be read again (a failed spawn_data read, #4785): the
// NPCs have already left, nothing spawns, the spawn list in use stays, and
// no game master is told the respawn is complete.
func TestAdminRespawnAllAbortsOnUnreadableSpawnList(t *testing.T) {
	t.Parallel()
	reloads := network.DataReloads{
		NPCs: func() (*npc.Table, error) { return spawnTemplates(), nil },
		SpawnList: func(context.Context, *gamemanager.Spawns) (*gamemanager.Spawns, error) {
			return nil, errors.New("load spawn states: spawn_data unreadable")
		},
	}
	srv, _ := bootAdmin(t, adminLevel, gameservertest.WithNPCs(spawnTemplates()), gameservertest.WithNpcSpawns(wolfDen(t)), gameservertest.WithDataReloads(reloads))
	gm := srv.Client
	enterWorld(t, gm)
	srv.Settle(t)
	if len(allNpcs(srv)) == 0 {
		t.Fatal("no npcs in the world at boot")
	}
	boot := srv.NpcSpawns.Spawns().Table()

	frames := exchange(t, gm, encodeBuildCmd("respawnall"))
	if got := noticesIn(frames); len(got) != 0 {
		t.Fatalf("game master messages = %q, want none", got)
	}
	srv.Settle(t)
	if got := allNpcs(srv); len(got) != 0 {
		t.Fatalf("npcs in the world after the failed //respawnall = %v, want none", got)
	}
	if srv.NpcSpawns.Spawns().Table() != boot {
		t.Fatal("the spawn list in use changed")
	}
	if got := srv.NpcSpawns.LiveCount(); got != 0 {
		t.Fatalf("live spawned npcs = %d, want 0", got)
	}
}
