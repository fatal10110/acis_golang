// Package clan owns the clan registry: every clan's header, roster and rank
// privileges, the rules for founding, joining, leaving, expelling, ranking
// and levelling, and the rows those changes write. It decides and mutates;
// the network layer turns the returned outcomes into packets.
//
// A change a player asks for goes through a Service method taking the
// acting *player.Character, which checks the actor's rights itself. The
// methods taking only a *Clan check no rights: SetSkill, RaiseSkills,
// RemoveSkill, RemoveAllSkills, ChangeLevel, SetLeader, AddReputation,
// TakeReputation, EndWar and Destroy serve admin commands and the server's
// own changes (rewards, sieges, timers), or run after a player method
// judged the request. A new player entry point takes the actor-taking
// form.
package clan

import (
	"sort"
	"sync"

	"github.com/fatal10110/acis_golang/internal/commons/hashorder"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// Sub-unit (pledge type) ids. The main clan is 0.
const (
	SubunitMain    = wireconst.PledgeTypeMain
	SubunitAcademy = wireconst.PledgeTypeAcademy
	SubunitRoyal1  = wireconst.PledgeTypeRoyal1
	SubunitRoyal2  = wireconst.PledgeTypeRoyal2
	SubunitKnight1 = wireconst.PledgeTypeKnight1
	SubunitKnight2 = wireconst.PledgeTypeKnight2
	SubunitKnight3 = wireconst.PledgeTypeKnight3
	SubunitKnight4 = wireconst.PledgeTypeKnight4
)

// LeaderPowerGrade and MemberPowerGrade are the ranks a clan's leader and a
// main-clan recruit hold.
const (
	LeaderPowerGrade = 0
	MemberPowerGrade = 6
)

// Member is one roster row. For an online member the network layer reads
// the level, class, sex, race and title off the live character instead;
// these fields are the values last known while it was offline.
type Member struct {
	ObjectID   int32
	Name       string
	Title      string
	Level      int
	ClassID    int
	Sex        int
	Race       int
	PledgeType int
	PowerGrade int
	Apprentice int32
	Sponsor    int32
	// LvlJoinedAcademy is the level the member joined the academy at; 0
	// for a member that never did, which is what marks an academy member.
	LvlJoinedAcademy int
	Online           bool
	// Entering marks a member removed while offline with its selection in
	// flight: the character already loaded takes the leave as it enters the
	// world (Service.Enter), so nothing changes its stored rows behind it.
	// Only a removal's copy carries it.
	Entering bool
}

// Clan is one clan. mu guards every field: members join and leave on their
// own queues while other members' packets read the roster.
type Clan struct {
	mu sync.RWMutex

	id                int32
	name              string
	leaderID          int32
	newLeaderID       int32
	level             int
	castleID          int32
	hallID            int32
	crestID           int32
	crestLargeID      int32
	allyID            int32
	allyName          string
	allyCrestID       int32
	reputation        int
	rank              int
	allyPenaltyExpiry int64
	allyPenaltyType   int
	charPenaltyExpiry int64
	dissolvingExpiry  int64
	// storedReputation is the score the clan's row holds once its queued
	// writes land: the ladder orders the clans by it. It differs from
	// reputation only for a clan restored below level 5 with a score in its
	// row, until its row is next written.
	storedReputation int
	// destroyed marks a clan dissolved for good (Service.Destroy).
	destroyed bool
	board     board

	// members maps each member's object id to its roster entry;
	// memberOrder holds those ids in the roster's hash table order. Ids go
	// in on boot restore in stored row order and as each member joins, and
	// come out when a member leaves; insertion order only breaks ties
	// inside a bucket.
	members     map[int32]*Member
	memberOrder hashorder.Set
	// loginGrades holds the stored power grade of an offline member whose
	// roster entry still shows an older one; the entry takes it when the
	// member logs in.
	loginGrades map[int32]int
	privileges  map[int]int32
	// skills maps each skill the clan learnt to its level; skillOrder
	// holds their ids in the order the clan skill list shows them.
	skills     map[int]int
	skillOrder hashorder.Set
	// subunits are the academy, royal guards and knight orders the clan
	// founded, by pledge type.
	subunits map[int]*SubPledge
	// wars are the clans this clan declared war on; attackers the clans
	// that declared war on it; warPenalties when this clan may declare
	// war again on a clan it stopped a war with, in epoch milliseconds.
	wars         hashorder.Set
	attackers    hashorder.Set
	warPenalties map[int32]int64
	// headquarters is the siege headquarters the clan put up; nil for none.
	headquarters Headquarters
}

// newClan returns a clan with empty rosters and registries.
func newClan(id int32, name string, leaderID int32) *Clan {
	return &Clan{
		id: id, name: name, leaderID: leaderID,
		members:      map[int32]*Member{},
		loginGrades:  map[int32]int{},
		privileges:   map[int]int32{},
		skills:       map[int]int{},
		subunits:     map[int]*SubPledge{},
		warPenalties: map[int32]int64{},
	}
}

// Info is a clan's header as the pledge window shows it.
type Info struct {
	ID         int32
	Name       string
	LeaderID   int32
	LeaderName string
	Level      int
	CastleID   int32
	HallID     int32
	CrestID    int32
	CrestLarge int32
	Rank       int
	Reputation int
	// DissolvingExpiry is the epoch millisecond a requested dissolution
	// completes, 0 when none is pending.
	DissolvingExpiry int64
	AllyID           int32
	AllyName         string
	AllyCrestID      int32
	// AllyPenaltyExpiry is the epoch millisecond the clan's alliance
	// penalty, of kind AllyPenaltyType, ends; 0 when it has none.
	AllyPenaltyExpiry int64
	AllyPenaltyType   int
	AtWar             bool
}

// ID is the clan's id.
func (cl *Clan) ID() int32 { return cl.id }

// Name is the clan's name.
func (cl *Clan) Name() string {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.name
}

// LeaderID is the object id of the clan's leader.
func (cl *Clan) LeaderID() int32 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.leaderID
}

// IsLeader reports whether objectID leads the clan.
func (cl *Clan) IsLeader(objectID int32) bool { return cl.LeaderID() == objectID }

// Level is the clan's level.
func (cl *Clan) Level() int {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.level
}

// Dissolving reports whether the clan's dissolution is pending as of nowMs
// (epoch milliseconds) or already carried out.
func (cl *Clan) Dissolving(nowMs int64) bool {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.destroyed || nowMs < cl.dissolvingExpiry
}

// Info returns the clan's header.
func (cl *Clan) Info() Info {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.infoLocked()
}

func (cl *Clan) infoLocked() Info {
	info := Info{
		ID: cl.id, Name: cl.name, LeaderID: cl.leaderID,
		Level: cl.level, CastleID: cl.castleID, HallID: cl.hallID,
		CrestID: cl.crestID, CrestLarge: cl.crestLargeID,
		Rank: cl.rank, Reputation: cl.reputation,
		DissolvingExpiry: cl.dissolvingExpiry,
		AllyID:           cl.allyID, AllyName: cl.allyName, AllyCrestID: cl.allyCrestID,
		AllyPenaltyExpiry: cl.allyPenaltyExpiry, AllyPenaltyType: cl.allyPenaltyType,
		AtWar: cl.wars.Len() > 0,
	}
	if leader, ok := cl.members[cl.leaderID]; ok {
		info.LeaderName = leader.Name
	}
	return info
}

// Member returns the roster row of objectID.
func (cl *Clan) Member(objectID int32) (Member, bool) {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	m, ok := cl.members[objectID]
	if !ok {
		return Member{}, false
	}
	return *m, true
}

// IsMember reports whether objectID is on the roster.
func (cl *Clan) IsMember(objectID int32) bool {
	_, ok := cl.Member(objectID)
	return ok
}

// MemberByName returns the roster row named exactly name; the match is
// case-sensitive.
func (cl *Clan) MemberByName(name string) (Member, bool) {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.memberByNameLocked(name)
}

func (cl *Clan) memberByNameLocked(name string) (Member, bool) {
	for _, m := range cl.members {
		if m.Name == name {
			return *m, true
		}
	}
	return Member{}, false
}

// Members returns the roster in ascending object id order.
func (cl *Clan) Members() []Member {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.membersLocked()
}

func (cl *Clan) membersLocked() []Member {
	out := make([]Member, 0, len(cl.members))
	for _, m := range cl.members {
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ObjectID < out[j].ObjectID })
	return out
}

// OnlineMemberIDs returns the object ids of the members online, in
// ascending order.
func (cl *Clan) OnlineMemberIDs() []int32 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	var out []int32
	for id, m := range cl.members {
		if m.Online {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// MembersCount is the roster size, every sub-unit included.
func (cl *Clan) MembersCount() int {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return len(cl.members)
}

func (cl *Clan) subunitCountLocked(pledgeType int) int {
	n := 0
	for _, m := range cl.members {
		if m.PledgeType == pledgeType {
			n++
		}
	}
	return n
}

// MaxMembers is how many members the sub-unit pledgeType may hold at the
// clan's level; 0 for an unknown sub-unit.
func MaxMembers(level, pledgeType int) int {
	switch pledgeType {
	case SubunitMain:
		switch level {
		case 0:
			return 10
		case 1:
			return 15
		case 2:
			return 20
		case 3:
			return 30
		default:
			return 40
		}
	case SubunitAcademy, SubunitRoyal1, SubunitRoyal2:
		return 20
	case SubunitKnight1, SubunitKnight2, SubunitKnight3, SubunitKnight4:
		return 10
	}
	return 0
}

// RankPrivileges returns the privilege mask of power grade rank; none when
// the clan never set it.
func (cl *Clan) RankPrivileges(rank int) int32 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.privileges[rank]
}

// PrivilegesAt returns the privilege mask objectID holds at power grade
// rank: every privilege for the leader, the rank's otherwise. It takes the
// rank from the caller, so it also answers for a member the roster no longer
// lists.
func (cl *Clan) PrivilegesAt(objectID int32, rank int) int32 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.privilegesAtLocked(objectID, rank)
}

func (cl *Clan) privilegesAtLocked(objectID int32, rank int) int32 {
	if objectID == cl.leaderID {
		return int32(PrivAll)
	}
	return cl.privileges[rank]
}

// memberPrivilegesLocked is privilegesAtLocked at the rank the roster holds
// for objectID; none for a non-member.
func (cl *Clan) memberPrivilegesLocked(objectID int32) int32 {
	rank := 0 // unread for the leader, whom the roster may no longer list
	if m, ok := cl.members[objectID]; ok {
		rank = m.PowerGrade
	} else if objectID != cl.leaderID {
		return int32(PrivNone)
	}
	return cl.privilegesAtLocked(objectID, rank)
}

// HasPrivilege reports whether objectID holds p. It takes cl.mu for
// reading itself, so it serves a judgment that changes nothing of the
// clan; a check guarding a change of the clan runs under that change's
// lock, with hasPrivilegeLocked.
func (cl *Clan) HasPrivilege(objectID int32, p Privilege) bool {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.hasPrivilegeLocked(objectID, p)
}

// hasPrivilegeLocked is HasPrivilege with cl.mu held.
func (cl *Clan) hasPrivilegeLocked(objectID int32, p Privilege) bool {
	return cl.memberPrivilegesLocked(objectID)&int32(p) != 0
}

// leadsSubunit returns the sub-unit objectID leads, 0 when none.
func (cl *Clan) leadsSubunit(objectID int32) int {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.leadsSubunitLocked(objectID)
}

// PowerGradeCounts returns how many members hold each power grade 0-9.
func (cl *Clan) PowerGradeCounts() [10]int {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	var out [10]int
	for _, m := range cl.members {
		if m.PowerGrade >= 0 && m.PowerGrade < len(out) {
			out[m.PowerGrade]++
		}
	}
	return out
}

// SetOnline marks objectID online with its live values, reporting whether
// it is a member. A stored power grade its entry did not show yet shows
// from now on.
func (cl *Clan) SetOnline(objectID int32, live Member) bool {
	return cl.setPresence(objectID, live, true)
}

// SetOffline marks objectID offline, keeping its live values as the
// offline row, and reports whether it is a member.
func (cl *Clan) SetOffline(objectID int32, live Member) bool {
	return cl.setPresence(objectID, live, false)
}

func (cl *Clan) setPresence(objectID int32, live Member, online bool) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	m, ok := cl.members[objectID]
	if !ok {
		return false
	}
	m.Title, m.Level, m.ClassID, m.Sex, m.Race = live.Title, live.Level, live.ClassID, live.Sex, live.Race
	m.Online = online
	if grade, ok := cl.loginGrades[objectID]; ok && online {
		m.PowerGrade = grade
		delete(cl.loginGrades, objectID)
	}
	return true
}

// RefreshLevel records objectID's new level, reporting whether it is a
// member.
func (cl *Clan) RefreshLevel(objectID int32, level int) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	m, ok := cl.members[objectID]
	if ok {
		m.Level = level
	}
	return ok
}

// RefreshName records objectID's new name, reporting whether it is a
// member.
func (cl *Clan) RefreshName(objectID int32, name string) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	m, ok := cl.members[objectID]
	if ok {
		m.Name = name
	}
	return ok
}

func (cl *Clan) rowLocked() Row {
	return Row{
		ID: cl.id, Name: cl.name, Level: cl.level, Reputation: cl.reputation,
		CastleID: cl.castleID, AllyID: cl.allyID, AllyName: cl.allyName,
		LeaderID: cl.leaderID, NewLeaderID: cl.newLeaderID,
		CrestID: cl.crestID, CrestLargeID: cl.crestLargeID, AllyCrestID: cl.allyCrestID,
		AllyPenaltyExpiry: cl.allyPenaltyExpiry, AllyPenaltyType: cl.allyPenaltyType,
		CharPenaltyExpiry: cl.charPenaltyExpiry, DissolvingExpiry: cl.dissolvingExpiry,
	}
}
