package serverpackets

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/shared/crypt"
	logincrypt "github.com/fatal10110/acis_golang/shared/login/crypt"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// roundTrip is one value of a login server packet, to be encoded and decoded
// back.
type roundTrip struct {
	name    string
	want    any
	payload []byte
	decode  func([]byte) (any, error)
	// reencode decodes a payload and encodes what it read.
	reencode func([]byte) ([]byte, error)
}

func encoded[T any](encode func(*wire.Writer, T), v T) []byte {
	var w wire.Writer
	encode(&w, v)
	return w.Bytes()
}

func trip[T any](name string, v T, encode func(*wire.Writer, T), decode func([]byte) (T, error)) roundTrip {
	return roundTrip{
		name:    name,
		want:    v,
		payload: encoded(encode, v),
		decode:  func(p []byte) (any, error) { return decode(p) },
		reencode: func(p []byte) ([]byte, error) {
			got, err := decode(p)
			if err != nil {
				return nil, err
			}
			return encoded(encode, got), nil
		},
	}
}

// roundTrips holds a value of every packet, and each shape of the server list.
var roundTrips = []roundTrip{
	trip("Init", Init{SessionID: -5, ScrambledModulus: bytes.Repeat([]byte{0xa5}, modulusSize), BlowfishKey: bytes.Repeat([]byte{7}, blowfishKeySize)}, EncodeInit, DecodeInit),
	trip("GGAuth", GGAuth{Response: 0x11223344}, EncodeGGAuth, DecodeGGAuth),
	trip("LoginOk", LoginOk{SessionKey1: 11, SessionKey2: -22}, EncodeLoginOk, DecodeLoginOk),
	trip("LoginFail", LoginFail{Reason: LoginFailAccountInUse}, EncodeLoginFail, DecodeLoginFail),
	trip("ServerList", ServerList{LastServer: 2, Servers: []ServerEntry{
		{ID: 1, IP: [4]byte{127, 0, 0, 1}, Port: 7777, AgeLimit: 15, PvP: true, CurrentPlayers: 10, MaxPlayers: 300, Online: true, TestServer: true, ShowClock: true, ShowBrackets: true},
		{ID: 2, IP: [4]byte{10, 0, 0, 2}, Port: 7778, ShowClock: true},
	}}, EncodeServerList, DecodeServerList),
	trip("ServerList", ServerList{LastServer: 1}, EncodeServerList, DecodeServerList),
	trip("PlayOk", PlayOk{SessionKey1: 33, SessionKey2: -44}, EncodePlayOk, DecodePlayOk),
	trip("PlayFail", PlayFail{Reason: PlayFailTooManyPlayers}, EncodePlayFail, DecodePlayFail),
	trip("AccountKicked", AccountKicked{Reason: AccountKickedPermanentlyBanned}, EncodeAccountKicked, DecodeAccountKicked),
}

func TestLoginServerPacketRoundTrips(t *testing.T) {
	for _, rt := range roundTrips {
		got, err := rt.decode(rt.payload)
		if err != nil || !reflect.DeepEqual(got, rt.want) {
			t.Errorf("%s: decode(encode(%+v)) = %+v, %v", rt.name, rt.want, got, err)
		}
	}
}

func TestDecodersTakeExactlyOnePacket(t *testing.T) {
	for _, rt := range roundTrips {
		otherOpcode := bytes.Clone(rt.payload)
		otherOpcode[0] ^= 0x80
		for what, payload := range map[string][]byte{
			"a byte short":   rt.payload[:len(rt.payload)-1],
			"a byte more":    append(bytes.Clone(rt.payload), 0),
			"another opcode": otherOpcode,
			"empty":          nil,
		} {
			if got, err := rt.decode(payload); err == nil {
				t.Errorf("%s, %s: decoded %+v, want an error", rt.name, what, got)
			}
		}
	}
}

func TestDecodersRefuseValuesNoEncoderWrites(t *testing.T) {
	list := encoded(EncodeServerList, ServerList{Servers: []ServerEntry{{ID: 1}}})
	initPayload := roundTrips[0].payload
	loginOk := encoded(EncodeLoginOk, LoginOk{})
	ggAuth := encoded(EncodeGGAuth, GGAuth{})

	with := func(payload []byte, at int, value byte) []byte {
		p := bytes.Clone(payload)
		p[at] = value
		return p
	}
	for name, err := range map[string]error{
		"server list row count":      second(DecodeServerList(with(list, 1, 200))),
		"server list PvP flag":       second(DecodeServerList(with(list, serverListHeadSize+10, 2))),
		"server list type bits":      second(DecodeServerList(with(list, serverListHeadSize+16, 0x01))),
		"Init protocol revision":     second(DecodeInit(with(initPayload, 5, 0))),
		"Init GameGuard placeholder": second(DecodeInit(with(initPayload, 9+modulusSize, 1))),
		"Init last byte":             second(DecodeInit(with(initPayload, initSize-1, 1))),
		"LoginOk fixed field":        second(DecodeLoginOk(with(loginOk, 17, 0))),
		"LoginOk padding":            second(DecodeLoginOk(with(loginOk, loginOkSize-1, 1))),
		"GGAuth fixed field":         second(DecodeGGAuth(with(ggAuth, ggAuthSize-1, 1))),
	} {
		if err == nil {
			t.Errorf("%s: decoded, want an error", name)
		}
	}
}

func second[T any](_ T, err error) error { return err }

// TestUnpadCutsWhatTheLoginCryptSends runs every packet through the server's
// crypt and the client's, the way a client receives it.
func TestUnpadCutsWhatTheLoginCryptSends(t *testing.T) {
	key := []byte("0123456789abcdef")
	server, err := logincrypt.NewLoginCrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	client, err := logincrypt.NewClientLoginCrypt(key)
	if err != nil {
		t.Fatal(err)
	}

	first := server.Encrypt(roundTrips[0].payload)
	if err := logincrypt.DecryptFirst(first); err != nil {
		t.Fatal(err)
	}
	if got, err := Unpad(first); err != nil || !bytes.Equal(got, roundTrips[0].payload) {
		t.Errorf("Init: Unpad = % x, %v; want % x", got, err, roundTrips[0].payload)
	}

	for _, rt := range roundTrips[1:] {
		frame := server.Encrypt(rt.payload)
		if err := client.Decrypt(frame); err != nil {
			t.Fatalf("%s: %v", rt.name, err)
		}
		if got, err := Unpad(frame); err != nil || !bytes.Equal(got, rt.payload) {
			t.Errorf("%s: Unpad = % x, %v; want % x", rt.name, got, err, rt.payload)
		}
	}
}

func TestUnpadRefusesWhatTheCryptDoesNotSend(t *testing.T) {
	// LoginFail's 5 bytes and the checksum pad to 16.
	frame := make([]byte, 16)
	copy(frame, encoded(EncodeLoginFail, LoginFail{Reason: LoginFailSystemError}))
	if _, err := Unpad(frame); err != nil {
		t.Fatalf("Unpad: %v", err)
	}
	for name, f := range map[string][]byte{
		"empty":                    nil,
		"a block more":             append(bytes.Clone(frame), make([]byte, 8)...),
		"a block less":             frame[:8],
		"unknown opcode":           {0x7f, 0, 0, 0, 0, 0, 0, 0},
		"server list without head": {OpcodeServerList},
	} {
		if got, err := Unpad(f); err == nil {
			t.Errorf("%s: Unpad = % x, want an error", name, got)
		}
	}
}

// The crypt never writes its filler, so a server that reuses a send buffer
// leaves old bytes in it, and in the first packet's last word too.
func TestUnpadAcceptsAnyFiller(t *testing.T) {
	for name, payload := range map[string][]byte{
		"LoginFail": encoded(EncodeLoginFail, LoginFail{Reason: LoginFailSystemError}),
		"Init":      roundTrips[0].payload,
	} {
		reserved := checksumSize
		if payload[0] == OpcodeInit {
			reserved += xorKeySize
		}
		frame := bytes.Repeat([]byte{0xa5}, crypt.PaddedSize(len(payload)+reserved))
		copy(frame, payload)
		if got, err := Unpad(frame); err != nil || !bytes.Equal(got, payload) {
			t.Errorf("%s: Unpad = % x, %v; want % x", name, got, err, payload)
		}
	}
}
