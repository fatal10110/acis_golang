package admin

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestAdminReloadConfigKillFalloffTakesReloadedSettings: a kill after
// //reload config falls off by the reloaded level gap and factor. The
// level-1 game master kills a level-0 dummy worth 100 exp and 10 sp: one
// level over the victim, inside the stock 5-level gap the boot settings
// carry, it pays in full; reloaded to a gap of 0 and a factor of 0.5, it
// pays half. Each game master kills once, on its own server: the suite's
// level table recomputes a character's level from its exp on the first
// gain.
func TestAdminReloadConfigKillFalloffTakesReloadedSettings(t *testing.T) {
	t.Parallel()
	t.Run("boot settings", func(t *testing.T) {
		srv, gmID := bootAdmin(t, adminLevel)
		enterWorld(t, srv.Client)
		drain(t, srv.Client)
		if exp, sp, _ := killRewardMonster(t, srv, gmID, falloffDummy(25100)); exp != 100 || sp != 10 {
			t.Fatalf("boot-settings kill paid %d exp and %d sp; want 100 and 10", exp, sp)
		}
	})
	t.Run("reloaded", testReloadedKillFalloff)
}

func testReloadedKillFalloff(t *testing.T) {
	srv, gmID := bootAdmin(t, adminLevel,
		gameservertest.WithDataReloads(fixedConfig(network.PlayerConfig{
			RespawnRestoreHP: 0.7, MaxBuffsAmount: 20, WeightLimitMultiplier: 1,
			KillRewards: &manager.KillRewardSettings{
				Rates:      item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1},
				PartyRange: 1500, RateXP: 1, RateSP: 1,
				KillFalloff: player.KillLevelFalloff{LevelGap: 0, Factor: 0.5},
			},
		})))
	gm := srv.Client
	enterWorld(t, gm)
	drain(t, gm)

	assertTexts(t, exchange(t, gm, encodeBuildCmd("reload config")), configReloaded)

	if exp, sp, _ := killRewardMonster(t, srv, gmID, falloffDummy(25101)); exp != 50 || sp != 5 {
		t.Fatalf("reloaded kill paid %d exp and %d sp; want 50 and 5", exp, sp)
	}
}

// falloffDummy is a level-0 reward dummy of npc id, with no drops.
func falloffDummy(id int) *npc.Template {
	tmpl := reloadRewardMonster(id)
	tmpl.Level, tmpl.Drops = 0, nil
	return tmpl
}
