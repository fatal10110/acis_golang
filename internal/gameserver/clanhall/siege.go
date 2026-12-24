package clanhall

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	hallmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/rs/zerolog"
)

// The siegable halls the siege runtime treats apart.
const (
	// FortressOfResistance starts its siege even with no attacker.
	FortressOfResistance int32 = 21
	// BanditStronghold is fought as a flag war.
	BanditStronghold int32 = 35
	// RainbowSprings keeps its attackers in its own list (see
	// RainbowDecrees), not in the stored siege attackers.
	RainbowSprings int32 = 62
)

// The hall siege system messages the siege package does not name. Each
// names the hall as a castle name parameter.
const (
	MsgSiegeFinished = wireconst.SystemMessageSiegeFinished       // hall name
	MsgClanDefeated  = wireconst.SystemMessageClanDefeatedInSiege // clan name, hall name
	// msgNotRegistrationTime refuses a registration while the siege is
	// fought.
	msgNotRegistrationTime = wireconst.SystemMessageNotSiegeRegistrationTime
	// msgOtherSiegeRequested refuses a clan registered on another hall's
	// siege.
	msgOtherSiegeRequested = wireconst.SystemMessageOtherSiegeRequested
)

// SiegeConfig is the siege.properties siegable hall settings.
type SiegeConfig struct {
	// MinClanLevel is the clan level a clan needs to register
	// (ChSiegeClanMinLevel).
	MinClanLevel int
	// MaxAttackers caps the attacking clans (ChAttackerMaxClans).
	MaxAttackers int
}

// DefaultSiegeConfig is the siegable hall configuration with every key at
// its default.
func DefaultSiegeConfig() SiegeConfig {
	return SiegeConfig{MinClanLevel: 4, MaxAttackers: 10}
}

// SiegeScript is the script running a siegable hall's siege. Its hooks run
// with no lock of the halls held and may read the halls back; they must not
// take a siege step themselves (Instant, End): an override runs the base
// steps through its SiegeBase instead.
type SiegeScript struct {
	// Winner names the clan that won the siege, 0 for none. The siege's
	// end asks it first.
	Winner func() int32
	// SpawnNPCs puts the hall's siege NPCs in the world as the siege
	// starts; UnspawnNPCs takes them out as it ends.
	SpawnNPCs, UnspawnNPCs func()
	// Prepare, Start and End, when set, run in place of the base steps:
	// the registrations' close (after delay, the siege's start is due),
	// the start and the end. The timers, Instant and End run them, one
	// step at a time, End only while the siege is fought; base runs the
	// base steps as their part.
	Prepare func(base SiegeBase, delay time.Duration)
	Start   func(base SiegeBase)
	End     func(base SiegeBase)
	// OwnAttackers keeps the stored attackers out as the script binds the
	// siege: the script loads its attackers itself.
	OwnAttackers bool
	// DoorsUnattackable keeps the hall's doors out of everyone's attacks,
	// even while the siege is fought.
	DoorsUnattackable bool
	// MiniGameWinner hears that winner broke gourd in the hall's mini game
	// (HallSiege.SetMiniGameWinner); gourd may be nil.
	MiniGameWinner func(gourd, winner attackable.Combatant)
}

// AttackerRow is one clanhall_siege_attackers row.
type AttackerRow struct {
	HallID, ClanID int32
}

// DecreeRow is one rainbowsprings_attacker_list row: the war decrees a clan
// handed in to fight for Rainbow Springs.
type DecreeRow struct {
	ClanID int32
	Count  int
}

// ErrRowRefused reports a row the database refuses however often it is
// written: its key is stored already, or its columns cannot take its data.
var ErrRowRefused = errors.New("clan hall row refused")

// SiegeStore persists the hall sieges' attackers, the Rainbow Springs
// decrees and the flag war registrations.
type SiegeStore interface {
	LoadSiegeAttackers(ctx context.Context) ([]AttackerRow, error)
	// SaveSiegeAttackers replaces hall hallID's attackers with clanIDs.
	SaveSiegeAttackers(ctx context.Context, hallID int32, clanIDs []int32) error
	LoadRainbowDecrees(ctx context.Context) ([]DecreeRow, error)
	// AddRainbowDecree stores a clan's decrees.
	AddRainbowDecree(ctx context.Context, row DecreeRow) error
	DeleteRainbowDecree(ctx context.Context, clanID int32) error
	DeleteRainbowDecrees(ctx context.Context) error
	// LoadFlagWar returns the flag war tables.
	LoadFlagWar(ctx context.Context) (FlagWarRows, error)
	InsertFlagWarClan(ctx context.Context, row FlagWarClanRow) error
	// UpdateFlagWarNPC sets the NPC of every flag war clan row of clanID.
	UpdateFlagWarNPC(ctx context.Context, clanID, npcID int32) error
	InsertFlagWarMember(ctx context.Context, row FlagWarMemberRow) error
	InsertFlagWarOwnerNPC(ctx context.Context, row FlagWarOwnerNPCRow) error
	// DeleteFlagWarOwnerNPCs deletes the owner NPC rows of clanID.
	DeleteFlagWarOwnerNPCs(ctx context.Context, clanID int32) error
	// ClearFlagWar deletes hall hallID's flag war clan and member rows.
	ClearFlagWar(ctx context.Context, hallID int32) error
}

// SiegeNotifier tells the world what the hall sieges do. Its calls are made
// with no lock of the halls held, so they may read the halls back.
type SiegeNotifier interface {
	// Announce sends m to every player in the world.
	Announce(m siege.Message)
	// SetSiegeState gives each member in the world of the clans the siege
	// state s, then resends its UserInfo and its relations.
	SetSiegeState(clans []*clan.Clan, s siege.State)
	// GuardDoors makes s the siege of each door named in gates.
	GuardDoors(gates []string, s door.Siege)
	// RespawnDoors stands each door named in gates again: a broken one
	// revives, each closes, and its HP is set to its maximum, or to half of
	// it when weak.
	RespawnDoors(gates []string, weak bool)
	// TellClans sends m to the members in the world of each of clans, clan
	// by clan.
	TellClans(clans []*clan.Clan, m siege.Message)
	// FlagPvP puts every player standing in field on the pvp flag, as
	// fighting outside a combat zone does, but for those standing in hall
	// hallID's grounds of another clan than ownerID: the step banished
	// them just before.
	FlagPvP(field *zone.Siege, hallID, ownerID int32)
	// WhenHeard calls then, once, when every player in the world has taken
	// what the calls before it posted to it. It never waits itself: then
	// runs before it returns or later, on any goroutine.
	WhenHeard(then func())
}

// hallSiege is a siegable hall's siege state. data never changes. Every
// other field but field, restartPoints and effects is changed holding both
// mu and stateMu of sieges, and read holding either; field is guarded by
// fieldMu, restartPoints by stateMu alone, effects by a lock of its own.
type hallSiege struct {
	data   *hallmodel.Hall
	status siege.Status
	// next is the next siege's date, in Unix milliseconds.
	next int64
	// attackers are the attacking clans, in the order they joined.
	attackers []int32
	// script runs the siege; nil while no script runs it, when the hall
	// has no siege.
	script *SiegeScript
	// accomplished is set by the script once a clan won; previouslyOwned
	// tells the hall had an owner as its registrations closed.
	accomplished, previouslyOwned bool
	// task is the step armed last, the only one that runs: arming a step
	// stops the one before it, and gen, bumped on every arm and cancel,
	// drops a stopped step whose expiry was already under way (#4693).
	task  *sim.Timer
	gen   uint64
	armed bool
	field *zone.Siege
	// restartPoints are where the players of a clan restart to town while
	// the siege's battlefield is on, by clan.
	restartPoints map[int32]location.Location
	// effects are the siege's world effects decided and not yet run (see
	// decide).
	effects siege.StepEffects
	// registering serializes the clans' registrations (WithRegistration); it is
	// taken before every lock of sieges and halls.
	registering sync.Mutex
}

func (st *hallSiege) id() int32 { return int32(st.data.ID) }

// HallSiege is one siegable hall's siege, as readers and its script see it.
type HallSiege struct {
	ss *sieges
	st *hallSiege
}

// A hall siege is the door.Siege of its hall's gates.
var _ door.Siege = (*HallSiege)(nil)

// ID is the hall's id.
func (s *HallSiege) ID() int32 { return s.st.id() }

// Gates are the hall's gates (clanHalls.xml <gates>).
func (s *HallSiege) Gates() []string { return s.st.data.Gates }

// Status is where the siege stands in its cycle.
func (s *HallSiege) Status() siege.Status {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.status
}

// InProgress reports whether the siege is being fought.
func (s *HallSiege) InProgress() bool { return s.Status() == siege.StatusInProgress }

// WaitingBattle reports whether the registrations closed and the siege has
// not started.
func (s *HallSiege) WaitingBattle() bool { return s.Status() == siege.StatusRegistrationOver }

// Date is the next siege's date, in Unix milliseconds.
func (s *HallSiege) Date() int64 {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.next
}

// Scripted reports whether a script runs the siege: a hall without one has
// no siege, no attacker and no step.
func (s *HallSiege) Scripted() bool {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.script != nil
}

// Attackers are the attacking clans, in the order they joined.
func (s *HallSiege) Attackers() []int32 {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return slices.Clone(s.st.attackers)
}

// Registered reports whether clanID attacks the siege.
func (s *HallSiege) Registered(clanID int32) bool {
	if clanID == 0 {
		return false
	}
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return slices.Contains(s.st.attackers, clanID)
}

// Attacking reports whether the siege is being fought and clanID attacks
// it.
func (s *HallSiege) Attacking(clanID int32) bool {
	if clanID == 0 {
		return false
	}
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.status == siege.StatusInProgress && slices.Contains(s.st.attackers, clanID)
}

// SetMissionAccomplished records whether a clan won the siege; the siege's
// end then gives the hall to the script's winner.
func (s *HallSiege) SetMissionAccomplished(v bool) {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.setSiege(func() { s.st.accomplished = v })
}

// PreviouslyOwned reports whether the hall had an owner as its
// registrations closed.
func (s *HallSiege) PreviouslyOwned() bool {
	s.ss.stateMu.Lock()
	defer s.ss.stateMu.Unlock()
	return s.st.previouslyOwned
}

// Battlefield is the siege zone the siege turns on, nil for none.
func (s *HallSiege) Battlefield() *zone.Siege {
	s.ss.fieldMu.Lock()
	defer s.ss.fieldMu.Unlock()
	return s.st.field
}

// withBattlefield runs fn on the siege's battlefield, when it has one, with
// the battlefields held.
func (s *HallSiege) withBattlefield(fn func(f *zone.Siege)) {
	s.ss.fieldMu.Lock()
	defer s.ss.fieldMu.Unlock()
	if f := s.st.field; f != nil {
		fn(f)
	}
}

// AllowsDoorAttack reports whether attacker may attack one of the hall's
// doors: while the siege is fought, a player of an attacking clan or its
// summon, unless the script keeps the doors out of attacks.
func (s *HallSiege) AllowsDoorAttack(attacker skilltarget.Actor, _ bool) bool {
	if sc := s.script(); sc != nil && sc.DoorsUnattackable {
		return false
	}
	return s.Attacking(siege.ActingClanID(attacker))
}

// DoorHit is what the hall's siege makes of a hit on one of its doors: it
// lowers the door's HP while the battlefield is on, and is harmless
// otherwise.
func (s *HallSiege) DoorHit(attackable.Combatant) door.HitOutcome {
	if f := s.Battlefield(); f != nil && f.Active() {
		return door.HitDamages
	}
	return door.HitHarmless
}

// ShowsDoorHP reports false: a hall's doors never show their HP.
func (s *HallSiege) ShowsDoorHP() bool { return false }

// DoorBroken tells nobody: a hall's broken door goes unannounced.
func (s *HallSiege) DoorBroken(bool) {}

// RegisterResult is how a registration ended.
type RegisterResult uint8

const (
	// Registered made the clan an attacker.
	Registered RegisterResult = iota
	// RegisterRefused refused it; the message tells why.
	RegisterRefused
	// RegisterNoSiege found no script running the siege: the hall takes no
	// attacker.
	RegisterNoSiege
)

// Register makes cl an attacker of the siege, refusing, in this order, a
// clan below the configured level, a siege whose registrations closed or
// that is fought, the hall's owner, a clan owning a castle or a hall or
// bidding on one at auction (it could win both), a clan registered
// already, here or on another hall's siege, and a full attacker side.
// Registering is stored. The owners are held from the checks to the
// joining, so that no bid of cl slips in between.
func (s *HallSiege) Register(cl *clan.Clan) (result RegisterResult, refusal siege.Message) {
	s.ss.mu.Lock()
	defer s.ss.mu.Unlock()
	s.ss.withOwner(s.st.id(), func(o hallOwner) { result, refusal = s.registerLocked(cl, o) })
	return result, refusal
}

func (s *HallSiege) registerLocked(cl *clan.Clan, o hallOwner) (RegisterResult, siege.Message) {
	ss := s.ss
	ss.stateMu.Lock()
	defer ss.stateMu.Unlock()
	id := s.st.id()
	st := s.st
	refuse := func(m siege.Message) (RegisterResult, siege.Message) { return RegisterRefused, m }
	switch {
	case cl == nil || cl.Level() < ss.cfg.MinClanLevel:
		return refuse(siege.Message{ID: siege.MsgOnlyClanLevel4})
	case st.status == siege.StatusRegistrationOver:
		return refuse(siege.Message{ID: siege.MsgDeadlinePassed, CastleID: int(id)})
	case st.status == siege.StatusInProgress:
		return refuse(siege.Message{ID: msgNotRegistrationTime})
	case o.OwnerID() == cl.ID():
		return refuse(siege.Message{ID: siege.MsgOwnerAutomaticallyDefends})
	case cl.CastleID() != 0 || cl.HallID() != 0 || o.Bidding(cl.ID()):
		return refuse(siege.Message{ID: siege.MsgOwnerCannotJoinOther})
	case st.script == nil:
		return RegisterNoSiege, siege.Message{}
	case slices.Contains(st.attackers, cl.ID()):
		return refuse(siege.Message{ID: siege.MsgAlreadyRequested})
	case ss.attackingLocked(cl.ID()):
		return refuse(siege.Message{ID: msgOtherSiegeRequested})
	case len(st.attackers) >= ss.cfg.MaxAttackers:
		return refuse(siege.Message{ID: siege.MsgAttackerSideFull})
	}
	st.attackers = append(st.attackers, cl.ID())
	ss.saveAttackersLocked(s.st)
	return Registered, siege.Message{}
}

// Unregister drops clanID from the attackers, and stores it, while the
// siege takes registrations.
func (s *HallSiege) Unregister(clanID int32) {
	ss := s.ss
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if s.st.status != siege.StatusRegistrationOpened {
		return
	}
	ss.setSiege(func() { ss.removeAttackerLocked(s.st, clanID) })
}

// removeAttackerLocked drops clanID from st's attackers and stores it. mu
// and stateMu are held.
func (ss *sieges) removeAttackerLocked(st *hallSiege, clanID int32) {
	if st.script == nil {
		return
	}
	i := slices.Index(st.attackers, clanID)
	if i < 0 {
		return
	}
	st.attackers = slices.Delete(st.attackers, i, i+1)
	ss.saveAttackersLocked(st)
}

// saveAttackersLocked stores st's attackers, on its hall's lane. Rainbow
// Springs keeps none.
func (ss *sieges) saveAttackersLocked(st *hallSiege) {
	if st.id() == RainbowSprings {
		return
	}
	id, clans := st.id(), slices.Clone(st.attackers)
	ss.write("store hall siege attackers", id, func(ctx context.Context, st SiegeStore) error {
		return st.SaveSiegeAttackers(ctx, id, clans)
	})
}

// write queues fn on hallID's persistence lane, behind the hall's row
// writes, or runs it at once without a writer. Without a siege store it
// writes nothing.
func (ss *sieges) write(what string, hallID int32, fn func(context.Context, SiegeStore) error) {
	ss.writeOn(what, hallID, hallID, fn)
}

// writeOn is write of a write about hallID queued under owner. A write that
// fails is held and run again until it lands (persist.QueueWrite); a refused
// row is given up.
func (ss *sieges) writeOn(what string, owner, hallID int32, fn func(context.Context, SiegeStore) error) {
	store := ss.store
	if store == nil {
		return
	}
	log, msg := ss.log.With().Int32("hall_id", hallID).Logger(), "clanhall: "+what
	persist.RetryWrite(ss.writes, owner, log, msg, func(ctx context.Context) error {
		return giveUpRefused(log, msg, fn(ctx, store))
	})
}

// giveUpRefused is what a held write returns for err: nil, logged, for a
// refused row, which no retry can store and which would hold back its
// owner's later writes until shutdown.
func giveUpRefused(log zerolog.Logger, msg string, err error) error {
	if errors.Is(err, ErrRowRefused) {
		log.Error().Err(err).Msg(msg + ": row given up")
		return nil
	}
	return err
}
