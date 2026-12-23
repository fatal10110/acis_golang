package gameservertest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// The cursed weapons and the attack stance tracker are on in every Boot, as
// on a server with the shipped settings; the options below turn one off for a
// suite that needs it off. Both wait to be driven (Server.TickCursedWeapons,
// Server.AttackStance.Tick), so neither follows the wall clock.
//
// The other shipped features stay opt-in. The lottery and the fishing
// championship (WithLottery, WithFishingChampionship) run on the actor
// queues' weekly calendar: a suite that advances the clock would cross their
// drawings and be sent the announcements, depending on the day it runs, and
// the championship measures every catch with a random length. The monster
// race track and the boats (WithDerbyTrack, WithBoats) are made of datapack
// content Boot has no files for.

// shippedCursedWeaponFixture is cursedWeapons.xml's two weapons as shipped,
// but for their drop rate: no monster kill drops one by chance. A suite that
// wants a drop brings its own table with WithCursedWeapons.
func shippedCursedWeaponFixture(t *testing.T) *entity.CursedWeaponTable {
	t.Helper()
	weapon := func(itemID int32, skillID skill.ID, name string) entity.CursedWeapon {
		return entity.CursedWeapon{
			ItemID: itemID, Name: name, Skill: skill.Ref{ID: skillID, Level: 10},
			Duration: 72, DurationLost: 24, DisappearChance: 50, StageKills: 10,
		}
	}
	table, err := entity.NewCursedWeaponTable([]entity.CursedWeapon{
		weapon(8190, 3603, "Demonic Sword Zariche"),
		weapon(8689, 3629, "Blood Sword Akamanah"),
	})
	if err != nil {
		t.Fatalf("cursed weapon fixture: %v", err)
	}
	return table
}

// WithoutCursedWeapons runs no cursed weapons, as a server with
// AllowCursedWeapons off does.
func WithoutCursedWeapons() Option {
	return func(o *options) { o.cursedWeapons = nil }
}

// WithoutAttackStance leaves the link with no combat-stance tracker, so no
// stance is tracked or consulted: a character that just fought can restart or
// log out at once. Without Server.AttackStance ticking, a tracked stance
// never ends.
func WithoutAttackStance() Option {
	return func(o *options) { o.noAttackStance = true }
}
