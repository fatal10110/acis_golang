package network

import (
	"context"
	"math"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/memo"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
)

// tutorialRequest answers the four tutorial requests: the event they carry
// goes to live's tutorial quest, which answers through the tutorial window.
// A player with no tutorial quest state gets nothing at all;
// the tutorial window and its question marks leave the client waiting on
// no answer, so no ActionFailed is owed either. It runs on live's queue,
// so the quest's hook runs as a hook on that queue.
func (l *GameClientLink) tutorialRequest(live *livePlayer, name string) {
	live.NotifyTutorialOnQueue(player.TutorialEvent(name))
}

// noteRestoredHP runs live's restored-HP tutorial step once (see
// Character.NotifyRestoredHP), after the restored equipment and effects
// apply and before any tick of those effects runs (replaySavedEffects).
// The selection that restored the HP had no client to show the
// step's answer, so its frames are dropped; its journal writes stay.
func (live *livePlayer) noteRestoredHP() {
	if !live.restoredHPPending.CompareAndSwap(true, false) {
		return
	}
	live.quietTutorial.Store(true)
	defer live.quietTutorial.Store(false)
	live.NotifyRestoredHP(math.Float64frombits(live.restoredHP.Load()))
}

// tutorialPickedUp hands the tutorial quest of picker, the player that
// picked ground up itself or through its pet, the pickup of adena or of a
// blue gemstone. It runs right after the pickup's GetItem, before the item
// leaves the world.
func tutorialPickedUp(picker *livePlayer, itemID int32) {
	if itemID == item.AdenaID || itemID == blueGemstoneID {
		picker.NotifyTutorial(player.TutorialClientEvent(itemID))
	}
}

// blueGemstoneID is the gemstone whose pickup the tutorial hears of.
const blueGemstoneID = 6353

// soundVoice is the PlaySound type of a voice.
const soundVoice = wireconst.PlaySoundTypeVoice

// sendTutorial maps live's tutorial window and radar events to their
// packets, all for live alone.
func (l *GameClientLink) sendTutorial(live *livePlayer, ev event.Event) {
	switch e := ev.(type) {
	case event.TutorialPageShown:
		page, ok := "", false
		if l.html != nil {
			page, ok = l.html.Get(e.File)
		}
		if !ok {
			page = missingPage(e.File)
		}
		live.SendFrame(serverpackets.FrameTutorialShowHTML(page))
	case event.TutorialPageClosed:
		live.SendFrame(serverpackets.FrameTutorialCloseHTML())
	case event.TutorialQuestionMarkShown:
		live.SendFrame(serverpackets.FrameTutorialShowQuestionMark(e.ID))
	case event.TutorialClientEventEnabled:
		live.SendFrame(serverpackets.FrameTutorialEnableClientEvent(e.ID))
	case event.TutorialVoicePlayed:
		live.SendFrame(serverpackets.FramePlaySoundAt(serverpackets.Sound{
			Type: soundVoice, File: e.Voice, BindToObject: true,
			ObjectID: live.ObjectID(), Location: live.CurrentLocation(),
		}))
	case event.RadarMarkerAdded:
		live.SendFrame(serverpackets.FrameRadarControl(serverpackets.Radar{Show: 2, Type: 2, X: e.X, Y: e.Y, Z: e.Z}))
		live.SendFrame(serverpackets.FrameRadarControl(serverpackets.Radar{Show: 0, Type: 1, X: e.X, Y: e.Y, Z: e.Z}))
	case event.RadarMarkerRemoved:
		live.SendFrame(serverpackets.FrameRadarControl(serverpackets.Radar{Show: 1, Type: 1, X: e.X, Y: e.Y, Z: e.Z}))
	}
}

// memoStore reads and writes the character_memo rows.
type memoStore interface {
	ListMemos(ctx context.Context, ownerID int32) (map[string]string, error)
	SetMemo(ctx context.Context, ownerID int32, key, value string) error
	UnsetMemo(ctx context.Context, ownerID int32, key string) error
}

// restoreMemos loads c's memos at its selection. A failed read is
// returned: the selection must not go on with no memos, which would offer
// the one-time rewards they record again.
func (l *GameClientLink) restoreMemos(ctx context.Context, c *player.Character) error {
	if l.memos == nil {
		return nil
	}
	vals, err := l.memos.ListMemos(ctx, c.ID)
	if err != nil {
		return err
	}
	c.Memos().Restore(vals, memoWriter{link: l, ownerID: c.ID})
	return nil
}

// memoWriter saves one character's memo changes on its persistence lane, in
// the order they are made. A change that fails is held until it lands
// (persist.RetryWrite); each writes its memo's whole row, or deletes it, so
// running it again leaves the same row.
type memoWriter struct {
	link    *GameClientLink
	ownerID int32
}

var _ memo.Writer = memoWriter{}

func (w memoWriter) Set(key, value string) {
	w.write("set", key, func(ctx context.Context) error { return w.link.memos.SetMemo(ctx, w.ownerID, key, value) })
}

func (w memoWriter) Unset(key string) {
	w.write("unset", key, func(ctx context.Context) error { return w.link.memos.UnsetMemo(ctx, w.ownerID, key) })
}

func (w memoWriter) write(op, key string, run func(context.Context) error) {
	log := w.link.log.With().Int32("object_id", w.ownerID).Str("op", op).Str("memo", key).Logger()
	persist.RetryWrite(w.link.persist, w.ownerID, log, "write memo", run)
}

// tutorialDecoder returns the decoder of the tutorial request opcode.
func tutorialDecoder(opcode byte) func([]byte) (clientpackets.TutorialEvent, error) {
	switch opcode {
	case clientpackets.OpcodeRequestTutorialLinkHTML:
		return clientpackets.DecodeRequestTutorialLinkHTML
	case clientpackets.OpcodeRequestTutorialPassCmdToServer:
		return clientpackets.DecodeRequestTutorialPassCmdToServer
	case clientpackets.OpcodeRequestTutorialQuestionMark:
		return clientpackets.DecodeRequestTutorialQuestionMark
	default:
		return clientpackets.DecodeRequestTutorialClientEvent
	}
}
