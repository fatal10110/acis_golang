package loginserver

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"math"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/commons/netutil"
	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/internal/loginserver/data/manager"
	loginsql "github.com/fatal10110/acis_golang/internal/loginserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/loginserver/model"
	commoncrypt "github.com/fatal10110/acis_golang/shared/crypt"
	"github.com/fatal10110/acis_golang/shared/login/clientpackets"
	logincrypt "github.com/fatal10110/acis_golang/shared/login/crypt"
	"github.com/fatal10110/acis_golang/shared/login/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// DefaultLoginTryBeforeBan is the default number of failed credential
	// attempts allowed from one IP before it is banned.
	DefaultLoginTryBeforeBan = 3
	// DefaultLoginBlockAfterBan is the default temporary IP ban duration.
	DefaultLoginBlockAfterBan = 10 * time.Minute
	// LoginTimeout is how long an authenticated client may hold its
	// session without joining a game server before the purge loop drops it.
	LoginTimeout = 60 * time.Second
	// loginDBTimeout bounds every account-store call a login makes, so a
	// stalled database fails that one request instead of holding its
	// connection indefinitely.
	loginDBTimeout = 10 * time.Second
	// minFailedAttemptWindow is the shortest idle time after which an IP's
	// failed-attempt count is forgotten; see failedAttemptWindow.
	minFailedAttemptWindow = time.Hour
)

// accountStore is the account persistence ClientLink needs. *sql.AccountStore
// satisfies it in production; tests pass an in-memory fake to NewClientLink
// so the login flow can be exercised without a database.
type accountStore interface {
	Account(ctx context.Context, login string) (model.Account, error)
	CreateAccount(ctx context.Context, login, hashedPassword string, createdAt time.Time) (model.Account, error)
	SetLastServer(ctx context.Context, login string, serverID int) error
	SetLastActive(ctx context.Context, login string, at time.Time) error
}

// ClientLink accepts and drives connections from Interlude game clients over
// the login protocol: the Init/crypto handshake, credential authentication,
// and the server-list/play-server selection that hands a client's session
// off to a game server (validated there via GameServerLink.PlayerAuthRequest).
type ClientLink struct {
	accounts           accountStore
	servers            *manager.ServerRegistry
	sessions           *manager.SessionStore
	bans               *manager.IPBanList
	roster             *LinkRoster
	autoCreateAccounts bool
	skipLicenceCheck   bool
	loginTryBeforeBan  int
	loginBlockAfterBan time.Duration
	log                zerolog.Logger

	// failedMu guards failedAttempts, which handler goroutines update and
	// the purge loop sweeps.
	failedMu       sync.Mutex
	failedAttempts map[string]failedAttempt

	// loginTimeout is how long an authed connection may outstay its
	// welcome before the purge loop closes it; zero disables purging.
	loginTimeout time.Duration

	// handshakeTimeout bounds how long a connection may stay
	// unauthenticated between frames that carry a body.
	handshakeTimeout time.Duration

	// purgeMu guards purgeable, the set of authenticated connections the
	// purge loop walks. Connections join on successful authentication and
	// leave when their handler finishes.
	purgeMu   sync.Mutex
	purgeable map[*clientConn]struct{}

	// liveMu guards live, the number of open connections per remote
	// address (ip.String()). A connection is counted from before its ban
	// check until its handler returns, so the ban sweep keeps an expired ban
	// that a still-open connection could otherwise observe through Ban.
	// Lock order: the ban list's lock, then liveMu.
	liveMu sync.Mutex
	live   map[string]int

	// authMu guards the authenticated-account mapping: every session this
	// link issues or drops, plus holders and unclaimed. A second
	// authentication for a mapped account closes both the old holder and
	// the new client, so check-and-insert must be atomic. A connection only
	// drops a session while it is still the account's holder, so a client
	// that was replaced can never remove its replacement's session. The
	// game-server link claims sessions outside authMu through
	// SessionStore.Take, which only removes the exact key it validated.
	authMu  sync.Mutex
	holders map[string]*clientConn
	// unclaimed holds the sessions whose connection closed after PlayOk,
	// kept for the game server to claim until the login timeout.
	unclaimed map[string]unclaimedSession

	// keys supplies each connection's RSA key pair; newSessionKey and
	// newSessionID its dynamic Blowfish key and Init session id, overridden
	// in tests for a deterministic handshake.
	keys          loginKeySource
	newSessionKey func() ([]byte, error)
	newSessionID  func() int32

	// hashPassword hashes an auto-created account's password for storage;
	// overridden in tests with a cheaper cost, which the race detector
	// otherwise slows past the fake client's read deadline.
	hashPassword func(string) (string, error)
}

// ClientConfig is the login policy a ClientLink enforces.
type ClientConfig struct {
	// AutoCreateAccounts registers an unrecognized login on its first
	// successful RequestAuthLogin instead of rejecting it.
	AutoCreateAccounts bool
	// ShowLicence answers a successful login with LoginOk. When false the
	// reply is ServerList and the session-key pair on RequestServerLogin is
	// not enforced.
	ShowLicence bool
	// LoginTryBeforeBan is how many failed credential attempts one IP may
	// make before it is banned for LoginBlockAfterBan.
	LoginTryBeforeBan  int
	LoginBlockAfterBan time.Duration
}

// loginKeySource hands out the RSA key pair a connection's handshake uses.
type loginKeySource interface {
	Random() *commoncrypt.LoginKeyPair
}

// NewClientLink builds a ClientLink from its collaborators and policy.
func NewClientLink(
	accounts accountStore,
	servers *manager.ServerRegistry,
	sessions *manager.SessionStore,
	bans *manager.IPBanList,
	keys loginKeySource,
	roster *LinkRoster,
	cfg ClientConfig,
	log zerolog.Logger,
) *ClientLink {
	return &ClientLink{
		accounts:           accounts,
		servers:            servers,
		sessions:           sessions,
		bans:               bans,
		roster:             roster,
		autoCreateAccounts: cfg.AutoCreateAccounts,
		skipLicenceCheck:   !cfg.ShowLicence,
		loginTryBeforeBan:  cfg.LoginTryBeforeBan,
		loginBlockAfterBan: cfg.LoginBlockAfterBan,
		log:                log,
		failedAttempts:     make(map[string]failedAttempt),
		loginTimeout:       LoginTimeout,
		handshakeTimeout:   connectionHandshakeTimeout,
		purgeable:          make(map[*clientConn]struct{}),
		live:               make(map[string]int),
		holders:            make(map[string]*clientConn),
		unclaimed:          make(map[string]unclaimedSession),
		keys:               keys,
		newSessionKey:      logincrypt.NewSessionKey,
		newSessionID:       randomInt32,
		hashPassword:       model.HashPassword,
	}
}

// Serve accepts login-client connections on ln until ctx is canceled or
// accepting fails. Each connection is handled on its own goroutine. A
// purge loop closes authenticated connections that outstay LoginTimeout
// without joining a game server. The caller owns ln: Serve closes it on
// ctx cancellation but does not create it, so tests can bind an ephemeral
// port.
func (l *ClientLink) Serve(ctx context.Context, ln net.Listener) error {
	go l.purgeLoop(ctx)
	return netutil.AcceptLoop(ctx, ln, func(conn net.Conn) {
		l.handleConnection(ctx, conn)
	}, l.log)
}

// purgeLoop sweeps the authenticated connections every half login timeout,
// dropping those whose connection outlived it. The same tick drops expired
// failed-attempt counts and expired
// temporary IP bans no open connection could still observe (see
// IPBanList.SweepExpired); with purging disabled (zero loginTimeout) it
// still ticks at half LoginTimeout for those sweeps alone.
func (l *ClientLink) purgeLoop(ctx context.Context) {
	interval := l.loginTimeout / 2
	if interval <= 0 {
		interval = LoginTimeout / 2
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.sweep(time.Now())
		}
	}
}

// sweep is one purge-loop tick at now. It never waits on a client socket.
func (l *ClientLink) sweep(now time.Time) {
	if l.loginTimeout > 0 {
		l.purgeStale(now)
		l.expireUnclaimed(now)
	}
	l.sweepFailedAttempts(now)
	l.bans.SweepExpired(now, l.hasLiveConnection)
}

// purgeStale asks every registered connection that connected more than
// loginTimeout ago to close with a LoginFail; see clientConn.requestClose.
func (l *ClientLink) purgeStale(now time.Time) {
	l.purgeMu.Lock()
	var stale []*clientConn
	for c := range l.purgeable {
		if now.Sub(c.connectedAt) > l.loginTimeout {
			stale = append(stale, c)
		}
	}
	l.purgeMu.Unlock()

	for _, c := range stale {
		if c.kick() {
			l.log.Info().Str("ip", c.remoteIP.String()).Str("account", c.account).Msg("purging login client stuck past the login timeout")
		}
	}
}

// registerPurgeable adds c to the purge set.
func (l *ClientLink) registerPurgeable(c *clientConn) {
	l.purgeMu.Lock()
	l.purgeable[c] = struct{}{}
	l.purgeMu.Unlock()
}

// trackConnection counts an open connection from ip.
func (l *ClientLink) trackConnection(ip net.IP) {
	l.liveMu.Lock()
	l.live[ip.String()]++
	l.liveMu.Unlock()
}

// untrackConnection reverses one trackConnection for ip.
func (l *ClientLink) untrackConnection(ip net.IP) {
	key := ip.String()
	l.liveMu.Lock()
	if l.live[key] <= 1 {
		delete(l.live, key)
	} else {
		l.live[key]--
	}
	l.liveMu.Unlock()
}

// hasLiveConnection reports whether a connection from addr (an ip.String()
// key) is open.
func (l *ClientLink) hasLiveConnection(addr string) bool {
	l.liveMu.Lock()
	defer l.liveMu.Unlock()
	return l.live[addr] > 0
}

// unregisterPurgeable removes c from the purge set.
func (l *ClientLink) unregisterPurgeable(c *clientConn) {
	l.purgeMu.Lock()
	delete(l.purgeable, c)
	l.purgeMu.Unlock()
}

// unclaimedSession is a session whose login connection closed after PlayOk:
// the game server may still claim key until expires.
type unclaimedSession struct {
	key     link.SessionKey
	expires time.Time
}

// releaseSession gives up c's session when its connection closes at now.
// Nothing happens unless c is still its account's holder, so a replaced
// connection never touches its replacement. A session whose play keys went
// out is kept for the game server until the connection's login timeout;
// any other is dropped at once.
func (l *ClientLink) releaseSession(c *clientConn, now time.Time) {
	l.authMu.Lock()
	defer l.authMu.Unlock()
	if l.holders[c.account] != c {
		return
	}
	delete(l.holders, c.account)
	key := c.sessionKey()
	if !c.joinedGame {
		l.sessions.Take(c.account, key)
		return
	}
	if l.loginTimeout <= 0 {
		return // purging disabled: the game server's claim is the only way out
	}
	expires := c.connectedAt.Add(l.loginTimeout)
	if now.After(expires) {
		l.sessions.Take(c.account, key)
		return
	}
	l.unclaimed[c.account] = unclaimedSession{key: key, expires: expires}
}

// expireUnclaimed drops every unclaimed session past its login timeout at
// now. Take leaves a newer session for the same account alone.
func (l *ClientLink) expireUnclaimed(now time.Time) {
	l.authMu.Lock()
	defer l.authMu.Unlock()
	for account, u := range l.unclaimed {
		if now.After(u.expires) {
			l.sessions.Take(account, u.key)
			delete(l.unclaimed, account)
		}
	}
}

// clientConn is one connected login client. Its handler goroutine owns the
// protocol flow and every write. The purge loop and a duplicate login's
// eviction close it from outside only through requestClose, which never
// blocks on the socket; the handler then writes that final packet itself.
type clientConn struct {
	conn        net.Conn
	remoteIP    net.IP
	crypt       *logincrypt.LoginCrypt
	key         *commoncrypt.LoginKeyPair
	sessionID   int32
	connectedAt time.Time

	account     string
	authed      bool
	ggAuthed    bool
	joinedGame  bool
	accessLevel int
	lastServer  int
	loginKey1   int32
	loginKey2   int32
	playKey1    int32
	playKey2    int32

	// sendMu guards closed and serializes every write and the close.
	// closed is set by the first close; from then on nothing else is
	// written, so that close's packet is the last frame the client sees.
	sendMu sync.Mutex
	closed bool

	// closeRequest holds the final packet of the first requestClose. Once
	// set, the next send or close writes that packet instead and closes the
	// connection, so a requested close wins over any later reply or close.
	closeRequest atomic.Pointer[[]byte]
}

// sessionKey is the session issued to c at authentication.
func (c *clientConn) sessionKey() link.SessionKey {
	return link.SessionKey{LoginKey1: c.loginKey1, LoginKey2: c.loginKey2, PlayKey1: c.playKey1, PlayKey2: c.playKey2}
}

// errFrameTooLarge rejects a payload whose frame would exceed the wire
// limit; nothing is written for it.
var errFrameTooLarge = errors.New("login packet exceeds maximum frame length")

// send writes payload unless the connection has already been closed. When a
// close was requested, it performs that close instead and writes nothing
// else.
func (c *clientConn) send(payload []byte) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if c.closed {
		return net.ErrClosed
	}
	if final := c.closeRequest.Load(); final != nil {
		c.closeLocked(*final)
		return net.ErrClosed
	}
	if err := c.writeLocked(payload); err != nil {
		if !errors.Is(err, errFrameTooLarge) {
			// A failed or timed-out write may have left part of a frame on
			// the wire: nothing may follow it, not even a final packet.
			c.closed = true
			c.conn.Close()
		}
		return err
	}
	return nil
}

func (c *clientConn) writeLocked(payload []byte) error {
	if wire.FrameHeaderSize+commoncrypt.PaddedSize(len(payload)+8) > wire.MaxFrameLength {
		return errFrameTooLarge
	}
	if err := setWriteDeadline(c.conn); err != nil {
		return err
	}
	return wire.WriteFrame(c.conn, c.crypt.Encrypt(payload))
}

// kick asks the connection to close with LoginFail AccessFailed; see
// requestClose.
func (c *clientConn) kick() bool {
	return c.requestClose(loginFail(serverpackets.LoginFailAccessFailed))
}

// requestClose asks the handler goroutine to close the connection with
// payload as its final packet, and reports whether this was the first
// request. It never blocks on the socket, so a peer that stopped reading
// cannot stall the caller: a handler blocked reading is woken through an
// expired read deadline, and one blocked writing closes the connection
// once that write ends, with the requested packet unless the write failed.
// The first request wins, as does a close that already happened.
func (c *clientConn) requestClose(payload []byte) bool {
	if !c.closeRequest.CompareAndSwap(nil, &payload) {
		return false
	}
	// The handler re-checks closeRequest after every read-deadline reset,
	// so this past deadline cannot be overwritten before it takes effect.
	_ = c.conn.SetReadDeadline(time.Unix(1, 0))
	return true
}

// closeWith writes the final packet, when payload is non-nil, and closes
// the connection. A pending requestClose's packet replaces payload. The
// first close wins: once the connection is closed, a later closeWith does
// nothing and send refuses, so the client never receives anything after a
// final packet. Only the handler goroutine calls it; other goroutines use
// requestClose.
func (c *clientConn) closeWith(payload []byte) {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	c.closeLocked(payload)
}

func (c *clientConn) closeLocked(payload []byte) {
	if c.closed {
		return
	}
	c.closed = true
	if final := c.closeRequest.Load(); final != nil {
		payload = *final
	}
	if payload != nil {
		_ = c.writeLocked(payload)
	}
	c.conn.Close()
}

func (l *ClientLink) handleConnection(ctx context.Context, conn net.Conn) {
	var c *clientConn
	defer func() {
		if c == nil {
			conn.Close()
			return
		}
		// Close first: a handler that ended without a final packet still
		// closes through closeWith, which writes a requested close's packet
		// if one is pending; a later kick or eviction then finds the
		// connection closed.
		c.closeWith(nil)
		l.unregisterPurgeable(c)
		if c.account != "" {
			l.releaseSession(c, time.Now())
		}
	}()

	ip := remoteIP(conn)
	// Counted before the ban check, so the ban sweep never drops an expired
	// ban that a later failed attempt on this connection could observe.
	l.trackConnection(ip)
	defer l.untrackConnection(ip)
	if l.bans.IsBanned(ip) {
		l.log.Info().Str("ip", ip.String()).Msg("banned login client tried to connect")
		return
	}

	sessionKey, err := l.newSessionKey()
	if err != nil {
		l.log.Error().Err(err).Msg("generate login session key")
		return
	}
	cr, err := logincrypt.NewLoginCrypt(sessionKey)
	if err != nil {
		l.log.Error().Err(err).Msg("build login crypt")
		return
	}

	c = &clientConn{
		conn:        conn,
		remoteIP:    ip,
		crypt:       cr,
		key:         l.keys.Random(),
		sessionID:   l.newSessionID(),
		connectedAt: time.Now(),
	}

	if err := c.send(encodePacket(serverpackets.EncodeInit, serverpackets.Init{SessionID: c.sessionID, ScrambledModulus: c.key.ScrambledModulus, BlowfishKey: sessionKey})); err != nil {
		return
	}

	frames := wire.NewFrameReader(conn)
	rearm := true
	for {
		if rearm {
			if err := l.setClientReadDeadline(conn, c.authed); err != nil {
				return
			}
		}
		if c.closeRequest.Load() != nil {
			return // the deferred close writes the requested packet
		}
		payload, err := frames.ReadFrame()
		if errors.Is(err, wire.ErrFrameTooShort) {
			// A length below the header's own size is a frame with no
			// body: its header is consumed and the next frame starts
			// right after it.
			payload, err = nil, nil
		}
		if err != nil {
			return
		}
		// A frame with no body is skipped undecrypted and unanswered. It
		// keeps the current read deadline, so a client sending only empty
		// frames still runs into it.
		rearm = len(payload) > 0
		if !rearm {
			continue
		}
		if err := c.crypt.Decrypt(payload); err != nil {
			l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
			return
		}

		// Each state accepts only its own opcodes: AuthGameGuard before the
		// GameGuard exchange, RequestAuthLogin between it and a successful
		// login, and the server list and server choice after.
		op := payload[0]
		switch {
		case op == clientpackets.OpcodeAuthGameGuard && !c.ggAuthed:
			if !l.onAuthGameGuard(c, payload) {
				return
			}
		case op == clientpackets.OpcodeRequestAuthLogin && c.ggAuthed && !c.authed:
			open, dropped := l.onRequestAuthLogin(ctx, c, payload)
			if !open {
				return
			}
			// A dropped packet keeps the current read deadline, so a
			// client sending only truncated ones still runs into it.
			rearm = !dropped
		case op == clientpackets.OpcodeRequestServerList && c.authed:
			if !l.onRequestServerList(c, payload) {
				return
			}
		case op == clientpackets.OpcodeRequestServerLogin && c.authed:
			if !l.onRequestServerLogin(ctx, c, payload) {
				return
			}
		default:
			// An unknown opcode, or one the connection's state does not
			// accept, is dropped without a reply and the connection stays
			// open: the login protocol defines no answer for it, and the
			// client only sends the opcode its own state calls for, so it
			// awaits none. The frame keeps the current read deadline, like an
			// empty one, so such frames cannot hold a connection open.
			l.log.Debug().Str("ip", c.remoteIP.String()).Uint8("opcode", op).
				Bool("gg_authed", c.ggAuthed).Bool("authed", c.authed).
				Msg("login client sent an opcode its state does not accept")
			rearm = false
		}
	}
}

// encodePacket is one login server packet's payload, as its encoder lays it
// out.
func encodePacket[T any](encode func(*wire.Writer, T), v T) []byte {
	var w wire.Writer
	encode(&w, v)
	return w.Bytes()
}

// loginFail is the payload of a LoginFail for reason.
func loginFail(reason serverpackets.LoginFailReason) []byte {
	return encodePacket(serverpackets.EncodeLoginFail, serverpackets.LoginFail{Reason: reason})
}

// onAuthGameGuard validates the client's GameGuard response against the
// Init session id and replies GGAuth. It reports false when the connection
// must close.
func (l *ClientLink) onAuthGameGuard(c *clientConn, payload []byte) bool {
	req, err := clientpackets.DecodeAuthGameGuard(payload)
	if err != nil {
		l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
		return true
	}
	if req.SessionID != c.sessionID {
		l.log.Warn().Str("ip", c.remoteIP.String()).Int32("got", req.SessionID).Int32("want", c.sessionID).
			Msg("login client failed the GameGuard session-id check")
		c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
		return false
	}
	if err := c.send(encodePacket(serverpackets.EncodeGGAuth, serverpackets.GGAuth{Response: c.sessionID})); err != nil {
		return false
	}
	c.ggAuthed = true
	return true
}

// onRequestAuthLogin authenticates the presented credentials, issues a
// session, and replies LoginOk, or replies LoginFail/AccountKicked and
// reports open false when the connection must close. It reports dropped
// when the packet was ignored unanswered.
func (l *ClientLink) onRequestAuthLogin(ctx context.Context, c *clientConn, payload []byte) (open, dropped bool) {
	req, err := clientpackets.DecodeRequestAuthLogin(payload, c.key.Private)
	if errors.Is(err, clientpackets.ErrCredentialBlockShort) {
		// Too short to carry a credential block: the packet is dropped
		// unanswered and the connection waits for a complete one.
		l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
		return true, true
	}
	if err != nil {
		// A block the RSA key cannot decrypt is refused before any account
		// lookup, so it never counts as a failed attempt.
		l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
		c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
		return false, false
	}

	// Accounts are stored and looked up under the folded name, whatever case
	// the client sent.
	req.Username = model.NormalizeLogin(req.Username)

	account, ok := l.authenticate(ctx, c, req)
	if !ok {
		return false, false
	}

	if account.AccessLevel < 0 {
		c.closeWith(encodePacket(serverpackets.EncodeAccountKicked, serverpackets.AccountKicked{Reason: serverpackets.AccountKickedPermanentlyBanned}))
		return false, false
	}

	// The account is already in play on a linked game server: reject the
	// new login and evict the live game session.
	if serverID, online := l.servers.AccountServerID(account.Login); online {
		l.log.Info().Str("account", account.Login).Int("server_id", serverID).
			Msg("login for an account already on a game server")
		c.closeWith(loginFail(serverpackets.LoginFailAccountInUse))
		if entry, ok := l.servers.Get(serverID); ok && entry.Authed && l.roster != nil {
			l.roster.kick(serverID, account.Login)
		}
		return false, false
	}

	l.authMu.Lock()
	_, mapped := l.sessions.Get(account.Login)
	old := l.holders[account.Login]
	delete(l.holders, account.Login)
	delete(l.unclaimed, account.Login)
	l.sessions.Delete(account.Login)
	if !mapped {
		c.account = account.Login
		c.lastServer = account.LastServer
		c.accessLevel = account.AccessLevel
		// The whole session, play keys included, is issued here: a game
		// server only ever sees play keys this login server drew, which the
		// client learns from PlayOk once its server choice is admitted.
		c.loginKey1, c.loginKey2 = randomInt32(), randomInt32()
		c.playKey1, c.playKey2 = randomInt32(), randomInt32()
		l.sessions.Put(c.account, c.sessionKey(), manager.NoServer)
		l.holders[c.account] = c
	}
	l.authMu.Unlock()

	if mapped {
		// A second authentication while the account is still mapped here:
		// both the previous holder, when one is still connected, and the
		// new client are closed and the mapping is dropped. The previous
		// holder's own handler writes its final packet, so a holder that
		// stopped reading cannot stall this login.
		if old != nil {
			old.requestClose(loginFail(serverpackets.LoginFailAccountInUse))
		}
		c.closeWith(loginFail(serverpackets.LoginFailAccountInUse))
		return false, false
	}

	c.authed = true
	l.registerPurgeable(c)

	if l.skipLicenceCheck {
		return c.send(encodePacket(serverpackets.EncodeServerList, serverpackets.ServerList{LastServer: byte(c.lastServer), Servers: l.serverEntries(c.accessLevel, c.remoteIP)})) == nil, false
	}
	return c.send(encodePacket(serverpackets.EncodeLoginOk, serverpackets.LoginOk{SessionKey1: c.loginKey1, SessionKey2: c.loginKey2})) == nil, false
}

// authenticate resolves req's account, auto-creating it on first login when
// allowed, and verifies its password. It sends the appropriate LoginFail
// itself on any failure, so the caller only needs to check the bool result.
func (l *ClientLink) authenticate(ctx context.Context, c *clientConn, req clientpackets.RequestAuthLogin) (model.Account, bool) {
	dbCtx, cancel := context.WithTimeout(ctx, loginDBTimeout)
	defer cancel()
	account, err := l.accounts.Account(dbCtx, req.Username)
	switch {
	case err != nil:
		// A failed lookup is treated exactly like an unknown account: with
		// auto-creation off it counts as a failed attempt, so a database
		// outage can lead to IP bans; with it on, creation is attempted and
		// is refused by the store if the account does exist.
		if !errors.Is(err, loginsql.ErrAccountNotFound) {
			l.log.Error().Str("account", req.Username).Err(err).Msg("look up account")
		}
		if !l.autoCreateAccounts {
			l.recordFailedAttempt(c.remoteIP, req.Username, time.Now())
			c.closeWith(loginFail(serverpackets.LoginFailUserOrPassWrong))
			return model.Account{}, false
		}
		hashed, herr := l.hashPassword(req.Password)
		if herr != nil {
			l.log.Error().Err(herr).Msg("hash password for auto-created account")
			c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
			return model.Account{}, false
		}
		createCtx, cancel := context.WithTimeout(ctx, loginDBTimeout)
		defer cancel()
		account, err = l.accounts.CreateAccount(createCtx, req.Username, hashed, time.Now())
		if err != nil {
			l.log.Error().Str("account", req.Username).Err(err).Msg("auto-create account")
			c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
			return model.Account{}, false
		}
		return account, true

	default:
		if account.Login != req.Username {
			// The table's collation matched a differently spelled name (for
			// instance an accented one) to this account. The game server
			// keys the session by the typed name, so such a login could
			// never enter the game: refuse it here like an unknown account,
			// before the password is checked so the reply says nothing
			// about it (#5464).
			l.recordFailedAttempt(c.remoteIP, req.Username, time.Now())
			c.closeWith(loginFail(serverpackets.LoginFailUserOrPassWrong))
			return model.Account{}, false
		}
		match, cerr := model.CheckPassword(account.Password, req.Password)
		if cerr != nil {
			// A stored hash that cannot be checked is the server's fault, not
			// the client's: refuse without counting toward the IP ban.
			l.log.Error().Str("account", account.Login).Err(cerr).Msg("check stored password hash")
			c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
			return model.Account{}, false
		}
		if !match {
			l.recordFailedAttempt(c.remoteIP, req.Username, time.Now())
			c.closeWith(loginFail(serverpackets.LoginFailPasswordWrong))
			return model.Account{}, false
		}
		l.clearFailedAttempts(c.remoteIP, req.Username)
		activeCtx, cancel := context.WithTimeout(ctx, loginDBTimeout)
		defer cancel()
		if err := l.accounts.SetLastActive(activeCtx, account.Login, time.Now()); err != nil {
			l.log.Error().Str("account", account.Login).Err(err).Msg("set last-active time")
			c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
			return model.Account{}, false
		}
		return account, true
	}
}

// failedAttempt is one IP's running count of failed credential attempts,
// split by the account each attempt named, and the time of the most recent
// one. count is the sum of byAccount; the ban is decided on count, so
// spreading guesses over many accounts reaches it as fast as guessing one,
// while a good login takes back only its own account's failures. byAccount
// never holds more than loginTryBeforeBan names, as each has at least one
// failure and the entry is dropped once count reaches the threshold.
type failedAttempt struct {
	count     int
	last      time.Time
	byAccount map[string]int
}

// failedAttemptWindow is how long an IP's failed-attempt count survives
// without a further failure; ok is false when counts never expire. Counts
// are kept per IP until the ban threshold or successful logins on every
// account they name clear them; the window only exists so an address that fails a few times and
// never returns does not hold memory forever.
//
// Deliberate trade-off: with temporary bans, an address whose consecutive
// failures are always more than one window apart never reaches the ban. The
// window is at least loginBlockAfterBan, so pacing below the threshold that
// slowly yields fewer attempts per unit of time than tripping the ban and
// waiting it out, and at least an hour, so any client retrying faster than
// that sees the same threshold, LoginFail replies, and ban timing as with an
// unexpiring count.
//
// A non-positive loginBlockAfterBan makes the ban permanent, so no pacing
// may ever earn more than loginTryBeforeBan attempts: counts never expire
// and the memory bound does not apply. The ban list already keeps one
// permanent entry per banned address in that configuration.
func (l *ClientLink) failedAttemptWindow() (window time.Duration, ok bool) {
	if l.loginBlockAfterBan <= 0 {
		return 0, false
	}
	return max(l.loginBlockAfterBan, minFailedAttemptWindow), true
}

// recordFailedAttempt counts a failed credential attempt from ip naming
// account at now and bans ip once loginTryBeforeBan failures, over all
// accounts, accumulate within the failed-attempt window without a good
// login clearing them.
func (l *ClientLink) recordFailedAttempt(ip net.IP, account string, now time.Time) {
	key := ip.String()
	window, expires := l.failedAttemptWindow()

	l.failedMu.Lock()
	entry := l.failedAttempts[key]
	if expires && now.Sub(entry.last) > window {
		entry = failedAttempt{}
	}
	if entry.byAccount == nil {
		entry.byAccount = make(map[string]int)
	}
	entry.count++
	entry.byAccount[account]++
	entry.last = now
	if entry.count < l.loginTryBeforeBan {
		l.failedAttempts[key] = entry
		l.failedMu.Unlock()
		return
	}
	delete(l.failedAttempts, key)
	l.failedMu.Unlock()

	l.bans.Ban(ip, l.loginBlockAfterBan)
	l.log.Info().Str("ip", key).Msg("IP address banned due to too many login attempts")
}

// clearFailedAttempts takes back ip's failures that named account after a
// good login on it; failures against other accounts keep counting.
func (l *ClientLink) clearFailedAttempts(ip net.IP, account string) {
	key := ip.String()

	l.failedMu.Lock()
	defer l.failedMu.Unlock()
	entry, ok := l.failedAttempts[key]
	if !ok {
		return
	}
	entry.count -= entry.byAccount[account]
	delete(entry.byAccount, account)
	if entry.count <= 0 {
		delete(l.failedAttempts, key)
		return
	}
	l.failedAttempts[key] = entry
}

// sweepFailedAttempts drops every failed-attempt count idle for longer than
// the failed-attempt window at now: the same test recordFailedAttempt
// applies on the next failure, so a swept count is one that failure would
// have discarded anyway.
func (l *ClientLink) sweepFailedAttempts(now time.Time) {
	window, expires := l.failedAttemptWindow()
	if !expires {
		return
	}

	l.failedMu.Lock()
	defer l.failedMu.Unlock()
	for key, entry := range l.failedAttempts {
		if now.Sub(entry.last) > window {
			delete(l.failedAttempts, key)
		}
	}
}

// onRequestServerList validates the session keys and replies ServerList.
// It reports false when the connection must close.
func (l *ClientLink) onRequestServerList(c *clientConn, payload []byte) bool {
	req, err := clientpackets.DecodeRequestServerList(payload)
	if err != nil {
		l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
		return true
	}
	if req.SessionKey1 != c.loginKey1 || req.SessionKey2 != c.loginKey2 {
		c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
		return false
	}
	entries := l.serverEntries(c.accessLevel, c.remoteIP)
	for _, e := range entries {
		l.log.Debug().
			Uint8("id", e.ID).
			Str("ip", net.IP(e.IP[:]).String()).
			Int32("port", e.Port).
			Bool("online", e.Online).
			Msg("serving ServerList entry")
	}
	return c.send(encodePacket(serverpackets.EncodeServerList, serverpackets.ServerList{LastServer: byte(c.lastServer), Servers: entries})) == nil
}

// serverEntries projects the registry's live server state into the wire
// format, folding in each server's current online-account count. GM-only
// servers are masked as down for accounts at access level 0 or below, and a
// client connecting from a local address is pointed at each game server's
// link connection IP instead of its advertised host.
func (l *ClientLink) serverEntries(accessLevel int, clientIP net.IP) []serverpackets.ServerEntry {
	localClient := isLocalIP(clientIP)
	all := l.servers.All()
	out := make([]serverpackets.ServerEntry, 0, len(all))
	for _, e := range all {
		online := e.Status != link.ServerTypeDown && !(e.Status == link.ServerTypeGMOnly && accessLevel <= 0) && accessLevel >= 0
		host := e.Host
		// ConnIP outlives the link: a server that went offline keeps its
		// last link address, so a local client still sees that address on
		// the entry. The entry is listed down then, so the address is never
		// used to connect.
		if localClient && e.ConnIP != nil {
			host = e.ConnIP.String()
		}
		ip := [4]byte{127, 0, 0, 1}
		if parsed := net.ParseIP(host).To4(); parsed != nil {
			copy(ip[:], parsed)
		}
		out = append(out, serverpackets.ServerEntry{
			ID:             byte(e.ID),
			IP:             ip,
			Port:           int32(e.Port),
			AgeLimit:       byte(e.AgeLimit),
			PvP:            e.Pvp,
			CurrentPlayers: uint16(l.servers.OnlineAccountCount(e.ID)),
			MaxPlayers:     uint16(e.MaxPlayers),
			Online:         online,
			TestServer:     e.TestServer,
			ShowClock:      e.ShowClock,
			ShowBrackets:   e.Brackets,
		})
	}
	return out
}

// isLocalIP reports whether addr is missing or points at this machine's
// vicinity (loopback, link-local, unspecified, or site-private). ServerList
// uses it to decide host substitution.
func isLocalIP(addr net.IP) bool {
	return addr == nil || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() || addr.IsPrivate()
}

// loginPossible mirrors the account-level gate for entering a game server:
// the server must be linked and authed, its status must not be down, and a
// GM-only or full server admits only superior access levels.
func (l *ClientLink) loginPossible(c *clientConn, serverID int) bool {
	entry, ok := l.servers.Get(serverID)
	if !ok || !entry.Authed || entry.Status == link.ServerTypeDown {
		return false
	}
	if entry.Status == link.ServerTypeGMOnly || l.servers.OnlineAccountCount(serverID) >= int(entry.MaxPlayers) {
		return c.accessLevel > 0
	}
	return c.accessLevel >= 0
}

// onRequestServerLogin validates the session keys where the licence window
// is shown, gates the chosen game server on the account's eligibility, and
// hands over the play keys issued at authentication. It replies with
// LoginFail/PlayFail and reports false when the connection must close.
func (l *ClientLink) onRequestServerLogin(ctx context.Context, c *clientConn, payload []byte) bool {
	req, err := clientpackets.DecodeRequestServerLogin(payload)
	if err != nil {
		l.log.Warn().Str("ip", c.remoteIP.String()).Err(err).Msg("login client")
		return true
	}
	if !l.skipLicenceCheck && (req.SessionKey1 != c.loginKey1 || req.SessionKey2 != c.loginKey2) {
		c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
		return false
	}

	serverID := int(req.ServerID)
	if !l.loginPossible(c, serverID) {
		c.closeWith(encodePacket(serverpackets.EncodePlayFail, serverpackets.PlayFail{Reason: serverpackets.PlayFailTooManyPlayers}))
		return false
	}

	if c.lastServer != serverID {
		dbCtx, cancel := context.WithTimeout(ctx, loginDBTimeout)
		err := l.accounts.SetLastServer(dbCtx, c.account, serverID)
		cancel()
		if err != nil {
			l.log.Error().Str("account", c.account).Err(err).Msg("set last server")
		}
	}
	// The play keys are good only on the server chosen here (#4655). A
	// session already replaced by a newer login cannot be bound.
	if !l.sessions.Bind(c.account, c.sessionKey(), serverID) {
		c.closeWith(loginFail(serverpackets.LoginFailAccessFailed))
		return false
	}
	if err := c.send(encodePacket(serverpackets.EncodePlayOk, serverpackets.PlayOk{SessionKey1: c.playKey1, SessionKey2: c.playKey2})); err != nil {
		return false
	}
	// Only a session whose play keys went out outlives its connection; see
	// releaseSession.
	c.joinedGame = true
	return true
}

// randomInt32 draws a non-negative int32 from the system's secure random
// source: session ids and session keys gate a game server login, so a
// client that saw some of them must not be able to predict the next.
func randomInt32() int32 {
	var b [4]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
	return int32(binary.LittleEndian.Uint32(b[:]) & math.MaxInt32)
}
