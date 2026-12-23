package olympiad

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestOlympiadSpectatorObserverReturnLeavesStadium pins the parity
// exception of #4955: a stadium spectator that sends the viewpoint's
// ObserverReturn instead of RequestOlympiadObserverEnd leaves as through the
// spectator window. The reference takes it out through the viewpoint path,
// keeping its stadium and its client in spectating mode; Go clears the
// stadium, sends ExOlympiadMode 0 and no ObserverEnd, and brings it back
// where it left, shown and hurtable. Sent before its entry jump has landed,
// ObserverReturn is ignored as RequestOlympiadObserverEnd is.
func TestOlympiadSpectatorObserverReturnLeavesStadium(t *testing.T) {
	t.Parallel()
	s := bootSpectate(t)
	w := s.watcher
	s.atManager(t, w)
	c := s.char(t, w)
	left := c.CurrentLocation()
	observerReturn := wire.NewPacketWriter(clientpackets.OpcodeObserverReturn).Bytes()

	s.sendUnlanded(t, w, clientwire.Bypass("arenachange 0"))
	if !c.Teleporting() || c.OlympiadGameID() != 0 {
		t.Fatalf("entry: teleporting=%v game=%d, want the jump into stadium 0 in flight", c.Teleporting(), c.OlympiadGameID())
	}
	if got := s.sendUnlanded(t, w, observerReturn); len(got) != 0 {
		t.Fatalf("ObserverReturn before Appearing answered %x, want nothing", testsupport.FrameOpcodes(got))
	}
	if saved, ok := c.SavedLocation(); !c.ObserverMode() || !c.Invisible() || !c.Invul() || c.OlympiadGameID() != 0 || !ok || saved != left {
		t.Fatalf("after early ObserverReturn: observer=%v invisible=%v invul=%v game=%d saved=%+v/%v, want watching stadium 0 from %+v",
			c.ObserverMode(), c.Invisible(), c.Invul(), c.OlympiadGameID(), saved, ok, left)
	}
	w.c.Send(wire.NewPacketWriter(clientpackets.OpcodeAppearing).Bytes())
	s.srv.Advance(t, 50*time.Millisecond)
	s.read(t)
	if c.Teleporting() {
		t.Fatal("entry jump still in flight after Appearing")
	}

	frames := s.send(t, w, observerReturn)
	got := spectatorLines(w.id, frames)
	if leave := []string{"Mode 0", fmt.Sprintf("Teleport %d %d", left.X, left.Y)}; !subsequence(got, leave) {
		t.Fatalf("Charlie's ObserverReturn = %q, want %q", got, leave)
	}
	if slices.Contains(testsupport.FrameOpcodes(frames), serverpackets.OpcodeObserverEnd) {
		t.Fatalf("Charlie's ObserverReturn sent ObserverEnd (%x), want the stadium leave only", testsupport.FrameOpcodes(frames))
	}
	if _, ok := c.SavedLocation(); c.ObserverMode() || c.Invisible() || c.Invul() || c.Paralyzed() || c.OlympiadGameID() != -1 || ok {
		t.Fatalf("after ObserverReturn: observer=%v invisible=%v invul=%v paralyzed=%v game=%d saved=%v, want none",
			c.ObserverMode(), c.Invisible(), c.Invul(), c.Paralyzed(), c.OlympiadGameID(), ok)
	}
	if at := c.CurrentLocation(); at.X != left.X || at.Y != left.Y {
		t.Fatalf("after ObserverReturn Charlie stands at %+v, want back at %+v", at, left)
	}
}
