package serverpackets

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// reread decodes a payload with a shared layout and encodes what it read.
type reread func(payload []byte) ([]byte, error)

func rereads[T any](encode func(*wire.Writer, T), decode func([]byte) (T, error)) reread {
	return func(payload []byte) ([]byte, error) {
		p, err := decode(payload)
		if err != nil {
			return nil, err
		}
		var w wire.Writer
		encode(&w, p)
		return w.Bytes(), nil
	}
}

func rereadsBare(encode func(*wire.Writer), decode func([]byte) error) reread {
	return func(payload []byte) ([]byte, error) {
		if err := decode(payload); err != nil {
			return nil, err
		}
		var w wire.Writer
		encode(&w)
		return w.Bytes(), nil
	}
}

// TestSharedDecodersReadTheReferencePackets feeds every packet of
// testdata/packets.golden that the shared module lays out to its decoder: a
// client built on it reads what the reference sends, field for field.
func TestSharedDecodersReadTheReferencePackets(t *testing.T) {
	layouts := map[byte]reread{
		OpcodeVersionCheck:       rereads(layout.EncodeVersionCheck, layout.DecodeVersionCheck),
		OpcodeAuthLoginFail:      rereads(layout.EncodeAuthLoginFail, layout.DecodeAuthLoginFail),
		OpcodeCharCreateOk:       rereadsBare(layout.EncodeCharCreateOk, layout.DecodeCharCreateOk),
		OpcodeCharCreateFail:     rereads(layout.EncodeCharCreateFail, layout.DecodeCharCreateFail),
		OpcodeCharSelectInfo:     rereads(layout.EncodeCharSelectInfo, layout.DecodeCharSelectInfo),
		OpcodeServerClose:        rereadsBare(layout.EncodeServerClose, layout.DecodeServerClose),
		OpcodeLeaveWorld:         rereadsBare(layout.EncodeLeaveWorld, layout.DecodeLeaveWorld),
		OpcodeActionFailed:       rereadsBare(layout.EncodeActionFailed, layout.DecodeActionFailed),
		OpcodeDie:                rereads(layout.EncodeDie, layout.DecodeDie),
		OpcodeRevive:             rereads(layout.EncodeRevive, layout.DecodeRevive),
		OpcodeDeleteObject:       rereads(layout.EncodeDeleteObject, layout.DecodeDeleteObject),
		OpcodeMoveToLocation:     rereads(layout.EncodeMoveToLocation, layout.DecodeMoveToLocation),
		OpcodeMoveToPawn:         rereads(layout.EncodeMoveToPawn, layout.DecodeMoveToPawn),
		OpcodeStopMove:           rereads(layout.EncodeStopMove, layout.DecodeStopMove),
		OpcodeValidateLocation:   rereads(layout.EncodeValidateLocation, layout.DecodeValidateLocation),
		OpcodeTeleportToLocation: rereads(layout.EncodeTeleportToLocation, layout.DecodeTeleportToLocation),
		OpcodeChangeMoveType:     rereads(layout.EncodeChangeMoveType, layout.DecodeChangeMoveType),
		OpcodeChangeWaitType:     rereads(layout.EncodeChangeWaitType, layout.DecodeChangeWaitType),
		OpcodeMyTargetSelected:   rereads(layout.EncodeMyTargetSelected, layout.DecodeMyTargetSelected),
		OpcodeTargetSelected:     rereads(layout.EncodeTargetSelected, layout.DecodeTargetSelected),
		OpcodeTargetUnselected:   rereads(layout.EncodeTargetUnselected, layout.DecodeTargetUnselected),
		OpcodeStatusUpdate:       rereads(layout.EncodeStatusUpdate, layout.DecodeStatusUpdate),
		OpcodeAutoAttackStart:    rereads(layout.EncodeAutoAttackStart, layout.DecodeAutoAttackStart),
		OpcodeAutoAttackStop:     rereads(layout.EncodeAutoAttackStop, layout.DecodeAutoAttackStop),
		OpcodeMagicSkillUse:      rereads(layout.EncodeMagicSkillUse, layout.DecodeMagicSkillUse),
		OpcodeMagicSkillLaunched: rereads(layout.EncodeMagicSkillLaunched, layout.DecodeMagicSkillLaunched),
		OpcodeMagicSkillCanceled: rereads(layout.EncodeMagicSkillCanceled, layout.DecodeMagicSkillCanceled),
		OpcodeSetupGauge:         rereads(layout.EncodeSetupGauge, layout.DecodeSetupGauge),

		OpcodeCreatureSay:           rereads(layout.EncodeCreatureSay, layout.DecodeCreatureSay),
		OpcodeSystemMessage:         rereads(layout.EncodeSystemMessage, layout.DecodeSystemMessage),
		OpcodeSkillList:             rereads(layout.EncodeSkillList, layout.DecodeSkillList),
		OpcodeSkillCoolTime:         rereads(layout.EncodeSkillCoolTime, layout.DecodeSkillCoolTime),
		OpcodeAcquireSkillList:      rereads(layout.EncodeAcquireSkillList, layout.DecodeAcquireSkillList),
		OpcodeAcquireSkillInfo:      rereads(layout.EncodeAcquireSkillInfo, layout.DecodeAcquireSkillInfo),
		OpcodeAcquireSkillDone:      rereadsBare(layout.EncodeAcquireSkillDone, layout.DecodeAcquireSkillDone),
		OpcodeRelationChanged:       rereads(layout.EncodeRelationChanged, layout.DecodeRelationChanged),
		OpcodeEtcStatusUpdate:       rereads(layout.EncodeEtcStatusUpdate, layout.DecodeEtcStatusUpdate),
		OpcodeAbnormalStatusUpdate:  rereads(layout.EncodeAbnormalStatusUpdate, layout.DecodeAbnormalStatusUpdate),
		OpcodeShortBuffStatusUpdate: rereads(layout.EncodeShortBuffStatusUpdate, layout.DecodeShortBuffStatusUpdate),
		OpcodePartySpelled:          rereads(layout.EncodePartySpelled, layout.DecodePartySpelled),
		OpcodeChooseInventoryItem:   rereads(layout.EncodeChooseInventoryItem, layout.DecodeChooseInventoryItem),
		OpcodeEnchantResult:         rereads(layout.EncodeEnchantResult, layout.DecodeEnchantResult),
		OpcodeSpawnItem:             rereads(layout.EncodeSpawnItem, layout.DecodeSpawnItem),
		OpcodeDropItem:              rereads(layout.EncodeDropItem, layout.DecodeDropItem),
		OpcodeGetItem:               rereads(layout.EncodeGetItem, layout.DecodeGetItem),
		OpcodeSiegeInfo:             rereads(layout.EncodeSiegeInfo, layout.DecodeSiegeInfo),
		OpcodeSiegeAttackerList:     rereads(layout.EncodeSiegeAttackerList, layout.DecodeSiegeAttackerList),
		OpcodeSiegeDefenderList:     rereads(layout.EncodeSiegeDefenderList, layout.DecodeSiegeDefenderList),
	}
	// The extended packets share the first byte and differ in the sub-opcode
	// after it.
	extended := map[uint16]reread{
		OpcodeExAutoSoulShot:                 rereads(layout.EncodeExAutoSoulShot, layout.DecodeExAutoSoulShot),
		OpcodeExUseSharedGroupItem:           rereads(layout.EncodeExUseSharedGroupItem, layout.DecodeExUseSharedGroupItem),
		OpcodeExDuelAskStart:                 rereads(layout.EncodeExDuelAskStart, layout.DecodeExDuelAskStart),
		OpcodeExDuelReady:                    rereads(layout.EncodeExDuelReady, layout.DecodeExDuelReady),
		OpcodeExDuelStart:                    rereads(layout.EncodeExDuelStart, layout.DecodeExDuelStart),
		OpcodeExDuelEnd:                      rereads(layout.EncodeExDuelEnd, layout.DecodeExDuelEnd),
		OpcodeExDuelUpdateUserInfo:           rereads(layout.EncodeExDuelUpdateUserInfo, layout.DecodeExDuelUpdateUserInfo),
		OpcodeExMultiPartyCommandChannelInfo: rereads(layout.EncodeExMultiPartyCommandChannelInfo, layout.DecodeExMultiPartyCommandChannelInfo),
	}

	f, err := os.Open("testdata/packets.golden")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	read := map[byte]int{}
	readExtended := map[uint16]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		name, hexBytes, ok := strings.Cut(sc.Text(), " ")
		if !ok {
			t.Fatalf("malformed golden line %q", sc.Text())
		}
		want, err := hex.DecodeString(hexBytes)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		decodeAndEncode, ok := layouts[want[0]]
		if ok {
			read[want[0]]++
		} else if want[0] == OpcodeExtended && len(want) >= 3 {
			sub := binary.LittleEndian.Uint16(want[1:])
			if decodeAndEncode, ok = extended[sub]; ok {
				readExtended[sub]++
			}
		}
		if !ok {
			continue
		}
		if got, err := decodeAndEncode(want); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: read back as %x, %v; want %x", name, got, err, want)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	for op := range layouts {
		if read[op] == 0 {
			t.Errorf("no golden packet has opcode %#02x", op)
		}
	}
	for sub := range extended {
		if readExtended[sub] == 0 {
			t.Errorf("no golden packet has extended sub-opcode %#04x", sub)
		}
	}
}
