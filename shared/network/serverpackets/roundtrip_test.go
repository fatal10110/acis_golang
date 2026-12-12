package serverpackets

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// roundTrip is one packet value and the two directions of its layout.
type roundTrip struct {
	packet  string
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

func trip[T any](packet string, v T, encode func(*wire.Writer, T), decode func([]byte) (T, error)) roundTrip {
	return roundTrip{
		packet:  packet,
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

// bare is the round trip of a packet with nothing the sender chooses.
func bare(packet string, encode func(*wire.Writer), decode func([]byte) error) roundTrip {
	return trip(packet, struct{}{},
		func(w *wire.Writer, _ struct{}) { encode(w) },
		func(p []byte) (struct{}, error) { return struct{}{}, decode(p) })
}

var (
	here  = location.Location{X: -84318, Y: 244579, Z: -3730}
	there = location.Location{X: math.MaxInt32, Y: math.MinInt32, Z: 0}
)

var charSelectEntry = CharSelectEntry{
	Name: "Fighter", LoginName: "account", SessionID: -7, ClanID: 12,
	Sex: 1, Race: 2, BaseClassID: 3, ClassID: 4,
	X: -84318, Y: 244579, Z: -3730,
	CurHP: 80.5, CurMP: 30.25, MaxHP: 120, MaxMP: 60,
	SP: 500, Exp: 1 << 40, Level: 40,
	Karma: 5, PKKills: 6, PvPKills: 7,
	PaperdollObjectIDs:   [CharSelectPaperdollSlots]int32{0: 1, 7: 268435456, 14: 268435456, 16: 9},
	PaperdollTemplateIDs: [CharSelectPaperdollSlots]int32{0: 10, 7: 2369, 14: 2369, 16: 90},
	HairStyle:            1, HairColor: 2, Face: 3,
	DeleteTimerSeconds: -1, Active: true,
	EnchantLevel: 127, AugmentationID: 42,
}

var roundTrips = []roundTrip{
	trip("VersionCheck", VersionCheck{Key: [VersionCheckKeySize]byte{1, 2, 3, 4, 5, 6, 7, 8}, CipherEnabled: true}, EncodeVersionCheck, DecodeVersionCheck),
	trip("VersionCheck", VersionCheck{}, EncodeVersionCheck, DecodeVersionCheck),
	trip("AuthLoginFail", AuthLoginFail{Reason: wireconst.LoginFailSystemErrorTryLater}, EncodeAuthLoginFail, DecodeAuthLoginFail),
	bare("CharCreateOk", EncodeCharCreateOk, DecodeCharCreateOk),
	trip("CharCreateFail", CharCreateFail{Reason: wireconst.CharCreateFailReasonNameAlreadyExists}, EncodeCharCreateFail, DecodeCharCreateFail),
	trip("CharSelectInfo", CharSelectInfo{}, EncodeCharSelectInfo, DecodeCharSelectInfo),
	trip("CharSelectInfo", CharSelectInfo{Characters: []CharSelectEntry{charSelectEntry, {}}}, EncodeCharSelectInfo, DecodeCharSelectInfo),
	bare("ServerClose", EncodeServerClose, DecodeServerClose),
	bare("LeaveWorld", EncodeLeaveWorld, DecodeLeaveWorld),
	bare("ActionFailed", EncodeActionFailed, DecodeActionFailed),

	trip("Die", Die{ObjectID: 5}, EncodeDie, DecodeDie),
	trip("Die", Die{ObjectID: 5, Options: DieOptions{ClanHall: true, SiegeHQ: true, FixedRes: true}}, EncodeDie, DecodeDie),
	trip("Die", Die{ObjectID: 5, Options: DieOptions{Castle: true, Sweep: true}}, EncodeDie, DecodeDie),
	trip("Revive", Revive{ObjectID: -5}, EncodeRevive, DecodeRevive),
	trip("DeleteObject", DeleteObject{ObjectID: 5}, EncodeDeleteObject, DecodeDeleteObject),
	trip("DeleteObject", DeleteObject{ObjectID: 5, Seated: true}, EncodeDeleteObject, DecodeDeleteObject),

	trip("MoveToLocation", MoveToLocation{ObjectID: 5, Destination: there, Origin: here}, EncodeMoveToLocation, DecodeMoveToLocation),
	trip("MoveToPawn", MoveToPawn{ObjectID: 5, TargetID: 6, Distance: 40, Origin: here}, EncodeMoveToPawn, DecodeMoveToPawn),
	trip("StopMove", StopMove{ObjectID: 5, At: here, Heading: 65535}, EncodeStopMove, DecodeStopMove),
	trip("ValidateLocation", ValidateLocation{ObjectID: 5, At: here, Heading: 32768}, EncodeValidateLocation, DecodeValidateLocation),
	trip("TeleportToLocation", TeleportToLocation{ObjectID: 5, To: here}, EncodeTeleportToLocation, DecodeTeleportToLocation),
	trip("TeleportToLocation", TeleportToLocation{ObjectID: 5, To: here, Fast: true}, EncodeTeleportToLocation, DecodeTeleportToLocation),
	trip("ChangeMoveType", ChangeMoveType{ObjectID: 5, Running: true}, EncodeChangeMoveType, DecodeChangeMoveType),
	trip("ChangeMoveType", ChangeMoveType{ObjectID: 5, Swimming: true}, EncodeChangeMoveType, DecodeChangeMoveType),
	trip("ChangeWaitType", ChangeWaitType{ObjectID: 5, WaitType: wireconst.WaitFakeDeathStop, At: here}, EncodeChangeWaitType, DecodeChangeWaitType),

	trip("MyTargetSelected", MyTargetSelected{ObjectID: 5, Color: -12}, EncodeMyTargetSelected, DecodeMyTargetSelected),
	trip("TargetSelected", TargetSelected{ObjectID: 5, TargetID: 6, At: here}, EncodeTargetSelected, DecodeTargetSelected),
	trip("TargetUnselected", TargetUnselected{ObjectID: 5, At: here}, EncodeTargetUnselected, DecodeTargetUnselected),
	trip("StatusUpdate", StatusUpdate{ObjectID: 5}, EncodeStatusUpdate, DecodeStatusUpdate),
	trip("StatusUpdate", StatusUpdate{ObjectID: 5, Attributes: []StatusAttribute{
		{Type: wireconst.StatusCurrentHP, Value: 1200},
		{Type: wireconst.StatusKarma, Value: -1},
	}}, EncodeStatusUpdate, DecodeStatusUpdate),

	trip("AutoAttackStart", AutoAttackStart{ObjectID: 5}, EncodeAutoAttackStart, DecodeAutoAttackStart),
	trip("AutoAttackStop", AutoAttackStop{ObjectID: 5}, EncodeAutoAttackStop, DecodeAutoAttackStop),
	trip("MagicSkillUse", MagicSkillUse{
		Caster: SkillCastObject{ObjectID: 5, Location: here}, Target: SkillCastObject{ObjectID: 6, Location: there},
		SkillID: 1177, Level: 3, HitTime: 4000, ReuseDelay: 6000,
	}, EncodeMagicSkillUse, DecodeMagicSkillUse),
	trip("MagicSkillUse", MagicSkillUse{
		Caster: SkillCastObject{ObjectID: 5, Location: here}, Target: SkillCastObject{ObjectID: 6, Location: there},
		SkillID: 1177, Level: 3, HitTime: 4000, ReuseDelay: 6000, Success: true,
	}, EncodeMagicSkillUse, DecodeMagicSkillUse),
	trip("MagicSkillLaunched", MagicSkillLaunched{ObjectID: 5, SkillID: 1177, Level: 3}, EncodeMagicSkillLaunched, DecodeMagicSkillLaunched),
	trip("MagicSkillLaunched", MagicSkillLaunched{ObjectID: 5, SkillID: 1177, Level: 3, TargetIDs: []int32{6, 7}}, EncodeMagicSkillLaunched, DecodeMagicSkillLaunched),
	trip("MagicSkillCanceled", MagicSkillCanceled{ObjectID: 5}, EncodeMagicSkillCanceled, DecodeMagicSkillCanceled),
	trip("SetupGauge", SetupGauge{Color: wireconst.GaugeCyan, CurrentTime: 100, MaxTime: 200}, EncodeSetupGauge, DecodeSetupGauge),
}

func TestServerPacketRoundTrip(t *testing.T) {
	for _, rt := range roundTrips {
		got, err := rt.decode(rt.payload)
		if err != nil {
			t.Errorf("%s: decode % x: %v", rt.packet, rt.payload, err)
			continue
		}
		if !reflect.DeepEqual(got, rt.want) {
			t.Errorf("%s = %+v, want %+v", rt.packet, got, rt.want)
		}
		again, err := rt.reencode(rt.payload)
		if err != nil || !bytes.Equal(again, rt.payload) {
			t.Errorf("%s re-encodes to % x, %v; want % x", rt.packet, again, err, rt.payload)
		}
	}
}

// TestDecodersConsumeExactly: a payload missing any of its bytes, carrying one
// more, or starting with another opcode is not the packet.
func TestDecodersConsumeExactly(t *testing.T) {
	for _, rt := range roundTrips {
		for n := range len(rt.payload) {
			prefix := rt.payload[:n]
			if _, err := rt.decode(prefix); err != nil {
				continue
			}
			// A packet whose rows run to its end is, cut between two rows,
			// the same packet with fewer of them.
			if openEnded[rt.packet] {
				if again, err := rt.reencode(prefix); err == nil && bytes.Equal(again, prefix) {
					continue
				}
			}
			t.Errorf("%s decoded %d of its %d bytes", rt.packet, n, len(rt.payload))
		}
		if _, err := rt.decode(append(bytes.Clone(rt.payload), 0)); err == nil {
			t.Errorf("%s decoded with a trailing byte", rt.packet)
		}
		other := bytes.Clone(rt.payload)
		other[0]++
		if _, err := rt.decode(other); err == nil {
			t.Errorf("%s decoded under opcode %#02x", rt.packet, other[0])
		}
	}
}

// TestDecodersRefuseWhatNoEncoderWrites changes one field of a payload to a
// value its encoder never puts there.
func TestDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	die := encoded(EncodeDie, Die{ObjectID: 5})
	version := encoded(EncodeVersionCheck, VersionCheck{})
	list := encoded(EncodeCharSelectInfo, CharSelectInfo{Characters: []CharSelectEntry{{}}})
	status := encoded(EncodeStatusUpdate, StatusUpdate{ObjectID: 5})
	launched := encoded(EncodeMagicSkillLaunched, MagicSkillLaunched{ObjectID: 5})
	use := encoded(EncodeMagicSkillUse, MagicSkillUse{Success: true})
	deleted := encoded(EncodeDeleteObject, DeleteObject{ObjectID: 5})

	set := func(payload []byte, offset int, value ...byte) []byte {
		out := bytes.Clone(payload)
		copy(out[offset:], value)
		return out
	}
	negative := []byte{0xff, 0xff, 0xff, 0xff}
	huge := []byte{0xff, 0xff, 0xff, 0x7f}
	for _, tc := range []struct {
		name    string
		packet  string
		payload []byte
	}{
		{"Die fixed field", "Die", set(die, 5, 2)},
		{"Die flag", "Die", set(die, 9, 2)},
		{"DeleteObject flag", "DeleteObject", set(deleted, 5, 2)},
		{"VersionCheck leading byte", "VersionCheck", set(version, 1, 0)},
		{"VersionCheck trailing field", "VersionCheck", set(version, 14, 0)},
		{"CharSelectInfo negative count", "CharSelectInfo", set(list, 1, negative...)},
		{"CharSelectInfo huge count", "CharSelectInfo", set(list, 1, huge...)},
		{"CharSelectInfo character id", "CharSelectInfo", set(list, 7, 0)},
		{"StatusUpdate negative count", "StatusUpdate", set(status, 5, negative...)},
		{"StatusUpdate huge count", "StatusUpdate", set(status, 5, huge...)},
		{"MagicSkillLaunched filler", "MagicSkillLaunched", set(launched, 17, 1)},
		{"MagicSkillLaunched huge count", "MagicSkillLaunched", set(launched, 13, huge...)},
		{"MagicSkillUse padding", "MagicSkillUse", set(use, 41, 1)},
	} {
		if _, err := decoders()[tc.packet].decode(tc.payload); err == nil {
			t.Errorf("%s: % x decoded", tc.name, tc.payload)
		}
	}
}

// The smallest list entry bounds how many a payload can claim to hold.
func TestCharSelectEntryMinSize(t *testing.T) {
	empty := len(encoded(EncodeCharSelectInfo, CharSelectInfo{}))
	one := len(encoded(EncodeCharSelectInfo, CharSelectInfo{Characters: []CharSelectEntry{{}}}))
	if one-empty != charSelectEntryMinSize {
		t.Fatalf("an entry with empty strings takes %d bytes, charSelectEntryMinSize = %d", one-empty, charSelectEntryMinSize)
	}
}

// decoders is one round trip per packet.
func decoders() map[string]roundTrip {
	byPacket := map[string]roundTrip{}
	for _, rt := range roundTrips {
		byPacket[rt.packet] = rt
	}
	return byPacket
}

// TestEveryServerDecoderHasARoundTrip fails when an exported Decode function of
// this package is not used in a roundtrip*_test.go file, so a new packet cannot ship without a
// round trip and outside FuzzGameServerPackets.
func TestEveryServerDecoderHasARoundTrip(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	used := map[string]bool{}
	for _, entry := range entries {
		file := entry.Name()
		if !strings.HasSuffix(file, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(file, "roundtrip") && strings.HasSuffix(file, "_test.go") {
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					used[id.Name] = true
				}
				return true
			})
			continue
		}
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() && strings.HasPrefix(fn.Name.Name, "Decode") {
				declared = append(declared, fn.Name.Name)
			}
		}
	}
	if len(declared) < len(decoders()) {
		t.Fatalf("found %d exported Decode functions for %d packets, the scan is broken", len(declared), len(decoders()))
	}
	for _, name := range declared {
		if !used[name] {
			t.Errorf("%s has no entry in roundTrips", name)
		}
	}
}
