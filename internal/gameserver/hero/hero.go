// Package hero owns the heroes: the ones the end of an Olympiad elects,
// one per third-class profession, and every character that was ever one.
// It keeps them in the heroes table and writes the hero diary entries to
// heroes_diary.
//
// An elected hero stays inactive until it claims the status at a Monument
// of Heroes; only an active hero is a hero in game. It also keeps what a
// hero's pages show: the diary, the Olympiad fights and the hero's
// message, stored in the heroes table at shutdown.
package hero

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/rs/zerolog"
)

// electionTimeout bounds one attempt at an election, whose reads and
// transaction are some 35 statements.
const electionTimeout = time.Minute

// The heroes_diary actions.
const (
	DiaryRaidKilled  = 1
	DiaryHeroGained  = 2
	DiaryCastleTaken = 3
)

// Hero is one heroes row, with the clan and alliance its entry shows.
type Hero struct {
	Name    string
	ClassID int
	// Count is how many times the character was elected.
	Count int
	// Played marks a hero of the running era.
	Played bool
	// Active marks a hero that claimed its status.
	Active    bool
	ClanName  string
	ClanCrest int32
	AllyName  string
	AllyCrest int32
}

// Row is one stored heroes row, with the character's current name and
// clan.
type Row struct {
	ObjectID int32
	Name     string
	ClassID  int
	Count    int
	Played   bool
	Active   bool
	ClanID   int32
}

// Store persists the heroes.
type Store interface {
	// LoadHeroes returns every heroes row whose character still exists.
	LoadHeroes(ctx context.Context) ([]Row, error)
	// ClanID returns the clan objectID's character belongs to, 0 for none;
	// found is false when the character does not exist.
	ClanID(ctx context.Context, objectID int32) (clanID int32, found bool, err error)
	// BestNoble returns the noble of classID with the most points, then
	// matches, then wins, among those with at least minMatches matches and
	// one win; found is false when there is none.
	BestNoble(ctx context.Context, classID, minMatches int) (objectID int32, name string, found bool, err error)
	// StoreElection stores election, numbered, in one transaction: every
	// stored hero leaves the running era; unless heroes is empty, every
	// hero item no game master owns is deleted and heroes are saved as
	// SaveHeroes does; the number is kept as the last election's. A
	// failure stores none of it.
	StoreElection(ctx context.Context, heroes map[int32]Hero, election int64) error
	// LastElection returns the number of the last election stored, 0 for
	// none.
	LastElection(ctx context.Context) (int64, error)
	// SaveHeroes inserts each hero, or updates its count and flags.
	SaveHeroes(ctx context.Context, heroes map[int32]Hero) error
	// AddDiaryEntry stores one diary entry made at at, in Unix
	// milliseconds; one stored already is not stored again.
	AddDiaryEntry(ctx context.Context, objectID int32, at int64, action, param int) error
	// LoadDiary returns objectID's diary entries, oldest first.
	LoadDiary(ctx context.Context, objectID int32) ([]DiaryRow, error)
	// LoadFights returns objectID's Olympiad fights started before before,
	// in Unix milliseconds, oldest first.
	LoadFights(ctx context.Context, objectID int32, before int64) ([]FightRow, error)
	// LoadMessage returns objectID's hero message; found is false when
	// objectID is no stored hero.
	LoadMessage(ctx context.Context, objectID int32) (message string, found bool, err error)
	// SaveMessages stores each hero's message.
	SaveMessages(ctx context.Context, messages map[int32]string) error
}

// Writer runs a database write later, on ownerID's persistence lane.
type Writer interface {
	Enqueue(ownerID int32, job func()) bool
}

// Clans finds a clan by id.
type Clans interface {
	Get(id int32) (*clan.Clan, bool)
}

// Online reaches the players online.
type Online interface {
	// Dethrone takes hero status and every hero item from objectID's
	// player when it is online.
	Dethrone(objectID int32)
}

// Manager holds the heroes. It is safe for concurrent use.
type Manager struct {
	store      Store
	clans      Clans
	names      Names
	writes     Writer
	minMatches int
	now        func() time.Time
	log        zerolog.Logger

	// mu guards the fields below it; never held across I/O.
	mu     sync.Mutex
	online Online
	// heroes are the running era's heroes, allTime every hero ever
	// elected, both by character object id.
	heroes  map[int32]Hero
	allTime map[int32]Hero
	// table holds the running era's heroes in the order they are listed.
	table   heroTable
	records records
	// electing is set from an election's first attempt until it lands; no
	// hero claims its status meanwhile.
	electing bool

	// unreported is the era the last failed attempt at an election tried to
	// store, whose rows may have landed all the same. Only Elect touches it,
	// one call at a time.
	unreported *newEra
}

// New returns a Manager persisting through store, its writes queued on
// writes (run inline when nil), reading the clan names and crests the
// heroes show from clans and the raid bosses and castles their diaries
// tell of from names. An election picks only nobles with at least
// minMatches matches. Restore then Start bring it up.
func New(store Store, clans Clans, names Names, writes Writer, minMatches int, now func() time.Time, log zerolog.Logger) *Manager {
	return &Manager{
		store: store, clans: clans, names: names, writes: writes, minMatches: minMatches, now: now, log: log,
		heroes: map[int32]Hero{}, allTime: map[int32]Hero{}, records: newRecords(),
	}
}

// Restore loads the heroes: every stored one whose character exists, the
// running era's among them with their fights, diaries and messages.
func (m *Manager) Restore(ctx context.Context) error {
	rows, err := m.store.LoadHeroes(ctx)
	if err != nil {
		return err
	}
	heroes, allTime := map[int32]Hero{}, map[int32]Hero{}
	var table heroTable
	for _, r := range rows {
		h := Hero{Name: r.Name, ClassID: r.ClassID, Count: r.Count, Played: r.Played, Active: r.Active}
		m.setClan(&h, r.ClanID)
		allTime[r.ObjectID] = h
		if r.Played {
			heroes[r.ObjectID] = h
			table.put(r.ObjectID)
		}
	}
	m.mu.Lock()
	m.heroes, m.allTime, m.table = heroes, allTime, table
	m.mu.Unlock()
	for _, r := range rows {
		if r.Played {
			m.restoreRecords(ctx, r.ObjectID)
			m.loadMessage(ctx, r.ObjectID)
		}
	}
	m.log.Info().Int("heroes", len(heroes)).Int("all_time", len(allTime)).Msg("hero: restored")
	return nil
}

// Start lets an election reach the heroes online through online.
func (m *Manager) Start(online Online) {
	m.mu.Lock()
	m.online = online
	m.mu.Unlock()
}

// setClan fills h's clan and alliance from clanID's clan; a character
// without a clan, or whose clan is gone, shows none.
func (m *Manager) setClan(h *Hero, clanID int32) {
	if clanID <= 0 || m.clans == nil {
		return
	}
	cl, ok := m.clans.Get(clanID)
	if !ok {
		return
	}
	info := cl.Info()
	h.ClanName, h.ClanCrest = info.Name, info.CrestID
	if info.AllyID > 0 {
		h.AllyName, h.AllyCrest = info.AllyName, info.AllyCrestID
	}
}

// IsActive reports whether objectID is a hero of the running era that
// claimed its status.
func (m *Manager) IsActive(objectID int32) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	h, ok := m.heroes[objectID]
	return ok && h.Active
}

// IsInactive reports whether objectID is a hero of the running era that
// has not claimed its status yet.
func (m *Manager) IsInactive(objectID int32) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	h, ok := m.heroes[objectID]
	return ok && !h.Active
}

// Heroes returns the running era's heroes in the order the hero list
// shows them (see heroTable).
func (m *Manager) Heroes() []Hero {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := m.table.order()
	out := make([]Hero, len(ids))
	for i, id := range ids {
		out[i] = m.heroes[id]
	}
	return out
}

// Activate has objectID claim the hero status it was elected to, and
// returns its entry. It reports false, changing nothing, unless objectID
// is an inactive hero of the running era, so two claims never both
// succeed, or while an election runs or waits to be run again, so no
// outgoing hero claims a status the election is about to take. The hero's
// message is emptied; the claim's diary entry is stored, then the hero's
// fights and diary are read back into its pages, then the heroes are
// stored, all behind it.
//
// The save reads the heroes when it runs, not when the claim queues it:
// an election queued before the claim has replaced them by then, and a
// later claim's save, queued first, already holds this claim too.
func (m *Manager) Activate(objectID int32) (Hero, bool) {
	m.mu.Lock()
	h, ok := m.heroes[objectID]
	if !ok || h.Active || m.electing {
		m.mu.Unlock()
		return Hero{}, false
	}
	h.Active = true
	m.heroes[objectID] = h
	m.records.messages[objectID] = ""
	m.mu.Unlock()
	m.AddDiaryEntry(objectID, DiaryHeroGained, 0)
	m.write("load hero records", func(ctx context.Context) error {
		return m.loadRecords(ctx, objectID)
	})
	m.write("save heroes", func(ctx context.Context) error {
		m.mu.Lock()
		heroes := maps.Clone(m.heroes)
		m.mu.Unlock()
		return m.store.SaveHeroes(ctx, heroes)
	})
	return h, true
}

// AddDiaryEntry queues a diary entry for objectID, dated now. A raid boss
// kill or a castle taken also joins the diary pages once its store has run,
// whether or not that failed, when objectID has a diary page.
func (m *Manager) AddDiaryEntry(objectID int32, action, param int) {
	at := m.now().UnixMilli()
	noted := false
	m.write("add diary entry", func(ctx context.Context) error {
		err := m.store.AddDiaryEntry(ctx, objectID, at, action, param)
		if !noted {
			noted = true
			m.noteDiaryEntry(objectID, at, action, param)
		}
		return err
	})
}

// Elect replaces the running era's heroes with the best noble of each
// third-class profession, as the stored records rank them; it is run on
// the persistence lane, right behind the save of those records. Every
// stored hero leaves the running era, and the outgoing heroes online lose
// their status and hero items. A new hero is inactive. With nobody to
// elect the era is left without heroes; otherwise every hero item no game
// master owns is deleted and the heroes are stored. A re-elected hero
// keeps the class and clan of its first election and counts one more.
// Every hero loses its pages and its message.
//
// Every read comes first and changes nothing; the stored heroes then
// change in one transaction, and only once it commits do the heroes, their
// pages and the outgoing heroes online change. One Elect makes one attempt,
// within electionTimeout: a held write's own bound is too short for it. A
// failed one leaves the running era's heroes, stored and in memory, as they
// were and returns the error, for the caller to run the election again until
// it lands (#4697, #5734). No hero claims its status from the first attempt
// until the election lands.
//
// election numbers the election: one stored under that number or a later
// one already is not made again, so an election a restart repeats counts
// no hero twice (#4695). An attempt whose rows landed although it failed is
// completed by the next one: the heroes it stored become the era's.
func (m *Manager) Elect(election int64) error {
	m.mu.Lock()
	m.electing = true
	m.mu.Unlock()
	if err := m.elect(election); err != nil {
		return err
	}
	m.mu.Lock()
	m.electing = false
	m.mu.Unlock()
	return nil
}

// newEra is what an election elected.
type newEra struct {
	election int64
	heroes   map[int32]Hero
	// order is the order the heroes are listed in.
	order []int32
}

func (m *Manager) elect(election int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), electionTimeout)
	defer cancel()

	last, err := m.store.LastElection(ctx)
	if err != nil {
		return fmt.Errorf("read the last election: %w", err)
	}
	if last >= election {
		if era := m.unreported; era != nil && era.election == last {
			m.enter(era)
		}
		m.log.Info().Int64("election", election).Msg("hero: election already stored")
		return nil
	}

	type pick struct {
		objectID int32
		name     string
		classID  int
	}
	var picks []pick
	for classID := range player.MaxClassID + 1 {
		if level, ok := player.ClassLevel(classID); !ok || level != 3 {
			continue
		}
		id, name, found, err := m.store.BestNoble(ctx, classID, m.minMatches)
		if err != nil {
			return fmt.Errorf("pick the hero of class %d: %w", classID, err)
		}
		if found {
			picks = append(picks, pick{objectID: id, name: name, classID: classID})
		}
	}

	m.mu.Lock()
	elected := make(map[int32]Hero, len(picks))
	// The new heroes are gathered in a table of their own, in class
	// order, and copied over in that table's order.
	var gathered heroTable
	var newcomers []int32
	for _, p := range picks {
		gathered.put(p.objectID)
		h, ok := m.allTime[p.objectID]
		if ok {
			h.Count++
			h.Played, h.Active = true, false
		} else {
			h = Hero{Name: p.name, ClassID: p.classID, Count: 1, Played: true}
			newcomers = append(newcomers, p.objectID)
		}
		elected[p.objectID] = h
	}
	m.mu.Unlock()
	for _, id := range newcomers {
		clanID, found, err := m.store.ClanID(ctx, id)
		if err != nil {
			return fmt.Errorf("read the clan of new hero %d: %w", id, err)
		}
		if found {
			h := elected[id]
			m.setClan(&h, clanID)
			elected[id] = h
		}
	}

	era := &newEra{election: election, heroes: elected, order: gathered.order()}
	if err := m.store.StoreElection(ctx, maps.Clone(elected), election); err != nil {
		// The commit may have landed all the same.
		m.unreported = era
		return err
	}
	m.enter(era)
	return nil
}

// enter makes era, just stored, the running one.
func (m *Manager) enter(era *newEra) {
	m.unreported = nil
	m.mu.Lock()
	m.records.reset()
	outgoing := slices.Sorted(maps.Keys(m.heroes))
	m.heroes = era.heroes
	maps.Copy(m.allTime, era.heroes)
	m.table.replace(era.order)
	online := m.online
	m.mu.Unlock()
	if online != nil {
		// Outgoing heroes are reached by object id, never by a name, so a
		// hero renamed since its election is still dethroned and no other
		// character is (parity exception, #5027).
		for _, id := range outgoing {
			online.Dethrone(id)
		}
	}
}

// write queues fn on the game-wide services' persistence lane, or runs it
// at once without a writer. One that keeps failing is held and run again
// until it lands (persist.RetryWrite), so fn must leave the same rows and
// pages when run twice. Its owner id is the Olympiad's too, so an election
// waits for every noble's record the Olympiad saved before it, held ones
// included, and a later activation lands after the election.
func (m *Manager) write(what string, fn func(context.Context) error) {
	persist.RetryWrite(m.writes, persist.OlympiadOwner, m.log, "hero: "+what, fn)
}
