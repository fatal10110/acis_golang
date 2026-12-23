package clan

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// academyCircletID is the circlet an academy graduate is handed.
const academyCircletID = 8181

// academyGraduationTier is the occupation tier whose taking graduates an
// academy member: the second occupation.
const academyGraduationTier = 2

// Graduation is an academy member's graduation from its clan.
type Graduation struct {
	Clan *Clan
	// Member is the graduate's roster entry as it left the clan.
	Member Member
	// Points is the reputation the clan earned.
	Points int
	// Crossed is the reported change's: whether those points took the
	// clan's score across 0, which changes its members' skills.
	Crossed int
}

// graduationPoints is the reputation a member that joined the academy at
// level joined earns its clan by graduating: 400 at level 16 or below, 170
// at 39 or above, 10 less per level in between.
func graduationPoints(joined int) int {
	switch {
	case joined <= 16:
		return 400
	case joined >= 39:
		return 170
	default:
		return 400 - (joined-16)*10
	}
}

// Graduate graduates c, which is taking the occupation classID, from its
// clan when classID is a second occupation and c joined the clan's
// academy: the clan earns the graduation's reputation and c leaves the
// roster, as one step, so no other change to the roster runs between them.
// The reputation change, when there is one, is reported before it returns.
// It reports false, having done nothing, for another occupation tier, or a
// character outside any clan or that never joined an academy. The caller
// clears c's clan state with ApplyGraduated, then hands the graduate its
// circlet with GiveGraduateCirclet.
func (s *Service) Graduate(c *player.Character, classID int, now time.Time) (Graduation, bool) {
	if tier, _ := player.ClassLevel(classID); tier != academyGraduationTier {
		return Graduation{}, false
	}
	cl, ok := s.ClanOf(c)
	if !ok {
		return Graduation{}, false
	}
	// Declared before the lock, so it reports once that is released.
	var earned event.ClanReputationChanged
	var moved bool
	defer func() {
		if moved {
			s.report(earned)
		}
	}()
	cl.mu.Lock()
	defer cl.mu.Unlock()
	m, ok := cl.members[c.ID]
	if !ok || m.LvlJoinedAcademy == 0 {
		return Graduation{}, false
	}
	g := Graduation{Clan: cl, Points: graduationPoints(m.LvlJoinedAcademy)}
	earned, moved = s.addReputationLocked(cl, g.Points)
	earned.ActorID, earned.ActorLeft = c.ID, true
	g.Crossed = earned.Crossed
	g.Member, _ = s.removeLocked(cl, c.ID, 0, c, now)
	return g, true
}

// ApplyGraduated clears the clan state of m, which graduated, on its live
// character; it runs on that character's queue. A graduate carries no
// join penalty: an academy member keeps whatever it had, and one moved out
// of the academy since has its penalty cleared.
func (s *Service) ApplyGraduated(c *player.Character, m Member) {
	s.applyLeft(c, m, 0)
}

// GiveGraduateCirclet hands c, which graduated, the Academy Circlet, on
// c's queue; nextID allocates its object id. It reports whether the
// circlet was added.
func GiveGraduateCirclet(c *player.Character, nextID func() (int32, error)) bool {
	return c.AddCreatedItem(academyCircletID, 1, nextID)
}
