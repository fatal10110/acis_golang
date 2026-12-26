package skills

import (
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// TestSavedReuseIsFilteredOnTheServerClock logs a player out with a 45 s
// reuse timer running and back in, on a server clock years behind the wall
// clock: a login within the 45 s restores the timer, and one after them
// drops it.
func TestSavedReuseIsFilteredOnTheServerClock(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		away time.Duration
		kept bool
	}{
		{"back within the reuse", 10 * time.Second, true},
		{"back after the reuse", 46 * time.Second, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := gameservertest.Boot(t,
				gameservertest.WithDrivenClockStart(time.Date(2020, time.January, 8, 14, 0, 0, 0, time.Local)),
				gameservertest.WithCharacter("Newbie", 5, 0),
				gameservertest.WithWantChars(1),
				gameservertest.WithCapturedLog(),
				gameservertest.WithSkills(skillPersistence(t, []modelskill.Definition{{
					ID: 1204, Level: 2, Activation: modelskill.ActivationActive, Target: modelskill.TargetSelf,
					HitTime: 500, ReuseDelay: 45_000, StaticHitTime: true, StaticReuse: true, SkillType: "BUFF",
				}})),
			)
			c, objID := srv.Client, srv.SoleObjectID(t)
			seedKnownSkill(t, srv, objID, 1204, 2)
			startInWorld(t, c)
			c.Send(encodeRequestMagicSkillUse(1204, false, false))
			readCastStartFrames(t, c, objID, 1204, 2, 500, 45_000, objID)
			drainUntilQuiet(t, c)
			logout(t, srv, c)

			srv.Advance(t, tt.away)
			relogin := srv.DialClient(t, "player1", 1)
			frames := startInWorld(t, relogin)
			timers := readSkillCoolTimeEntriesFromFrame(t, frames[len(frames)-2])
			if !tt.kept {
				if len(timers) != 0 {
					t.Fatalf("SkillCoolTime = %+v, want no timer once the reuse ran out", timers)
				}
				return
			}
			if len(timers) != 1 || timers[0].SkillID != 1204 || timers[0].RemainingSeconds <= 0 || timers[0].RemainingSeconds > 35 {
				t.Fatalf("SkillCoolTime = %+v, want skill 1204 with at most 35 s left", timers)
			}
		})
	}
}
