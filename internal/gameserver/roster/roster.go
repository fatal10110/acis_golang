package roster

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/shortcut"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/rs/zerolog"
)

// DefaultDeleteAfter is the grace period between scheduling a character for
// deletion and it actually being purged, matching the shipped default.
const DefaultDeleteAfter = 7 * 24 * time.Hour

// MaxCharactersPerAccount is how many characters one account may hold.
const MaxCharactersPerAccount = 7

// validCharacterName matches the client's own name charset check: 1-16
// ASCII letters or digits, nothing else.
var validCharacterName = regexp.MustCompile(`^[A-Za-z0-9]{1,16}$`)

// CreateOutcome reports why Create did not produce a character, so a caller
// can translate it into whatever client-facing reason it needs. CreateOK
// means a character was produced.
type CreateOutcome int

const (
	CreateOK CreateOutcome = iota
	// CreateRejected covers every appearance/profession validation failure
	// that has no more specific outcome below (bad race/face/hairstyle/hair
	// color, a profession id that isn't a selectable root profession, or a
	// sex past SexEtc).
	CreateRejected
	CreateTooManyCharacters
	CreateNameTaken
	CreateInvalidName
)

// CreateRequest is the client-supplied choice for a new character, plus the
// access level the server grants it. Appearance fields are validated by
// Create; nothing the client supplies is trusted as-is.
type CreateRequest struct {
	Name    string
	ClassID int
	// Race is validated for range but never stored: a character's actual
	// race always follows from ClassID (see player.ClassRace). The wire
	// protocol carries it anyway, so an out-of-range value is still rejected
	// as the client-facing creation check requires.
	Race                       int
	Sex                        player.Sex
	HairStyle, HairColor, Face byte
	// AccessLevel is the level the server grants every new character
	// (players.properties DefaultAccessLevel), never a client value. Create
	// stores the level it resolves to.
	AccessLevel int
}

// idAllocator hands out unique persistent-object ids. Roster needs only
// this much of the server's id allocator to number a new character or item.
type idAllocator interface {
	NextID() (int32, error)
}

// CharacterStore is the persistence Roster needs for the characters table.
// Satisfied by *sql.CharacterStore.
type CharacterStore interface {
	CreateWithStarters(ctx context.Context, c *player.Character, items []item.Instance, shortcuts []shortcut.Shortcut) error
	Save(ctx context.Context, st player.SaveState) error
	SaveOffline(ctx context.Context, st player.SaveState, lastAccess int64) error
	Get(ctx context.Context, objectID int32) (*player.Character, error)
	ListByAccount(ctx context.Context, accountName string) ([]*player.Character, error)
	CountByAccount(ctx context.Context, accountName string) (int, error)
	NameTaken(ctx context.Context, name string) (bool, error)
	SetDeleteAt(ctx context.Context, objectID int32, at int64) error
	SetNoble(ctx context.Context, objectID int32, noble bool) error
	SetOnline(ctx context.Context, objectID int32, lastAccess int64) error
	// Purge deletes the character together with every row it owns, as one
	// atomic unit.
	Purge(ctx context.Context, objectID int32) (bool, error)
}

// subclassStore is what Roster reads of character_subclasses. Satisfied by
// *sql.SubclassStore.
type subclassStore interface {
	List(ctx context.Context, charID int32) ([]player.SubClass, error)
}

// Roster creates, lists, deletes and restores the characters on an
// account. Its only mutable state of its own is the set of names being taken
// (ReserveName), guarded by its own lock; otherwise it is safe for
// concurrent use exactly to the extent its stores and id allocator are.
type Roster struct {
	characters CharacterStore
	subclasses subclassStore
	templates  *player.TemplateTable
	itemTable  *item.Table
	npcs       *npc.Table
	ids        idAllocator

	deleteAfter time.Duration
	now         func() time.Time
	// purged learns of every character deleted for good; nil for none.
	purged func(objectID int32)
	// settlePurge makes sure nothing is left to write a purged character's
	// rows back; nil for nothing to wait for.
	settlePurge func(ctx context.Context, objectID int32) error
	// saved learns of every landed save of a live state; nil for none.
	saved func(objectID int32)
	// accessLevels resolves the level a new character is granted.
	accessLevels *admin.Data
	log          zerolog.Logger
	// names holds the names creations and renames are taking.
	names nameReservations
}

// SetPurged has fn learn of every character deleted for good, after its
// rows are gone. It is set once at boot, before any client connects: the
// services that forget the character save through the roster, so they are
// built after it.
func (r *Roster) SetPurged(fn func(objectID int32)) { r.purged = fn }

// ErrPurgePostponed reports a character kept because writes of its rows, still
// queued or held, have not landed yet: they would put rows back after the purge.
var ErrPurgePostponed = errors.New("player roster: writes of the character's rows have not landed")

// SetSettlePurge has fn settle the writes still owed to a character's rows
// before they are deleted. An error from it keeps the character; one wrapping
// ErrPurgePostponed only until a later purge. It is set once at boot, before
// any client connects.
func (r *Roster) SetSettlePurge(fn func(ctx context.Context, objectID int32) error) {
	r.settlePurge = fn
}

// SetSaved has fn learn of every save of a character's live state that
// landed, on the goroutine that wrote it. It is set once at boot, before any
// client connects.
func (r *Roster) SetSaved(fn func(objectID int32)) { r.saved = fn }

// New returns a Roster backed by the given stores and lookup tables.
// subclasses and accessLevels are required: List and Load read each
// character's subclasses, and Create resolves the level a new character is
// granted against accessLevels, logging to log an undefined level and the
// master level. deleteAfter is the grace period MarkForDeletion schedules
// (see DefaultDeleteAfter); a zero value means deletion is immediate. now
// defaults to time.Now when nil.
func New(characters CharacterStore, subclasses subclassStore, templates *player.TemplateTable, itemTable *item.Table, npcs *npc.Table, ids idAllocator, accessLevels *admin.Data, deleteAfter time.Duration, now func() time.Time, log zerolog.Logger) (*Roster, error) {
	if subclasses == nil {
		return nil, errors.New("player roster: nil subclass store")
	}
	if accessLevels == nil {
		// Without the table every new character would silently get the
		// user level, whatever DefaultAccessLevel says.
		return nil, errors.New("player roster: nil access level table")
	}
	if now == nil {
		now = time.Now
	}
	return &Roster{
		characters:   characters,
		subclasses:   subclasses,
		templates:    templates,
		itemTable:    itemTable,
		npcs:         npcs,
		ids:          ids,
		accessLevels: accessLevels,
		deleteAfter:  deleteAfter,
		now:          now,
		log:          log,
	}, nil
}

// Create validates req and, if it passes, allocates a new character owned
// by accountName, persists it, and grants its profession's starter items.
// A caller should check err first: only when err is nil does the returned
// CreateOutcome distinguish success from an expected, client-triggerable
// rejection (a fault always comes back as err, never as CreateRejected).
//
// The character row, its starter items and its starter shortcuts are
// written as one transaction: an error partway through leaves none of them.
// The object ids a failed creation took are not returned to the allocator.
func (r *Roster) Create(ctx context.Context, accountName string, req CreateRequest) (*player.Character, CreateOutcome, error) {
	if req.Race < 0 || req.Race > 4 {
		return nil, CreateRejected, nil
	}
	if req.Face > 2 {
		return nil, CreateRejected, nil
	}
	if req.HairStyle > hairStyleLimit(req.Sex) {
		return nil, CreateRejected, nil
	}
	if req.HairColor > 3 {
		return nil, CreateRejected, nil
	}
	if !validCharacterName.MatchString(req.Name) {
		return nil, CreateInvalidName, nil
	}
	if r.npcs == nil {
		return nil, CreateInvalidName, nil
	}
	if _, ok := r.npcs.GetByName(req.Name); ok {
		return nil, CreateInvalidName, nil
	}

	count, err := r.characters.CountByAccount(ctx, accountName)
	if err != nil {
		return nil, CreateRejected, err
	}
	if count >= MaxCharactersPerAccount {
		return nil, CreateTooManyCharacters, nil
	}

	// The name is held from before the check until Create returns, by
	// when its row holds it, so a concurrent creation or rename of the
	// same name is refused rather than both passing the check.
	release, ok := r.names.reserve(req.Name)
	if !ok {
		return nil, CreateNameTaken, nil
	}
	defer release()
	taken, err := r.characters.NameTaken(ctx, req.Name)
	if err != nil {
		return nil, CreateRejected, err
	}
	if taken {
		return nil, CreateNameTaken, nil
	}

	tmpl, ok := r.templates.Get(req.ClassID)
	if !ok || tmpl.BaseLevel > 1 {
		// Only a root profession (the 9 starting classes) may be chosen at
		// creation; every upgrade is reached by playing, not by picking it
		// up front.
		return nil, CreateRejected, nil
	}
	// A sex past SexEtc is checked last, once every other check has
	// passed: a bad name with a bad sex still answers the name's failure.
	if req.Sex > player.SexEtc {
		return nil, CreateRejected, nil
	}

	id, err := r.ids.NextID()
	if err != nil {
		return nil, CreateRejected, fmt.Errorf("player roster: create %q: %w", req.Name, err)
	}

	c, err := player.NewCharacter(id, tmpl, accountName, req.Name, req.HairStyle, req.HairColor, req.Face, req.Sex)
	if err != nil {
		return nil, CreateRejected, fmt.Errorf("player roster: create %q: %w", req.Name, err)
	}
	// The row stores the level the granted one resolves to. The title stays
	// empty: the access level's name is shown as title once the character
	// enters the world, not stored at creation.
	c.AccessLevel = r.accessLevels.Grant(req.AccessLevel, req.Name, r.log).Level

	starterShortcuts := shortcut.Starter()
	items := make([]item.Instance, 0, len(tmpl.Items))
	for _, grant := range tmpl.Items {
		inst, err := r.starterItem(grant)
		if err != nil {
			return nil, CreateRejected, err
		}
		items = append(items, inst)
		if grant.ItemID == shortcut.TutorialBookItemID {
			starterShortcuts = append(starterShortcuts, shortcut.TutorialBookShortcut(inst.ObjectID))
		}
	}
	autoGet := make(map[int32]int32)
	for _, grant := range tmpl.AutoGetSkillGrants(1, nil) {
		autoGet[int32(grant.SkillID)] = int32(grant.Level)
	}
	starterShortcuts = append(starterShortcuts, shortcut.AutoGetSkillShortcuts(autoGet)...)

	if err := r.characters.CreateWithStarters(ctx, c, items, starterShortcuts); err != nil {
		return nil, CreateRejected, err
	}
	return c, CreateOK, nil
}

// starterItem numbers a new instance of grant.
func (r *Roster) starterItem(grant player.StarterItem) (item.Instance, error) {
	tmpl, ok := r.itemTable.Get(int32(grant.ItemID))
	if !ok {
		return item.Instance{}, fmt.Errorf("player roster: starter item %d has no template", grant.ItemID)
	}
	itemID, err := r.ids.NextID()
	if err != nil {
		return item.Instance{}, fmt.Errorf("player roster: grant item %d: %w", grant.ItemID, err)
	}
	return item.NewStackOrEquip(itemID, tmpl, grant.Count, grant.Equipped), nil
}

// hairStyleLimit returns the highest hairstyle index sex may choose: male
// character models expose fewer hairstyles than female ones.
func hairStyleLimit(sex player.Sex) byte {
	if sex == player.SexMale {
		return 4
	}
	return 6
}

// List returns the characters on accountName, purging (and excluding) any
// whose scheduled deletion deadline has already passed. One whose purge has to
// wait (ErrPurgePostponed) is excluded too, and purged by a later List. A character playing
// a subclass is listed with that subclass's level, experience and SP.
func (r *Roster) List(ctx context.Context, accountName string) ([]*player.Character, error) {
	chars, err := r.characters.ListByAccount(ctx, accountName)
	if err != nil {
		return nil, err
	}

	now := r.now().UnixMilli()
	live := chars[:0]
	for _, c := range chars {
		if c.DeleteAt > 0 && now > c.DeleteAt {
			if err := r.purge(ctx, c.ID); err != nil && !errors.Is(err, ErrPurgePostponed) {
				return nil, err
			}
			continue
		}
		if c.ClassID() != c.BaseClassID() {
			subs, err := r.subclasses.List(ctx, c.ID)
			if err != nil {
				return nil, err
			}
			c.RestoreSubclasses(subs)
		}
		live = append(live, c)
	}
	return live, nil
}

// Load reads objectID's characters row and subclasses, for a selection
// that must see them as last saved rather than as the character list read
// them. A row naming an active class the character does not hold is played
// on the base class.
func (r *Roster) Load(ctx context.Context, objectID int32) (*player.Character, error) {
	c, err := r.characters.Get(ctx, objectID)
	if err != nil {
		return nil, err
	}
	subs, err := r.subclasses.List(ctx, objectID)
	if err != nil {
		return nil, err
	}
	if !c.RestoreSubclasses(subs) {
		c.SetClassID(c.BaseClassID())
	}
	return c, nil
}

// purge deletes the character and every row it owns. The character store
// removes all of them as one atomic unit, so an error here never leaves
// items or shortcuts orphaned behind a deleted character.
func (r *Roster) purge(ctx context.Context, objectID int32) error {
	if r.settlePurge != nil {
		if err := r.settlePurge(ctx, objectID); err != nil {
			return err
		}
	}
	if _, err := r.characters.Purge(ctx, objectID); err != nil {
		return err
	}
	if r.purged != nil {
		r.purged(objectID)
	}
	return nil
}

// PurgesOnDelete reports whether MarkForDeletion purges a character at once
// (DeleteCharAfterDays = 0) instead of scheduling it. A negative period,
// which would put the deletion time in the past, purges at once too.
func (r *Roster) PurgesOnDelete() bool { return r.deleteAfter <= 0 }

// MarkForDeletion schedules objectID for deletion after the Roster's grace
// period, or purges it immediately when PurgesOnDelete. The caller refuses a
// clan member's deletion first, and before an immediate purge waits for the
// saves already queued, so none of them writes a row back after it. While one
// that failed is still held, the purge is refused with ErrPurgePostponed.
func (r *Roster) MarkForDeletion(ctx context.Context, objectID int32) error {
	if r.deleteAfter <= 0 {
		return r.purge(ctx, objectID)
	}
	return r.characters.SetDeleteAt(ctx, objectID, r.now().Add(r.deleteAfter).UnixMilli())
}

// Restore clears objectID's scheduled deletion.
func (r *Roster) Restore(ctx context.Context, objectID int32) error {
	return r.characters.SetDeleteAt(ctx, objectID, 0)
}

// Save persists the live character's full in-memory stats (level, exp, sp,
// cur/max HP/CP/MP), position and subclasses, as the periodic autosave
// writes them, marking the row online.
func (r *Roster) Save(ctx context.Context, st player.SaveState) error {
	return r.reportSaved(st.ID, r.characters.Save(ctx, st))
}

// SaveOffline is Save for a character leaving the game: the same write marks
// the row offline and stamps the current epoch-millisecond time as its
// lastAccess, so char-select highlights it as the most recently played
// character on the next reload.
func (r *Roster) SaveOffline(ctx context.Context, st player.SaveState) error {
	return r.reportSaved(st.ID, r.characters.SaveOffline(ctx, st, r.now().UnixMilli()))
}

// reportSaved tells SetSaved's function that objectID's save landed, unless
// err says it did not, and returns err.
func (r *Roster) reportSaved(objectID int32, err error) error {
	if err == nil && r.saved != nil {
		r.saved(objectID)
	}
	return err
}

// SaveNoble persists the live character's noblesse status as soon as it
// changes, ahead of the next full save.
func (r *Roster) SaveNoble(ctx context.Context, objectID int32, noble bool) error {
	return r.characters.SetNoble(ctx, objectID, noble)
}

// SaveOnlineRecency marks the live character in game and stamps the
// current epoch-millisecond time as its lastAccess, so external DB
// consumers see the character as online from the moment it enters the
// world until SaveOffline marks it offline again.
func (r *Roster) SaveOnlineRecency(ctx context.Context, c *player.Character) error {
	return r.characters.SetOnline(ctx, c.ID, r.now().UnixMilli())
}
