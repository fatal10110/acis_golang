package serverpackets

import (
	"bytes"
	"testing"
)

func init() {
	roundTrips = append(roundTrips,
		trip("VehicleInfo", VehicleInfo{ObjectID: 5, At: here, Heading: 32768}, EncodeVehicleInfo, DecodeVehicleInfo),
		trip("OnVehicleCheckLocation", OnVehicleCheckLocation{ObjectID: 5, At: here, Heading: 32768}, EncodeOnVehicleCheckLocation, DecodeOnVehicleCheckLocation),
		trip("VehicleDeparture", VehicleDeparture{ObjectID: 5, MoveSpeed: 150, RotationSpeed: 800, Destination: here}, EncodeVehicleDeparture, DecodeVehicleDeparture),
		trip("VehicleStarted", VehicleStarted{ObjectID: 5, Moving: true}, EncodeVehicleStarted, DecodeVehicleStarted),
		trip("BoatSay", BoatSay{MessageID: 1223}, EncodeBoatSay, DecodeBoatSay),
		trip("GetOnVehicle", GetOnVehicle{ObjectID: 5, BoatID: 7, At: here}, EncodeGetOnVehicle, DecodeGetOnVehicle),
		trip("GetOffVehicle", GetOffVehicle{ObjectID: 5, BoatID: 7, At: here}, EncodeGetOffVehicle, DecodeGetOffVehicle),
		trip("MoveToLocationInVehicle", MoveToLocationInVehicle{ObjectID: 5, BoatID: 7, Target: there, Origin: here}, EncodeMoveToLocationInVehicle, DecodeMoveToLocationInVehicle),
		trip("StopMoveInVehicle", StopMoveInVehicle{ObjectID: 5, BoatID: 7, At: here, Heading: 65535}, EncodeStopMoveInVehicle, DecodeStopMoveInVehicle),
		trip("ValidateLocationInVehicle", ValidateLocationInVehicle{ObjectID: 5, BoatID: 7, At: here, Heading: 61440}, EncodeValidateLocationInVehicle, DecodeValidateLocationInVehicle),

		bare("ExShowVariationMakeWindow", EncodeExShowVariationMakeWindow, DecodeExShowVariationMakeWindow),
		bare("ExShowVariationCancelWindow", EncodeExShowVariationCancelWindow, DecodeExShowVariationCancelWindow),
		trip("ExConfirmVariationItem", ExConfirmVariationItem{ObjectID: 5}, EncodeExConfirmVariationItem, DecodeExConfirmVariationItem),
		trip("ExConfirmVariationRefiner", ExConfirmVariationRefiner{RefinerObjectID: 5, LifeStoneItemID: 8723, GemstoneItemID: 2130, GemstoneCount: 20}, EncodeExConfirmVariationRefiner, DecodeExConfirmVariationRefiner),
		trip("ExConfirmVariationGemstone", ExConfirmVariationGemstone{ObjectID: 5, Count: 20}, EncodeExConfirmVariationGemstone, DecodeExConfirmVariationGemstone),
		trip("ExConfirmCancelItem", ExConfirmCancelItem{ObjectID: 5, ItemID: 57, AugmentationLow: -2, AugmentationHigh: 9, Price: 1 << 40}, EncodeExConfirmCancelItem, DecodeExConfirmCancelItem),
		trip("ExVariationResult", ExVariationResult{Stat12: 1, Stat34: 2, Result: 1}, EncodeExVariationResult, DecodeExVariationResult),
		trip("ExVariationCancelResult", ExVariationCancelResult{Result: 1}, EncodeExVariationCancelResult, DecodeExVariationCancelResult),

		trip("TutorialShowHTML", TutorialShowHTML{HTML: "<html></html>"}, EncodeTutorialShowHTML, DecodeTutorialShowHTML),
		trip("TutorialShowQuestionMark", TutorialShowQuestionMark{ID: 3}, EncodeTutorialShowQuestionMark, DecodeTutorialShowQuestionMark),
		trip("TutorialEnableClientEvent", TutorialEnableClientEvent{ID: 8}, EncodeTutorialEnableClientEvent, DecodeTutorialEnableClientEvent),
		bare("TutorialCloseHTML", EncodeTutorialCloseHTML, DecodeTutorialCloseHTML),
		trip("RadarControl", RadarControl{Show: 2, Type: 2, X: 1, Y: -2, Z: 3}, EncodeRadarControl, DecodeRadarControl),

		trip("ExFishingStart", ExFishingStart{ObjectID: 5, FishType: -1, Bait: here, NightLure: true, RankingButton: true}, EncodeExFishingStart, DecodeExFishingStart),
		trip("ExFishingEnd", ExFishingEnd{ObjectID: 5, Win: true}, EncodeExFishingEnd, DecodeExFishingEnd),
		trip("ExFishingStartCombat", ExFishingStartCombat{ObjectID: 5, Time: 30, HP: 900, Mode: 1, LureType: 2, Deceptive: 1}, EncodeExFishingStartCombat, DecodeExFishingStartCombat),
		trip("ExFishingHpRegen", ExFishingHpRegen{ObjectID: 5, FishingHPRegen: FishingHPRegen{Time: 20, HP: 800, Mode: 1, GoodUse: 2, Anim: 1, Penalty: 5, Deceptive: 1}}, EncodeExFishingHpRegen, DecodeExFishingHpRegen),

		trip("FriendAddRequestResult", FriendAddRequestResult{Accepted: true}, EncodeFriendAddRequestResult, DecodeFriendAddRequestResult),
		trip("FriendAddRequest", FriendAddRequest{Requester: "Fighter"}, EncodeFriendAddRequest, DecodeFriendAddRequest),
		trip("L2Friend", L2Friend{Action: 1, Name: "Fighter", Online: true, ObjectID: 5}, EncodeL2Friend, DecodeL2Friend),
		trip("L2FriendStatus", L2FriendStatus{Online: true, Name: "Fighter", ObjectID: 5}, EncodeL2FriendStatus, DecodeL2FriendStatus),
		trip("L2FriendSay", L2FriendSay{FailureMessage: 3, Receiver: "Other", Sender: "Fighter", Message: "hi"}, EncodeL2FriendSay, DecodeL2FriendSay),
		trip("FriendList", FriendList{Friends: []FriendListEntry{{ObjectID: 5, Name: "Fighter", Online: true}, {ObjectID: 6, Name: "Other"}}}, EncodeFriendList, DecodeFriendList),
		trip("FriendList", FriendList{}, EncodeFriendList, DecodeFriendList),

		trip("ObserverStart", ObserverStart{At: here, Yaw: 49152, Pitch: -200}, EncodeObserverStart, DecodeObserverStart),
		trip("ObserverEnd", ObserverEnd{To: here}, EncodeObserverEnd, DecodeObserverEnd),

		trip("ShowMiniMap", ShowMiniMap{MapID: 1665, Period: 3}, EncodeShowMiniMap, DecodeShowMiniMap),
		trip("ShowCalculator", ShowCalculator{CalculatorID: 4393}, EncodeShowCalculator, DecodeShowCalculator),
		trip("ShowXMasSeal", ShowXMasSeal{ItemID: 5555}, EncodeShowXMasSeal, DecodeShowXMasSeal),
		trip("Dice", Dice{ObjectID: 5, ItemID: 4625, Number: 6, At: here}, EncodeDice, DecodeDice),

		trip("ExOlympiadMode", ExOlympiadMode{Mode: 3}, EncodeExOlympiadMode, DecodeExOlympiadMode),
		bare("ExOlympiadMatchEnd", EncodeExOlympiadMatchEnd, DecodeExOlympiadMatchEnd),
		trip("ExOlympiadUserInfo", ExOlympiadUserInfo{Side: 2, ObjectID: 5, Name: "Fighter", ClassID: 88, HP: 900, MaxHP: 1200, CP: 80, MaxCP: 100}, EncodeExOlympiadUserInfo, DecodeExOlympiadUserInfo),
		trip("ExOlympiadSpelledInfo", ExOlympiadSpelledInfo{ObjectID: 5, Effects: []EffectIcon{{SkillID: 1040, Level: 3, Seconds: 1200}, {SkillID: 4, Level: 1, Seconds: -1}}}, EncodeExOlympiadSpelledInfo, DecodeExOlympiadSpelledInfo),
		trip("ExOlympiadSpelledInfo", ExOlympiadSpelledInfo{ObjectID: 5}, EncodeExOlympiadSpelledInfo, DecodeExOlympiadSpelledInfo),

		trip("QuestList", QuestList{Quests: []QuestListEntry{{QuestID: 303, Flags: 3}}}, EncodeQuestList, DecodeQuestList),
		trip("QuestList", QuestList{}, EncodeQuestList, DecodeQuestList),
		trip("ExShowQuestMark", ExShowQuestMark{QuestID: 303}, EncodeExShowQuestMark, DecodeExShowQuestMark),
	)
}

// TestWindowDecodersRefuseWhatNoEncoderWrites changes one field of a payload
// to a value its encoder never puts there.
func TestWindowDecodersRefuseWhatNoEncoderWrites(t *testing.T) {
	// Payloads with empty strings, so every offset is fixed.
	started := encoded(EncodeVehicleStarted, VehicleStarted{})
	say := encoded(EncodeBoatSay, BoatSay{})
	item := encoded(EncodeExConfirmVariationItem, ExConfirmVariationItem{})
	refiner := encoded(EncodeExConfirmVariationRefiner, ExConfirmVariationRefiner{})
	gemstone := encoded(EncodeExConfirmVariationGemstone, ExConfirmVariationGemstone{})
	cancel := encoded(EncodeExConfirmCancelItem, ExConfirmCancelItem{})
	cancelled := encoded(EncodeExVariationCancelResult, ExVariationCancelResult{})
	cast := encoded(EncodeExFishingStart, ExFishingStart{})
	ended := encoded(EncodeExFishingEnd, ExFishingEnd{})
	answered := encoded(EncodeFriendAddRequestResult, FriendAddRequestResult{})
	row := encoded(EncodeL2Friend, L2Friend{})
	status := encoded(EncodeL2FriendStatus, L2FriendStatus{})
	offline := encoded(EncodeFriendList, FriendList{Friends: []FriendListEntry{{ObjectID: 5}}})
	online := encoded(EncodeFriendList, FriendList{Friends: []FriendListEntry{{ObjectID: 5, Online: true}}})
	spelled := encoded(EncodeExOlympiadSpelledInfo, ExOlympiadSpelledInfo{})
	quests := encoded(EncodeQuestList, QuestList{})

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
		{"boat started flag", "VehicleStarted", set(started, 5, 2)},
		{"boat say speaker", "BoatSay", set(say, 1, 1)},
		{"boat say channel", "BoatSay", set(say, 5, 0)},
		{"boat say sysstring", "BoatSay", set(say, 9, 0, 0)},
		{"variation item first fixed field", "ExConfirmVariationItem", set(item, 7, 0)},
		{"variation item second fixed field", "ExConfirmVariationItem", set(item, 11, 0)},
		{"variation refiner fixed field", "ExConfirmVariationRefiner", set(refiner, 19, 0)},
		{"variation gemstone first fixed field", "ExConfirmVariationGemstone", set(gemstone, 7, 0)},
		{"variation gemstone second fixed field", "ExConfirmVariationGemstone", set(gemstone, 15, 0)},
		{"variation gemstone third fixed field", "ExConfirmVariationGemstone", set(gemstone, 19, 0)},
		{"variation removal fixed field", "ExConfirmCancelItem", set(cancel, 27, 0)},
		{"variation removal result fixed field", "ExVariationCancelResult", set(cancelled, 3, 0)},
		{"fishing night lure flag", "ExFishingStart", set(cast, 23, 2)},
		{"fishing ranking button flag", "ExFishingStart", set(cast, 24, 2)},
		{"fishing win flag", "ExFishingEnd", set(ended, 7, 2)},
		{"friend answer flag", "FriendAddRequestResult", set(answered, 1, 2)},
		{"friend row fixed field", "L2Friend", set(row, 5, 1)},
		{"friend row online flag", "L2Friend", set(row, 11, 2)},
		{"friend status flag", "L2FriendStatus", set(status, 1, 2)},
		{"friend list huge count", "FriendList", set(offline, 1, huge...)},
		{"friend list negative count", "FriendList", set(offline, 1, negative...)},
		{"friend list online flag", "FriendList", set(offline, 11, 2)},
		{"offline friend with an object id", "FriendList", set(offline, 15, 5)},
		{"online friend without one", "FriendList", set(online, 15, 0)},
		{"spelled huge count", "ExOlympiadSpelledInfo", set(spelled, 7, huge...)},
		{"spelled negative count", "ExOlympiadSpelledInfo", set(spelled, 7, negative...)},
		{"quest list huge count", "QuestList", set(quests, 1, 0xff, 0xff)},
	} {
		if _, err := decoders()[tc.packet].decode(tc.payload); err == nil {
			t.Errorf("%s: % x decoded", tc.name, tc.payload)
		}
	}
}

// The smallest list rows bound how many a payload can claim to hold.
func TestWindowRowMinSizes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		empty, one []byte
		min        int
	}{
		{"FriendListEntry", encoded(EncodeFriendList, FriendList{}), encoded(EncodeFriendList, FriendList{Friends: []FriendListEntry{{}}}), friendListEntryMinSize},
		{"QuestListEntry", encoded(EncodeQuestList, QuestList{}), encoded(EncodeQuestList, QuestList{Quests: []QuestListEntry{{}}}), questListEntrySize},
		{"EffectIcon", encoded(EncodeExOlympiadSpelledInfo, ExOlympiadSpelledInfo{}), encoded(EncodeExOlympiadSpelledInfo, ExOlympiadSpelledInfo{Effects: []EffectIcon{{}}}), effectIconSize},
	} {
		if got := len(tc.one) - len(tc.empty); got != tc.min {
			t.Errorf("%s: an empty row takes %d bytes, want %d", tc.name, got, tc.min)
		}
	}
}
