package persist

import "time"

// The owner ids of the services whose writes are held and run again until
// they land (QueueWrite). Each has its own, on ServiceOwner's lane: a write is
// held per owner, so one service's failing write never keeps another's
// waiting, and each service's writes still land in the order they were made.
// A service queues every write of its rows under its one id. Like
// ServiceOwner, they are far below every object, clan and list id.
const (
	RaidPointsOwner = ServiceOwner + 1 + iota
	CursedWeaponsOwner
	FestivalOwner
	FishingOwner
	SevenSignsOwner
	SpawnRowsOwner
	BuyListStockOwner
	LotteryOwner
	// OlympiadOwner is the Olympiad's and the heroes' together: an election
	// reads the nobles' records the Olympiad saved before it, and a hero's
	// claim lands behind the election.
	OlympiadOwner
	// RecommendationsOwner holds a daily recommendation refresh that failed.
	RecommendationsOwner

	// serviceOwnersEnd is the first id that is no service's.
	serviceOwnersEnd
)

// ServiceTaskTimeout bounds one database job a game-wide service runs.
const ServiceTaskTimeout = 10 * time.Second

// Enqueuer queues a job on an owner's lane, reporting false when it refused
// the job.
type Enqueuer interface {
	Enqueue(ownerID int32, job func()) bool
}
