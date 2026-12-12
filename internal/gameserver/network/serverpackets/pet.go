package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodePetStatusShow is the wire opcode for the small pet action/status
	// window toggle packet.
	OpcodePetStatusShow = opcode.GameServerPetStatusShow
	// OpcodePetInventoryUpdate is the wire opcode for pet inventory deltas.
	OpcodePetInventoryUpdate = opcode.GameServerPetInventoryUpdate
	// OpcodePetItemList is the wire opcode for a full pet inventory snapshot.
	OpcodePetItemList = opcode.GameServerPetItemList
	// OpcodePetDelete tells the owner to remove a pet/servitor object from
	// the client.
	OpcodePetDelete = opcode.GameServerPetDelete
	// OpcodeSetSummonRemainTime is the wire opcode for a servitor's
	// remaining-lifetime bar.
	OpcodeSetSummonRemainTime = opcode.GameServerSetSummonRemainTime
)

// FramePetStatusShow builds a PetStatusShow packet for summonType.
func FramePetStatusShow(summonType int) wire.Frame {
	w := newWriter()
	layout.EncodePetStatusShow(w, layout.PetStatusShow{SummonType: int32(summonType)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePetDelete builds a PetDelete packet for summonType and objectID.
func FramePetDelete(summonType int, objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodePetDelete(w, layout.PetDelete{SummonType: int32(summonType), ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameSetSummonRemainTime builds a SetSummonRemainTime packet: the
// servitor's total and remaining lifetime, in ms.
func FrameSetSummonRemainTime(total, remaining int32) wire.Frame {
	w := newWriter()
	layout.EncodeSetSummonRemainTime(w, layout.SetSummonRemainTime{Total: total, Remaining: remaining})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePetItemList builds a full pet inventory snapshot. An item whose
// template templates no longer holds (one a reload removed) is left out.
func FramePetItemList(items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	if _, err := wire.Uint16Count(len(items)); err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	countOffset := layout.EncodePetItemListHead(w)
	var written int
	var row layout.ItemInfo
	for _, inst := range items {
		if inst == nil {
			continue
		}
		tmpl, ok := templates.Get(inst.TemplateID)
		if !ok {
			continue
		}
		update := itemcontainer.NewUpdate(inst.Snapshot(), 0)
		fillUpdatedItem(&row, &update, tmpl)
		layout.EncodeItemInfo(w, &row)
		written++
	}
	w.PatchUint16(countOffset, uint16(written))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FramePetInventoryUpdate builds a PetInventoryUpdate packet for queued pet
// inventory changes, each entry written from the instance state its update
// carries. An entry whose template templates no longer holds is left out.
func FramePetInventoryUpdate(updates []itemcontainer.Update, templates *item.Table) (wire.Frame, error) {
	if _, err := wire.Uint16Count(len(updates)); err != nil {
		return wire.Frame{}, err
	}
	w := newWriter()
	countOffset := layout.EncodePetInventoryUpdateHead(w)
	var written int
	var row layout.PetItemChange
	for _, update := range updates {
		tmpl, ok := templates.Get(update.TemplateID)
		if !ok {
			continue
		}
		row.State = uint16(update.State)
		fillUpdatedItem(&row.ItemInfo, &update, tmpl)
		layout.EncodePetItemChange(w, &row)
		written++
	}
	w.PatchUint16(countOffset, uint16(written))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}
