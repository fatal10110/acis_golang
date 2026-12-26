package app

import (
	"database/sql"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/playersave"
	"github.com/fatal10110/acis_golang/internal/gameserver/roster"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
)

// characters provides the characters of every account, the saves a
// session's end left held, the skill state saved with them, and what saves
// the players in the world. The test harness replaces the id source and
// wraps the roster's store.
var characters = fx.Provide(
	NewObjectIDs,
	NewRosterStore,
	NewRoster,
	NewCharacterSaves,
	NewSkillPersistence,
	NewPlayerSaves,
)

// ObjectIDs numbers new characters, their starter items and the other
// objects the services create, and takes back an id they no longer use.
type ObjectIDs interface {
	NextID() (int32, error)
	ReleaseID(id int32)
}

// NewObjectIDs returns the server's object id allocator.
func NewObjectIDs(ids *idfactory.Allocator) ObjectIDs { return ids }

// NewCharacterStore returns the characters table, starting the playtime of
// the characters it reads on the playtime clock.
func NewCharacterStore(db *sql.DB, clocks Clocks) *gamesql.CharacterStore {
	return gamesql.NewCharacterStoreWithClock(db, clocks.Playtime)
}

// NewRosterStore returns the characters table the roster reads and writes.
func NewRosterStore(store *gamesql.CharacterStore) roster.CharacterStore { return store }

// NewRoster returns the roster over store, numbering new characters from
// ids and granting them access levels from the loaded table.
func NewRoster(cfg ServerConfig, data *Data, store roster.CharacterStore, subclasses *gamesql.SubclassStore, ids ObjectIDs, log zerolog.Logger) (*roster.Roster, error) {
	return roster.New(store, subclasses, data.Players, data.Items, data.NPCs, ids, data.Admin, cfg.CharacterDeleteAfter, time.Now, log)
}

// NewCharacterSaves holds the character saves a session's end could not
// land, written again through roster on the characters' persistence lanes. It
// also learns of every save of roster's that lands.
func NewCharacterSaves(roster *roster.Roster, worker *persist.Worker, log zerolog.Logger) *manager.CharacterSaves {
	saves := manager.NewCharacterSaves(roster, worker, log)
	roster.SetSaved(saves.Written)
	return saves
}

// NewSkillPersistence returns the saved skill state over the game database.
func NewSkillPersistence(db *sql.DB, data *Data, gameplay GameplayConfig, worker *persist.Worker, held *manager.CharacterSaves, log zerolog.Logger) (*skillstate.Persistence, error) {
	skills := skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), data.Skills, gamesql.NewCharacterSkillStore(db))
	if err := ConfigureSkillPersistence(skills, data, gameplay, worker, held, log); err != nil {
		return nil, err
	}
	return skills, nil
}

// PlayerSavesDeps is what NewPlayerSaves builds from.
type PlayerSavesDeps struct {
	fx.In

	Roster      *roster.Roster
	Skills      *skillstate.Persistence
	Held        *manager.CharacterSaves
	Pets        *gamesql.PetStore
	Items       *task.ItemInstances
	Worker      *persist.Worker
	Log         zerolog.Logger
	Subclasses  *gamesql.SubclassStore
	Shortcuts   *gamesql.ShortcutStore
	Hennas      *gamesql.HennaStore
	RecipeBooks *gamesql.RecipeBookStore
}

// NewPlayerSaves returns what saves the players in the world, those changing
// class and those leaving it, with their pets and containers.
func NewPlayerSaves(d PlayerSavesDeps) *playersave.Service {
	return &playersave.Service{
		Roster: d.Roster, Skills: d.Skills, Held: d.Held, Pets: d.Pets, Items: d.Items,
		Subclasses: d.Subclasses, Shortcuts: d.Shortcuts, Hennas: d.Hennas, RecipeBooks: d.RecipeBooks,
		Lanes: d.Worker, Log: d.Log,
	}
}

// ConfigureSkillPersistence gives skills the server's settings, its
// persistence worker, held for the paid writes to ask, and the augmentation
// and armor set tables.
func ConfigureSkillPersistence(skills *skillstate.Persistence, data *Data, gameplay GameplayConfig, worker *persist.Worker, held *manager.CharacterSaves, log zerolog.Logger) error {
	skills.SetStoreSkillCooltime(gameplay.StoreSkillCooltime)
	// A learn, enchant or level refresh runs on the player's queue; its
	// character_skills write must not block that queue.
	skills.SetPersistWorker(worker, log)
	skills.SetCharacterSaves(held)
	if err := skills.SetAugmentations(data.Augmentations); err != nil {
		return err
	}
	skills.SetArmorSets(data.ArmorSets)
	return nil
}
