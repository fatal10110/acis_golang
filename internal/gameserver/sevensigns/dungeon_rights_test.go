package sevensigns

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
)

// A game master stays in a Seven Signs dungeon whatever the period and its
// sign-up, on a period change and at login (Player.isGM ahead of both
// expulsion rules); the same players without the right are sent out.
func TestGameMasterIsNeverExpelledFromDungeons(t *testing.T) {
	gm := admin.AccessLevel{IsGM: true}
	for _, period := range []Period{Recruiting, Competition, Results, SealValidation} {
		s := strifeState(t, period, NoCabal)
		var changed, entering int
		for id := int32(1); id <= 4; id++ {
			if s.ExpelledAtPeriodChange(id, gm) {
				t.Errorf("%v: ExpelledAtPeriodChange(%d, game master) = true, want false", period, id)
			}
			if s.ExpelledAtLogin(id, gm) {
				t.Errorf("%v: ExpelledAtLogin(%d, game master) = true, want false", period, id)
			}
			if s.ExpelledAtPeriodChange(id, admin.AccessLevel{}) {
				changed++
			}
			if s.ExpelledAtLogin(id, admin.AccessLevel{}) {
				entering++
			}
		}
		if changed == 0 || entering == 0 {
			t.Errorf("%v: users expelled on change %d, at login %d; want some of each", period, changed, entering)
		}
	}
}
