package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Extended client packet opcodes of the castle manor setting windows.
const (
	OpcodeRequestSetSeed = opcode.GameClientRequestSetSeed
	OpcodeRequestSetCrop = opcode.GameClientRequestSetCrop
)

const (
	// manorSetHeaderSize is the sub-opcode, manor id and row count.
	manorSetHeaderSize = 2 + 2*4
	setSeedRowSize     = 3 * 4
	setCropRowSize     = 3*4 + 1
)

// ManorSeedSetting is one seed a castle offers for the next manor period:
// Sales seeds at Price each.
type ManorSeedSetting struct {
	SeedID, Sales, Price int32
}

// RequestSetSeed sets the seeds castle ManorID sells over the next manor
// period.
type RequestSetSeed struct {
	ManorID int32
	Items   []ManorSeedSetting
}

// ManorCropSetting is one crop a castle wants for the next manor period:
// Sales crops at Price each, paid with reward type Reward.
type ManorCropSetting struct {
	CropID, Sales, Price int32
	Reward               byte
}

// RequestSetCrop sets the crops castle ManorID buys over the next manor
// period.
type RequestSetCrop struct {
	ManorID int32
	Items   []ManorCropSetting
}

// DecodeRequestSetSeed parses a raw RequestSetSeed payload (opcode byte
// included) of at most maxItems rows (player.InventorySlots.MaxItemInPacket).
// A row count out of range or not matching the bytes left refuses the
// request; a row naming no item or a negative amount or price, or a seed
// named twice, discards it (ErrDiscarded).
func DecodeRequestSetSeed(payload []byte, maxItems int) (RequestSetSeed, error) {
	const name = "RequestSetSeed"
	r, err := newExtendedReader(payload, name, OpcodeRequestSetSeed, manorSetHeaderSize)
	if err != nil {
		return RequestSetSeed{}, err
	}
	req := RequestSetSeed{ManorID: r.ReadInt32()}
	count := r.ReadInt32()
	if err := validateShopRows(name, count, maxItems, setSeedRowSize, r.Remaining()); err != nil {
		return RequestSetSeed{}, err
	}
	req.Items = make([]ManorSeedSetting, count)
	seen := make(map[int32]struct{}, count)
	for i := range req.Items {
		row := ManorSeedSetting{SeedID: r.ReadInt32(), Sales: r.ReadInt32(), Price: r.ReadInt32()}
		if row.SeedID < 1 || row.Sales < 0 || row.Price < 0 {
			return RequestSetSeed{}, discarded(fmt.Errorf("clientpackets: %s: invalid row seed=%d sales=%d price=%d", name, row.SeedID, row.Sales, row.Price))
		}
		if _, dup := seen[row.SeedID]; dup {
			return RequestSetSeed{}, discarded(fmt.Errorf("clientpackets: %s: seed %d named twice", name, row.SeedID))
		}
		seen[row.SeedID] = struct{}{}
		req.Items[i] = row
	}
	if err := r.Err(); err != nil {
		return RequestSetSeed{}, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return req, nil
}

// EncodeRequestSetSeed writes the payload DecodeRequestSetSeed parses.
func EncodeRequestSetSeed(w *wire.Writer, req RequestSetSeed) {
	writeExtended(w, OpcodeRequestSetSeed)
	w.WriteInt32(req.ManorID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.SeedID, row.Sales, row.Price)
	}
}

// DecodeRequestSetCrop parses a raw RequestSetCrop payload (opcode byte
// included) of at most maxItems rows, refused as DecodeRequestSetSeed
// refuses. A crop with no sales is left out of Items before the repeat
// check, so only a crop named twice with sales refuses the request.
func DecodeRequestSetCrop(payload []byte, maxItems int) (RequestSetCrop, error) {
	const name = "RequestSetCrop"
	r, err := newExtendedReader(payload, name, OpcodeRequestSetCrop, manorSetHeaderSize)
	if err != nil {
		return RequestSetCrop{}, err
	}
	req := RequestSetCrop{ManorID: r.ReadInt32()}
	count := r.ReadInt32()
	if err := validateShopRows(name, count, maxItems, setCropRowSize, r.Remaining()); err != nil {
		return RequestSetCrop{}, err
	}
	req.Items = make([]ManorCropSetting, 0, count)
	seen := make(map[int32]struct{}, count)
	for range count {
		row := ManorCropSetting{CropID: r.ReadInt32(), Sales: r.ReadInt32(), Price: r.ReadInt32(), Reward: r.ReadUint8()}
		if row.CropID < 1 || row.Sales < 0 || row.Price < 0 {
			return RequestSetCrop{}, discarded(fmt.Errorf("clientpackets: %s: invalid row crop=%d sales=%d price=%d", name, row.CropID, row.Sales, row.Price))
		}
		if row.Sales == 0 {
			continue
		}
		if _, dup := seen[row.CropID]; dup {
			return RequestSetCrop{}, discarded(fmt.Errorf("clientpackets: %s: crop %d named twice", name, row.CropID))
		}
		seen[row.CropID] = struct{}{}
		req.Items = append(req.Items, row)
	}
	if err := r.Err(); err != nil {
		return RequestSetCrop{}, fmt.Errorf("clientpackets: %s: %w", name, err)
	}
	return req, nil
}

// EncodeRequestSetCrop writes the payload DecodeRequestSetCrop parses.
// The decoder drops a row whose Sales is zero.
func EncodeRequestSetCrop(w *wire.Writer, req RequestSetCrop) {
	writeExtended(w, OpcodeRequestSetCrop)
	w.WriteInt32(req.ManorID)
	w.WriteInt32(int32(len(req.Items)))
	for _, row := range req.Items {
		writeInt32s(w, row.CropID, row.Sales, row.Price)
		w.WriteUint8(row.Reward)
	}
}
