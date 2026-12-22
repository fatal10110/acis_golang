package petition

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// helperLevel is an access level that may run //petition without being a game
// master. The shipped tables define none.
const helperLevel = 3

// TestAdminPetitionViewNeedsOnlyTheCommandRights pins //petition view: the
// command's access level is its only gate, so a level granted the command
// without being a game master opens the petition (parity exception #4714),
// while a level without the command is refused it.
func TestAdminPetitionViewNeedsOnlyTheCommandRights(t *testing.T) {
	t.Parallel()
	data, err := admin.NewData([]admin.AccessLevel{
		{Level: userLevel, Name: "User"},
		{Level: helperLevel, Name: "Helper"},
		{Level: adminLevel, Name: "Admin", IsGM: true},
	}, []admin.Command{
		{Name: "admin_petition", AccessLevel: helperLevel},
		// Lists the game master, without which no petition is taken.
		{Name: "admin_gmlist", AccessLevel: adminLevel},
	})
	if err != nil {
		t.Fatalf("admin data: %v", err)
	}
	r := boot(t, gameservertest.WithAdmin(data))
	r.enterAll(t)
	id := r.submit(t)

	helperID := r.srv.SeedCharacterFor(t, "helper3", "Helper", 1, 0).ID
	r.setAccessLevel(t, helperID, helperLevel)
	helper := r.srv.DialClient(t, "helper3", 1)
	enterWorld(t, helper)
	drain(t, helper)

	frames := exchange(t, helper, encodeBuildCmd("petition view "+itoa(id)))
	if len(frames) != 1 {
		t.Fatalf("helper view frames = %d, want the petition page", len(frames))
	}
	htmlBody(t, frames[0])

	drain(t, r.player)
	assertMessages(t, exchange(t, r.player, encodeBuildCmd("petition view "+itoa(id))),
		msg(serverpackets.SystemMessageS1, "You don't have the access right to use this command."))
}
