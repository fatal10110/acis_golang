// Package gatekeeper runs the teleport rules of civilian NPCs: listing the
// destinations an NPC offers, and taking a player to one of them for its
// price or for free. It decides and mutates; the caller turns the returned
// notices into client packets and moves the player.
package gatekeeper

import (
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/shared/commons"

	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/model/travel"
)

// ScatterRadius is how far around a destination a teleported player lands.
const ScatterRadius = 20

// Service applies the teleport rules against the loaded destinations.
type Service struct {
	// tables are the destinations; //reload teleport swaps them.
	tables    atomic.Pointer[destinations]
	inventory *inventory.Service
	free      bool
	now       func() time.Time
	// gnosis reports a talker who travels for an ancient adena price's
	// base count; nil reports nobody.
	gnosis func(objectID int32) bool
	// besieged reports a castle whose siege is being fought; nil reports
	// none.
	besieged func(castleID int) bool
}

// destinations is one loaded snapshot of both destination tables.
type destinations struct {
	teleports travel.TeleportTable
	instants  travel.InstantTable
}

// NewService returns a Service over teleports and instants, taking prices
// through inv. free waives every price (npcs.properties FreeTeleport). now
// supplies the local wall clock the weekend half-price hours are read from;
// nil means time.Now.
func NewService(teleports travel.TeleportTable, instants travel.InstantTable, inv *inventory.Service, free bool, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	s := &Service{inventory: inv, free: free, now: now}
	s.SetTables(teleports, instants)
	return s
}

// SetTables replaces the destinations with teleports and instants, at once
// for every later request, as a teleport reload does. A request already
// running keeps the tables it started with.
func (s *Service) SetTables(teleports travel.TeleportTable, instants travel.InstantTable) {
	s.tables.Store(&destinations{teleports: teleports, instants: instants})
}

// SetGnosisFollower sets the Seven Signs rule an ancient adena price
// reads: follower reports whether a talker travels for the base count
// (sevensigns.State.GnosisFollower); everyone else pays 1.6 times it. Call
// it before the service is shared.
func (s *Service) SetGnosisFollower(follower func(objectID int32) bool) {
	s.gnosis = follower
}

// SetCastleSieges sets the siege rule a destination tied to a castle reads:
// besieged reports whether that castle's siege is being fought. Call it
// before the service is shared.
func (s *Service) SetCastleSieges(besieged func(castleID int) bool) {
	s.besieged = besieged
}

// Notices a teleport reports, in the order they happen.
type (
	// CastleBesieged refuses a trip to a destination tied to a castle
	// whose siege is being fought.
	CastleBesieged struct{}
	// NotEnoughAdena refuses a trip the player cannot pay in adena for.
	NotEnoughAdena struct{}
	// AdenaSpent names the adena a trip took.
	AdenaSpent struct{ Count int }
	// NotEnoughItems refuses a trip the player holds too few of the price
	// item for.
	NotEnoughItems struct{}
	// ItemsSpent names the price items a trip took.
	ItemsSpent struct {
		ItemID int32
		Count  int
	}
)

// Trip is the outcome of one teleport request.
type Trip struct {
	// Notices are the messages to send, in order, before anything else.
	Notices []any
	// Depart moves the player to Destination, scattered by ScatterRadius.
	Depart      bool
	Destination location.Location
	// Release answers ActionFailed of the request's own, after the move
	// when there is one.
	Release bool
}

// Window returns the page listing the destinations of kind npcID offers,
// for the NPC objectID and the talker talkerID: each one a link to its
// "teleport <index>" command, index counting every destination of npcID,
// with its price for the talker unless teleports are free. ok is false
// when npcID offers no destination.
func (s *Service) Window(objectID int32, npcID int, kind travel.Kind, talkerID int32) (page string, ok bool) {
	list, ok := s.tables.Load().teleports[npcID]
	if !ok {
		return "", false
	}
	id := strconv.Itoa(int(objectID))
	now := s.now()
	var b strings.Builder
	b.WriteString("<html><body>&$556;<br><br>")
	for index, t := range list {
		if t.Kind != kind {
			continue
		}
		b.WriteString(`<a action="bypass -h npc_` + id + `_teleport ` + strconv.Itoa(index) + `" msg="811;` + t.Description + `">` + t.Description)
		if !s.free {
			if price := s.price(t, now, talkerID); price > 0 {
				b.WriteString(" - " + strconv.Itoa(price) + " &#" + strconv.Itoa(t.PriceID) + ";")
			}
		}
		b.WriteString("</a><br1>")
	}
	b.WriteString("</body></html>")
	return b.String(), true
}

// Teleport takes c to destination index of npcID's list. An NPC without a
// list, or an index past its end, answers nothing; a negative index, or
// one equal to the list's length, is only released. A destination tied to
// a castle whose siege is being fought is refused, unreleased. A priced
// destination, unless teleports are free, is paid first: in adena, or in
// its price item. A trip c cannot pay for is refused and released; a paid
// or free trip departs, then releases.
func (s *Service) Teleport(c *player.Character, npcID, index int) Trip {
	list, ok := s.tables.Load().teleports[npcID]
	if !ok || index > len(list) {
		return Trip{}
	}
	if index < 0 || index == len(list) {
		return Trip{Release: true}
	}
	t := list[index]
	if t.CastleID > 0 && s.besieged != nil && s.besieged(t.CastleID) {
		return Trip{Notices: []any{CastleBesieged{}}}
	}
	trip := Trip{Depart: true, Destination: t.Location, Release: true}
	if s.free || t.PriceCount == 0 {
		return trip
	}
	trip.Notices, trip.Depart = s.pay(c, int32(t.PriceID), s.price(t, s.now(), c.ID))
	return trip
}

// Instant takes the player to instant destination index of npcID's list,
// free and unreleased. An NPC without a list, or an index past its end,
// answers nothing; a negative index, or one equal to the list's length, is
// only released.
func (s *Service) Instant(npcID, index int) Trip {
	list, ok := s.tables.Load().instants[npcID]
	if !ok || index > len(list) {
		return Trip{}
	}
	if index < 0 || index == len(list) {
		return Trip{Release: true}
	}
	return Trip{Depart: true, Destination: list[index]}
}

// price is t's price at now for the talker talkerID: an ancient adena price is
// its base count for a Gnosis follower and 1.6 times it, truncated, for
// everyone else.
func (s *Service) price(t travel.Teleport, now time.Time, talkerID int32) int {
	if t.PriceID == int(item.AncientAdenaID) {
		if s.gnosis != nil && s.gnosis(talkerID) {
			return t.PriceCount
		}
		return int(commons.TruncInt32Sat(float64(t.PriceCount) * 1.6))
	}
	return t.CalculatedPrice(now)
}

// pay takes count of itemID from c, reporting whether it did and what to
// say about it. The check and the take are one step on c's own queue, so
// nothing spent in between can buy a free trip.
func (s *Service) pay(c *player.Character, itemID int32, count int) ([]any, bool) {
	inv := c.Inventory()
	if itemID == item.AdenaID {
		if inv == nil || count > inv.Adena() {
			return []any{NotEnoughAdena{}}, false
		}
		if _, ok := s.inventory.Pay(inv, count); !ok {
			return nil, false
		}
		return []any{AdenaSpent{Count: count}}, true
	}
	if _, ok := s.inventory.TakeByTemplateID(inv, itemID, count); !ok {
		return []any{NotEnoughItems{}}, false
	}
	return []any{ItemsSpent{ItemID: itemID, Count: count}}, true
}
