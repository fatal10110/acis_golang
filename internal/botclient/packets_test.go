package botclient

import (
	"bytes"
	"testing"
	"time"

	commoncrypt "github.com/fatal10110/acis_golang/shared/crypt"
	logincrypt "github.com/fatal10110/acis_golang/shared/login/crypt"
	loginserver "github.com/fatal10110/acis_golang/shared/login/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The bot's login packets are the shared layouts, which test both directions.
// What is checked here is its own handling of what the server's crypt sends.
// Its game packets are encoded by shared/network/clientpackets, which tests
// them.

func TestLoginRepliesDecode(t *testing.T) {
	pair, err := commoncrypt.NewLoginKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	key := []byte("fedcba9876543210")
	server, err := logincrypt.NewLoginCrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	var w wire.Writer
	loginserver.EncodeInit(&w, loginserver.Init{SessionID: 0x1234, ScrambledModulus: pair.ScrambledModulus, BlowfishKey: key})
	init, pub, err := decodeInit(server.Encrypt(w.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if init.SessionID != 0x1234 || !bytes.Equal(init.BlowfishKey, key) || !pub.Equal(&pair.Private.PublicKey) {
		t.Fatalf("Init = %+v, key %v", init, pub)
	}

	client, err := logincrypt.NewClientLoginCrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	// received is what the bot reads off the wire for one server payload.
	received := func(encode func(*wire.Writer)) []byte {
		t.Helper()
		var w wire.Writer
		encode(&w)
		frame := server.Encrypt(w.Bytes())
		if err := client.Decrypt(frame); err != nil {
			t.Fatal(err)
		}
		body, err := loginserver.Unpad(frame)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}

	var le *LoginError
	reply := received(func(w *wire.Writer) {
		loginserver.EncodePlayFail(w, loginserver.PlayFail{Reason: loginserver.PlayFailReason3})
	})
	if err := expectLoginReply(reply, loginserver.OpcodePlayOk, "PlayOk"); !asLoginError(err, &le) || le.Packet != "PlayFail" || le.Reason != 3 {
		t.Fatalf("PlayFail reply = %v", err)
	}
	reply = received(func(w *wire.Writer) {
		loginserver.EncodeLoginFail(w, loginserver.LoginFail{Reason: loginserver.LoginFailPasswordWrong})
	})
	if err := expectLoginReply(reply, loginserver.OpcodeLoginOk, "LoginOk"); !asLoginError(err, &le) || le.Packet != "LoginFail" || le.Reason != 2 {
		t.Fatalf("LoginFail reply = %v", err)
	}
	reply = received(func(w *wire.Writer) {
		loginserver.EncodeAccountKicked(w, loginserver.AccountKicked{Reason: loginserver.AccountKickedPermanentlyBanned})
	})
	if err := expectLoginReply(reply, loginserver.OpcodeLoginOk, "LoginOk"); !asLoginError(err, &le) || le.Packet != "AccountKicked" || le.Reason != 0x20 {
		t.Fatalf("AccountKicked reply = %v", err)
	}
}

func asLoginError(err error, out **LoginError) bool {
	le, ok := err.(*LoginError)
	*out = le
	return ok
}

func TestSummarizeNearestRank(t *testing.T) {
	var ds []time.Duration
	for i := 100; i >= 1; i-- {
		ds = append(ds, time.Duration(i)*time.Millisecond)
	}
	got := summarize(ds)
	if got != (Latency{Count: 100, P50ms: 50, P99ms: 99, Maxms: 100}) {
		t.Fatalf("summarize = %+v", got)
	}
	if summarize(nil) != (Latency{}) {
		t.Fatal("summarize(nil) is not zero")
	}
}

func TestConfigValidate(t *testing.T) {
	ok := DefaultConfig()
	if err := ok.Validate(); err != nil {
		t.Fatalf("default config: %v", err)
	}
	for name, mutate := range map[string]func(*Config){
		"long account":  func(c *Config) { c.Prefix = "abcdefghijklm"; c.Bots = 11 },
		"upper prefix":  func(c *Config) { c.Prefix = "Bot" },
		"no budget":     func(c *Config) { c.Duration, c.Actions = 0, 0 },
		"long password": func(c *Config) { c.Password = "12345678901234567" },
		"no bots":       func(c *Config) { c.Bots = 0 },
		"past duration": func(c *Config) { c.Duration, c.Actions = -time.Second, 0 },
		"minus actions": func(c *Config) { c.Actions = -1 },
	} {
		c := DefaultConfig()
		mutate(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: Validate accepted %+v", name, c)
		}
	}
}
