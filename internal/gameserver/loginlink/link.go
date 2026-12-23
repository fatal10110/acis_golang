// Package loginlink is the game server's side of its link to the login
// server: the handshake and registration, the reconnect loop, the messages
// sent and received over it, and the status the server is listed under.
package loginlink

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/link"
	"github.com/fatal10110/acis_golang/shared/crypt"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// dynamicKeySize is the fixed length in bytes of the Blowfish key this game
// server generates for the GS-LS link once the bootstrap handshake
// completes.
const dynamicKeySize = 40

// linkPublicExponent is the RSA public exponent the login server always
// uses for its GS-LS link key pair (F4/65537); InitLS carries only the
// modulus, so the game server assumes this fixed exponent to rebuild the
// public key.
const linkPublicExponent = 65537

// DefaultReconnectDelay is the reconnect delay a caller would normally pass
// to Maintain between failed or ended link attempts.
const DefaultReconnectDelay = 10 * time.Second

// handshakeReadTimeout bounds each read of the handshake; an established
// link waits for the login server's next message without limit.
const handshakeReadTimeout = time.Minute

// linkWriteTimeout bounds one write to the login server: a peer that stops
// reading fails the write instead of blocking the sender forever.
const linkWriteTimeout = time.Minute

// generateDynamicKey reads a dynamicKeySize-byte Blowfish key from src,
// redrawing if the first byte is zero. The login server recovers this key by
// RSA-decrypting it with no padding and stripping leading zero bytes from
// the result; a leading zero byte here would make it strip a byte we didn't
// intend to lose, leaving the two sides with different-length keys.
// Redrawing is cheap: the odds of it triggering are 1 in 256.
func generateDynamicKey(src io.Reader) ([]byte, error) {
	key := make([]byte, dynamicKeySize)
	for {
		if _, err := io.ReadFull(src, key); err != nil {
			return nil, err
		}
		if key[0] != 0 {
			return key, nil
		}
	}
}

// Auth is the identity a game server presents when registering
// on the login server's GS-LS link: the server id it wants, its hex auth
// key, and the address/capacity it advertises to clients through the login
// server's server list.
type Auth struct {
	ServerID          int
	AcceptAlternateID bool
	HexID             []byte
	HostName          string // "*" lets the login server use the observed connection address
	Port              uint16
	ReserveHost       bool
	MaxPlayers        int32
	InitialStatus     link.ServerStatus
}

// Handlers are a game server's callbacks for messages the login
// server sends after a Link is established. A nil field is ignored.
type Handlers struct {
	// PlayerAuthResponse reports whether account's session keys, presented
	// in a prior SendPlayerAuthRequest, were valid.
	PlayerAuthResponse func(account string, ok bool)
	// KickPlayer requests that account be disconnected from this game
	// server.
	KickPlayer func(account string)
}

// Link is this game server's established connection to the login
// server over the GS-LS link protocol. Past the handshake performed by
// Dial, it carries the confirmed registration identity and lets
// callers send further protocol messages; a background goroutine dispatches
// inbound ones to Handlers until the connection closes.
//
// send is the only thing allowed to write conn or advance crypt on the
// encrypt side, so concurrent callers of the Send* methods never interleave
// partial frames; the background goroutine started by Dial is the
// only reader.
type Link struct {
	conn  net.Conn
	crypt *crypt.LinkCrypt
	log   zerolog.Logger
	done  chan struct{}

	// frames reuses one payload buffer across inbound frames; it belongs to
	// the single reader goroutine.
	frames      *wire.FrameReader
	handshaking bool

	sendMu sync.Mutex

	// admitted holds the accounts admitted on this link (see Admit) whose
	// logout the login server has not been sent. It is the reader
	// goroutine's and the senders'; admittedMu guards it.
	admittedMu sync.Mutex
	admitted   map[string]struct{}

	// ServerID and ServerName are the identity the login server confirmed
	// for this game server during the handshake.
	ServerID   byte
	ServerName string
}

// Dial connects to the login server at address and performs the
// full GS-LS link handshake: it reads InitLS, rejects a protocol revision
// mismatch, generates a fresh dynamic Blowfish key and sends it RSA-
// encrypted with the login server's public key, switches the link to that
// key, then registers with auth. It returns once the login server has
// accepted or refused the registration; on acceptance, a background
// goroutine starts dispatching further inbound messages to handlers until
// the connection closes.
func Dial(ctx context.Context, address string, auth Auth, handlers Handlers, log zerolog.Logger) (*Link, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("dial login server: %w", err)
	}

	// Canceling ctx closes the connection for as long as the handshake
	// runs, so a stop never waits out a login server that stalls mid-way.
	stopWatch := context.AfterFunc(ctx, func() { _ = conn.Close() })
	l := &Link{conn: conn, crypt: crypt.NewLinkCrypt(), log: log, done: make(chan struct{}), frames: wire.NewFrameReader(conn), handshaking: true}
	if err := l.handshake(auth); err != nil {
		stopWatch()
		conn.Close()
		if ctx.Err() != nil {
			return nil, fmt.Errorf("login link handshake: %w", ctx.Err())
		}
		return nil, err
	}
	if !stopWatch() {
		// The cancel closed the connection just as the handshake ended.
		return nil, fmt.Errorf("login link handshake: %w", ctx.Err())
	}
	l.handshaking = false

	go func() {
		defer func() {
			if r := recover(); r != nil {
				l.log.Error().Interface("panic", r).Msg("login link reader panic")
			}
		}()
		l.readLoop(handlers)
	}()
	return l, nil
}

// handshake drives the bootstrap-key InitLS/BlowFishKey exchange and the
// subsequent GameServerAuth registration, leaving the link on its dynamic
// key and ServerID/ServerName populated on success.
func (l *Link) handshake(auth Auth) error {
	payload, err := l.readFrame()
	if err != nil {
		return fmt.Errorf("read InitLS: %w", err)
	}
	if firstByte(payload) != link.OpcodeInitLS {
		return fmt.Errorf("first packet opcode = %#x, want InitLS", firstByte(payload))
	}
	revision, modulus, err := link.DecodeInitLS(payload)
	if err != nil {
		return err
	}
	// A revision mismatch fails the dial, so the maintain loop logs it and
	// redials every reconnect delay. This is deliberate: the alternative of
	// keeping the socket open without a session key leaves the game server
	// unlisted with no retry, and an operator would see only one log line.
	if revision != link.ProtocolRevision {
		return fmt.Errorf("login server protocol revision %#x, want %#x", revision, link.ProtocolRevision)
	}
	// The modulus bytes may carry a leading 0x00 the login server added so a
	// signed reader never mistakes them for negative; SetBytes treats input
	// as unsigned magnitude, so a leading zero byte is harmless either way.
	pub := &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: linkPublicExponent}

	dynamicKey, err := generateDynamicKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate dynamic link key: %w", err)
	}

	if err := l.send(link.EncodeBlowFishKey(pub, dynamicKey)); err != nil {
		return fmt.Errorf("send BlowFishKey: %w", err)
	}
	if err := l.crypt.SetKey(dynamicKey); err != nil {
		return fmt.Errorf("set dynamic link key: %w", err)
	}

	if err := l.send(link.EncodeGameServerAuth(link.GameServerAuth{
		DesiredID:         byte(auth.ServerID),
		AcceptAlternateID: auth.AcceptAlternateID,
		HostReserved:      auth.ReserveHost,
		HostName:          auth.HostName,
		Port:              auth.Port,
		MaxPlayers:        auth.MaxPlayers,
		HexID:             auth.HexID,
	})); err != nil {
		return fmt.Errorf("send GameServerAuth: %w", err)
	}

	payload, err = l.readFrame()
	if err != nil {
		return fmt.Errorf("read registration result: %w", err)
	}
	switch firstByte(payload) {
	case link.OpcodeAuthResponse:
		id, name, err := link.DecodeAuthResponse(payload)
		if err != nil {
			return err
		}
		l.ServerID, l.ServerName = id, name
		if err := l.SendServerStatus(initialServerStatus(auth.InitialStatus)); err != nil {
			return fmt.Errorf("send ServerStatus: %w", err)
		}
		return nil
	case link.OpcodeLoginServerFail:
		reason, err := link.DecodeLoginServerFail(payload)
		if err != nil {
			return err
		}
		return fmt.Errorf("login server refused registration: %s", reason)
	default:
		return fmt.Errorf("registration result opcode = %#x, want AuthResponse or LoginServerFail", firstByte(payload))
	}
}

func initialServerStatus(status link.ServerStatus) link.ServerStatus {
	if status.Status == nil {
		st := link.ServerTypeAuto
		status.Status = &st
	}
	return status
}

// readLoop dispatches inbound messages to handlers until the connection
// closes or a fatal protocol error occurs, then closes the connection and
// signals Done.
func (l *Link) readLoop(handlers Handlers) {
	defer close(l.done)
	defer l.conn.Close()

	for {
		payload, err := l.readFrame()
		if err != nil {
			return
		}
		switch firstByte(payload) {
		case link.OpcodePlayerAuthResponse:
			account, ok, err := link.DecodePlayerAuthResponse(payload)
			if err != nil {
				l.log.Warn().Err(err).Msg("login link")
				continue
			}
			if handlers.PlayerAuthResponse != nil {
				handlers.PlayerAuthResponse(account, ok)
			}
		case link.OpcodeKickPlayer:
			account, err := link.DecodeKickPlayer(payload)
			if err != nil {
				l.log.Warn().Err(err).Msg("login link")
				continue
			}
			if handlers.KickPlayer != nil {
				handlers.KickPlayer(account)
			}
		case link.OpcodeLoginServerFail:
			if reason, err := link.DecodeLoginServerFail(payload); err == nil {
				l.log.Warn().Str("reason", reason.String()).Msg("login server closed the link")
			}
			return
		}
	}
}

// readFrame returns the next decrypted inbound payload. It reuses a
// per-link buffer, so the payload is only valid until the next readFrame
// call; only the single reader goroutine may call it.
func (l *Link) readFrame() ([]byte, error) {
	deadline := time.Time{}
	if l.handshaking {
		deadline = time.Now().Add(handshakeReadTimeout)
	}
	if err := l.conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	payload, err := l.frames.ReadFrame()
	if err != nil {
		return nil, err
	}
	if err := l.crypt.Decrypt(payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// send writes payload as one frame. A payload too large for a frame fails
// before anything is written, so only that message fails and the link
// stays up; a failed write may have left a partial frame, so it closes the
// link.
func (l *Link) send(payload []byte) error {
	l.sendMu.Lock()
	defer l.sendMu.Unlock()
	frame, err := wire.FrameBytes(l.crypt.Encrypt(payload))
	if err != nil {
		return err
	}
	if err := l.conn.SetWriteDeadline(time.Now().Add(linkWriteTimeout)); err != nil {
		return err
	}
	if _, err := l.conn.Write(frame); err != nil {
		_ = l.conn.Close()
		return err
	}
	return nil
}

func firstByte(payload []byte) byte {
	if len(payload) == 0 {
		return 0
	}
	return payload[0]
}

// SendPlayerAuthRequest asks the login server to validate req's session
// keys for a client entering this game server.
func (l *Link) SendPlayerAuthRequest(req link.PlayerAuthRequest) error {
	return l.send(link.EncodePlayerAuthRequest(req))
}

// SendPlayerLogout reports that account just logged out of this game
// server.
func (l *Link) SendPlayerLogout(account string) error {
	l.setAdmitted(account, false)
	return l.send(link.EncodePlayerLogout(account))
}

// maxLinkPayload is the longest payload whose encrypted body (checksum
// appended, padded to whole Blowfish blocks) still fits one frame.
const maxLinkPayload = (wire.MaxFrameLength-wire.FrameHeaderSize)/crypt.BlockSize*crypt.BlockSize - linkChecksumSize

// linkChecksumSize is the checksum the link cipher appends to each payload.
const linkChecksumSize = 4

// SendPlayerInGame reports accounts that just entered the game on this
// server, in order, over as many messages as one frame each needs: a
// roster too large for one frame goes whole as several.
func (l *Link) SendPlayerInGame(accounts []string) error {
	batches, err := link.EncodePlayerInGameBatches(accounts, maxLinkPayload)
	if err != nil {
		return err
	}
	for _, payload := range batches {
		if err := l.send(payload); err != nil {
			return err
		}
	}
	return nil
}

// SendAccessLevelChange asks the login server to change account's access
// level.
func (l *Link) SendAccessLevelChange(account string, level int32) error {
	return l.send(link.EncodeChangeAccessLevel(link.ChangeAccessLevel{Level: level, Account: account}))
}

// Admit records that the login server's approval of account's session keys
// on this link reached the client that asked for it. An approval no client
// takes is not recorded: nothing reports such an account logged out, and the
// login server may since have admitted it elsewhere.
func (l *Link) Admit(account string) {
	l.setAdmitted(account, true)
}

// Admitted reports whether account was admitted on this link and the login
// server has not been told it logged out since. The login server lets this
// server change the access level of such an account; for any other it does
// so only if it trusts this server. A new link admits no one.
func (l *Link) Admitted(account string) bool {
	l.admittedMu.Lock()
	defer l.admittedMu.Unlock()
	_, ok := l.admitted[strings.ToLower(account)]
	return ok
}

func (l *Link) setAdmitted(account string, admitted bool) {
	account = strings.ToLower(account)
	l.admittedMu.Lock()
	defer l.admittedMu.Unlock()
	if !admitted {
		delete(l.admitted, account)
		return
	}
	if l.admitted == nil {
		l.admitted = make(map[string]struct{})
	}
	l.admitted[account] = struct{}{}
}

// SendServerStatus pushes updated status attributes about this game
// server; status's nil fields leave that attribute unchanged.
func (l *Link) SendServerStatus(status link.ServerStatus) error {
	return l.send(link.EncodeServerStatus(status))
}

// Done returns a channel that is closed once the link's read loop has
// ended, whether from the connection closing or a fatal protocol error.
func (l *Link) Done() <-chan struct{} {
	return l.done
}

// Close closes the underlying connection, ending the link's read loop.
func (l *Link) Close() error {
	return l.conn.Close()
}

// Maintain keeps this game server linked to the login server at address for
// as long as ctx is not canceled: it dials and performs the handshake with
// the registration auth returns at that moment, passes the established
// Link to onLink, then blocks until the link ends and dials again
// after retryDelay. A failed dial or handshake is
// logged and retried the same way. onLink may be nil.
func Maintain(ctx context.Context, address string, auth func() Auth, handlers Handlers, retryDelay time.Duration, onLink func(*Link), log zerolog.Logger) {
	maintain(ctx, address, auth, handlers, retryDelay, time.After, onLink, log)
}

// maintain is Maintain waiting out retryDelay on the channel after returns.
func maintain(ctx context.Context, address string, auth func() Auth, handlers Handlers, retryDelay time.Duration, after func(time.Duration) <-chan time.Time, onLink func(*Link), log zerolog.Logger) {
	for ctx.Err() == nil {
		l, err := Dial(ctx, address, auth(), handlers, log)
		if err != nil {
			log.Error().Err(err).Msg("login link")
		} else {
			if onLink != nil {
				onLink(l)
			}
			select {
			case <-ctx.Done():
				l.Close()
				<-l.Done()
			case <-l.Done():
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-after(retryDelay):
		}
	}
}
