package clientpackets

import (
	"crypto/rsa"
	"testing"

	"github.com/fatal10110/acis_golang/shared/wire"
)

func roundTrip[T comparable](t *testing.T, want T, encode func(*wire.Writer, T), decode func([]byte) (T, error)) {
	t.Helper()
	var w wire.Writer
	encode(&w, want)
	if got, err := decode(w.Bytes()); err != nil || got != want {
		t.Errorf("decode(encode(%+v)) = %+v, %v", want, got, err)
	}
}

func TestLoginClientPacketRoundTrips(t *testing.T) {
	roundTrip(t, AuthGameGuard{SessionID: -1, Data1: 1, Data2: -2, Data3: 3, Data4: -4}, EncodeAuthGameGuard, DecodeAuthGameGuard)
	roundTrip(t, RequestServerList{SessionKey1: 7, SessionKey2: -9}, EncodeRequestServerList, DecodeRequestServerList)
	roundTrip(t, RequestServerLogin{SessionKey1: 7, SessionKey2: -9, ServerID: 200}, EncodeRequestServerLogin, DecodeRequestServerLogin)

	key := newFuzzKey(t)
	encodeAuth := func(w *wire.Writer, v RequestAuthLogin) {
		EncodeRequestAuthLogin(w, v, &key.PublicKey)
	}
	decodeAuth := func(p []byte) (RequestAuthLogin, error) { return DecodeRequestAuthLogin(p, key) }
	roundTrip(t, RequestAuthLogin{Username: "Bot45678901234", Password: "Pass567890123456"}, encodeAuth, decodeAuth)
	roundTrip(t, RequestAuthLogin{}, encodeAuth, decodeAuth)
}

func TestEncodeRequestAuthLoginCutsLongCredentials(t *testing.T) {
	key := newFuzzKey(t)
	var w wire.Writer
	EncodeRequestAuthLogin(&w, RequestAuthLogin{Username: "123456789012345", Password: "12345678901234567"}, &rsa.PublicKey{N: key.N, E: key.E})
	want := RequestAuthLogin{Username: "12345678901234", Password: "1234567890123456"}
	if got, err := DecodeRequestAuthLogin(w.Bytes(), key); err != nil || got != want {
		t.Fatalf("DecodeRequestAuthLogin = %+v, %v; want %+v", got, err, want)
	}
}
