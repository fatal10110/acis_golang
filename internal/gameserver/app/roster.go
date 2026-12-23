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
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
)

// characters provides the characters of every account, the saves a
// session's end left held, and the skill state saved with them. The test
// harness replaces the id source and wraps the roster's store.
var characters = fx.Provide(
	NewObjectIDs,
	NewRosterStore,
	NewRoster,
	NewCharacterSaves,
	NewSkillPersistence,
)

// ObjectIDs numbers new characters, their starter items and the other
// objects the services create, and takes back an id they no longer use.
type ObjectIDs interface {
	NextID() (int32, error)
	ReleaseID(id int32)
}

// NewObjectIDs returns the server's object id allocator.
func NewObjectIDs(ids *idfactory.Allocator) ObjectIDs { return ids }

// NewRosterStore returns the characters table the roster reads and writes.
func NewRosterStore(store *gamesql.CharacterStore) manager.CharacterStore { return store }

// NewRoster returns the roster over store, numbering new characters from
// ids and granting them access levels from the loaded table.
func NewRoster(cfg ServerConfig, data *Data, store manager.CharacterStore, subclasses *gamesql.SubclassStore, ids ObjectIDs, log zerolog.Logger) *manager.Roster {
	roster := manager.NewRoster(store, data.Players, data.Items, data.NPCs, ids, cfg.CharacterDeleteAfter, time.Now)
	roster.SetSubclasses(subclasses)
	roster.SetAccessLevels(data.Admin, log)
	return roster
}

// NewCharacterSaves holds the character saves a session's end could not
// land, written again through roster on the characters' persistence lanes. It
// also learns of every save of roster's that lands.
func NewCharacterSaves(roster *manager.Roster, worker *persist.Worker, log zerolog.Logger) *manager.CharacterSaves {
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

// ConfigureSkillPersistence gives skills the server's settings, its
// persistence worker, held to tell of the paid writes that landed, and the augmentation and armor set tables.
func ConfigureSkillPersistence(skills *skillstate.Persistence, data *Data, gameplay GameplayConfig, worker *persist.Worker, held *manager.CharacterSaves, log zerolog.Logger) error {
	skills.SetStoreSkillCooltime(gameplay.StoreSkillCooltime)
	// A learn, enchant or level refresh runs on the player's queue; its
	// character_skills write must not block that queue.
	skills.SetPersistWorker(worker, log)
	skills.SetPaidWritten(held.PaidWritten)
	if err := skills.SetAugmentations(data.Augmentations); err != nil {
		return err
	}
	skills.SetArmorSets(data.ArmorSets)
	return nil
}
