package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/item"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeWarehouseDepositList is the wire opcode for WarehouseDepositList.
	OpcodeWarehouseDepositList = opcode.GameServerWarehouseDepositList
	// OpcodeWarehouseWithdrawList is the wire opcode for WarehouseWithdrawList.
	OpcodeWarehouseWithdrawList = opcode.GameServerWarehouseWithdrawList
	// OpcodePackageToList is the wire opcode for PackageToList.
	OpcodePackageToList = opcode.GameServerPackageToList
	// OpcodePackageSendableList is the wire opcode for PackageSendableList.
	OpcodePackageSendableList = opcode.GameServerPackageSendableList
)

// WarehouseType identifies which warehouse tab the client displays.
type WarehouseType = wireconst.WarehouseType

const (
	// WarehousePrivate is a player's private warehouse.
	WarehousePrivate = wireconst.WarehousePrivate
	// WarehouseClan is a clan warehouse.
	WarehouseClan = wireconst.WarehouseClan
	// WarehouseCastle is a castle warehouse.
	WarehouseCastle = wireconst.WarehouseCastle
	// WarehouseFreight is freight storage.
	WarehouseFreight = wireconst.WarehouseFreight
)

// PackageRecipient is one same-account character that can receive freight.
type PackageRecipient = layout.PackageRecipient

// FramePackageToList builds the freight recipient list.
func FramePackageToList(recipients []PackageRecipient) wire.Frame {
	w := newWriter()
	layout.EncodePackageToList(w, layout.PackageToList{Recipients: recipients})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FramePackageSendableList builds the list of inventory items that can be
// sent as freight. An item whose template templates no longer holds (one a
// reload removed) is left out.
func FramePackageSendableList(objectID, playerAdena int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	// The count is backfilled with the written count once the loop finishes.
	countOffset := layout.EncodePackageSendableListHead(w, objectID, playerAdena)
	var written int32
	var row layout.WarehouseItem
	for _, inst := range items {
		if fillWarehouseItem(&row, inst, templates) {
			layout.EncodePackageItem(w, &row.TradeItem)
			written++
		}
	}
	w.PatchInt32(countOffset, written)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// FrameWarehouseDepositList builds the list of inventory items that can be
// deposited into a warehouse.
func FrameWarehouseDepositList(whType WarehouseType, playerAdena int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodeWarehouseDepositListHead(w, whType, playerAdena)
	return frameWarehouseRows(w, countOffset, items, templates)
}

// FrameWarehouseWithdrawList builds the active warehouse contents that can
// be withdrawn.
func FrameWarehouseWithdrawList(whType WarehouseType, playerAdena int32, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	w := newWriter()
	countOffset := layout.EncodeWarehouseWithdrawListHead(w, whType, playerAdena)
	return frameWarehouseRows(w, countOffset, items, templates)
}

// frameWarehouseRows writes the rows of a deposit or withdraw list started in
// w and patches its count. An item whose template templates no longer holds
// (one a reload removed) is left out.
func frameWarehouseRows(w *wire.Writer, countOffset int, items []*item.Instance, templates *item.Table) (wire.Frame, error) {
	if _, err := wire.Uint16Count(len(items)); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	var written int
	var row layout.WarehouseItem
	for _, inst := range items {
		if fillWarehouseItem(&row, inst, templates) {
			layout.EncodeWarehouseItem(w, &row)
			written++
		}
	}
	w.PatchUint16(countOffset, uint16(written))
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

// fillWarehouseItem sets row to inst's row and reports whether it has one: a
// nil item, or one whose template templates no longer holds, has none.
func fillWarehouseItem(row *layout.WarehouseItem, inst *item.Instance, templates *item.Table) bool {
	if inst == nil {
		return false
	}
	st := inst.Snapshot()
	tmpl, ok := templates.Get(st.TemplateID)
	if !ok {
		return false
	}
	fillTradeItem(&row.TradeItem, tmpl, st.ObjectID, st.TemplateID, st.Count, st.EnchantLevel, st.CustomType1, st.CustomType2)
	row.Augmentation = 0
	if st.Augmentation != nil {
		row.Augmentation = st.Augmentation.Attributes
	}
	return true
}
