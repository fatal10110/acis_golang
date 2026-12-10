package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
)

// unreadableSpawnData returns a data root holding a one-maker spawn list
// and a database whose spawn_data table cannot be read: it does not exist.
func unreadableSpawnData(t *testing.T) (app.Paths, *sql.DB) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "data", "xml", "spawnlist")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const list = `<list><territory name="a" minZ="-10" maxZ="10">` +
		`<node x="0" y="0"/><node x="1" y="0"/><node x="1" y="1"/></territory>` +
		`<npcmaker name="m" territory="a" maximumNpcs="1"><npc id="100" total="1"/></npcmaker></list>`
	if err := os.WriteFile(filepath.Join(dir, "list.xml"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	return app.Paths{DataRoot: root}, dbtest.NewDB(t)
}

// TestBootAbortsWhenSpawnDataCannotBeRead pins the owner ruling on #4785: a
// spawn_data read that fails stops boot (the reference logs it and goes on
// with every spawn row lost). The fx graph fails at app.NewSpawns, so
// nothing that takes the spawns is built and the server never starts.
func TestBootAbortsWhenSpawnDataCannotBeRead(t *testing.T) {
	paths, db := unreadableSpawnData(t)
	var started bool
	app := fx.New(
		fx.NopLogger,
		fx.Supply(paths, app.GameplayConfig{SpawnMultiplier: 1}),
		fx.Provide(
			app.NewBootContext,
			func() zerolog.Logger { return zerolog.Nop() },
			func() *sql.DB { return db },
			func() *persist.Worker { return nil },
			gamesql.NewSpawnStore,
			provideSpawnList,
			app.NewSpawnData,
			app.NewSpawns,
		),
		fx.Invoke(func(*manager.Spawns) { started = true }),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := app.Start(ctx)
	if err == nil || !strings.Contains(err.Error(), "load spawn states") {
		t.Fatalf("app.Start() error = %v, want the spawn_data read failure", err)
	}
	_ = app.Stop(context.Background())
	if started {
		t.Fatal("boot went on past the failed spawn_data read")
	}
}

// TestSpawnListReloadFailsWhenSpawnDataCannotBeRead pins the //respawnall
// side of the same ruling: the spawn list reload hook returns the spawn_data
// read failure instead of a list with every row lost, so //respawnall stops
// without spawning anything.
func TestSpawnListReloadFailsWhenSpawnDataCannotBeRead(t *testing.T) {
	paths, db := unreadableSpawnData(t)
	store := gamesql.NewSpawnStore(db)
	table, err := gamexml.LoadSpawnlist(filepath.Join(paths.DataRoot, "data", "xml", "spawnlist"), zerolog.Nop(), 1)
	if err != nil {
		t.Fatalf("load spawn list: %v", err)
	}
	reloads := provideDataReloads(paths, app.ServerConfig{}, nil, store, app.GameplayConfig{SpawnMultiplier: 1}, zerolog.Nop())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fresh, err := reloads.SpawnList(ctx, manager.NewSpawns(table, nil))
	if err == nil || !strings.Contains(err.Error(), "load spawn states") {
		t.Fatalf("SpawnList() error = %v, want the spawn_data read failure", err)
	}
	if fresh != nil {
		t.Fatal("SpawnList() returned a spawn list despite the failed read")
	}
}
