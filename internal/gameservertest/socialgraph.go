package gameservertest

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	gamemanager "github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/derby"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/hero"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
)

// socialConfig is the social and economy settings Boot's options give, the
// shipped ones where no option sets them. The siege, manor, lottery and
// championship settings are read only when their option asks for the
// service. The Olympiad's window is placed by socialSeams, on the booted
// server's clock.
func (o *options) socialConfig() app.SocialConfig {
	cfg := app.SocialConfig{
		Clan:           clan.DefaultConfig(),
		HeroMinMatches: HeroMinMatches,
		Olympiad:       olympiad.DefaultConfig(),
		Wedding:        wedding.DefaultConfig(),
		SchemeBuffer:   schemebuffer.DefaultConfig(),
		Board:          o.board,
		ShowServerNews: o.serverNews,
	}
	if o.clanConfig != nil {
		cfg.Clan = *o.clanConfig
	}
	if o.weddingConfig != nil {
		cfg.Wedding = *o.weddingConfig
	}
	if o.sieges != nil {
		cfg.Siege = *o.sieges
	}
	if o.castleManor != nil {
		cfg.CastleManor = o.castleManor.cfg
	}
	if o.lottery != nil {
		cfg.Lottery = o.lottery.cfg
	}
	if o.fishChamp != nil {
		cfg.FishingChampionship = o.fishChamp.cfg
	}
	return cfg
}

// heldRestores holds the restores of the shared graph's clans, residences
// and community board until Boot has seeded the rows they read.
type heldRestores struct {
	restores []func(context.Context) error
}

// Restore holds restore for run.
func (h *heldRestores) Restore(restore func(context.Context) error) error {
	h.restores = append(h.restores, restore)
	return nil
}

// run runs the held restores in the order their services were built.
func (h *heldRestores) run(t *testing.T) {
	t.Helper()
	for _, restore := range h.restores {
		if err := restore(context.Background()); err != nil {
			t.Fatalf("gameservertest: %v", err)
		}
	}
}

// castleDoors are the WithDoors doors as the castles' gate upgrades reach
// them. Boot spawns the doors after it has built the graph, then sets
// objects.
type castleDoors struct {
	objects *gamemanager.WorldObjects
}

func (d *castleDoors) DoorByName(name string) (*door.Object, bool) {
	return d.objects.DoorByName(name)
}

func (d *castleDoors) UpgradeDoor(id, ratio int) bool { return d.objects.UpgradeDoor(id, ratio) }

func (d *castleDoors) ResetDoorUpgrade(id int) { d.objects.ResetDoorUpgrade(id) }

// socialSeams are Boot's decorations of the shared graph's social and
// economy subsystems; their clocks are among taskSeams':
//   - restores waits for Boot's seeded rows;
//   - the Olympiad calendar is placed in the WithOlympiadCompetition or
//     WithOlympiadValidation window, then adjusted by WithOlympiadConfig;
//   - WithHeroStore wraps the hero store;
//   - the lottery, the fishing championship and the manor take their
//     options' adjustments, and the race track WithDerbyTrack's runners and
//     draw;
//   - the scheme buffer is WithSchemeBuffer's, or the one
//     WithStoredSchemeBuffer builds over the fixture database.
func socialSeams(o *options, restores *heldRestores) fx.Option {
	return fx.Decorate(
		func() app.Restorer { return restores },
		func(cfg app.SocialConfig, executor app.Executor) app.SocialConfig {
			cfg.Olympiad = o.olympiadWindow.config(executor.(*queues).now())
			if o.olympiadConfig != nil {
				o.olympiadConfig(&cfg.Olympiad)
			}
			return cfg
		},
		func(store hero.Store) hero.Store {
			if o.wrapHeroStore != nil {
				return o.wrapHeroStore(store)
			}
			return store
		},
		func() app.LotteryOptions {
			if o.lottery == nil {
				return nil
			}
			return app.LotteryOptions(o.lottery.opts)
		},
		func() app.FishingChampionshipOptions {
			if o.fishChamp == nil {
				return nil
			}
			return app.FishingChampionshipOptions(o.fishChamp.opts)
		},
		func() app.CastleManorOptions {
			if o.castleManor == nil {
				return nil
			}
			return app.CastleManorOptions(o.castleManor.opts)
		},
		func(shared app.DerbyField) app.DerbyField {
			if o.derby == nil {
				return shared
			}
			return app.DerbyField{Runners: o.derby.runners, Rand: o.derby.rnd}
		},
		func(shared *schemebuffer.Manager, db *sql.DB, worker *persist.Worker, log zerolog.Logger) *schemebuffer.Manager {
			switch {
			case o.newSchemeBuffer != nil:
				return o.newSchemeBuffer(schemebuffer.WithStore(gamesql.NewBufferSchemeStore(db), worker, log))
			case o.schemeBuffer != nil:
				return o.schemeBuffer
			}
			return shared
		},
	)
}

// now is the time the queues' clock reads.
func (q *queues) now() time.Time {
	if q.inline != nil {
		return q.inline.Now()
	}
	return time.Now()
}

// optionalServices are the shared services Boot takes only when their
// option asks for them, so a server without the option runs none.
type optionalServices struct {
	sieges      *siege.Engine
	castleManor *castlemanor.Manager
	lottery     *lottery.Lottery
	fishChamp   *fishchamp.Championship
	derby       *derby.Track
}

// take has the graph build into s the services o asks for.
func (s *optionalServices) take(o *options) fx.Option {
	var opts []fx.Option
	if o.sieges != nil {
		opts = append(opts, fx.Populate(&s.sieges))
	}
	if o.castleManor != nil {
		opts = append(opts, fx.Populate(&s.castleManor))
	}
	if o.lottery != nil {
		opts = append(opts, fx.Populate(&s.lottery))
	}
	if o.fishChamp != nil {
		opts = append(opts, fx.Populate(&s.fishChamp))
	}
	if o.derby != nil {
		opts = append(opts, fx.Populate(&s.derby))
	}
	return fx.Options(opts...)
}
