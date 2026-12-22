package clan

import (
	"context"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
)

// minCreateLevel is the character level a clan founder needs.
const minCreateLevel = 10

// Clan name length bounds, in UTF-16 units.
const (
	minNameLength = 2
	maxNameLength = 16
)

// CreateResult is the outcome of founding a clan.
type CreateResult int

// The founding outcomes, in the order they are checked.
const (
	Created CreateResult = iota
	CreateLevelTooLow
	CreateAlreadyInClan
	CreateMustWait
	CreateNameInvalid
	CreateNameLength
	// CreateNameTaken refuses a name another clan carries, ignoring case.
	CreateNameTaken
	// CreateFailed is an id allocation failure.
	CreateFailed
)

// Create founds a clan named name with c as its leader, whose title is
// cleared.
func (s *Service) Create(c *player.Character, name string, now time.Time) (*Clan, CreateResult) {
	switch {
	case c.Level() < minCreateLevel:
		return nil, CreateLevelTooLow
	case c.ClanID() != 0:
		return nil, CreateAlreadyInClan
	case now.UnixMilli() < c.ClanCreateExpiryTime():
		return nil, CreateMustWait
	case !validName(name):
		return nil, CreateNameInvalid
	case nameLength(name) < minNameLength || nameLength(name) > maxNameLength:
		return nil, CreateNameLength
	}
	if _, taken := s.table.ByName(name); taken {
		return nil, CreateNameTaken
	}
	if s.ids == nil {
		return nil, CreateFailed
	}
	id, err := s.ids.NextID()
	if err != nil {
		s.log.Error().Err(err).Msg("clan: allocate clan id")
		return nil, CreateFailed
	}
	cl := newClan(id, name, c.ID)
	leader := LiveMember(c)
	leader.Title = ""
	leader.PowerGrade = LeaderPowerGrade
	leader.PledgeType = SubunitMain
	leader.Online = true
	cl.members[c.ID] = &leader
	cl.memberOrder.Add(c.ID)
	if !s.table.insert(cl) {
		return nil, CreateNameTaken
	}
	// Only the founder, whose queue this runs on, can act on the clan yet;
	// its rows are still queued under cl.mu like every later change, so
	// they reach the store first.
	cl.mu.Lock()
	clanRow := Row{ID: id, Name: name, LeaderID: c.ID}
	s.write(id, "store new clan", func(ctx context.Context, st Store) error { return st.InsertClan(ctx, clanRow) })
	s.saveMembershipLocked(MembershipRow{
		ObjectID: c.ID, ClanID: id, Title: leader.Title, PowerGrade: leader.PowerGrade, PledgeType: leader.PledgeType,
		JoinExpiry: c.ClanJoinExpiryTime(),
	})
	cl.mu.Unlock()

	c.SetTitle("")
	c.SetClanID(id)
	c.SetPledgeClass(s.pledgeClass(c))
	return cl, Created
}

// LiveMember is c's roster row from its live values, for a member joining,
// founding, or being marked online or offline.
func LiveMember(c *player.Character) Member {
	return Member{
		ObjectID: c.ID, Name: c.CharacterName(), Title: c.Title(),
		Level: c.Level(), ClassID: c.ClassID(), Sex: int(c.Sex()), Race: int(c.Race),
	}
}

// saveMembershipLocked queues row; the clan's mu is held, so the row lands
// before any removal of the same member that follows it.
func (s *Service) saveMembershipLocked(row MembershipRow) {
	s.write(row.ObjectID, "save clan membership", func(ctx context.Context, st Store) error { return st.SaveMembership(ctx, row) })
}

// JoinRefusal is why a clan invitation, or its acceptance, is refused.
type JoinRefusal int

// The invitation refusals, in the order they are checked. JoinNotAuthorized
// and the rest are answered to the inviter.
const (
	JoinAllowed JoinRefusal = iota
	JoinNotAuthorized
	JoinInviteSelf
	// JoinTargetBlockingAll refuses a target that blocks everything.
	JoinTargetBlockingAll
	// JoinTargetBlocksInviter refuses a target whose block list holds the
	// inviter.
	JoinTargetBlocksInviter
	JoinTargetInClan
	JoinClanPenalty
	JoinTargetPenalty
	JoinClanFull
	JoinSubunitFull
	// JoinAcademyRequirements refuses an academy recruit above level 40
	// or past its first class transfer.
	JoinAcademyRequirements
)

// CheckJoin reports whether inviterID may invite target into cl's sub-unit
// pledgeType now. block is what in target's block settings refuses the
// inviter.
func (s *Service) CheckJoin(cl *Clan, inviterID int32, target *player.Character, block relation.BlockCause, pledgeType int, now time.Time) JoinRefusal {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.checkJoinLocked(inviterID, target, block, pledgeType, now)
}

// checkJoinLocked runs the invitation rules. An invitation into a sub-unit
// the clan has not founded finds no room: a crafted request could
// otherwise fill a sub-unit no roster lists. A destroyed clan takes no one:
// Destroy sets the flag under mu before it empties the roster, so a join
// answered while it runs, or later on a stale *Clan, is refused rather than
// left on a roster nothing removes.
func (cl *Clan) checkJoinLocked(inviterID int32, target *player.Character, block relation.BlockCause, pledgeType int, now time.Time) JoinRefusal {
	nowMs := now.UnixMilli()
	switch {
	case cl.destroyed, !cl.hasPrivilegeLocked(inviterID, PrivInvite):
		return JoinNotAuthorized
	case inviterID == target.ID:
		return JoinInviteSelf
	case block == relation.BlocksEverything:
		return JoinTargetBlockingAll
	case block == relation.BlocksSender:
		return JoinTargetBlocksInviter
	case target.ClanID() != 0:
		return JoinTargetInClan
	case cl.charPenaltyExpiry > nowMs:
		return JoinClanPenalty
	case target.ClanJoinExpiryTime() > nowMs:
		return JoinTargetPenalty
	case pledgeType == SubunitAcademy && !academyAge(target):
		return JoinAcademyRequirements
	}
	if _, founded := cl.subunits[pledgeType]; pledgeType != SubunitMain && !founded {
		return JoinSubunitFull
	}
	if cl.subunitCountLocked(pledgeType) >= MaxMembers(cl.level, pledgeType) {
		if pledgeType == SubunitMain {
			return JoinClanFull
		}
		return JoinSubunitFull
	}
	return JoinAllowed
}

// academyAge reports whether c may join an academy: level 40 or below and
// not past its first class transfer.
func academyAge(c *player.Character) bool {
	classLevel, _ := player.ClassLevel(c.ClassID())
	return c.Level() <= academyMaxLevel && classLevel <= academyMaxClassLevel
}

// Join puts c into cl's sub-unit pledgeType on inviterID's invitation,
// re-checking the invitation rules first; block is what in c's block settings
// refuses the inviter. A recruit takes rank 6 in the main clan, 7
// in a royal guard, 8 in a knight order and 9 in the academy, which also
// records the level it joined at. The recruit's title is cleared.
func (s *Service) Join(cl *Clan, inviterID int32, c *player.Character, block relation.BlockCause, pledgeType int, now time.Time) JoinRefusal {
	m := LiveMember(c)
	m.Title = ""
	m.PledgeType = pledgeType
	m.PowerGrade = recruitPowerGrade(pledgeType)
	if pledgeType == SubunitAcademy {
		m.LvlJoinedAcademy = c.Level()
	}
	m.Online = true
	cl.mu.Lock()
	if refusal := cl.checkJoinLocked(inviterID, c, block, pledgeType, now); refusal != JoinAllowed {
		cl.mu.Unlock()
		return refusal
	}
	cl.members[c.ID] = &m
	cl.memberOrder.Add(c.ID)
	s.saveMembershipLocked(MembershipRow{
		ObjectID: c.ID, ClanID: cl.id, Title: m.Title, PowerGrade: m.PowerGrade, PledgeType: m.PledgeType,
		LvlJoinedAcademy: m.LvlJoinedAcademy,
	})
	cl.mu.Unlock()

	c.SetTitle("")
	c.SetClanID(cl.id)
	c.SetPledgeClass(s.pledgeClass(c))
	c.SetClanJoinExpiryTime(0)
	return JoinAllowed
}

// LeaveRefusal is why a member may not withdraw.
type LeaveRefusal int

// The withdrawal refusals, in the order they are checked.
const (
	Left LeaveRefusal = iota
	LeaveNotMember
	LeaveIsLeader
	LeaveInCombat
)

// Withdraw takes c out of its clan, which it may not rejoin, nor join
// another, for JoinDays. The caller clears c's clan state with ApplyLeft,
// once whatever runs while c still holds the clan is done.
func (s *Service) Withdraw(c *player.Character, now time.Time) (*Clan, Member, LeaveRefusal) {
	cl, ok := s.ClanOf(c)
	switch {
	case !ok:
		return nil, Member{}, LeaveNotMember
	case cl.IsLeader(c.ID):
		return nil, Member{}, LeaveIsLeader
	case c.InCombat():
		return nil, Member{}, LeaveInCombat
	}
	joinExpiry := s.joinExpiry(now)
	m, removed := s.remove(cl, c.ID, joinExpiry, c, now)
	if !removed {
		return nil, Member{}, LeaveNotMember
	}
	return cl, m, Left
}

// OustRefusal is why an expulsion is refused.
type OustRefusal int

// The expulsion refusals, in the order they are checked.
const (
	Ousted OustRefusal = iota
	OustNotMember
	// OustUnknownTarget is a name no member carries; it is not answered.
	OustUnknownTarget
	OustNotAuthorized
	OustSelf
	OustInCombat
)

// Oust expels the member named targetName from c's clan. online resolves a
// member's live character; nil when it is not in the world. connected
// reports whether a member in the world still has its client: the combat
// of one lingering after its connection dropped refuses nothing, though it
// leaves the clan as an online member does, so that the character it
// stores on leaving the world is clanless. The expelled member may not join
// a clan, nor the clan recruit, for JoinDays. The leader cannot be
// expelled: an expulsion naming it is refused as unauthorized, as a clan
// without its leader would be left unusable.
func (s *Service) Oust(c *player.Character, targetName string, online func(int32) *player.Character, connected func(int32) bool, now time.Time) (*Clan, Member, OustRefusal) {
	cl, ok := s.ClanOf(c)
	if !ok {
		return nil, Member{}, OustNotMember
	}
	target, ok := cl.MemberByName(targetName)
	switch {
	case !ok:
		return nil, Member{}, OustUnknownTarget
	case !cl.HasPrivilege(c.ID, PrivDismiss):
		return nil, Member{}, OustNotAuthorized
	case strings.EqualFold(c.CharacterName(), targetName):
		return nil, Member{}, OustSelf
	case cl.IsLeader(target.ObjectID):
		return nil, Member{}, OustNotAuthorized
	}
	var live *player.Character
	if target.Online {
		live = online(target.ObjectID)
	}
	if live != nil && live.InCombat() && connected(target.ObjectID) {
		return nil, Member{}, OustInCombat
	}
	joinExpiry := s.joinExpiry(now)
	// The right is judged again under the removal's lock: the leader may
	// have revoked it since the check above.
	m, removed, denied := s.removeMember(cl, target.ObjectID, joinExpiry, online, now, func() bool {
		return cl.hasPrivilegeLocked(c.ID, PrivDismiss)
	})
	switch {
	case denied:
		return nil, Member{}, OustNotAuthorized
	case !removed:
		return nil, Member{}, OustUnknownTarget
	}
	cl.mu.Lock()
	cl.charPenaltyExpiry = joinExpiry
	s.updateClanLocked(cl)
	cl.mu.Unlock()
	return cl, m, Ousted
}

// remove drops objectID from cl's roster and queues its row under cl.mu:
// live is its character when online, nil otherwise. A member offline whose
// selection is in flight comes back Entering, its removal kept for the
// character the selection loaded.
func (s *Service) remove(cl *Clan, objectID int32, joinExpiry int64, live *player.Character, now time.Time) (Member, bool) {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return s.removeLocked(cl, objectID, joinExpiry, live, now)
}

// removeMember is remove for a member whose presence the roster tells:
// online resolves its live character while the roster shows it online.
// The removal goes ahead only on the presence its character was resolved
// for; when the member entered or left the world in between, the presence
// is read again. A member entering meanwhile is so either removed online,
// or removed before it is marked online, its removal kept for its
// selection; never removed as offline once online. A member listed online
// that online finds out of the world is leaving it, not yet marked offline
// (Leave): its removal is handed to it (handOffLocked). allowed, when not
// nil, judges with cl.mu held whether a member still on the roster may be
// removed; denied reports that it may not, the member kept.
func (s *Service) removeMember(cl *Clan, objectID int32, joinExpiry int64, online func(int32) *player.Character, now time.Time, allowed func() bool) (out Member, removed, denied bool) {
	for {
		m, ok := cl.Member(objectID)
		if !ok {
			return Member{}, false, false
		}
		resolved := m.Online && online != nil
		var live *player.Character
		if resolved {
			live = online(objectID)
		}
		cl.mu.Lock()
		cur, onRoster := cl.members[objectID]
		if onRoster && cur.Online != m.Online {
			cl.mu.Unlock()
			continue
		}
		if onRoster && allowed != nil && !allowed() {
			cl.mu.Unlock()
			return Member{}, false, true
		}
		if resolved && live == nil {
			out, removed = s.handOffLocked(cl, objectID, joinExpiry, now)
		} else {
			out, removed = s.removeLocked(cl, objectID, joinExpiry, live, now)
		}
		cl.mu.Unlock()
		return out, removed, false
	}
}

// removeLocked is remove with cl.mu held.
func (s *Service) removeLocked(cl *Clan, objectID int32, joinExpiry int64, live *player.Character, now time.Time) (Member, bool) {
	m, wasLeader, ok := s.dropLocked(cl, objectID)
	if !ok {
		return Member{}, false
	}
	row := s.removalRow(m, wasLeader, joinExpiry, live, now)
	if live == nil {
		m.Entering = s.entries.depart(row)
	}
	s.writeRow(objectID, "remove clan member", func(ctx context.Context, st Store) error { return st.RemoveMembership(ctx, row) })
	return m, true
}

// handOffLocked is removeLocked, with cl.mu held, for a member listed
// online whose character already left the world and is yet to be marked
// offline. No row is written here: the removal is kept for that character,
// which writes it as an online member's when it is marked offline (Leave),
// as the saves it queued on its way out took it online.
func (s *Service) handOffLocked(cl *Clan, objectID int32, joinExpiry int64, now time.Time) (Member, bool) {
	m, wasLeader, ok := s.dropLocked(cl, objectID)
	if !ok {
		return Member{}, false
	}
	s.entries.handOff(handOff{member: m, leader: wasLeader, joinExpiry: joinExpiry, now: now})
	return m, true
}

// dropLocked takes objectID off cl's roster, with cl.mu held, returning
// the member it was and whether it led cl.
func (s *Service) dropLocked(cl *Clan, objectID int32) (m Member, wasLeader, ok bool) {
	mp, ok := cl.members[objectID]
	if !ok {
		return Member{}, false, false
	}
	wasLeader = objectID == cl.leaderID
	delete(cl.members, objectID)
	cl.memberOrder.Remove(objectID)
	delete(cl.loginGrades, objectID)
	s.unlinkLeaverLocked(cl, mp)
	return *mp, wasLeader, true
}

// removalRow is the row removing m at now stores: live is its character
// when online, nil otherwise. A leader takes the creation penalty a leader
// leaving takes; a member online keeps its own, and in the academy its own
// join penalty too.
func (s *Service) removalRow(m Member, leader bool, joinExpiry int64, live *player.Character, now time.Time) RemovalRow {
	row := RemovalRow{ObjectID: m.ObjectID, JoinExpiry: joinExpiry, Online: live != nil}
	switch {
	case leader:
		row.CreateExpiry = now.UnixMilli() + int64(s.cfg.CreateDays)*dayMillis
	case live != nil:
		row.CreateExpiry = live.ClanCreateExpiryTime()
		if m.PledgeType == SubunitAcademy {
			row.JoinExpiry = live.ClanJoinExpiryTime()
		}
	}
	return row
}

// ApplyLeft clears the clan state of m, removed at now, on its live
// character; it runs on that character's queue. Its title and siege state
// clear. An academy member leaves without a join penalty. A personal
// surrender stays, following the character into its next clan.
func (s *Service) ApplyLeft(c *player.Character, m Member, now time.Time) {
	s.applyLeft(c, m, s.joinExpiry(now))
}

// applyLeft clears the clan state of m on its live character; a member
// outside the academy takes joinExpiry as its join penalty's end.
func (s *Service) applyLeft(c *player.Character, m Member, joinExpiry int64) {
	c.SetTitle("")
	c.SetClanID(0)
	c.SetSiegeState(player.SiegeStateNone)
	if m.PledgeType != SubunitAcademy {
		c.SetClanJoinExpiryTime(joinExpiry)
	}
	c.SetPledgeClass(s.pledgeClass(c))
}

// joinExpiry is when a join penalty starting at now ends.
func (s *Service) joinExpiry(now time.Time) int64 {
	return now.UnixMilli() + int64(s.cfg.JoinDays)*dayMillis
}

// RemoveDeleted takes a character deleted for good off its clan's roster.
func (s *Service) RemoveDeleted(objectID int32, now time.Time) {
	if cl, ok := s.table.MemberClan(objectID); ok {
		s.remove(cl, objectID, 0, nil, now)
	}
}
