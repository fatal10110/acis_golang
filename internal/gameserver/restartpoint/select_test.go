package restartpoint

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// A jailed player's request resolves as the jail and a festival participant's
// as the fixed restart, the jail first; the fixed restart then needs a game
// master (not merely an access level allowed the death window's button) or a
// festival participant, and the jail restart a jailed player
// (RequestRestartPoint.portPlayer).
func TestSelect(t *testing.T) {
	user := admin.AccessLevel{}
	gm := admin.AccessLevel{IsGM: true}
	fixedButton := admin.AccessLevel{AllowFixedRes: true}
	for _, tc := range []struct {
		name             string
		rights           admin.AccessLevel
		jailed, festival bool
		asked, want      Type
		refused          bool
	}{
		{name: "town", rights: user, asked: 0, want: 0},
		{name: "unknown type", rights: user, asked: 99, want: 99},
		{name: "clan hall", rights: user, asked: ClanHall, want: ClanHall},
		{name: "castle", rights: user, asked: Castle, want: Castle},
		{name: "siege headquarters", rights: user, asked: SiegeHQ, want: SiegeHQ},
		{name: "fixed as a user", rights: user, asked: Fixed, refused: true},
		{name: "fixed with allowFixedRes but no GM", rights: fixedButton, asked: Fixed, refused: true},
		{name: "fixed as a GM", rights: gm, asked: Fixed, want: Fixed},
		{name: "festival participant asking fixed", rights: user, festival: true, asked: Fixed, want: Fixed},
		{name: "festival participant asking town", rights: user, festival: true, asked: 0, want: Fixed},
		{name: "jail while free", rights: user, asked: Jail, refused: true},
		{name: "jail while free as a GM", rights: gm, asked: Jail, refused: true},
		{name: "jailed asking town", rights: user, jailed: true, asked: 0, want: Jail},
		{name: "jailed GM asking fixed", rights: gm, jailed: true, asked: Fixed, want: Jail},
		{name: "jailed festival participant", rights: user, jailed: true, festival: true, asked: Fixed, want: Jail},
	} {
		got, ok := Select(tc.rights, tc.jailed, tc.festival, tc.asked)
		if ok == tc.refused {
			t.Errorf("%s: Select() ok = %v, want %v", tc.name, ok, !tc.refused)
			continue
		}
		if ok && got != tc.want {
			t.Errorf("%s: Select() = %d, want %d", tc.name, got, tc.want)
		}
	}
}
