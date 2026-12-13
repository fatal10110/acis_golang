package clan

import (
	"context"
	"time"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// minCrestLevel is the clan level a clan needs to register a crest.
const minCrestLevel = 3

// crestIDTries bounds how many fresh ids a crest upload draws looking for
// one no stored crest of its family uses.
const crestIDTries = 8

// CrestResult is the outcome of a crest upload.
type CrestResult int

// The crest upload outcomes, in the order they are checked.
const (
	// CrestIgnored answers nothing: the uploader has no clan, there is no
	// crest to delete, or the image was not stored.
	CrestIgnored CrestResult = iota
	CrestDissolving
	CrestNotAuthorized
	CrestDeleted
	CrestLevelTooLow
	// CrestPending accepts an image that is yet to be stored (StoreCrest)
	// and committed (CommitCrest or CommitAllyCrest).
	CrestPending
	CrestRegistered
)

// CrestUpload is an image a crest upload accepted, under the fresh id drawn
// for it. It is stored to disk before the clan points at it, outside every
// lock and off the uploader's queue, so a slow disk holds up neither.
type CrestUpload struct {
	Type   datacache.CrestType
	ID     int32
	Data   []byte
	clanID int32
}

// SetCrest replaces c's clan's pledge or large pledge crest, typ, with
// data, or deletes it when data is empty. A delete is done here. A new
// image is only accepted (CrestPending): the caller stores it with
// StoreCrest, then CommitCrest points the clan at it. The replaced image is
// removed from files once the clan's column write has landed. The alliance
// crest is not set here.
func (s *Service) SetCrest(c *player.Character, typ datacache.CrestType, data []byte, files *datacache.Crests, now time.Time) (*Clan, CrestResult, CrestUpload) {
	cl, ok := s.crestClan(c, typ)
	if !ok {
		return nil, CrestIgnored, CrestUpload{}
	}
	if len(data) == 0 {
		return cl, s.deleteCrest(cl, c.ID, typ, files, now), CrestUpload{}
	}
	cl.mu.RLock()
	result := cl.crestRefusalLocked(c.ID, false, now)
	cl.mu.RUnlock()
	if result != CrestPending {
		return cl, result, CrestUpload{}
	}
	if !typ.Fits(data) {
		// Refused before an object id is drawn for it (#5148).
		return cl, CrestIgnored, CrestUpload{}
	}
	id, ok := s.newCrestID(typ, files)
	if !ok {
		return cl, CrestIgnored, CrestUpload{}
	}
	return cl, CrestPending, CrestUpload{Type: typ, ID: id, Data: data, clanID: cl.id}
}

// crestClan returns c's clan when typ is a crest a member may set there.
func (s *Service) crestClan(c *player.Character, typ datacache.CrestType) (*Clan, bool) {
	cl, ok := s.ClanOf(c)
	if !ok || (typ != datacache.PledgeCrest && typ != datacache.LargePledgeCrest) {
		return nil, false
	}
	return cl, true
}

// crestRefusalLocked judges objectID's right to set or, deleting, clear a
// crest of cl, answering CrestPending when it has it. cl.mu is held.
func (cl *Clan) crestRefusalLocked(objectID int32, deleting bool, now time.Time) CrestResult {
	switch {
	case cl.dissolvingExpiry > now.UnixMilli():
		return CrestDissolving
	case !cl.hasPrivilegeLocked(objectID, PrivEditCrest):
		return CrestNotAuthorized
	case !deleting && cl.level < minCrestLevel:
		return CrestLevelTooLow
	}
	return CrestPending
}

// deleteCrest clears cl's typ crest on the order of objectID, whose right is
// judged under the lock of the change.
func (s *Service) deleteCrest(cl *Clan, objectID int32, typ datacache.CrestType, files *datacache.Crests, now time.Time) CrestResult {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if result := cl.crestRefusalLocked(objectID, true, now); result != CrestPending {
		return result
	}
	if !s.changeCrestLocked(cl, typ, 0, files) {
		return CrestIgnored
	}
	return CrestDeleted
}

// StoreCrest writes up's image to files. It takes no lock of the service,
// so it runs off the uploader's queue. A failed write is logged and
// reported false; nothing then points at the image.
func (s *Service) StoreCrest(up CrestUpload, files *datacache.Crests) bool {
	if err := files.Save(up.Type, int(up.ID), up.Data); err != nil {
		s.log.Warn().Err(err).Int32("clan_id", up.clanID).Int("crest_type", int(up.Type)).Msg("clan: crest not saved")
		return false
	}
	return true
}

// CommitCrest points c's clan at up, which SetCrest accepted and
// StoreCrest stored, checking SetCrest's gates again: one that refuses now
// refuses the upload as SetCrest would have, and a clan that is not the one
// up was accepted for ignores it. A refused image is removed from files.
func (s *Service) CommitCrest(c *player.Character, up CrestUpload, files *datacache.Crests, now time.Time) (*Clan, CrestResult) {
	cl, ok := s.crestClan(c, up.Type)
	result := CrestIgnored
	if ok {
		result = s.registerCrest(cl, c.ID, up, files, now)
	}
	if result != CrestRegistered {
		s.discardCrest(up, files)
	}
	return cl, result
}

// registerCrest points cl at up on the order of objectID, whose right is
// judged under the lock of the change.
func (s *Service) registerCrest(cl *Clan, objectID int32, up CrestUpload, files *datacache.Crests, now time.Time) CrestResult {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	if result := cl.crestRefusalLocked(objectID, false, now); result != CrestPending {
		return result
	}
	if cl.id != up.clanID {
		return CrestIgnored
	}
	s.changeCrestLocked(cl, up.Type, up.ID, files)
	return CrestRegistered
}

// discardCrest removes up's stored image, which no clan points at, on the
// clan's write lane, off the caller's queue.
func (s *Service) discardCrest(up CrestUpload, files *datacache.Crests) {
	remove := func() {
		if err := files.Remove(up.Type, int(up.ID)); err != nil {
			s.log.Error().Err(err).Int32("clan_id", up.clanID).Msg("clan: remove refused crest")
		}
	}
	if s.store == nil {
		remove()
		return
	}
	s.write(up.clanID, "remove refused crest", func(context.Context, Store) error {
		remove()
		return nil
	})
}

// newCrestID draws a fresh object id for a typ crest. An id may come back
// that a crest stored before the last restart still uses, since crest ids
// are not reserved at boot; such an id is skipped so the upload never
// overwrites another clan's image.
func (s *Service) newCrestID(typ datacache.CrestType, files *datacache.Crests) (int32, bool) {
	if s.ids == nil {
		return 0, false
	}
	for range crestIDTries {
		id, err := s.ids.NextID()
		if err != nil {
			s.log.Error().Err(err).Msg("clan: allocate crest id")
			return 0, false
		}
		if !files.Has(typ, int(id)) {
			return id, true
		}
	}
	s.log.Error().Msg("clan: no free crest id")
	return 0, false
}

// changeCrestLocked points cl's typ crest at id and queues the clan_data
// column; the image it pointed at before is removed once that column write
// has landed. Clearing a crest that is not set changes nothing and reports
// false. cl.mu is held.
func (s *Service) changeCrestLocked(cl *Clan, typ datacache.CrestType, id int32, files *datacache.Crests) bool {
	field := cl.crestFieldLocked(typ)
	if field == nil || (id == 0 && *field == 0) {
		return false
	}
	old := *field
	*field = id
	s.queueCrestLocked(cl, typ, id, old, files)
	return true
}

// DropMissingCrests clears every clan crest id whose image files does not
// hold, as the clans are restored at boot before any player connects. With
// no crest cache at all, or a partial one that cannot tell which crests are
// gone, nothing is cleared.
func (s *Service) DropMissingCrests(files *datacache.Crests) {
	if files == nil {
		return
	}
	if files.Partial() {
		s.log.Warn().Msg("clan: crest load incomplete; clan crest ids are kept")
		return
	}
	for _, cl := range s.table.allClans() {
		cl.mu.Lock()
		for _, typ := range []datacache.CrestType{datacache.PledgeCrest, datacache.LargePledgeCrest, datacache.AllyCrest} {
			field := cl.crestFieldLocked(typ)
			if *field == 0 || files.Has(typ, int(*field)) {
				continue
			}
			s.log.Warn().Int32("clan_id", cl.id).Int("crest_type", int(typ)).Int32("crest_id", *field).Msg("clan: removing non-existent crest")
			*field = 0
			s.queueCrestLocked(cl, typ, 0, 0, files)
		}
		cl.mu.Unlock()
	}
}

// crestFieldLocked is cl's crest id field of typ; cl.mu is held.
func (cl *Clan) crestFieldLocked(typ datacache.CrestType) *int32 {
	switch typ {
	case datacache.PledgeCrest:
		return &cl.crestID
	case datacache.LargePledgeCrest:
		return &cl.crestLargeID
	case datacache.AllyCrest:
		return &cl.allyCrestID
	}
	return nil
}

// queueCrestLocked queues cl's typ crest column as id; cl.mu is held. A
// non-zero replaced crest is removed from files right after the column
// write succeeds on the clan's lane, so a crash before the write lands
// leaves the stored column pointing at an image that still exists, and a
// failed write keeps the image the stored column still names.
func (s *Service) queueCrestLocked(cl *Clan, typ datacache.CrestType, id, replaced int32, files *datacache.Crests) {
	clanID, log := cl.id, s.log
	removeReplaced := func() {
		if replaced == 0 {
			return
		}
		if err := files.Remove(typ, int(replaced)); err != nil {
			log.Error().Err(err).Int32("clan_id", clanID).Msg("clan: remove replaced crest")
		}
	}
	if s.store == nil {
		removeReplaced()
		return
	}
	s.write(clanID, "update clan crest", func(ctx context.Context, st Store) error {
		if err := st.UpdateCrest(ctx, clanID, typ, id); err != nil {
			return err
		}
		removeReplaced()
		return nil
	})
}
