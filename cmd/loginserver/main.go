// Command loginserver boots the login server process.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/db"
	"github.com/fatal10110/acis_golang/internal/commons/debughttp"
	"github.com/fatal10110/acis_golang/internal/commons/logging"
	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/loginserver"
	"github.com/fatal10110/acis_golang/internal/loginserver/data/manager"
	loginsql "github.com/fatal10110/acis_golang/internal/loginserver/data/sql"
)

type loginServerPaths struct {
	ConfigPath            string
	LoggingPath           string
	ServerNamesPath       string
	BannedIPsPath         string
	LogRoot               string
	DebugAddr             string
	DebugAllowNonLoopback bool
}

type loginServerConfig struct {
	ClientAddr          string
	GameServerAddr      string
	AllowNewGameServers bool
	// TrustedGameServers are the server ids that may also change the access
	// level of an offline account.
	TrustedGameServers []int
	AutoCreateAccounts bool
	ShowLicence        bool
	LoginTryBeforeBan  int
	LoginBlockAfterBan time.Duration
	Flood              netutil.FloodGuardConfig
	// AcceptFilter guards the login-client port; Flood guards only the
	// game-server link.
	AcceptFilter netutil.AcceptFilterConfig
	Database     db.Config
}

func main() {
	paths := parseLoginServerFlags()
	newLoginServerApp(paths).Run()
}

func parseLoginServerFlags() loginServerPaths {
	var paths loginServerPaths
	flag.StringVar(&paths.ConfigPath, "config", "config/loginserver.properties", "login server properties file")
	flag.StringVar(&paths.LoggingPath, "logging", "config/logging.properties", "logging properties file")
	flag.StringVar(&paths.ServerNamesPath, "server-names", "serverNames.xml", "server id/name list file")
	flag.StringVar(&paths.BannedIPsPath, "banned-ips", "config/banned_ips.properties", "banned IP list file")
	flag.StringVar(&paths.LogRoot, "log-root", ".", "root directory for log files")
	flag.StringVar(&paths.DebugAddr, "debug-addr", "", "optional loopback host:port serving pprof and expvar")
	flag.BoolVar(&paths.DebugAllowNonLoopback, debughttp.AllowNonLoopbackFlag, false, "let -debug-addr bind beyond loopback; pprof and expvar have no authentication")
	flag.Parse()
	return paths
}

func newLoginServerApp(paths loginServerPaths) *fx.App {
	return fx.New(
		fx.Supply(paths),
		fx.Provide(
			loadLoginServerProperties,
			loginServerConfigFromLoadedProperties,
			provideLoginServerLogger,
			provideLoginServerDatabase,
			loginsql.NewAccountStore,
			loginsql.NewGameServerStore,
			provideServerNames,
			provideServerRegistry,
			manager.NewSessionStore,
			manager.NewRSAKeyPool,
			manager.NewLoginKeyPool,
			provideIPBanList,
			provideAcceptFilter,
			provideFloodGuard,
			loginserver.NewLinkRoster,
			provideGameServerLink,
			provideClientLink,
		),
		fx.Invoke(reportConfigKeys),
		fx.Invoke(startDebugHTTP, startLoginServer),
	)
}

// reportConfigKeys logs, once per key, every key of loginserver.properties
// the server does not read (config.ReportUnreadKeys).
func reportConfigKeys(props *config.Properties, log zerolog.Logger) {
	config.ReportUnreadKeys(log, config.LoginServer, "loginserver.properties", props)
}

// loadLoginServerProperties reads loginserver.properties, whose config
// warnings go to log.
func loadLoginServerProperties(paths loginServerPaths, log zerolog.Logger) (*config.Properties, error) {
	return config.LoadFile(paths.ConfigPath, log)
}

func loginServerConfigFromLoadedProperties(paths loginServerPaths, props *config.Properties) (loginServerConfig, error) {
	return loginServerConfigFromProperties(paths, props)
}

// trustedGameServerIDs reads the optional TrustedGameServerIDs list. Absent
// or empty trusts no server; anything but server ids is a config error.
func trustedGameServerIDs(props *config.Properties) ([]int, error) {
	if value, _ := props.Lookup("TrustedGameServerIDs"); strings.TrimSpace(value) == "" {
		return nil, nil
	}
	ids, err := props.Ints("TrustedGameServerIDs", nil)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if id < 1 || id > math.MaxUint8 {
			return nil, fmt.Errorf("TrustedGameServerIDs: %d is not a server id (1-%d)", id, math.MaxUint8)
		}
	}
	return ids, nil
}

func loginServerConfigFromProperties(_ loginServerPaths, props *config.Properties) (loginServerConfig, error) {
	clientPort, err := props.Int("LoginserverPort", 2106)
	if err != nil {
		return loginServerConfig{}, err
	}
	linkPort, err := props.Int("LoginPort", 9014)
	if err != nil {
		return loginServerConfig{}, err
	}
	loginTryBeforeBan, err := props.Int("LoginTryBeforeBan", loginserver.DefaultLoginTryBeforeBan)
	if err != nil {
		return loginServerConfig{}, err
	}
	loginBlockAfterBan, err := props.Int("LoginBlockAfterBan", int(loginserver.DefaultLoginBlockAfterBan/time.Second))
	if err != nil {
		return loginServerConfig{}, err
	}
	floodEnabled := props.Bool("EnableFloodProtection", true)
	fastConnectionLimit, err := props.Int("FastConnectionLimit", 15)
	if err != nil {
		return loginServerConfig{}, err
	}
	normalConnectionTime, err := props.Int("NormalConnectionTime", 700)
	if err != nil {
		return loginServerConfig{}, err
	}
	fastConnectionTime, err := props.Int("FastConnectionTime", 350)
	if err != nil {
		return loginServerConfig{}, err
	}
	maxConnectionsPerIP, err := props.Int("MaxConnectionPerIP", 50)
	if err != nil {
		return loginServerConfig{}, err
	}
	for _, r := range []struct {
		key             string
		value, min, max int
	}{
		// Port 0 listens on any free port.
		{"LoginserverPort", clientPort, 0, math.MaxUint16},
		{"LoginPort", linkPort, 0, math.MaxUint16},
		{"LoginTryBeforeBan", loginTryBeforeBan, 1, math.MaxInt32},
		// 0 bans for good.
		{"LoginBlockAfterBan", loginBlockAfterBan, 0, math.MaxInt32},
		{"FastConnectionLimit", fastConnectionLimit, 0, math.MaxInt32},
		{"NormalConnectionTime", normalConnectionTime, 0, math.MaxInt32},
		{"FastConnectionTime", fastConnectionTime, 0, math.MaxInt32},
		{"MaxConnectionPerIP", maxConnectionsPerIP, 0, math.MaxInt32},
	} {
		if r.value < r.min || r.value > r.max {
			return loginServerConfig{}, fmt.Errorf("%s %d outside range %d to %d", r.key, r.value, r.min, r.max)
		}
	}
	maxConnections, set, err := props.OptionalInt("MaxConnections")
	if err != nil {
		return loginServerConfig{}, err
	}
	// An absent key keeps the default pool size; a present one must name a
	// usable pool.
	if set && maxConnections < 1 {
		return loginServerConfig{}, fmt.Errorf("MaxConnections %d must be at least 1", maxConnections)
	}
	acceptFilter, err := config.AcceptFilter(props)
	if err != nil {
		return loginServerConfig{}, err
	}
	trustedServers, err := trustedGameServerIDs(props)
	if err != nil {
		return loginServerConfig{}, err
	}

	return loginServerConfig{
		ClientAddr:          netutil.ListenAddress(props.String("LoginserverHostname", "*"), clientPort),
		GameServerAddr:      netutil.ListenAddress(props.String("LoginHostname", "127.0.0.1"), linkPort),
		AllowNewGameServers: props.Bool("AcceptNewGameServer", false),
		TrustedGameServers:  trustedServers,
		AutoCreateAccounts:  props.Bool("AutoCreateAccounts", true),
		ShowLicence:         props.Bool("ShowLicence", true),
		LoginTryBeforeBan:   loginTryBeforeBan,
		LoginBlockAfterBan:  time.Duration(loginBlockAfterBan) * time.Second,
		Flood: netutil.FloodGuardConfig{
			Enabled:              floodEnabled,
			FastConnectionLimit:  fastConnectionLimit,
			NormalConnectionTime: time.Duration(normalConnectionTime) * time.Millisecond,
			FastConnectionTime:   time.Duration(fastConnectionTime) * time.Millisecond,
			MaxConnectionsPerIP:  maxConnectionsPerIP,
		},
		AcceptFilter: acceptFilter,
		// The driver read/write timeout comes from a socketTimeout=<ms> URL
		// option (for example ...?socketTimeout=10000); each login database
		// call is bounded on its own as well.
		Database: db.ConfigFromProperties(props, maxConnections),
	}, nil
}

func provideLoginServerLogger(lc fx.Lifecycle, paths loginServerPaths) (zerolog.Logger, error) {
	props, err := config.LoadFile(paths.LoggingPath, config.StderrLogger())
	if err != nil {
		return zerolog.Logger{}, err
	}
	cfg, err := logging.ConfigFromProperties(props)
	if err != nil {
		return zerolog.Logger{}, err
	}
	rt, err := logging.Setup(paths.LogRoot, cfg, os.Stderr)
	if err != nil {
		return zerolog.Logger{}, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return rt.Close() }})
	return rt.Logger, nil
}

// provideLoginServerDatabase opens the pool. At start it reaches the database
// and checks the login server's tables and columns, refusing to boot on a
// database that lacks any, naming all of them.
func provideLoginServerDatabase(lc fx.Lifecycle, cfg loginServerConfig) (*sql.DB, error) {
	pool, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := pool.PingContext(ctx); err != nil {
				return fmt.Errorf("reach database: %w", err)
			}
			return loginsql.CheckSchema(ctx, pool)
		},
		OnStop: func(context.Context) error { return pool.Close() },
	})
	return pool, nil
}

func provideServerNames(paths loginServerPaths) (*manager.ServerNames, error) {
	return manager.LoadServerNames(paths.ServerNamesPath)
}

func provideServerRegistry(lc fx.Lifecycle, store *loginsql.GameServerStore, log zerolog.Logger) *manager.ServerRegistry {
	registry := manager.NewServerRegistry()
	lc.Append(fx.Hook{OnStart: func(ctx context.Context) error {
		servers, err := store.GameServers(ctx)
		if err != nil {
			if servers == nil {
				return err
			}
			log.Error().Err(err).Msg("load registered gameservers")
		}
		known := make(map[int][]byte, len(servers))
		for id, server := range servers {
			known[id] = server.HexID
		}
		registry.Load(known)
		log.Info().Int("registered_gameservers", len(known)).Msg("loginserver registry loaded")
		return nil
	}})
	return registry
}

func provideIPBanList(paths loginServerPaths, log zerolog.Logger) *manager.IPBanList {
	return manager.LoadIPBanList(paths.BannedIPsPath, log)
}

// provideAcceptFilter is the login-client port's accept filter, shared by
// the listener and the ban API.
func provideAcceptFilter(cfg loginServerConfig, log zerolog.Logger) *netutil.AcceptFilter {
	return netutil.NewAcceptFilter(cfg.AcceptFilter, log)
}

func provideFloodGuard(cfg loginServerConfig, log zerolog.Logger) *netutil.FloodGuard {
	return netutil.NewFloodGuard(cfg.Flood, log)
}

func provideGameServerLink(
	cfg loginServerConfig,
	servers *manager.ServerRegistry,
	names *manager.ServerNames,
	keys *manager.RSAKeyPool,
	sessions *manager.SessionStore,
	bans *manager.IPBanList,
	accounts *loginsql.AccountStore,
	registrations *loginsql.GameServerStore,
	flood *netutil.FloodGuard,
	roster *loginserver.LinkRoster,
	log zerolog.Logger,
) *loginserver.GameServerLink {
	gsLink := loginserver.NewGameServerLink(servers, names, keys, sessions, bans, accounts, registrations, cfg.AllowNewGameServers, flood, roster, log)
	if len(cfg.TrustedGameServers) > 0 {
		gsLink.TrustGameServers(cfg.TrustedGameServers...)
		log.Info().Ints("server_ids", cfg.TrustedGameServers).Msg("gameservers trusted to change offline accounts")
	}
	return gsLink
}

func provideClientLink(
	cfg loginServerConfig,
	accounts *loginsql.AccountStore,
	servers *manager.ServerRegistry,
	sessions *manager.SessionStore,
	bans *manager.IPBanList,
	keys *manager.LoginKeyPool,
	roster *loginserver.LinkRoster,
	log zerolog.Logger,
) *loginserver.ClientLink {
	return loginserver.NewClientLink(accounts, servers, sessions, bans, keys, roster, loginserver.ClientConfig{
		AutoCreateAccounts: cfg.AutoCreateAccounts,
		ShowLicence:        cfg.ShowLicence,
		LoginTryBeforeBan:  cfg.LoginTryBeforeBan,
		LoginBlockAfterBan: cfg.LoginBlockAfterBan,
	}, log)
}

func startDebugHTTP(lc fx.Lifecycle, paths loginServerPaths, bans *manager.IPBanList, filter *netutil.AcceptFilter, log zerolog.Logger) {
	if paths.DebugAddr == "" {
		return
	}
	api := debughttp.BanHandler("login", []debughttp.BanStore{
		{Name: "login-ban", Bans: bans},
		{Name: "login-accept-filter", Bans: filter},
	}, log)
	var srv *http.Server
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			var err error
			srv, err = debughttp.Listen(paths.DebugAddr, paths.DebugAllowNonLoopback, debughttp.Route{Path: debughttp.BansPath, Handler: api})
			if err != nil {
				return fmt.Errorf("listen for debug http on %s: %w", paths.DebugAddr, err)
			}
			log.Info().Str("addr", paths.DebugAddr).Msg("debug http listening")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return debughttp.Shutdown(ctx, srv)
		},
	})
}

func startLoginServer(lc fx.Lifecycle, cfg loginServerConfig, link *loginserver.GameServerLink, clients *loginserver.ClientLink, filter *netutil.AcceptFilter, log zerolog.Logger) {
	var cancel context.CancelFunc
	var wg sync.WaitGroup

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			clientAddr := clientBindAddress(ctx, cfg.ClientAddr, net.DefaultResolver.LookupIPAddr, log)
			runCtx, stop := context.WithCancel(context.Background())
			cancel = stop

			gameLn, err := net.Listen("tcp", cfg.GameServerAddr)
			if err != nil {
				return fmt.Errorf("listen for gameservers on %s: %w", cfg.GameServerAddr, err)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := link.Serve(runCtx, gameLn); err != nil {
					log.Error().Err(err).Str("addr", cfg.GameServerAddr).Msg("gameserver link listener stopped")
				}
			}()
			log.Info().Str("addr", cfg.GameServerAddr).Msg("listening for gameservers")

			clientLn, err := net.Listen("tcp", clientAddr)
			if err != nil {
				stop()
				_ = gameLn.Close()
				return fmt.Errorf("listen for login clients on %s: %w", clientAddr, err)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				// Connection bursts from one address are refused at
				// accept, before the IP ban list is consulted.
				filtered := netutil.FilterAccepts(clientLn, filter, time.Now)
				if err := clients.Serve(runCtx, filtered); err != nil {
					log.Error().Err(err).Str("addr", clientAddr).Msg("login client listener stopped")
				}
			}()
			log.Info().Str("addr", clientAddr).Msg("listening for login clients")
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
