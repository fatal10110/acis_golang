package killreward

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
)

type noChannels struct{}

func (noChannels) LootChannel(int32) (LootChannel, bool) { return nil, false }

// TestWire: only a raid or grand boss holds its rewards from the spawn on,
// watching its hits when channels can win its loot rights; any other
// hostile has them built at its death, and nothing watches its hits.
func TestWire(t *testing.T) {
	for _, tc := range []struct {
		name, kind  string
		config      Config
		boss, watch bool
	}{
		{"monster", "Monster", Config{Channels: noChannels{}}, false, false},
		{"raid boss", "RaidBoss", Config{Channels: noChannels{}}, true, true},
		{"grand boss", "GrandBoss", Config{Channels: noChannels{}}, true, true},
		{"raid boss without channels", "RaidBoss", Config{}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst, err := npc.NewInstance(100, &npc.Template{ID: 29001, TemplateID: 29001, Type: tc.kind, HPMax: 1000})
			if err != nil {
				t.Fatal(err)
			}
			var rt npc.Runtime
			New(tc.config, Env{}).Wire(&npc.Hostile{Instance: inst}, &rt)
			if (rt.Rewards != nil) != tc.boss || (rt.RewardsFor != nil) == tc.boss {
				t.Errorf("Rewards = %v, RewardsFor = %v, want its own rewards %v", rt.Rewards, rt.RewardsFor, tc.boss)
			}
			if (rt.Hits != nil) != tc.watch {
				t.Errorf("Hits = %v, want a watch %v", rt.Hits, tc.watch)
			}
			if rt.Drops == nil {
				t.Error("Drops = nil, want the script item drops")
			}
			// No settings must leave a nil interface, not a nil *Book in one.
			if rt.Party != nil {
				t.Errorf("Party = %v without settings, want nil", rt.Party)
			}
		})
	}
}
