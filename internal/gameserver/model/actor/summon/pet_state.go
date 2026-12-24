package summon

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
)

// petState is what a pet has and a servitor does not: its collar, inventory,
// growth, meals and owner-heal. It has no lock of its own for the state that
// changes with the summon's level: Actor.statusMu guards that, so a level and
// the growth row it brings are always read together.
type petState struct {
	// These are immutable after construction. feedPeriod is how often the
	// pet eats; baby marks one that heals its owner (heal).
	inventory     *itemcontainer.Inventory
	config        *petmodel.Config
	controlItemID int32
	baby          bool
	food1, food2  int32
	autoFeedLimit float64
	hungryLimit   float64
	unsummonLimit float64
	feedPeriod    time.Duration
	growth        *npc.PetData

	// The fields from here to belowUnsummonLimit are guarded by
	// Actor.statusMu.
	named bool
	exp   int64
	// expBeforeDeath is the experience before the last death penalty, until
	// a resurrection gives some of it back.
	expBeforeDeath     int64
	sp                 int
	expType            int
	fed                int
	maxMeal            int
	mealInNormal       int
	mealInBattle       int
	belowUnsummonLimit bool

	// weightPenalty is the weight-penalty band, read lock-free by the speed
	// and regeneration formulas. weightPenaltyMu serializes a refresh's read
	// of the carried weight with its store, so the last refresh to run always
	// leaves the band the latest weight gives.
	weightPenalty   atomic.Int32
	weightPenaltyMu sync.Mutex

	// heal is a baby pet's owner-heal task.
	heal babyHealTask
}
