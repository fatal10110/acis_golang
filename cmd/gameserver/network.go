package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/debughttp"
	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/itemapi"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/link"
)

// onlineAccounts collects the account names of every player currently in
// the world, forming the roster reported to the login server at
// registration.
func onlineAccounts(state *world.State) []string {
	var out []string
	for _, obj := range state.Players() {
		if name := obj.AccountName(); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// onLoginLink returns what runs each time the login link comes up: it
// publishes the link, writes the registration the login server confirmed
// to the hexid file the next boot reads, and reports every account in the
// world as the online roster, in as many messages as it needs. A failed
// hexid write is logged and keeps the link.
func onLoginLink(links *app.LoginLinks, status *loginlink.Status, state *world.State, hexIDPath string, hexID []byte, log zerolog.Logger) func(*loginlink.Link) {
	return func(ll *loginlink.Link) {
		links.Set(ll)
		status.Registered(ll.ServerName)
		if err := link.WriteHexIDFile(hexIDPath, int(ll.ServerID), hexID, time.Now()); err != nil {
			log.Error().Err(err).Str("path", hexIDPath).Msg("save hexid")
		}
		if accounts := onlineAccounts(state); len(accounts) > 0 {
			if err := ll.SendPlayerInGame(accounts); err != nil {
				log.Error().Err(err).Int("accounts", len(accounts)).Msg("send online roster to loginserver")
			} else {
				log.Info().Int("accounts", len(accounts)).Msg("online roster sent to loginserver")
			}
		}
		go func() {
			<-ll.Done()
			links.Clear(ll)
		}()
		log.Info().Int("server_id", int(ll.ServerID)).Str("name", ll.ServerName).Msg("linked to loginserver")
	}
}

func startDebugHTTP(lc fx.Lifecycle, paths app.Paths, state *world.State, bans *app.ClientBans, link *network.GameClientLink, log zerolog.Logger) {
	debughttp.SetPlayersOnlineFunc(func() int { return len(state.Players()) })
	if paths.DebugAddr == "" {
		return
	}
	api := debughttp.BanHandler("game", []debughttp.BanStore{
		{Name: "game-ban", Bans: bans.Bans},
		{Name: "game-accept-filter", Bans: bans.Filter},
	}, log)
	var srv *http.Server
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			var err error
			srv, err = debughttp.Listen(paths.DebugAddr, paths.DebugAllowNonLoopback,
				debughttp.Route{Path: debughttp.BansPath, Handler: api},
				debughttp.Route{Path: itemapi.Path, Handler: itemapi.Handler(link)})
			if err != nil {
				return fmt.Errorf("listen for debug http on %s: %w", paths.DebugAddr, err)
			}
			log.Info().Str("addr", paths.DebugAddr).Msg("debug http listening")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, debugHTTPStopTimeout)
			defer cancel()
			return debughttp.Shutdown(ctx, srv)
		},
	})
}

func startGameServer(lc fx.Lifecycle, cfg app.ServerConfig, paths app.Paths, _ *app.Data, _ *manager.Roster, validator *network.SessionValidator, links *app.LoginLinks, status *loginlink.Status, clients *network.GameClientLink, state *world.State, bans *app.ClientBans, log zerolog.Logger) {
	var cancel context.CancelFunc
	var wg sync.WaitGroup
	lc.Append(fx.Hook{
		OnStart: func(startCtx context.Context) error {
			runCtx, stop := context.WithCancel(context.Background())
			cancel = stop

			wg.Add(1)
			go func() {
				defer wg.Done()
				auth := func() loginlink.Auth { return status.Auth(cfg.Auth) }
				loginlink.Maintain(runCtx, cfg.LoginAddr, auth, loginlink.Handlers{
					PlayerAuthResponse: network.PlayerAuthAnswers(validator, links.ForClients, log),
					KickPlayer:         clients.KickPlayer,
				}, loginlink.DefaultReconnectDelay, onLoginLink(links, status, state, paths.HexIDPath, cfg.Auth.HexID, log), log)
			}()

			addr := gameBindAddress(startCtx, cfg.ListenAddr, net.DefaultResolver.LookupIPAddr, log)
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				stop()
				return fmt.Errorf("listen for game clients on %s: %w", addr, err)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				// Banned addresses, then connection bursts from one
				// address, are refused at accept; a banned address's
				// attempts do not count toward a burst.
				filtered := netutil.FilterAccepts(netutil.RefuseBanned(ln, bans.Bans), bans.Filter, time.Now)
				if err := network.Serve(runCtx, filtered, clients.Handle, log); err != nil {
					log.Error().Err(err).Str("addr", addr).Msg("game client listener stopped")
				}
			}()
			log.Info().Str("addr", addr).Msg("listening for game clients")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if cancel != nil {
				cancel()
			}
			done := make(chan struct{})
			go func() {
				wg.Wait()
				close(done)
			}()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
}
