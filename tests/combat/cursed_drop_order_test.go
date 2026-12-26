package combat

import (
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// cursedDropSteps lists, in the order frames carry them, the frames a
// cursed weapon's drop from a monster shows: its item, the red sky, the
// earthquake and the region message.
func cursedDropSteps(frames [][]byte, itemObjectID int32) []string {
	var steps []string
	for _, f := range frames {
		switch f[0] {
		case serverpackets.OpcodeDropItem:
			r := wire.NewReader(f[1:])
			if r.ReadInt32(); r.ReadInt32() == itemObjectID {
				steps = append(steps, "item")
			}
		case serverpackets.OpcodeExtended:
			if wire.NewReader(f[1:]).ReadUint16() == serverpackets.OpcodeExRedSky {
				steps = append(steps, "red sky")
			}
		case serverpackets.OpcodeEarthquake:
			steps = append(steps, "quake")
		case serverpackets.OpcodeSystemMessage:
			if id, _ := cursedMessage(f); id == serverpackets.SystemMessageS2WasDroppedInTheS1Region {
				steps = append(steps, "region")
			}
		}
	}
	return steps
}

// TestCursedWeaponMonsterDropOrder pins what a cursed weapon's drop from a
// monster shows the killer, each once and in this order: the item landing,
// the red sky, the earthquake, then the region it dropped in
// (CursedWeapon.dropFromMob). Its other scenario,
// TestCursedWeaponDropsFromMonsterKill, pins their fields and that players
// far away see all but the item.
func TestCursedWeaponMonsterDropOrder(t *testing.T) {
	t.Parallel()
	srv := cursedBoot(t, 10, gameservertest.WithCharacter("Newbie", 5, 0))
	c, objID := srv.Client, srv.SoleObjectID(t)
	seedKnownSkill(t, srv, objID, 42, 1)
	startInWorld(t, c)
	hostile := srv.SpawnHostileNPC(t)
	drainUntilQuiet(t, c)

	setVictimRoll(t, srv, objID, 0)
	targetHostile(t, c, hostile.ObjectID())
	drainUntilQuiet(t, c)
	castKillSkill(t, srv, c, objID, hostile.ObjectID(), false)
	srv.AdvanceUntil(t, "monster death", func() bool { return hostile.CurrentHP() <= 0 })
	srv.Settle(t)

	got := cursedDropSteps(readQuiet(c), groundWeapon(t, srv, akamanahID).ObjectID())
	want := []string{"item", "red sky", "quake", "region"}
	if !slices.Equal(got, want) {
		t.Fatalf("the drop showed %v, want %v", got, want)
	}
}
