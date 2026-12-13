package serverpackets

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// summonDlg is a dialog with both parameter types a sender writes and both
// trailing values.
var summonDlg = ConfirmDlg{
	ID: wireconst.ConfirmDlgSummonFriendRequest,
	Params: []SystemMessageParam{
		{Type: wireconst.SystemMessageParamText, Text: "Fighter"},
		{Type: wireconst.SystemMessageParamZoneName, X: math.MaxInt32, Y: math.MinInt32, Z: -3730},
	},
	Time: 30000, RequesterID: 268435456,
}

func init() {
	// The trailing values are not counted, so a dialog with parameters cut
	// between them is a dialog with fewer of them.
	openEnded["ConfirmDlg"] = true

	timeOnly := summonDlg
	timeOnly.RequesterID = 0
	negative := summonDlg
	negative.Time, negative.RequesterID = -5, -1
	roundTrips = append(roundTrips,
		trip("ConfirmDlg", summonDlg, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", timeOnly, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", negative, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", ConfirmDlg{ID: wireconst.ConfirmDlgResurrectionRequest, Params: []SystemMessageParam{{Type: wireconst.SystemMessageParamText, Text: "Healer"}}}, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", ConfirmDlg{ID: wireconst.ConfirmDlgEngageRequest, Params: []SystemMessageParam{{Type: wireconst.SystemMessageParamText}}}, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", ConfirmDlg{ID: wireconst.ConfirmDlgOpenGate}, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", ConfirmDlg{ID: wireconst.ConfirmDlgCloseGate, Time: 30000, RequesterID: 5}, EncodeConfirmDlg, DecodeConfirmDlg),
		trip("ConfirmDlg", ConfirmDlg{ID: wireconst.ConfirmDlgCloseGate, RequesterID: 5}, EncodeConfirmDlg, DecodeConfirmDlg),
	)
}

// A dialog with parameters leaves out a zero countdown and requester id and
// does not say which one it carries, so a lone trailing value is the
// countdown: a requester id sent alone comes back as one, from the same bytes.
func TestConfirmDlgLoneTrailingValueIsTheCountdown(t *testing.T) {
	sent := summonDlg
	sent.Time = 0
	payload := encoded(EncodeConfirmDlg, sent)

	got, err := DecodeConfirmDlg(payload)
	if err != nil {
		t.Fatal(err)
	}
	want := summonDlg
	want.Time, want.RequesterID = summonDlg.RequesterID, 0
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded %+v, want %+v", got, want)
	}
	if again := encoded(EncodeConfirmDlg, got); !bytes.Equal(again, payload) {
		t.Fatalf("re-encodes to % x, want % x", again, payload)
	}
}

func TestConfirmDlgRefusesWhatNoEncoderWrites(t *testing.T) {
	bare := summonDlg
	bare.Time, bare.RequesterID = 0, 0
	withParams := encoded(EncodeConfirmDlg, bare)
	gate := encoded(EncodeConfirmDlg, ConfirmDlg{ID: wireconst.ConfirmDlgOpenGate})

	add := func(payload []byte, tail ...byte) []byte { return append(bytes.Clone(payload), tail...) }
	set := func(payload []byte, offset int, value ...byte) []byte {
		out := bytes.Clone(payload)
		copy(out[offset:], value)
		return out
	}
	// head is the opcode, message id and a parameter count of one.
	head := []byte{0xed, 0xe6, 0x05, 0, 0, 1, 0, 0, 0}
	for _, tc := range []struct {
		name    string
		payload []byte
	}{
		{"lone trailing zero", add(withParams, 0, 0, 0, 0)},
		{"zero countdown before a requester id", add(withParams, 0, 0, 0, 0, 1, 0, 0, 0)},
		{"zero requester id after a countdown", add(withParams, 1, 0, 0, 0, 0, 0, 0, 0)},
		{"three trailing values", add(withParams, 1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0)},
		{"number parameter", add(head, 1, 0, 0, 0, 7, 0, 0, 0)},
		{"item-name parameter", add(head, 3, 0, 0, 0, 57, 0, 0, 0)},
		{"skill-name parameter", add(head, 4, 0, 0, 0, 3, 0, 0, 0, 1, 0, 0, 0)},
		{"gate with one trailing value", gate[:len(gate)-4]},
		{"gate with a third trailing value", add(gate, 1, 0, 0, 0)},
		{"negative count", set(gate, 5, 0xff, 0xff, 0xff, 0xff)},
		{"huge count", set(gate, 5, 0xff, 0xff, 0xff, 0x7f)},
	} {
		if got, err := DecodeConfirmDlg(tc.payload); err == nil {
			t.Errorf("%s: % x decoded to %+v", tc.name, tc.payload, got)
		}
	}
}
