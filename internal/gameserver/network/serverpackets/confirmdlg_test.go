package serverpackets

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestConfirmDlgFramesReadBack reads each dialog the server builds through
// the decoder a client runs.
func TestConfirmDlgFramesReadBack(t *testing.T) {
	text := func(s string) layout.SystemMessageParam {
		return layout.SystemMessageParam{Type: confirmDlgTypeText, Text: s}
	}
	for _, tc := range []struct {
		name  string
		frame wire.Frame
		want  layout.ConfirmDlg
	}{
		{"summon", FrameConfirmDlgSummonFriendRequest("Bo", 7, -1, 2, -3, 30*time.Second), layout.ConfirmDlg{
			ID:     ConfirmDlgSummonFriendRequest,
			Params: []layout.SystemMessageParam{text("Bo"), {Type: confirmDlgTypeZoneName, X: -1, Y: 2, Z: -3}},
			Time:   30000, RequesterID: 7,
		}},
		{"resurrection", FrameConfirmDlgResurrectionRequest("Healer"), layout.ConfirmDlg{
			ID: ConfirmDlgResurrectionRequest, Params: []layout.SystemMessageParam{text("Healer")},
		}},
		{"engage", FrameConfirmDlgEngageRequest("marry me?"), layout.ConfirmDlg{
			ID: ConfirmDlgEngageRequest, Params: []layout.SystemMessageParam{text("marry me?")},
		}},
		{"open gate", FrameConfirmDlgGate(true), layout.ConfirmDlg{ID: ConfirmDlgOpenGate}},
		{"close gate", FrameConfirmDlgGate(false), layout.ConfirmDlg{ID: ConfirmDlgCloseGate}},
	} {
		got, err := layout.DecodeConfirmDlg(framePayload(t, tc.frame))
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: decoded %+v, %v; want %+v", tc.name, got, err, tc.want)
		}
	}
}

// TestConfirmDlgRequesterOnlyIsReadAsCountdown pins the one golden that does
// not round-trip field for field (ConfirmDlg/summon/requester-only). The
// layout does not say which trailing value a lone one is, and it is read as
// the countdown: no sender writes a requester id without one. The bytes are
// still the ones read.
func TestConfirmDlgRequesterOnlyIsReadAsCountdown(t *testing.T) {
	payload := framePayload(t, FrameConfirmDlgSummonFriendRequest("Bo", 0x01020304, 1, 2, 3, 0))
	got, err := layout.DecodeConfirmDlg(payload)
	if err != nil {
		t.Fatal(err)
	}
	if got.Time != 0x01020304 || got.RequesterID != 0 {
		t.Fatalf("decoded countdown %#x and requester id %#x, want 0x01020304 and 0", got.Time, got.RequesterID)
	}
	var w wire.Writer
	layout.EncodeConfirmDlg(&w, got)
	if !bytes.Equal(w.Bytes(), payload) {
		t.Fatalf("re-encodes to % x, want % x", w.Bytes(), payload)
	}
}
