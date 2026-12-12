package botclient

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	gamecipher "github.com/fatal10110/acis_golang/shared/cipher"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Counters are packet totals shared by every connection of a swarm.
type Counters struct {
	Sent, Received atomic.Int64
}

// GameConn is the client side of one game-server connection. One goroutine
// may Send while another reads: the cipher keeps separate inbound and
// outbound keys, and both are armed before Dial returns.
type GameConn struct {
	conn     net.Conn
	frames   *wire.FrameReader
	cipher   *gamecipher.Cipher // nil when the server left crypt off
	timeout  time.Duration
	counters *Counters
}

// DialGame connects to a game server and completes the cleartext
// ProtocolVersion/VersionCheck exchange that arms the connection's cipher.
// Each later Send waits at most timeout; counters may be nil.
func DialGame(ctx context.Context, addr string, revision int32, timeout time.Duration, counters *Counters) (*GameConn, error) {
	if counters == nil {
		counters = &Counters{}
	}
	conn, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial game server: %w", err)
	}
	g := &GameConn{conn: conn, frames: wire.NewFrameReader(conn), timeout: timeout, counters: counters}
	if err := g.handshake(revision); err != nil {
		conn.Close()
		return nil, err
	}
	return g, nil
}

func (g *GameConn) handshake(revision int32) error {
	if err := g.Send(payload(clientpackets.EncodeProtocolVersion, clientpackets.ProtocolVersion{Revision: revision})); err != nil {
		return fmt.Errorf("send ProtocolVersion: %w", err)
	}
	raw, err := g.Read(time.Now().Add(g.timeout))
	if err != nil {
		return fmt.Errorf("read VersionCheck: %w", err)
	}
	key, enabled, err := readVersionCheck(raw)
	if err != nil {
		return err
	}
	if enabled {
		c, err := gamecipher.NewCipher(key)
		if err != nil {
			return err
		}
		c.Encrypt(nil) // arms both directions: VersionCheck itself was cleartext
		g.cipher = c
	}
	return nil
}

// Send encrypts a copy of payload and writes it as one frame.
func (g *GameConn) Send(payload []byte) error {
	buf := append([]byte(nil), payload...)
	if g.cipher != nil {
		g.cipher.Encrypt(buf)
	}
	if err := g.conn.SetWriteDeadline(time.Now().Add(g.timeout)); err != nil {
		return err
	}
	if err := wire.WriteFrame(g.conn, buf); err != nil {
		return err
	}
	g.counters.Sent.Add(1)
	return nil
}

// Read waits until deadline (zero: forever) for one frame and returns it
// decrypted.
func (g *GameConn) Read(deadline time.Time) ([]byte, error) {
	if err := g.conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	payload, err := g.frames.ReadFrame()
	if err != nil {
		return nil, err
	}
	if g.cipher != nil {
		g.cipher.Decrypt(payload)
	}
	if len(payload) == 0 {
		return nil, errors.New("empty game frame")
	}
	g.counters.Received.Add(1)
	return payload, nil
}

// Close closes the connection; a blocked Read returns.
func (g *GameConn) Close() error { return g.conn.Close() }

// Self is the bot's own character as the EnterWorld burst described it.
type Self struct {
	ObjectID int32
	X, Y, Z  int32
	Heading  int32
	// Burst holds copies of the EnterWorld frames that preceded UserInfo
	// (objects already in sight among them), in arrival order.
	Burst [][]byte
}

// GameStartError reports a game-server rejection before the world was entered.
type GameStartError struct {
	Packet string
	Reason int32
}

func (e *GameStartError) Error() string {
	return fmt.Sprintf("game server replied %s (reason %d)", e.Packet, e.Reason)
}

// EnterGame authenticates account with the keys its login session issued,
// selects the first character (creating charName when the account has none)
// and enters the world. ctx ending fails the entry at once. It returns once the
// burst's UserInfo arrives, with the burst frames before it; the rest of the
// burst is left unread.
func EnterGame(ctx context.Context, g *GameConn, account string, keys SessionKeys, charName string) (Self, error) {
	stop := context.AfterFunc(ctx, func() { _ = g.conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	auth := clientpackets.AuthLogin{
		LoginName: account,
		PlayKey1:  keys.PlayKey1,
		PlayKey2:  keys.PlayKey2,
		LoginKey1: keys.LoginKey1,
		LoginKey2: keys.LoginKey2,
	}
	if err := g.Send(payload(clientpackets.EncodeAuthLogin, auth)); err != nil {
		return Self{}, fmt.Errorf("send AuthLogin: %w", err)
	}
	reply, err := g.readUntil(opcode.GameServerCharSelectInfo, opcode.GameServerAuthLoginFail)
	if err != nil {
		return Self{}, fmt.Errorf("read CharSelectInfo: %w", err)
	}
	if reply[0] == opcode.GameServerAuthLoginFail {
		fail, err := serverpackets.DecodeAuthLoginFail(reply)
		if err != nil {
			return Self{}, err
		}
		return Self{}, &GameStartError{Packet: "AuthLoginFail", Reason: int32(fail.Reason)}
	}
	list, err := serverpackets.DecodeCharSelectInfo(reply)
	if err != nil {
		return Self{}, err
	}
	if len(list.Characters) == 0 {
		// A human fighter: race, sex and class 0.
		create := clientpackets.RequestCharacterCreate{Name: charName, HairStyle: 1}
		if err := g.Send(payload(clientpackets.EncodeRequestCharacterCreate, create)); err != nil {
			return Self{}, fmt.Errorf("send RequestCharacterCreate: %w", err)
		}
		reply, err := g.readUntil(opcode.GameServerCharCreateOk, opcode.GameServerCharCreateFail)
		if err != nil {
			return Self{}, fmt.Errorf("read CharCreateOk: %w", err)
		}
		if reply[0] == opcode.GameServerCharCreateFail {
			fail, err := serverpackets.DecodeCharCreateFail(reply)
			if err != nil {
				return Self{}, err
			}
			return Self{}, &GameStartError{Packet: "CharCreateFail", Reason: int32(fail.Reason)}
		}
		if _, err := g.readUntil(opcode.GameServerCharSelectInfo); err != nil {
			return Self{}, fmt.Errorf("read CharSelectInfo after create: %w", err)
		}
	}

	if err := g.Send(payload(clientpackets.EncodeRequestGameStart, clientpackets.RequestGameStart{Slot: 0})); err != nil {
		return Self{}, fmt.Errorf("send RequestGameStart: %w", err)
	}
	if _, err := g.readUntil(opcode.GameServerCharSelected); err != nil {
		return Self{}, fmt.Errorf("read CharSelected: %w", err)
	}
	if err := g.Send(opcodeOnly(clientpackets.EncodeEnterWorld)); err != nil {
		return Self{}, fmt.Errorf("send EnterWorld: %w", err)
	}
	var burst [][]byte
	deadline := time.Now().Add(g.timeout)
	for {
		raw, err := g.Read(deadline)
		if err != nil {
			return Self{}, fmt.Errorf("read UserInfo: %w", err)
		}
		switch raw[0] {
		case opcode.GameServerUserInfo:
			u, err := serverpackets.DecodeUserInfo(raw)
			if err != nil {
				return Self{}, fmt.Errorf("read UserInfo: %w", err)
			}
			return Self{ObjectID: u.ObjectID, X: int32(u.At.X), Y: int32(u.At.Y), Z: int32(u.At.Z), Heading: u.Heading, Burst: burst}, nil
		case opcode.GameServerServerClose:
			return Self{}, errServerClose
		}
		burst = append(burst, append([]byte(nil), raw...))
	}
}

// readUntil skips frames until one with any of opcodes arrives, all within
// one timeout budget.
func (g *GameConn) readUntil(opcodes ...byte) ([]byte, error) {
	deadline := time.Now().Add(g.timeout)
	for {
		reply, err := g.Read(deadline)
		if err != nil {
			return nil, err
		}
		for _, op := range opcodes {
			if reply[0] == op {
				return reply, nil
			}
		}
		if reply[0] == opcode.GameServerServerClose {
			return nil, errServerClose
		}
	}
}

var errServerClose = errors.New("server sent ServerClose")

// wait blocks for d or until ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
