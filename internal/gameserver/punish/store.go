package punish

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/restartpoint"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// StoreLeaving stores kind for minutes as the punishment of p, which has begun
// leaving the world and so is not punished there; its next login resumes it.
// The position changes as for a character out of the world, since the move p
// would have made can no longer reach its logout save: a jail stores it in the
// jail, a release from jail at the release point. It runs once p's logout saves
// are queued, so it lands after them.
func (s *Service) StoreLeaving(p Player, kind player.Punishment, minutes int32) {
	var at *location.Location
	switch current, _ := p.Punishment(); {
	case kind == player.PunishJail:
		at = &restartpoint.JailPoint
	case kind == player.PunishNone && current == player.PunishJail:
		at = &releasePoint
	}
	s.set(p.ObjectID(), kind, player.PunishmentMillis(minutes), at)
}

// StoreChatBan stores a chat ban of timer milliseconds, 0 for one without end,
// as the punishment of objectID, a character out of the world.
func (s *Service) StoreChatBan(objectID int32, timer int64) {
	s.set(objectID, player.PunishChat, timer, nil)
}

// StoreLift clears the punishment of objectID, a character out of the world,
// where it stands: a jail cleared so releases it at its next login (Resume).
func (s *Service) StoreLift(objectID int32) {
	s.set(objectID, player.PunishNone, 0, nil)
}

// StoreJail stores objectID, a character out of the world, jailed for timer
// milliseconds, 0 for without end, in the jail.
func (s *Service) StoreJail(objectID int32, timer int64) {
	s.set(objectID, player.PunishJail, timer, &restartpoint.JailPoint)
}

// StoreRelease clears the punishment of objectID, a character out of the world,
// and stores it at the release point.
func (s *Service) StoreRelease(objectID int32) {
	s.set(objectID, player.PunishNone, 0, &releasePoint)
}

// ReplaceStored stores kind and timer as objectID's punishment, after any save
// its logout queued, only while the stored one is expected: the check and the
// write are one step, so a punishment stored meanwhile is never replaced or
// lifted by mistake (#5502). report is then given the punishment stored
// before, expected when it was replaced. A write that fails is held until it
// lands, and reports then.
func (s *Service) ReplaceStored(objectID int32, expected, kind player.Punishment, timer int64, report func(stored player.Punishment)) {
	if s.Store == nil {
		return
	}
	store := s.Store
	tried := false
	s.Rows.Edit(objectID, "replace punishment", func(ctx context.Context) error {
		stored, err := store.ReplacePunishment(ctx, objectID, int(expected), int(kind), timer)
		if err != nil {
			tried = true
			return err
		}
		if tried && stored == int(kind) {
			// An attempt that reported an error had landed: this one found
			// its own punishment.
			stored = int(expected)
		}
		report(player.Punishment(stored))
		return nil
	})
}

// store stores the punishment p serves, ahead of any save its logout queues
// after.
func (s *Service) store(p Player) {
	kind, timer := p.Punishment()
	s.set(p.ObjectID(), kind, timer, nil)
}

// set stores kind and timer as objectID's punishment, moving the character to
// at as well when at is set.
func (s *Service) set(objectID int32, kind player.Punishment, timer int64, at *location.Location) {
	if s.Store == nil {
		return
	}
	store := s.Store
	s.Rows.Edit(objectID, "store punishment", func(ctx context.Context) error {
		if at != nil {
			return store.SetPunishmentAt(ctx, objectID, int(kind), timer, *at)
		}
		return store.SetPunishment(ctx, objectID, int(kind), timer)
	})
}
