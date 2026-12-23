package clan

import (
	"context"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// reputationLevel is the clan level from which a clan earns reputation; a
// leader is told so when its clan reaches the next level.
const reputationLevel = 4

// LevelPayer pays a clan level's price out of its leader's SP, adena and
// items, reporting each payment to the leader as it happens.
type LevelPayer interface {
	SP() int
	// PayAdena takes count adena, or reports the shortfall; it reports
	// whether it paid.
	PayAdena(count int) bool
	// PayItem takes count of itemID, or reports the shortfall; it reports
	// whether it paid.
	PayItem(itemID int32, count int) bool
	// TakeSP removes sp from the leader.
	TakeSP(sp int)
}

// levelPrice is what raising a clan from one level to the next costs.
type levelPrice struct {
	sp, adena  int
	itemID     int32
	reputation int
	members    int
}

var levelPrices = map[int]levelPrice{
	0: {sp: 30000, adena: 650000},
	1: {sp: 150000, adena: 2500000},
	2: {sp: 500000, itemID: 1419},  // Blood Mark
	3: {sp: 1400000, itemID: 3874}, // Alliance Manifesto
	4: {sp: 3500000, itemID: 3870}, // Seal of Aspiration
	5: {reputation: 10000, members: 30},
	6: {reputation: 20000, members: 80},
	7: {reputation: 40000, members: 120},
}

// Level-up notices, in the order they happen.
type (
	// LevelNotLeader refuses a level-up asked by anyone but the leader.
	LevelNotLeader struct{}
	// LevelDissolving refuses a level-up while a dissolution is pending.
	LevelDissolving struct{}
	// LevelFailed reports a price the leader could not pay.
	LevelFailed struct{}
	// ReputationDeducted names the reputation a level-up took.
	ReputationDeducted struct{ Points int }
	// LevelRaised reports the clan's new level.
	LevelRaised struct{ Level int }
)

// RaiseLevel raises c's clan by one level, c paying the price through pay.
// A reputation price is reported as a reputation change before it returns.
func (s *Service) RaiseLevel(c *player.Character, pay LevelPayer, now time.Time) []any {
	cl, ok := s.ClanOf(c)
	if !ok || !cl.IsLeader(c.ID) {
		return []any{LevelNotLeader{}}
	}
	info := cl.Info()
	if now.UnixMilli() < info.DissolvingExpiry {
		return []any{LevelDissolving{}}
	}
	price, ok := levelPrices[info.Level]
	if !ok {
		return []any{LevelFailed{}}
	}
	if price.reputation > 0 {
		notices, change, changed := s.raiseLevelForReputation(cl, info.Level, price)
		if changed {
			change.ActorID = c.ID
			s.report(change)
		}
		return notices
	}
	if pay.SP() < price.sp {
		return []any{LevelFailed{}}
	}
	paid := false
	if price.itemID != 0 {
		paid = pay.PayItem(price.itemID, 1)
	} else {
		paid = pay.PayAdena(price.adena)
	}
	if !paid {
		return []any{LevelFailed{}}
	}
	pay.TakeSP(price.sp)
	level := info.Level + 1
	cl.mu.Lock()
	cl.level = level
	cl.mu.Unlock()
	s.storePaidLevel(cl, c)
	return []any{LevelRaised{Level: level}}
}

// storePaidLevel stores cl's new level together with the SP left to the class
// of c that paid for it, as one transaction, so neither lands without the
// other and the SP does not wait for the next character save (parity exception
// #5615). Call it on c's queue, after the payment, without cl.mu held.
//
// The write is queued on c's lane, not the clan's: every save of c is queued
// there from c's own queue, so a save taken after this payment runs after it.
// A payment the database refuses is held (persist.QueueWrite) while such a save
// may land; that save carries the SP left by the payment and by everything
// since, so the payment then stores the level alone rather than put an older
// amount back.
//
// The changes of a clan's level are ordered on the clan's lane, and one may
// have landed while this write waited, so it stores the level the clan has as
// it runs, and once it lands the level the clan has by then is queued there.
func (s *Service) storePaidLevel(cl *Clan, c *player.Character) {
	charID, classIndex, sp := c.ID, c.SkillSaveClassIndex(), c.ProgressionValues().SP
	// saves is how many saves of c had landed when the write's turn first
	// came; only c's lane touches it.
	var saves uint64
	if s.held != nil && s.store != nil && s.writes != nil {
		s.writes.Enqueue(charID, func() { saves = s.held.Landed(charID) })
	}
	s.writeRow(charID, "update paid clan level", func(ctx context.Context, st Store) error {
		if s.held == nil || s.held.Landed(charID) == saves {
			if err := st.UpdateLevelPaid(ctx, cl.id, cl.Level(), charID, classIndex, sp); err != nil {
				return err
			}
		}
		cl.mu.Lock()
		level := cl.level
		queued := s.queueLevel(cl.id, level)
		cl.mu.Unlock()
		if !queued {
			// The clan's lane is done for good, so nothing is left there to
			// order this behind.
			return st.UpdateLevel(ctx, cl.id, level)
		}
		return nil
	})
}

// raiseLevelForReputation raises cl from level, which costs reputation.
// The price check, the deduction and the new level happen under one hold
// of cl.mu, so no other reputation change slips between them. It returns the
// notices and the reputation change, for the caller to report.
func (s *Service) raiseLevelForReputation(cl *Clan, level int, price levelPrice) ([]any, event.ClanReputationChanged, bool) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if cl.level != level || cl.reputation < price.reputation || len(cl.members) < price.members {
		return []any{LevelFailed{}}, event.ClanReputationChanged{}, false
	}
	change, changed := s.addReputationLocked(cl, -price.reputation)
	notices := []any{ReputationDeducted{Points: price.reputation}, LevelRaised{Level: s.setLevelLocked(cl, level+1)}}
	return notices, change, changed
}

// setLevelLocked stores level as cl's level; cl.mu is held.
func (s *Service) setLevelLocked(cl *Clan, level int) int {
	cl.level = level
	if !s.queueLevel(cl.id, level) {
		s.log.Error().Int32("owner_id", cl.id).Msg("clan: update clan level: write dropped")
	}
	return level
}

// queueLevel queues level as clanID's stored level, reporting false when the
// clan's lane refused it.
func (s *Service) queueLevel(clanID int32, level int) bool {
	return s.queue(clanID, "update clan level", func(ctx context.Context, st Store) error { return st.UpdateLevel(ctx, clanID, level) })
}

// ChangeLevel sets cl's level to level, up or down, and stores it. Nothing
// else about the clan changes: its leader's siege skills and what its
// members are shown are the caller's.
func (s *Service) ChangeLevel(cl *Clan, level int) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	s.setLevelLocked(cl, level)
}

// TellsLeaderAboutReputation reports whether reaching level earns the
// leader the reputation notice.
func TellsLeaderAboutReputation(level int) bool { return level > reputationLevel }

// StoreRestoredReputations queues the bounded score of each clan in ids,
// as Table.Restore returned them, over the stored score past the bounds it
// was restored from. It runs once at boot, before any player connects.
func (s *Service) StoreRestoredReputations(ids []int32) {
	for _, id := range ids {
		cl, ok := s.table.Get(id)
		if !ok {
			continue
		}
		cl.mu.Lock()
		score := cl.reputation
		s.write(cl.id, "update clan reputation", func(ctx context.Context, st Store) error {
			return st.UpdateReputation(ctx, cl.id, score)
		})
		cl.mu.Unlock()
	}
}

// addReputationLocked moves cl's reputation by delta; cl.mu is held. A
// clan below level 5 neither gains nor loses any; it returns no change
// then. The caller reports the change once it has released cl.mu.
func (s *Service) addReputationLocked(cl *Clan, delta int) (event.ClanReputationChanged, bool) {
	if cl.level < minReputationLevel {
		return event.ClanReputationChanged{}, false
	}
	before := cl.reputation
	// The score and the change add as 32-bit integers, wrapping past the
	// int range before the bounds apply.
	after := clampReputation(int(int32(before) + int32(delta)))
	cl.reputation, cl.storedReputation = after, after
	change := event.ClanReputationChanged{ClanID: cl.id, Score: after}
	switch {
	case before > 0 && after <= 0:
		change.Crossed = -1
	case after > 0 && before <= 0:
		change.Crossed = 1
	}
	s.write(cl.id, "update clan reputation", func(ctx context.Context, st Store) error {
		return st.UpdateReputation(ctx, cl.id, after)
	})
	return change, true
}
