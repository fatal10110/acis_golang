package skills

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/cursedweapon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestHeldCursedReleaseLandsAheadOfAPaidSkill pins #5734: a cursed weapon's
// release is held while its former holder learns a skill, whose write stores
// the SP paid but no karma. The skill waits behind the release, and once both
// land the karma and PK kills are given back and the SP is paid.
func TestHeldCursedReleaseLandsAheadOfAPaidSkill(t *testing.T) {
	t.Parallel()
	const zaricheID int32 = 8190
	table, err := entity.NewCursedWeaponTable([]entity.CursedWeapon{{
		ItemID: zaricheID, Skill: modelskill.Ref{ID: 3603, Level: 3}, Name: "Demonic Sword Zariche",
		DropRate: 1, Duration: 72, DurationLost: 24, DisappearChance: 50, StageKills: 10,
	}})
	if err != nil {
		t.Fatal(err)
	}
	srv, c, objID := bootLearner(t, append(generalLearnOpts(t, 50), gameservertest.WithCursedWeapons(table))...)
	startInWorld(t, c)
	selectTrainer(t, srv, c, objID, 0)
	srv.FlushPersistence(t)

	// What an autosave stored while the weapon was held.
	ctx := context.Background()
	for _, q := range []string{
		"UPDATE characters SET karma = 9999999, pkkills = 0",
		"CREATE TRIGGER held_release BEFORE UPDATE ON characters FOR EACH ROW IF NEW.karma <> OLD.karma THEN SIGNAL SQLSTATE '45000'; END IF",
	} {
		if _, err := srv.DB.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	srv.CursedWeapons.ReleaseHolder(cursedweapon.EndOfLife{ItemID: zaricheID, Held: true, HolderID: objID, Karma: 100, PKKills: 3})
	srv.FlushPersistence(t)
	if got := srv.HeldWrites(); got != 1 {
		t.Fatalf("held writes = %d, want the release", got)
	}

	c.Send(encodeRequestAcquireSkill(3, 1, 0))
	drainUntilQuiet(t, c)
	srv.RequireHeld(t, 2)
	assertKnownSkills(t, srv, objID, map[int]int{})
	stored := func() (karma, pk, sp int32) {
		t.Helper()
		if err := srv.DB.QueryRowContext(ctx, "SELECT karma, pkkills, sp FROM characters WHERE obj_Id = ?", objID).Scan(&karma, &pk, &sp); err != nil {
			t.Fatal(err)
		}
		return karma, pk, sp
	}
	if karma, pk, sp := stored(); karma != 9999999 || pk != 0 || sp != 50 {
		t.Fatalf("after the learn: karma %d pk %d sp %d, want 9999999, 0, 50", karma, pk, sp)
	}

	if _, err := srv.DB.ExecContext(ctx, "DROP TRIGGER held_release"); err != nil {
		t.Fatal(err)
	}
	srv.RetryHeldWrites(t)
	if karma, pk, sp := stored(); karma != 100 || pk != 3 || sp != 0 || srv.HeldWrites() != 0 {
		t.Fatalf("stored karma %d pk %d sp %d held %d, want 100, 3, 0, 0", karma, pk, sp, srv.HeldWrites())
	}
	assertKnownSkills(t, srv, objID, map[int]int{3: 1})
}
