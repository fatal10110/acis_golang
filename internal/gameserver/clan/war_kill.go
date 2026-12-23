package clan

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"

// CreditWarKill moves the reputation of victimID's death, in clan
// victimClanID, to killerID, in clan killerClanID. It moves only when each
// clan has declared war on the other and neither player is an academy
// member: the killer's clan gains 1 while the victim's clan holds a
// positive score, then the victim's clan loses 1 while the killer's clan
// (its gain counted) holds one. A clan below level 5 neither gains nor
// loses. Once both have moved, the gain is reported, then the loss as the
// price of victimID's death.
func (s *Service) CreditWarKill(victimID, victimClanID, killerID, killerClanID int32) {
	victimClan, ok := s.table.Get(victimClanID)
	if !ok {
		return
	}
	killerClan, ok := s.table.Get(killerClanID)
	if !ok || killerClan == victimClan {
		return
	}
	// Declared before the locks, so it reports once they are released.
	var changes []event.ClanReputationChanged
	defer func() {
		for _, change := range changes {
			s.report(change)
		}
	}()
	unlock := lockPair(victimClan, killerClan)
	defer unlock()
	victim, ok := victimClan.members[victimID]
	if !ok || victim.LvlJoinedAcademy > 0 {
		return
	}
	killer, ok := killerClan.members[killerID]
	if !ok || killer.LvlJoinedAcademy > 0 {
		return
	}
	victimAtWar, killerAtWar := victimClan.wars.Has(killerClan.id), killerClan.wars.Has(victimClan.id)
	if !victimAtWar || !killerAtWar {
		return
	}
	if victimClan.reputation > 0 {
		if gain, moved := s.addReputationLocked(killerClan, 1); moved {
			changes = append(changes, gain)
		}
	}
	if killerClan.reputation > 0 {
		if loss, moved := s.addReputationLocked(victimClan, -1); moved {
			loss.ActorID, loss.ActorDied = victimID, true
			changes = append(changes, loss)
		}
	}
}
