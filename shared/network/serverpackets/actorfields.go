package serverpackets

import "github.com/fatal10110/acis_golang/shared/wire"

// Fields the character status layouts share.

// paperdoll reads one int32 per equip-array position, in the wire's order.
func (r *reader) paperdoll() (slots [CharSelectPaperdollSlots]int32) {
	for i := range slots {
		slots[i] = r.ReadInt32()
	}
	return slots
}

// zeros16 reads n uint16 fields the layout always leaves 0.
func (r *reader) zeros16(n int) {
	for range n {
		r.fixed16(0)
	}
}

// writeHandAugmentations writes the per-slot augmentation block: only the
// two weapon hands can hold one, and the zeros around them are the slots
// that cannot.
func writeHandAugmentations(w *wire.Writer, right, left int32) {
	w.WriteInt32(right)
	for range 12 {
		w.WriteUint16(0)
	}
	w.WriteInt32(left)
	for range 4 {
		w.WriteUint16(0)
	}
}

func (r *reader) handAugmentations() (right, left int32) {
	right = r.ReadInt32()
	r.zeros16(12)
	left = r.ReadInt32()
	r.zeros16(4)
	return right, left
}

// writeCubicIDs writes a player's active cubics: their count, then each id.
// The sender checks that the count fits a uint16.
func writeCubicIDs(w *wire.Writer, ids []int) {
	w.WriteUint16(uint16(len(ids)))
	for _, id := range ids {
		w.WriteUint16(uint16(id))
	}
}

func (r *reader) cubicIDs() []int {
	return rows16(r, 2, func() int { return int(r.ReadUint16()) })
}
