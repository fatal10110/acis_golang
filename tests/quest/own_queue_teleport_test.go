package quest

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

const (
	teleportQuest = "Q952_TeleportOrder"
	// teleporterID is a civilian NPC the quest talks through.
	teleporterID = 30986
	// teleportItemID is the harness potion, which nothing else uses: its use
	// runs only the quest's item-use hook.
	teleportItemID = 20
)

// teleportOrderWorld is a player beside an NPC whose quest teleports it
// from a quest event, from a timer whose home queue is the player's, from a
// closure the event hook runs later on the player's queue (After), from the
// use of an item, and from an engine timer reading the player out of a cell.
type teleportOrderWorld struct {
	*dialogWorld
	char *player.Character
	// dest is where every teleport lands.
	dest location.Location
	// queue is the player's own queue.
	queue *sim.Queue
	// moved records, per hook, whether the player stood at dest right
	// after the TeleportTo call returned.
	moved map[string]*atomic.Bool
	fired *atomic.Int32
}

func bootTeleportOrder(t *testing.T) *teleportOrderWorld {
	t.Helper()
	w := &teleportOrderWorld{moved: map[string]*atomic.Bool{"event": {}, "own": {}, "after": {}, "item": {}, "stored": {}}, fired: &atomic.Int32{}}
	held := &script.PlayerCell{}
	teleport := func(hook string, p *script.Player) {
		p.TeleportTo(script.Loc{X: w.dest.X, Y: w.dest.Y, Z: w.dest.Z}, 0)
		x, y, z := w.char.Position()
		w.moved[hook].Store(location.Location{X: x, Y: y, Z: z} == w.dest)
	}
	// teleportAndShow teleports from hook, then shows a page.
	teleportAndShow := func(hook string, p *script.Player) {
		defer w.fired.Add(1)
		teleport(hook, p)
		p.ShowHTML(0, "<html><body>"+hook+"</body></html>")
	}
	catalog := script.Catalog{
		"quest." + teleportQuest: func() script.Script {
			return script.Script{
				Title: "Teleport Order", QuestID: 952,
				Bind:      script.Bindings{script.EventQuestStart: {teleporterID}, script.EventTalked: {teleporterID}},
				UsedItems: []int32{teleportItemID},
				Hooks: script.Hooks{
					OnEvent: func(s *script.Script, e script.Event) string {
						switch e.Name {
						case "go":
							teleport("event", e.Player)
							return "after.htm"
						case "own":
							s.StartTimer("own", nil, e.Player, 100*time.Millisecond)
						case "after":
							p := e.Player
							p.After(100*time.Millisecond, func() { teleportAndShow("after", p) })
						case "stored":
							held.Set(e.Player)
							s.StartTimer("stored", nil, nil, 100*time.Millisecond)
						}
						return ""
					},
					OnItemUse: func(_ *script.Script, e script.ItemUse) { teleportAndShow("item", e.Player) },
					OnTimer: func(_ *script.Script, e script.Timer) string {
						defer w.fired.Add(1)
						switch e.Name {
						case "own":
							teleport("own", e.Player)
							return "<html><body>landed</body></html>"
						case "stored":
							defer holdQueue(w.queue)()
							teleport("stored", held.Get())
						}
						return ""
					},
				},
			}
		},
	}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Traveler", 20, 0),
		gameservertest.WithWantChars(1),
		gameservertest.WithReuseDelays(0, 0),
		gameservertest.WithHTMLPages(map[string]string{
			"test/any.htm": anyBypassPage,
			"script/quest/" + teleportQuest + "/after.htm": "<html><body>after %objectId%</body></html>",
		}),
		gameservertest.WithNPCScripts(map[int32]script.NPCKind{teleporterID: script.KindFolk}, []script.Listing{{Path: "quest." + teleportQuest}}, catalog),
	)
	objID := srv.SoleObjectID(t)
	enterWorld(t, srv)
	x, y, z := srv.PlayerPosition(t, objID)
	w.dialogWorld = &dialogWorld{srv: srv, player: objID, at: location.Location{X: x, Y: y, Z: z}, roles: map[int32]string{}, npcs: map[string]int32{}}
	w.dest = location.Location{X: x + 50, Y: y, Z: z}
	w.queue = srv.PlayerQueue(t, objID)
	w.spawnFolk(t, "teleporter", teleporterID, 20, 0, 0)
	srv.RunQuest(t, objID, teleportQuest, func(_ *script.Quests, c *player.Character, _ *script.Script) { w.char = c })
	// The talk targets the NPC and makes it the last quest NPC, as before
	// the reference trace's event.
	w.interact(t, w.npcs["teleporter"])
	w.offerAll(t)
	return w
}

// teleportNames names the frames a teleport and a dialog answer send; any
// other frame is left out.
var teleportNames = map[byte]string{
	serverpackets.OpcodeActionFailed:       "ActionFailed",
	serverpackets.OpcodeTargetUnselected:   "TargetUnselected",
	serverpackets.OpcodeTeleportToLocation: "TeleportToLocation",
	serverpackets.OpcodeDeleteObject:       "DeleteObject",
	serverpackets.OpcodeNpcHtmlMessage:     "NpcHtmlMessage",
}

func teleportFrames(frames [][]byte) []string {
	var out []string
	for _, f := range frames {
		if name, ok := teleportNames[f[0]]; ok {
			out = append(out, name)
		}
	}
	return out
}

// abortAndTeleport is what a teleport sends its player, as the reference
// trace of Q247's teleporting event has it before the page: the abort of
// every action and of the target, the move, and the NPC left behind.
var abortAndTeleport = []string{
	"ActionFailed", "ActionFailed", "ActionFailed", "ActionFailed", "ActionFailed",
	"TargetUnselected", "TeleportToLocation", "DeleteObject",
}

// TestQuestEventTeleportLandsBeforeThePage: a quest event that teleports
// its player and answers a page teleports inside the call, as the
// reference's Player.teleportTo does: the hook reads the new position right
// after the call, and the teleport's packets go out before the page.
func TestQuestEventTeleportLandsBeforeThePage(t *testing.T) {
	t.Parallel()
	w := bootTeleportOrder(t)
	w.srv.Client.Send(clientwire.Bypass("Quest " + teleportQuest + " go"))
	got := teleportFrames(w.srv.ReadQueued(t, w.srv.Client))
	want := append(slices.Clone(abortAndTeleport), "NpcHtmlMessage", "ActionFailed")
	if !slices.Equal(got, want) {
		t.Fatalf("event teleport frames:\n got %q\nwant %q", got, want)
	}
	if !w.moved["event"].Load() {
		t.Fatal("the event hook read the old position after TeleportTo")
	}
	if x, y, z := w.srv.PlayerPosition(t, w.player); (location.Location{X: x, Y: y, Z: z}) != w.dest {
		t.Fatalf("player at %d,%d,%d, want %v", x, y, z, w.dest)
	}
}

// TestOwnTimerTeleportLandsBeforeThePage: a timer whose home queue is the
// player's runs on that queue, so its teleport also runs inside
// the call and lands before the page the timer answers.
func TestOwnTimerTeleportLandsBeforeThePage(t *testing.T) {
	t.Parallel()
	w := bootTeleportOrder(t)
	w.srv.Client.Send(clientwire.Bypass("Quest " + teleportQuest + " own"))
	// On the wall clock the timer may fire before this read is done, so its
	// frames count too.
	frames := w.srv.ReadQueued(t, w.srv.Client)
	w.srv.AdvanceUntil(t, "the player's timer fires", func() bool { return w.fired.Load() > 0 })
	got := teleportFrames(append(frames, w.srv.ReadQueued(t, w.srv.Client)...))
	want := append(slices.Clone(abortAndTeleport), "NpcHtmlMessage", "ActionFailed")
	if !slices.Equal(got, want) {
		t.Fatalf("timer teleport frames:\n got %q\nwant %q", got, want)
	}
	if !w.moved["own"].Load() {
		t.Fatal("the timer hook read the old position after TeleportTo")
	}
}

// TestAfterTeleportLandsBeforeThePage: a closure the event hook hands to
// Player.After runs later as a hook on the player's own queue, so its
// teleport runs inside the call and lands before the page it then shows.
func TestAfterTeleportLandsBeforeThePage(t *testing.T) {
	t.Parallel()
	w := bootTeleportOrder(t)
	w.srv.Client.Send(clientwire.Bypass("Quest " + teleportQuest + " after"))
	// On the wall clock the timer may fire before this read is done, so its
	// frames count too.
	frames := w.srv.ReadQueued(t, w.srv.Client)
	w.srv.AdvanceUntil(t, "the After closure runs", func() bool { return w.fired.Load() > 0 })
	got := teleportFrames(append(frames, w.srv.ReadQueued(t, w.srv.Client)...))
	want := append(slices.Clone(abortAndTeleport), "NpcHtmlMessage", "ActionFailed")
	if !slices.Equal(got, want) {
		t.Fatalf("After teleport frames:\n got %q\nwant %q", got, want)
	}
	if !w.moved["after"].Load() {
		t.Fatal("the After closure read the old position after TeleportTo")
	}
}

// TestItemUseTeleportLandsBeforeThePage: the item-use hook of a started
// quest runs on the player's own queue, after the item's own use, so its teleport runs inside
// the call and lands before the page it then shows.
func TestItemUseTeleportLandsBeforeThePage(t *testing.T) {
	t.Parallel()
	w := bootTeleportOrder(t)
	seedStarted(t, w.dialogWorld, teleportQuest)
	w.srv.RunScript(t, w.player, teleportQuest, func(s *script.Script, p *script.Player) { s.GiveItems(p, teleportItemID, 1) })
	w.srv.ReadQueued(t, w.srv.Client)
	potion := w.srv.PlayerInventory(t, w.player).ItemByTemplateID(teleportItemID)
	if potion == nil {
		t.Fatal("the potion was not given")
	}
	w.srv.Client.Send(clientwire.UseItem(potion.ObjectID, false))
	got := teleportFrames(w.srv.ReadQueued(t, w.srv.Client))
	// The use's own answer, as for any item nothing else uses, goes first.
	want := append(append([]string{"ActionFailed"}, abortAndTeleport...), "NpcHtmlMessage", "ActionFailed")
	if !slices.Equal(got, want) {
		t.Fatalf("item-use teleport frames:\n got %q\nwant %q", got, want)
	}
	if w.fired.Load() == 0 {
		t.Fatal("the item-use hook did not run")
	}
	if !w.moved["item"].Load() {
		t.Fatal("the item-use hook read the old position after TeleportTo")
	}
}

// TestStoredHandleTeleportPostsFromAnotherQueue: a handle the event hook
// stored in a cell, used by a hook on another queue (an engine timer), still
// asks the teleport of the player's own queue: that hook reads the old
// position, and the player lands once its queue runs the teleport. The hook
// holds that queue while it looks, so a posted teleport cannot run first.
func TestStoredHandleTeleportPostsFromAnotherQueue(t *testing.T) {
	t.Parallel()
	w := bootTeleportOrder(t)
	w.srv.Client.Send(clientwire.Bypass("Quest " + teleportQuest + " stored"))
	// On the wall clock the timer may fire before this read is done, so its
	// frames count too.
	frames := w.srv.ReadQueued(t, w.srv.Client)
	w.srv.AdvanceUntil(t, "the engine timer fires", func() bool { return w.fired.Load() > 0 })
	if w.moved["stored"].Load() {
		t.Fatal("a teleport asked from another queue ran inside the call")
	}
	w.srv.AdvanceUntil(t, "the posted teleport lands", func() bool {
		x, y, z := w.srv.PlayerPosition(t, w.player)
		return location.Location{X: x, Y: y, Z: z} == w.dest
	})
	frames = append(frames, w.srv.ReadQueued(t, w.srv.Client)...)
	if got := teleportFrames(frames); !slices.Equal(got, abortAndTeleport) {
		t.Fatalf("posted teleport frames:\n got %q\nwant %q", got, abortAndTeleport)
	}
}
