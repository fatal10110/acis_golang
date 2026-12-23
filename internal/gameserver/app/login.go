package app

import (
	"database/sql"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/config"
	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/loginlink"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/shutdown"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/link"
)

// RestartExitCode is the exit status of an admin-requested restart; an
// admin-requested shutdown exits 0. A supervisor restarts the server on
// the former only.
const RestartExitCode = 2

// login provides the login side of the game server: the link holder, the
// login status and the timed shutdown over it, the client IP bans, the
// crash flag of the session, and the datapack caches. Beside it, each
// composition root provides the log sinks (GMAuditLog, ChatLog, ItemLog),
// the //reload hooks (network.DataReloads), and the properties files the
// config roots are read from (*config.Properties, HexIDProperties).
var login = fx.Provide(
	NewHTMLCache,
	NewCrests,
	NewLoginLinks,
	NewLoginStatus,
	NewShutdown,
	NewClientBans,
	NewServerSession,
)

// LoginLinks holds the link to the login server, once it is up.
type LoginLinks struct {
	link atomic.Pointer[loginlink.Link]
}

// NewLoginLinks returns a holder with no link.
func NewLoginLinks() *LoginLinks {
	return &LoginLinks{}
}

// Set publishes link as the current login link.
func (s *LoginLinks) Set(link *loginlink.Link) {
	s.link.Store(link)
}

// Clear drops link when it is still the current one.
func (s *LoginLinks) Clear(link *loginlink.Link) {
	s.link.CompareAndSwap(link, nil)
}

// Get returns the current login link, or nil while there is none.
func (s *LoginLinks) Get() *loginlink.Link {
	return s.link.Load()
}

// ForClients is Get as client connections use the link: a nil interface
// while there is none.
func (s *LoginLinks) ForClients() network.LoginLink {
	if l := s.Get(); l != nil {
		return l
	}
	return nil
}

// NewLoginStatus returns the status the login server lists the server
// under, starting from server.properties' ServerGMOnly and
// MaximumOnlineUsers and pushed over the current login link.
func NewLoginStatus(cfg ServerConfig, links *LoginLinks, log zerolog.Logger) *loginlink.Status {
	initial := cfg.Auth.InitialStatus.Status
	gmOnly := initial != nil && *initial == link.ServerTypeGMOnly
	return loginlink.NewStatus(gmOnly, cfg.Auth.MaxPlayers, func(status link.ServerStatus) {
		l := links.Get()
		if l == nil {
			return
		}
		if err := l.SendServerStatus(status); err != nil {
			log.Error().Err(err).Msg("send ServerStatus to loginserver")
		}
	})
}

// NewShutdown returns the timed shutdown //server runs, warning every
// player in state and ending the process through StopProcess.
func NewShutdown(pool *sim.Pool, state *world.State, status *loginlink.Status, shutdowner fx.Shutdowner, log zerolog.Logger) *shutdown.Countdown {
	return shutdown.New(pool.NewQueue("shutdown"), network.NewShutdownNotices(state), status, StopProcess(shutdowner, log), log)
}

// StopProcess ends the process through the same stop hooks as SIGTERM,
// exiting with RestartExitCode for a restart.
func StopProcess(shutdowner fx.Shutdowner, log zerolog.Logger) func(restart bool) {
	return func(restart bool) {
		code := 0
		if restart {
			code = RestartExitCode
		}
		if err := shutdowner.Shutdown(fx.ExitCode(code)); err != nil {
			log.Error().Err(err).Msg("admin shutdown")
		}
	}
}

// ClientBans is the game-client port's IP ban list and accept filter,
// shared by the listener and the ban API.
type ClientBans struct {
	Bans   *netutil.BanList
	Filter *netutil.AcceptFilter
}

// NewClientBans returns the ban list and the accept filter cfg configures.
func NewClientBans(cfg ServerConfig, log zerolog.Logger) *ClientBans {
	return &ClientBans{Bans: netutil.NewBanList(time.Now), Filter: netutil.NewAcceptFilter(cfg.AcceptFilter, log)}
}

// ServerSession keeps server_memo's crash flag: set once boot completes,
// cleared at the very end of a clean shutdown, so a boot that finds it still
// set knows the previous session crashed.
//
// Marked is written by the start hook that sets the flag and read by the
// stop hook that clears it; fx runs its hooks one at a time.
type ServerSession struct {
	Store  *gamesql.ServerCrashStore
	Marked bool
}

// NewServerSession returns the session over the database's crash flag.
func NewServerSession(db *sql.DB) *ServerSession {
	return &ServerSession{Store: gamesql.NewServerCrashStore(db)}
}

// GMAuditLog is the gmaudit log sink, apart from the process logger.
type GMAuditLog zerolog.Logger

// Enabled returns the audit sink when on is set (server.properties
// GMAudit), else the zero logger, which records nothing.
func (g GMAuditLog) Enabled(on bool) zerolog.Logger {
	return sinkIf(zerolog.Logger(g), on)
}

// ChatLog is the chat log sink, apart from the process logger.
type ChatLog zerolog.Logger

// Enabled returns the chat sink when on is set (server.properties
// LogChat), else the zero logger, which records nothing.
func (c ChatLog) Enabled(on bool) zerolog.Logger {
	return sinkIf(zerolog.Logger(c), on)
}

// ItemLog is the item log sink, apart from the process logger.
type ItemLog zerolog.Logger

// Enabled returns the item sink when on is set (server.properties
// LogItems), else the zero logger, which records nothing.
func (i ItemLog) Enabled(on bool) zerolog.Logger {
	return sinkIf(zerolog.Logger(i), on)
}

func sinkIf(sink zerolog.Logger, on bool) zerolog.Logger {
	if !on {
		return zerolog.Logger{}
	}
	return sink
}

// HexIDProperties is the hexid file's properties, the registration the
// login server confirmed on a previous boot.
type HexIDProperties struct {
	Props *config.Properties
}

// NewHTMLCache loads the datapack HTML pages. A page that is not valid
// UTF-8 is logged at error level and left out, so every send of it shows
// the missing-page notice.
func NewHTMLCache(paths Paths, log zerolog.Logger) (*datacache.HTML, error) {
	html, undecodable, err := datacache.LoadHTML(filepath.Join(paths.DataRoot, "data", "html"))
	for _, name := range undecodable {
		log.Error().Str("page", name).Msg("error caching html page: not valid UTF-8; it is treated as missing")
	}
	return html, err
}

// NewCrests loads the datapack crest images; see LoadCrestDir.
func NewCrests(paths Paths, log zerolog.Logger) (*datacache.Crests, error) {
	return LoadCrestDir(filepath.Join(paths.DataRoot, "data", "crests"), log)
}

// LoadCrestDir loads the crest images in dir. A crest file that cannot be
// loaded is skipped and the server boots on: the skipped files are logged at
// error level, each deleted invalid crest file is warned about, and the
// loaded count is reported. A missing crest directory leaves an empty cache
// that still saves new crests there. Only a directory that exists but cannot
// be read fails.
func LoadCrestDir(dir string, log zerolog.Logger) (*datacache.Crests, error) {
	crests, deleted, err := datacache.LoadCrests(dir)
	if crests == nil {
		return nil, err
	}
	for _, name := range deleted {
		log.Warn().Str("crest", name).Msg("crest data is invalid; the crest file has been deleted")
	}
	if err != nil {
		log.Error().Err(err).Bool("partial", crests.Partial()).Msg("error loading crest files")
	}
	log.Info().Int("crests", crests.Len()).Msg("crests loaded")
	return crests, nil
}
