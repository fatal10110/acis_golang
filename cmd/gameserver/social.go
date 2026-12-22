package main

import (
	"context"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/relation"
)

// startRelationPersistence writes the friend and block list changes made
// during the run once more at shutdown: a final flush of what the persistence
// lanes already carry. It is invoked before startItemInstances, so it stops
// after the persistence worker's drain: a change still queued or held there may
// be older than the pair's last flags, and landing after this flush it would
// put them back.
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

// startPetitionPersistence writes every petition once more at shutdown: a
// final flush of what the persistence lanes already carry, after their drain
// for the reason startRelationPersistence gives.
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
