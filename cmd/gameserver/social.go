package main

import (
	"context"
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/idfactory"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

// provideRelations loads the friend and block lists, writing each change on
// the persistence lanes as it is made (#4706). It takes the id allocator
// only to run after it: the allocator's boot cleanup drops the relation rows
// of characters that no longer exist.
func provideRelations(ctx app.BootContext, store *gamesql.RelationStore, _ *idfactory.Allocator, worker *persist.Worker, log zerolog.Logger) (*relation.Manager, error) {
	rows, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	log.Info().Int("relations", len(rows)).Msg("character relations loaded")
	return relation.NewManager(rows, relation.WithStore(store, worker, log)), nil
}

// startRelationPersistence writes the friend and block list changes made
// during the run once more at shutdown, after the game listener has stopped
// and every player has left: a final flush of what the persistence lanes
// already carry. A change still queued there holds the pair's last flags
// too, so either write may land last.
func startRelationPersistence(lc fx.Lifecycle, relations *relation.Manager, store *gamesql.RelationStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save character relations", func(ctx context.Context) error {
				return store.Save(ctx, relations.Changes())
			})
			return nil
		},
	})
}

// providePetitions loads the petitions and the names of their petitioners
// and responders, writing each changed petition on the persistence lanes as
// it changes (#4706). It takes the id allocator to number new petitions; the
// allocator's boot cleanup has dropped the petitions of characters that no
// longer exist. A row it cannot read stops boot, so that the shutdown save
// cannot replace petitions it never read (parity exception, #5072).
func providePetitions(ctx app.BootContext, store *gamesql.PetitionStore, ids *idfactory.Allocator, characters *gamesql.CharacterStore, gameplay app.GameplayConfig, worker *persist.Worker, log zerolog.Logger) (*petition.Manager, error) {
	records, err := store.Load(ctx)
	if err != nil {
		return nil, err
	}
	names, err := characters.Names(ctx, petition.People(records))
	if err != nil {
		return nil, err
	}
	log.Info().Int("petitions", len(records)).Msg("petitions loaded")
	return petition.NewManager(gameplay.Petition, ids, time.Now, records, names, petition.WithStore(store, worker, log)), nil
}

// startPetitionPersistence writes every petition once more at shutdown,
// after the game listener has stopped and every player has left: a final
// flush of what the persistence lanes already carry. A petition's write
// still queued there holds its last state too, so either write may land
// last, and a dropped petition is in neither.
func startPetitionPersistence(lc fx.Lifecycle, petitions *petition.Manager, store *gamesql.PetitionStore, log zerolog.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			saveOnStop(ctx, shutdownSaveTimeout, log, "save petitions", func(ctx context.Context) error {
				return store.Save(ctx, petitions.Records())
			})
			return nil
		},
	})
}
