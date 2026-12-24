package playersave

import (
	"context"

	petmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/pet"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
)

// PetStore writes the pets table.
type PetStore interface {
	Save(ctx context.Context, itemObjectID int32, state petmodel.State) error
}

// petRow is a pet's row as a save copied it. write is nil when there is
// nothing to save.
type petRow struct {
	itemObjectID int32
	state        petmodel.State
	write        func(context.Context) error
}

// copyPet copies pet's row and sets the control item's enchant in ownerInv to
// the pet's level, which it displays, whether or not the write later succeeds.
// The write replaces the whole row with the copy, so running it again leaves
// the same row.
func (s *Service) copyPet(pet *summon.Actor, ownerInv *itemcontainer.Inventory) petRow {
	if s.Pets == nil || pet == nil {
		return petRow{}
	}
	itemObjectID, state, ok := pet.PetState()
	if !ok {
		return petRow{}
	}
	if ownerInv != nil {
		ownerInv.SetEnchantLevel(ownerInv.ItemByObjectID(itemObjectID), state.Level)
	}
	return petRow{itemObjectID: itemObjectID, state: state, write: func(ctx context.Context) error {
		return s.Pets.Save(ctx, itemObjectID, state)
	}}
}

// SavePet queues the pets-row write of a pet that leaves the world, its owner
// with it or not. queued is told the row before the write is queued, and what
// it returns runs once the write has landed.
func (s *Service) SavePet(pet *summon.Actor, ownerInv *itemcontainer.Inventory, queued func(itemObjectID int32, state petmodel.State) (landed func())) {
	row := s.copyPet(pet, ownerInv)
	if row.write == nil {
		return
	}
	landed := queued(row.itemObjectID, row.state)
	s.QueuePetWrite(row.itemObjectID, "save pet", func(ctx context.Context) error {
		if err := row.write(ctx); err != nil {
			return err
		}
		landed()
		return nil
	})
}

// QueuePetWrite queues write, a write of itemObjectID's pets row, on that
// item's lane. Every write of one pets row is keyed by its control item, not by
// the player holding it, so writes stay ordered when the item changes hands. A
// write that fails is held until it lands (persist.RetryWrite), and every other
// write of the row is queued the same way, so none lands ahead of an older one.
func (s *Service) QueuePetWrite(itemObjectID int32, msg string, write func(context.Context) error) {
	log := s.Log.With().Int32("item_obj_id", itemObjectID).Logger()
	persist.RetryWrite(s.Lanes, itemObjectID, log, msg, write)
}
