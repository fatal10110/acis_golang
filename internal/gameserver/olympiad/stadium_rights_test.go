package olympiad

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// Only a competitor, an observer or a game master may stay in a stadium it
// entered (OlympiadStadiumZone.onEnter); anybody else is sent out.
func TestMayStayInStadium(t *testing.T) {
	user, gm := admin.AccessLevel{}, admin.AccessLevel{IsGM: true}
	for _, tc := range []struct {
		name                 string
		rights               admin.AccessLevel
		competing, observing bool
		want                 bool
	}{
		{"uninvited player", user, false, false, false},
		{"competitor", user, true, false, true},
		{"observer", user, false, true, true},
		{"game master", gm, false, false, true},
	} {
		if got := MayStayInStadium(tc.rights, tc.competing, tc.observing); got != tc.want {
			t.Errorf("%s: MayStayInStadium() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
