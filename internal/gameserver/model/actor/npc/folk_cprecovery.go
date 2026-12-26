package npc

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// CPRecoveryOutcome is how an arena manager's CP restore went.
type CPRecoveryOutcome int

const (
	// CPRecoveryUnpaid took nothing and says nothing: the fee could not be
	// taken although the talker held it.
	CPRecoveryUnpaid CPRecoveryOutcome = iota
	// CPRecoveryNotEnoughAdena took nothing: the talker holds less than the
	// fee.
	CPRecoveryNotEnoughAdena
	// CPRecoveryPaid took the fee, and the NPC will cast the restore on the
	// talker.
	CPRecoveryPaid
)

// CPRecoveryFee is the adena an arena manager's CP restore costs.
const CPRecoveryFee = 100

// arenaCPRecovery is the skill an arena manager restores CP with.
var arenaCPRecovery = modelskill.Ref{ID: 4380, Level: 1}

// cpRecoveryWeight is the weight of the restore's cast desire.
const cpRecoveryWeight = 1_000_000

// arenaManagers are the arena managers that restore CP.
var arenaManagers = map[int]bool{
	31225: true, // Arena Manager
	31226: true, // Arena Director
}

// ArenaManager reports whether npcID is an arena manager that restores CP.
func ArenaManager(npcID int) bool { return arenaManagers[npcID] }

// CPRecovery takes the fee from talker through items, then has f cast its CP
// restore on talker on its next AI tick.
func (f *Folk) CPRecovery(talker *player.Character, items *inventory.Service) CPRecoveryOutcome {
	inv := talker.Inventory()
	if inv == nil || inv.Adena() < CPRecoveryFee {
		return CPRecoveryNotEnoughAdena
	}
	if _, ok := items.Pay(inv, CPRecoveryFee); !ok {
		return CPRecoveryUnpaid
	}
	f.AddCastDesire(talker, arenaCPRecovery, cpRecoveryWeight, true, true)
	return CPRecoveryPaid
}
