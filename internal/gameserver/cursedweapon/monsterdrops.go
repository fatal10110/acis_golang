package cursedweapon

import (
	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/commons/rnd"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// monsterDropOffset is how far from the monster, along each axis, the weapon
// it drops may land.
const monsterDropOffset = 70

// DropAnnouncer tells every player online that a monster dropped a weapon.
type DropAnnouncer interface {
	// MonsterDropped shows itemID's drop at the point at, to a killer
	// standing at killer.
	MonsterDropped(itemID int32, at, killer location.Location)
}

// DropGeo finds where a dropped weapon lands.
type DropGeo interface {
	ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location
}

// MonsterDrops lays the cursed weapons monster kills drop on the ground. It
// is safe for concurrent use.
type MonsterDrops struct {
	weapons  *Manager
	state    *world.State
	ground   *task.GroundItems
	geo      DropGeo
	items    *item.Table
	nextID   func() (int32, error)
	announce DropAnnouncer
	log      zerolog.Logger
}

// NewMonsterDrops returns the monster drops of weapons, laid on ground in
// state where geo lets them land, as items numbered by nextID, and told
// through announce. A nil weapons drops none.
func NewMonsterDrops(weapons *Manager, state *world.State, ground *task.GroundItems, geo DropGeo, items *item.Table, nextID func() (int32, error), announce DropAnnouncer, log zerolog.Logger) *MonsterDrops {
	return &MonsterDrops{weapons: weapons, state: state, ground: ground, geo: geo, items: items, nextID: nextID, announce: announce, log: log}
}

// DropCursedWeapon rolls killer's kill of the monster dropperID at
// (x, y, z), which may drop a cursed weapon not yet out. One that drops
// lands near the monster, kept from the ground cleanup, and every player is
// told. One a game master ended or reloaded before it was recorded on the
// ground leaves the world at once, unseen by any pickup, and nothing more is
// told.
func (d *MonsterDrops) DropCursedWeapon(killer *player.Character, dropperID int32, x, y, z int) {
	drop, ok := d.weapons.RollDrop(killer.Roll)
	if !ok {
		return
	}
	ground, ok := d.newItem(drop.ItemID)
	if !ok {
		// Nothing reached the world: the weapon goes back on the shelf.
		d.weapons.Expire(drop.ItemID)
		return
	}
	tx := x + rnd.GetRange(-monsterDropOffset, monsterDropOffset)
	ty := y + rnd.GetRange(-monsterDropOffset, monsterDropOffset)
	at := d.geo.ValidLocation(x, y, z, tx, ty, z)
	// Claimed until recorded: no pickup takes an item whose weapon ended
	// before PlaceOnGround.
	ground.Claim()
	d.ground.Drop(ground, task.DropOptions{X: at.X, Y: at.Y, Z: at.Z, DropperID: dropperID})
	if !d.weapons.PlaceOnGround(drop, ground, at) {
		d.ground.Remove(ground)
		d.state.Despawn(ground)
		return
	}
	kx, ky, kz := killer.Position()
	d.announce.MonsterDropped(drop.ItemID, at, location.Location{X: kx, Y: ky, Z: kz})
}

// newItem creates one itemID as a ground item no cleanup takes.
func (d *MonsterDrops) newItem(itemID int32) (*grounditem.Item, bool) {
	tmpl, ok := d.items.Get(itemID)
	if !ok {
		return nil, false
	}
	objectID, err := d.nextID()
	if err != nil {
		d.log.Error().Err(err).Int32("item_id", itemID).Msg("cursed weapon: allocate object id")
		return nil, false
	}
	ground, err := grounditem.New(item.Instance{ObjectID: objectID, TemplateID: itemID, Count: 1, Location: item.LocationVoid}, tmpl)
	if err != nil {
		d.log.Error().Err(err).Int32("item_id", itemID).Msg("cursed weapon: build ground item")
		return nil, false
	}
	ground.SetDestroyProtected(true)
	return ground, true
}
