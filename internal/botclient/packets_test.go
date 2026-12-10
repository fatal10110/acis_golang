package botclient

import (
	"crypto/rsa"
	"reflect"
	"testing"
	"time"

	loginclient "github.com/fatal10110/acis_golang/internal/loginserver/network/clientpackets"
	loginserver "github.com/fatal10110/acis_golang/internal/loginserver/network/serverpackets"
	commoncrypt "github.com/fatal10110/acis_golang/shared/crypt"
	logincrypt "github.com/fatal10110/acis_golang/shared/login/crypt"
)

// Every login packet the bot encodes is read back through the server's own
// decoder. Its game packets are encoded by shared/network/clientpackets, which
// tests them.

func TestLoginEncodersRoundTrip(t *testing.T) {
	gg, err := loginclient.DecodeAuthGameGuard(encodeAuthGameGuard(0x5a5a5a5a))
	if err != nil || gg != (loginclient.AuthGameGuard{SessionID: 0x5a5a5a5a}) {
		t.Fatalf("AuthGameGuard = %+v, %v", gg, err)
	}
	list, err := loginclient.DecodeRequestServerList(encodeRequestServerList(7, -9))
	if err != nil || list != (loginclient.RequestServerList{SessionKey1: 7, SessionKey2: -9}) {
		t.Fatalf("RequestServerList = %+v, %v", list, err)
	}
	sl, err := loginclient.DecodeRequestServerLogin(encodeRequestServerLogin(7, -9, 3))
	if err != nil || sl != (loginclient.RequestServerLogin{SessionKey1: 7, SessionKey2: -9, ServerID: 3}) {
		t.Fatalf("RequestServerLogin = %+v, %v", sl, err)
	}

	pair, err := commoncrypt.NewLoginKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	auth, err := loginclient.DecodeRequestAuthLogin(encodeRequestAuthLogin(&pair.Private.PublicKey, "bot12345678901", "pass456789012345"), pair.Private)
	if err != nil || auth != (loginclient.RequestAuthLogin{Username: "bot12345678901", Password: "pass456789012345"}) {
		t.Fatalf("RequestAuthLogin = %+v, %v", auth, err)
	}
}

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
	init, err := decodeInit(server.Encrypt(loginserver.EncodeInit(0x1234, pair.ScrambledModulus, key)))
	if err != nil {
		t.Fatal(err)
	}
	want := initPacket{sessionID: 0x1234, publicKey: &rsa.PublicKey{N: pair.Private.N, E: pair.Private.E}, blowfishKey: key}
	if !reflect.DeepEqual(init, want) {
		t.Fatalf("Init = %+v, want %+v", init, want)
	}

	if k1, k2 := decodeLoginOk(loginserver.EncodeLoginOk(11, -22)); k1 != 11 || k2 != -22 {
		t.Fatalf("LoginOk keys = %d, %d", k1, k2)
	}
	if k1, k2 := decodePlayOk(loginserver.EncodePlayOk(33, -44)); k1 != 33 || k2 != -44 {
		t.Fatalf("PlayOk keys = %d, %d", k1, k2)
	}
	servers, err := decodeServerList(loginserver.EncodeServerList(1, []loginserver.ServerEntry{
		{ID: 1, IP: [4]byte{127, 0, 0, 1}, Port: 7777, Online: true, MaxPlayers: 300},
		{ID: 2, IP: [4]byte{10, 0, 0, 2}, Port: 7778},
	}))
	wantServers := []ServerEntry{{ID: 1, Addr: "127.0.0.1:7777", Online: true}, {ID: 2, Addr: "10.0.0.2:7778"}}
	if err != nil || !reflect.DeepEqual(servers, wantServers) {
		t.Fatalf("ServerList = %+v, %v", servers, err)
	}

	var le *LoginError
	if err := expectLoginReply(loginserver.EncodePlayFail(loginserver.PlayFailReason(3)), loginserver.OpcodePlayOk, "PlayOk"); !asLoginError(err, &le) || le.Packet != "PlayFail" || le.Reason != 3 {
		t.Fatalf("PlayFail reply = %v", err)
	}
	if err := expectLoginReply(loginserver.EncodeLoginFail(loginserver.LoginFailReason(2)), loginserver.OpcodeLoginOk, "LoginOk"); !asLoginError(err, &le) || le.Packet != "LoginFail" || le.Reason != 2 {
		t.Fatalf("LoginFail reply = %v", err)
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
