package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/fatal10110/acis_golang/internal/commons/db"
	"github.com/fatal10110/acis_golang/internal/commons/logging"
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/rs/zerolog"
	"go.uber.org/fx"
)

func provideGameServerLogger(lc fx.Lifecycle, paths app.Paths) (zerolog.Logger, app.GMAuditLog, app.ChatLog, app.ItemLog, error) {
	props, err := config.LoadFile(paths.LoggingPath, config.StderrLogger())
	if err != nil {
		return zerolog.Logger{}, app.GMAuditLog{}, app.ChatLog{}, app.ItemLog{}, err
	}
	cfg, err := logging.ConfigFromProperties(props)
	if err != nil {
		return zerolog.Logger{}, app.GMAuditLog{}, app.ChatLog{}, app.ItemLog{}, err
	}
	rt, err := logging.Setup(paths.LogRoot, cfg, os.Stderr)
	if err != nil {
		return zerolog.Logger{}, app.GMAuditLog{}, app.ChatLog{}, app.ItemLog{}, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return rt.Close() }})
	return rt.Logger, app.GMAuditLog(rt.GMAudit), app.ChatLog(rt.Chat), app.ItemLog(rt.Item), nil
}

// provideGameServerDatabase opens the pool, reaches the database once,
// checks its tables and columns and adds the indexes the shipped schema
// lacks, within the boot deadline. A server that cannot reach it refuses to
// boot: its object ids would be handed out from an empty used set, and its
// empty clan, castle and hero tables would later be written over the stored
// ones. One whose database lacks a table or column the server uses refuses
// too, naming all of them, rather than fail on each as play reaches it. So
// does one that cannot add an index, naming it, rather than scan whole tables
// at every login.
func provideGameServerDatabase(lc fx.Lifecycle, ctx app.BootContext, cfg app.ServerConfig) (*sql.DB, error) {
	pool, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("reach database: %w", err)
	}
	// Before the indexes: adding them reads columns this check reports.
	if err := gamesql.CheckSchema(ctx, pool); err != nil {
		_ = pool.Close()
		return nil, err
	}
	if err := gamesql.EnsureIndexes(ctx, pool); err != nil {
		_ = pool.Close()
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return pool.Close() }})
	return pool, nil
}

// requireDatabase builds the database pool before anything else, so an
// unreachable database refuses the boot at once rather than after the
// datapack has loaded.
func requireDatabase(*sql.DB) {}
