package items

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestTargetItemsRefuseNonMonsterKinds uses a chest key, a beast spice and a
// seed on the creature kinds that are never a chest, a feedable beast or a
// seedable monster: a civilian NPC and the user itself. Each item answers
// its own refusal message alone, starts no cast and is kept.
func TestTargetItemsRefuseNonMonsterKinds(t *testing.T) {
	t.Parallel()
	bootManor := func(t *testing.T) *gameservertest.Server {
		srv, _ := bootManorItems(t, true)
		return srv
	}
	for _, item := range []struct {
		name    string
		boot    func(*testing.T) *gameservertest.Server
		id      int32
		message int
	}{
		{"chest key", bootTargetCastItems, chestKeyID, serverpackets.SystemMessageInvalidTarget},
		{"beast spice", bootTargetCastItems, goldenSpiceID, serverpackets.SystemMessageInvalidTarget},
		{"seed", bootManor, darkCodaSeedID, serverpackets.SystemMessageTargetUnavailableForSeeding},
	} {
		for _, target := range []struct {
			name string
			pick func(t *testing.T, srv *gameservertest.Server, objID int32) (int32, location.Location)
		}{
			{"civilian npc", func(t *testing.T, srv *gameservertest.Server, _ int32) (int32, location.Location) {
				folk := srv.SpawnFolkNPCAt(t, gameservertest.FolkTemplate("Merchant", 30001), targetCastSpot)
				drainUntilQuiet(t, srv.Client)
				return folk.ObjectID(), targetCastSpot
			}},
			{"self", func(_ *testing.T, _ *gameservertest.Server, objID int32) (int32, location.Location) {
				return objID, location.Location{X: spawnX, Y: spawnY, Z: spawnZ}
			}},
		} {
			t.Run(item.name+" on "+target.name, func(t *testing.T) {
				t.Parallel()
				srv := item.boot(t)
				c, objID := srv.Client, srv.SoleObjectID(t)
				held := srv.GiveItem(t, objID, item.id, 2)
				startInWorld(t, c)
				targetID, at := target.pick(t, srv, objID)
				selectAt(t, c, targetID, at)
				var selected world.Tracked
				onPlayerQueue(t, srv, objID, func(pc *player.Character) { selected = pc.Target() })
				if selected == nil || selected.ObjectID() != targetID {
					t.Fatalf("selected target = %v, want object %d", selected, targetID)
				}

				c.Send(clientwire.UseItem(held, false))
				assertRefusedAlone(t, srv, objID, item.message, item.name)
				assertItemCount(t, srv, objID, held, 2)
			})
		}
	}
}
