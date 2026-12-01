package skills

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
)

// TestDueDissolutionDropsHeadquartersAndCastle pins #5145: Siegers, whose
// dissolution is past due, attack Gludio, put up their headquarters and
// take the castle while the siege runs. A minute after boot the clan is
// destroyed: no headquarters stands in the world, the castle stands
// ownerless with its finances reset, and the siege forgets the clan.
// Dropping the headquarters and releasing the castle is an owner-approved
// parity exception.
func TestDueDissolutionDropsHeadquartersAndCastle(t *testing.T) {
	t.Parallel()
	w := bootHQ(t, hqSetup{dissolutionDue: true})
	w.putUp(t, buildHQSkillID)
	if _, ok := w.clan.Headquarters(); !ok || len(w.flags()) != 1 {
		t.Fatalf("headquarters held %v, in the world %d, want one", ok, len(w.flags()))
	}
	castle := w.gludio.Castle()
	if _, ok := w.srv.Castles.SetOwner(castle, w.clan); !ok {
		t.Fatal("Siegers could not take Gludio")
	}
	w.gludio.MidVictory()
	castle.EditTreasury(500, true)
	drainUntilQuiet(t, w.c)
	if castle.OwnerID() != hqClanID || len(w.flags()) != 1 || castle.Treasury() == 0 {
		t.Fatalf("after the mid-victory: owner %#x, headquarters %d, treasury %d", castle.OwnerID(), len(w.flags()), castle.Treasury())
	}
	if _, ok := w.srv.Clans.Table().Get(hqClanID); !ok {
		t.Fatal("the clan was destroyed before its dissolution came due")
	}

	w.srv.Advance(t, time.Minute)
	w.srv.Settle(t)
	if _, ok := w.srv.Clans.Table().Get(hqClanID); ok {
		t.Fatal("the clan outlived its due dissolution")
	}
	if _, ok := w.clan.Headquarters(); ok {
		t.Fatal("the destroyed clan holds a headquarters")
	}
	if n := len(w.flags()); n != 0 {
		t.Fatalf("headquarters in the world after the dissolution = %d, want 0", n)
	}
	if !castle.IsFree() || castle.Treasury() != 0 {
		t.Fatalf("Gludio after the dissolution: owner %#x, treasury %d, want free and 0", castle.OwnerID(), castle.Treasury())
	}
	if side := w.gludio.Side(hqClanID); side != siege.SideNone {
		t.Fatalf("the destroyed clan stands %v on the siege", side)
	}
	w.srv.FlushPersistence(t)
	var owners, registrations int
	var treasury int64
	ctx := context.Background()
	if err := w.srv.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM clan_data WHERE hasCastle = ?`, gludioCastleID).Scan(&owners); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM siege_clans WHERE clan_id = ?`, hqClanID).Scan(&registrations); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.DB.QueryRowContext(ctx, `SELECT treasury FROM castle WHERE id = ?`, gludioCastleID).Scan(&treasury); err != nil {
		t.Fatal(err)
	}
	if owners != 0 || registrations != 0 || treasury != 0 {
		t.Fatalf("stored: Gludio owners %d, registrations %d, treasury %d, want none", owners, registrations, treasury)
	}
}
