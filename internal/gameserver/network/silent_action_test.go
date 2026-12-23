package network

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestGameClientLinkNeverGoesSilentOnActionRequests is the guardrail against
// the bug class behind #828/#829/#873: an accepted client action packet that
// a handler quietly drops, leaving the client's pending action unresolved —
// which presented as a character that walks up to a target and freezes, a
// picked-up item that never leaves the ground, or an item-window click that
// does nothing. Every case here sends a request built to be rejected (a
// nonexistent object id, an unclaimed action id, a command with no target to
// act on) and asserts the exact rejection frames that come back, read up to a
// manor-list barrier so nothing is left in flight for the next case. A new
// rejection reason or message updates the case's want list.
//
// Scope limit: every case here is a *rejected* request, so this guardrail
// cannot catch a flow that answers rejections correctly but leaves the
// client's pending action outstanding when the action succeeds. Flows whose
// success path must also release the click (pickup, interact, follow — see
// docs/agents/action-response-contract.md) assert that release in their own
// success-path tests instead.
//
// RequestAcquireSkillInfo is deliberately absent: the reference returns
// without an alternative packet when no offer matches (#1638), and the
// opcode registers no pending client action, so its silence is documented
// reference parity rather than a silent drop.
//
// RequestSellItem is absent too: the reference answers every refusal with
// nothing (RequestSellItem.java:49-72: no merchant target or out of reach,
// another merchant's list id, a payout past the int32 cap), and the client
// closes its sell window when it sends the request, leaving no click
// pending. tests/npcs asserts that silence.
//
// RequestBuyItem and RequestPreviewItem answer most refusals with nothing
// (an unknown list, an untargeted or unreachable merchant, an item off the
// list, a count over the stock), as the reference does, and RequestItemList
// answers nothing while a shop window keeps the inventory disabled
// (RequestItemList.java:21-22). A shop window's submit and the inventory
// button register no pending client action, so that silence is reference
// parity; tests/npcs/merchant_test.go pins each silent branch. The
// try-on's empty request is answered and probed here.
//
// SendWarehouseDepositList, SendWarehouseWithdrawList and RequestPackageSend
// are absent too: the reference answers most of their refusals with nothing
// (no warehouse opened, no keeper selected or in reach, a karma player, a
// row naming an item not held), and the client closes its warehouse or
// package window when it sends the request, leaving no click pending.
// tests/npcs/warehouse_test.go pins those silences and every refusal that
// does answer.
//
// SendBypassBuildCmd and RequestBypassToServer's admin_ commands answer an
// unknown command from a player that is not a game master with nothing, as
// the reference does (SendBypassBuildCmd.java:34-41,
// RequestBypassToServer.java:53-60): a command typed in chat or a link click
// leaves no client action pending. tests/admin pins that silence and every
// refusal that does answer.
//
// PetitionVote without a closed petition awaiting feedback, or with a rate
// the client cannot name, is absent too: the reference drops it without an
// answer (PetitionVote.java:31-33), and the client closes its feedback
// window when it sends the vote. tests/petition asserts that silence.
//
// Logout at character select is absent for the same reason: with no character
// in the world the reference sends nothing and keeps the connection open
// (#2514), and the opcode registers no pending client action there.
// tests/character asserts that silence and the open connection.
//
// RequestRecipeBookDestroy, RequestRecipeItemMakeInfo and
// RequestRecipeItemMakeSelf naming an unknown recipe, and a craft of a recipe
// the book does not hold, are absent too: the reference drops each without an
// answer (an unknown recipe's craft window is a packet with no bytes), and
// none of them registers a pending client action — the recipe windows only
// ask again on the next click. tests/items asserts that silence.
//
// RequestHennaItemInfo, RequestHennaEquip and RequestHennaUnequipInfo naming
// an unknown symbol, and RequestHennaUnequip naming a symbol not worn, are
// absent for the same reason: the reference returns without an answer, and
// the symbol windows hold no pending action, asking again on the next click.
// tests/npcs asserts that silence.
//
// The private store and workshop window requests are absent as well
// (SetPrivateStoreListSell/Buy, RequestPrivateStoreBuy/Sell, the store
// titles, RequestPrivateStoreManage*/Quit*, RequestRecipeShop*): the
// reference answers their refusals with nothing, and each comes from a
// store window the client closes or keeps open itself, so no click waits on
// an answer. tests/trade asserts those refusals. The action-bar commands that
// open a store do answer a refusal, below.
//
// MultiSellChoose refused for its reuse window, its amount, list or entry,
// the NPC or the player's reach, or a non-stackable entry asked for more
// than once, is absent as well: the reference drops the open list without
// an answer, and the multisell window holds no pending action — it stays
// open and sends again only on the next click. tests/npcs asserts that
// silence.
//
// The augmentation window's requests are absent as well. RequestRefine and
// RequestRefineCancel answer every refusal with their extended result packet,
// which this barrier (itself an extended reply) cannot tell apart, so
// tests/items asserts those answers. The three confirmation steps and
// RequestConfirmCancelItem naming an item the player does not hold get
// nothing, as in the reference: the window registers no pending client
// action and only asks again on the next item dropped into it.
//
// Four friend and block branches are absent too, each silent in the
// reference: RequestAnswerFriendInvite with no answerable invitation (the
// dialog closed when the client answered), RequestBlock unblocking a name
// not on the block list or naming a type no command sends, and
// RequestSendL2FriendSay with an empty or over-long message. None registers
// a pending client action; tests/social asserts those silences.
//
// RequestDeleteMacro naming a macro the list lacks, and RequestEvaluate
// naming an online player other than the current selection, are absent as
// well: the reference returns without an answer, and neither the macro
// window nor the recommend command registers a pending client action.
// tests/character asserts both silences.
//
// The clan window requests are absent too when they name no clan, member or
// pending invitation (RequestJoinPledge from a clanless player,
// RequestAnswerJoinPledge with nothing pending, the roster, rank and member
// cards, RequestPledgeInfo for an unknown clan, RequestPledgePower set by a
// non-leader, an expulsion naming nobody): the reference answers each with
// nothing, and the clan window holds no pending action. tests/clan asserts
// those silences and every refusal that does answer. The same holds for
// the clan war requests from a clanless player or naming no clan (a stop,
// a surrender or a personal surrender), the war list without a clan, a reorganization or mentor link
// naming nobody, and every war proposal reply: no request proposes a war,
// a stop or a surrender to another player, so a reply never has one to
// answer.
//
// RequestAnswerJoinAlly with nothing pending, and RequestSetAllyCrest
// refused (from anyone but the alliance's leader, deleting no crest, an
// over-long or unstored image), are absent too: the reference answers each
// with nothing, the invitation dialog closed when the client answered and
// the crest dialog holds no pending action. tests/clan asserts the crest
// silence.
//
// Say2 lines the reference drops without an answer are absent as well: an
// empty or over-long line, an unknown channel, a non-GM announcement, a bot
// whisper, a flooded channel, a party, clan or command-channel line from a
// player outside one, a hero line from a non-hero, and a channel with no
// handler. Chat registers no pending client action (the client prints the
// line only when the server sends it back). tests/social asserts those
// silences.
//
// With the community board on, a board command or form whose arguments do
// not read (a missing token, a number that does not parse), or that names a
// clan page the player may not see, shows nothing, as in the reference: the
// board window holds no pending action. tests/bbs asserts those silences.
//
// RequestUserCommand is absent where the reference is silent: a command id
// no handler claims, /loc where no restart point covers the player, and
// /partyinfo, /mount, /dismount and the command channel commands from a
// player with no party, channel or mount to act on. A user command
// registers no pending client action; tests/character, tests/party and
// tests/clan assert those silences.
//
// RequestQuestAbort is absent where the reference is silent: a positive
// quest id the player has no state of, or a state that is not started. The
// client sends it once the player confirmed the abort and waits on no
// answer; tests/quest asserts those silences. An id of 0 or below answers
// ActionFailed (#5093).
//
// The four tutorial requests are absent where the reference is silent: a
// player with no tutorial quest state. The tutorial window and its question
// marks hold no pending action; tests/quest asserts that silence.
//
// An arenachange bypass is absent where the reference is silent: a player
// who neither selected an Olympiad manager last nor watches a stadium, or a
// stadium number that does not parse or names no stadium. The link click
// holds no pending action. RequestOlympiadObserverEnd and
// RequestOlympiadMatchList are absent too: from a player watching nothing
// the reference sends nothing, the spectator window's buttons holding no
// pending action. tests/olympiad asserts those silences.
//
// RequestSSQStatus for the seal prediction page is absent too: once the
// competition is over (results, seal validation) the reference sends
// nothing, and the record window holds no pending action. tests/lifecycle
// asserts that silence.
//
// RequestGMCommand is absent where the reference is silent: a player who is
// not a game master or whose access level does not open the character
// window, a name no online player carries (nor, for the warehouse view, a
// clan), the clan view of a clanless player and a view number outside 1-6.
// The character window (Alt+G) holds no pending client action; tests/admin
// asserts those silences.
func TestGameClientLinkNeverGoesSilentOnActionRequests(t *testing.T) {
	c, chars, _, _ := newLinkedGameClient(t)

	c.Send(encodeRequestCharacterCreate("Newbie", 0, 0, 0, 1, 0, 0))
	c.Read() // CharCreateOk
	c.Read() // CharSelectInfo
	self := sqlSoleObjectID(t, chars)

	c.Send(encodeRequestGameStart(0))
	c.Read() // SSQInfo
	c.Read() // CharSelected
	c.Send(encodeEnterWorld())
	readEnterWorldBurst(t, c, false)

	const missingObjectID = 999999

	// Select the player itself: a second click on it is a follow of
	// oneself, refused.
	testsupport.SyncBarrierFrames(t, c, func() {
		c.Send(encodeActionOn(self, false))
		c.Send(encodeRequestManorList())
	}, serverpackets.OpcodeExtended)

	cases := []struct {
		name    string
		payload []byte
		want    []byte // reply opcodes, in wire order
	}{
		{"UseItem on an object the player doesn't hold", clientwire.UseItem(missingObjectID, false), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestUnEquipItem for an empty body slot", encodeRequestUnEquipItem(0), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestActionUse with an action id no handler claims", encodeRequestActionUse(9999, false, false), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestActionUse pet command with no active summon", encodeRequestActionUse(16, false, false), []byte{serverpackets.OpcodeActionFailed}},
		{"Action on the selected player itself (a follow of oneself)", encodeActionOn(self, false), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestShowBoard while the community board is off", encodeRequestShowBoard(), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestBBSwrite while the community board is off", encodeRequestBBSWrite("Mail", "Send"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestGmList with no game master online", wire.NewPacketWriter(clientpackets.OpcodeRequestGmList).Bytes(), []byte{serverpackets.OpcodeSystemMessage, serverpackets.OpcodePlaySound}},
		{"RequestRecipeBookOpen on an empty book", encodeRequestRecipeBookOpen(1), []byte{serverpackets.OpcodeRecipeBookItemList}},
		{"RequestPreviewItem trying nothing on", encodeRequestPreviewItem(1), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestEvaluate naming no online player", encodeRequestEvaluate(missingObjectID), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestMakeMacro without a name", encodeRequestMakeMacro(""), []byte{serverpackets.OpcodeSystemMessage}},
		// The view resync answers with UserInfo, then each known object;
		// the player here knows nothing.
		{"RequestRecordInfo with nothing in view", wire.NewPacketWriter(clientpackets.OpcodeRequestRecordInfo).Bytes(), []byte{serverpackets.OpcodeUserInfo}},
		// The sell command puts the player in sell set-up; the buy command
		// that follows is refused without a message of its own.
		{"RequestActionUse private store sell", encodeRequestActionUse(10, false, false), []byte{serverpackets.OpcodePrivateStoreManageListSell}},
		{"RequestActionUse private store buy while setting up a sell store", encodeRequestActionUse(28, false, false), []byte{serverpackets.OpcodeActionFailed}},
		{"RequestFriendInvite naming nobody online", encodeNamedRequest(clientpackets.OpcodeRequestFriendInvite, "Nobody"), []byte{serverpackets.OpcodeSystemMessage, serverpackets.OpcodeFriendAddRequestResult}},
		{"RequestFriendDel naming no friend", encodeNamedRequest(clientpackets.OpcodeRequestFriendDel, "Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestBlock naming no character", encodeRequestBlock(clientpackets.BlockAdd, "Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestSendL2FriendSay to no friend", encodeRequestSendL2FriendSay("hi", "Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"Say2 whisper to nobody online", encodeSay2Tell("hi", "Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestWithdrawPledge without a clan", wire.NewPacketWriter(clientpackets.OpcodeRequestWithdrawPledge).Bytes(), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestOustPledgeMember without a clan", encodeRequestOustPledgeMember("Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestGiveNickName without a clan", encodeRequestGiveNickName("Nobody", "Knight"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestPetition with no game master online", encodeRequestPetition("help", 3), []byte{serverpackets.OpcodeSystemMessage, serverpackets.OpcodePlaySound}},
		{"RequestPetitionCancel with no petition", wire.NewPacketWriter(clientpackets.OpcodeRequestPetitionCancel).Bytes(), []byte{serverpackets.OpcodeSystemMessage}},
		{"Say2 petition line outside a petition", encodeSay2Petition("hello"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestUserCommand /attacklist without a clan", encodeRequestUserCommand(88), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestUserCommand /siegestatus without a clan", encodeRequestUserCommand(99), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestUserCommand /olympiadstat as a non-noble", encodeRequestUserCommand(109), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestJoinAlly without a clan", encodeAllyInt(clientpackets.OpcodeRequestJoinAlly, missingObjectID), []byte{serverpackets.OpcodeSystemMessage}},
		{"AllyLeave without a clan", wire.NewPacketWriter(clientpackets.OpcodeAllyLeave).Bytes(), []byte{serverpackets.OpcodeSystemMessage}},
		{"AllyDismiss without a clan", encodeNamedRequest(clientpackets.OpcodeAllyDismiss, "Nobody"), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestDismissAlly without a clan", wire.NewPacketWriter(clientpackets.OpcodeRequestDismissAlly).Bytes(), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestAllyInfo without an alliance", wire.NewPacketWriter(clientpackets.OpcodeRequestAllyInfo).Bytes(), []byte{serverpackets.OpcodeSystemMessage}},
		{"RequestSSQStatus festival page before the festival exists", []byte{clientpackets.OpcodeRequestSSQStatus, 2}, []byte{serverpackets.OpcodeActionFailed}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			frames := testsupport.SyncBarrierFrames(t, c, func() {
				c.Send(tc.payload)
				c.Send(encodeRequestManorList())
			}, serverpackets.OpcodeExtended)
			if len(frames) == 0 {
				t.Fatalf("%s: no reply at all — the request was silently dropped, leaving the client's action unresolved", tc.name)
			}
			got := make([]byte, len(frames))
			for i, f := range frames {
				got[i] = f[0]
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("%s: reply opcodes = %x, want %x", tc.name, got, tc.want)
			}
		})
	}
}

func encodeRequestUnEquipItem(bodySlot int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestUnEquipItem)
	w.WriteInt32(bodySlot)
	return w.Bytes()
}

func encodeActionOn(objectID int32, shift bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeAction)
	w.WriteInt32(objectID)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteUint8(wire.BoolByte(shift))
	return w.Bytes()
}

func encodeRequestRecipeBookOpen(typ int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestRecipeBookOpen)
	w.WriteInt32(typ)
	return w.Bytes()
}

func encodeRequestPreviewItem(listID int32, itemIDs ...int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestPreviewItem)
	w.WriteInt32(0)
	w.WriteInt32(listID)
	w.WriteInt32(int32(len(itemIDs)))
	for _, id := range itemIDs {
		w.WriteInt32(id)
	}
	return w.Bytes()
}

func encodeNamedRequest(opcode byte, name string) []byte {
	w := wire.NewPacketWriter(opcode)
	w.WriteString(name)
	return w.Bytes()
}

func encodeRequestBlock(typ int32, name string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestBlock)
	w.WriteInt32(typ)
	if typ == clientpackets.BlockAdd || typ == clientpackets.BlockRemove {
		w.WriteString(name)
	}
	return w.Bytes()
}

func encodeRequestSendL2FriendSay(message, recipient string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestSendL2FriendSay)
	w.WriteString(message)
	w.WriteString(recipient)
	return w.Bytes()
}

func encodeSay2Tell(text, target string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeSay2)
	w.WriteString(text)
	w.WriteInt32(2)
	w.WriteString(target)
	return w.Bytes()
}

func encodeRequestEvaluate(targetID int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestEvaluate)
	w.WriteInt32(targetID)
	return w.Bytes()
}

func encodeRequestMakeMacro(name string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestMakeMacro)
	w.WriteInt32(0)
	w.WriteString(name)
	w.WriteString("")
	w.WriteString("")
	w.WriteUint8(0)
	w.WriteUint8(0)
	return w.Bytes()
}

func encodeRequestOustPledgeMember(name string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestOustPledgeMember)
	w.WriteString(name)
	return w.Bytes()
}

func encodeRequestPetition(content string, typ int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestPetition)
	w.WriteString(content)
	w.WriteInt32(typ)
	return w.Bytes()
}

func encodeSay2Petition(text string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeSay2)
	w.WriteString(text)
	w.WriteInt32(6)
	return w.Bytes()
}

func encodeRequestUserCommand(id int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestUserCommand)
	w.WriteInt32(id)
	return w.Bytes()
}

func encodeAllyInt(opcode byte, v int32) []byte {
	w := wire.NewPacketWriter(opcode)
	w.WriteInt32(v)
	return w.Bytes()
}
