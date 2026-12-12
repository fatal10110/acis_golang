package botclient

import (
	"context"
	"crypto/rsa"
	"fmt"
	"net"
	"strconv"
	"time"

	commoncrypt "github.com/fatal10110/acis_golang/shared/crypt"
	loginclient "github.com/fatal10110/acis_golang/shared/login/clientpackets"
	logincrypt "github.com/fatal10110/acis_golang/shared/login/crypt"
	loginserver "github.com/fatal10110/acis_golang/shared/login/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// SessionKeys are the login and play key pairs the login server hands out;
// the game server checks them against the login server on AuthLogin.
type SessionKeys struct {
	LoginKey1, LoginKey2 int32
	PlayKey1, PlayKey2   int32
}

// LoginResult is what a completed login-server session yields.
type LoginResult struct {
	Keys SessionKeys
	// GameAddr is the address the chosen server advertised.
	GameAddr string
	// Connected is when the TCP connection and Init completed.
	Connected time.Time
}

// LoginError reports a login-server rejection: the reply opcode and its reason.
type LoginError struct {
	Packet string
	Reason int32
}

func (e *LoginError) Error() string {
	return fmt.Sprintf("login server replied %s (reason %d)", e.Packet, e.Reason)
}

// loginConn is the client side of one login-server connection.
type loginConn struct {
	conn    net.Conn
	frames  *wire.FrameReader
	crypt   *logincrypt.LoginCrypt
	timeout time.Duration
}

func (c *loginConn) send(payload []byte) error {
	if err := c.conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
		return err
	}
	return wire.WriteFrame(c.conn, c.crypt.Encrypt(payload))
}

func (c *loginConn) read() ([]byte, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
		return nil, err
	}
	payload, err := c.frames.ReadFrame()
	if err != nil {
		return nil, err
	}
	if err := c.crypt.Decrypt(payload); err != nil {
		return nil, err
	}
	return loginserver.Unpad(payload)
}

// Login runs one login-server session for account: Init, GameGuard,
// credentials, the server list and server selection. With no ServerList
// entry for serverID it fails. Each read and write waits at most timeout.
func Login(ctx context.Context, addr, account, password string, serverID byte, timeout time.Duration) (LoginResult, error) {
	var res LoginResult
	conn, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return res, fmt.Errorf("dial login server: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()

	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return res, err
	}
	frames := wire.NewFrameReader(conn)
	first, err := frames.ReadFrame()
	if err != nil {
		return res, fmt.Errorf("read Init: %w", err)
	}
	init, pub, err := decodeInit(first)
	if err != nil {
		return res, err
	}
	cr, err := logincrypt.NewClientLoginCrypt(init.BlowfishKey)
	if err != nil {
		return res, err
	}
	res.Connected = time.Now()
	c := &loginConn{conn: conn, frames: frames, crypt: cr, timeout: timeout}

	if err := c.send(payload(loginclient.EncodeAuthGameGuard, loginclient.AuthGameGuard{SessionID: init.SessionID})); err != nil {
		return res, fmt.Errorf("send AuthGameGuard: %w", err)
	}
	reply, err := c.read()
	if err != nil {
		return res, fmt.Errorf("read GGAuth: %w", err)
	}
	if err := expectLoginReply(reply, opcode.LoginServerGGAuth, "GGAuth"); err != nil {
		return res, err
	}

	var auth wire.Writer
	loginclient.EncodeRequestAuthLogin(&auth, loginclient.RequestAuthLogin{Username: account, Password: password}, pub)
	if err := c.send(auth.Bytes()); err != nil {
		return res, fmt.Errorf("send RequestAuthLogin: %w", err)
	}
	if reply, err = c.read(); err != nil {
		return res, fmt.Errorf("read login reply: %w", err)
	}
	// With ShowLicence off the server answers the credentials with the
	// ServerList itself and does not check the session keys afterwards.
	if reply[0] == opcode.LoginServerLoginOk {
		ok, err := loginserver.DecodeLoginOk(reply)
		if err != nil {
			return res, err
		}
		res.Keys.LoginKey1, res.Keys.LoginKey2 = ok.SessionKey1, ok.SessionKey2
		list := loginclient.RequestServerList{SessionKey1: ok.SessionKey1, SessionKey2: ok.SessionKey2}
		if err := c.send(payload(loginclient.EncodeRequestServerList, list)); err != nil {
			return res, fmt.Errorf("send RequestServerList: %w", err)
		}
		if reply, err = c.read(); err != nil {
			return res, fmt.Errorf("read ServerList: %w", err)
		}
	}
	if err := expectLoginReply(reply, opcode.LoginServerServerList, "ServerList"); err != nil {
		return res, err
	}
	servers, err := loginserver.DecodeServerList(reply)
	if err != nil {
		return res, err
	}
	for _, s := range servers.Servers {
		if s.ID == serverID {
			res.GameAddr = net.JoinHostPort(net.IP(s.IP[:]).String(), strconv.Itoa(int(s.Port)))
		}
	}
	if res.GameAddr == "" {
		return res, fmt.Errorf("server %d is not in the ServerList", serverID)
	}

	choice := loginclient.RequestServerLogin{SessionKey1: res.Keys.LoginKey1, SessionKey2: res.Keys.LoginKey2, ServerID: serverID}
	if err := c.send(payload(loginclient.EncodeRequestServerLogin, choice)); err != nil {
		return res, fmt.Errorf("send RequestServerLogin: %w", err)
	}
	if reply, err = c.read(); err != nil {
		return res, fmt.Errorf("read PlayOk: %w", err)
	}
	if err := expectLoginReply(reply, opcode.LoginServerPlayOk, "PlayOk"); err != nil {
		return res, err
	}
	play, err := loginserver.DecodePlayOk(reply)
	if err != nil {
		return res, err
	}
	res.Keys.PlayKey1, res.Keys.PlayKey2 = play.SessionKey1, play.SessionKey2
	return res, nil
}

// expectLoginReply maps a LoginFail, PlayFail or unexpected reply to an error.
func expectLoginReply(reply []byte, want byte, name string) error {
	switch reply[0] {
	case want:
		return nil
	case opcode.LoginServerLoginFail:
		fail, err := loginserver.DecodeLoginFail(reply)
		if err != nil {
			return err
		}
		return &LoginError{Packet: "LoginFail", Reason: int32(fail.Reason)}
	case opcode.LoginServerPlayFail:
		fail, err := loginserver.DecodePlayFail(reply)
		if err != nil {
			return err
		}
		return &LoginError{Packet: "PlayFail", Reason: int32(fail.Reason)}
	case opcode.LoginServerAccountKicked:
		kicked, err := loginserver.DecodeAccountKicked(reply)
		if err != nil {
			return err
		}
		return &LoginError{Packet: "AccountKicked", Reason: int32(kicked.Reason)}
	}
	return fmt.Errorf("login reply opcode %#x, want %s (%#x)", reply[0], name, want)
}

// decodeInit decrypts the first login packet in place and reads it, with the
// public key its modulus holds.
func decodeInit(frame []byte) (loginserver.Init, *rsa.PublicKey, error) {
	var p loginserver.Init
	if err := logincrypt.DecryptFirst(frame); err != nil {
		return p, nil, err
	}
	body, err := loginserver.Unpad(frame)
	if err != nil {
		return p, nil, err
	}
	if p, err = loginserver.DecodeInit(body); err != nil {
		return p, nil, fmt.Errorf("first login packet is not Init: %w", err)
	}
	pub, err := commoncrypt.UnscrambleModulus(p.ScrambledModulus)
	return p, pub, err
}
