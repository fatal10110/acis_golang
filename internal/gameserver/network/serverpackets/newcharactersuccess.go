package serverpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeNewCharacterSuccess is the wire opcode for NewCharacterSuccess,
// listing the professions the character-creation screen offers.
const OpcodeNewCharacterSuccess = opcode.GameServerNewCharacterSuccess

// creationScreenClassIDs are the profession ids the creation screen expects,
// in the exact order and count it expects them: 10 entries for 9 distinct
// root professions. The Human Fighter id (0) is listed twice — that
// duplication is the client's own contract, not a mistake introduced here.
var creationScreenClassIDs = [...]int{0, 0, 10, 18, 25, 31, 38, 44, 49, 53}

// CreationClass is one profession row of the creation screen: the race of
// its line, its id and its base stats.
type CreationClass struct {
	Race, ClassID                int32
	STR, DEX, CON, INT, WIT, MEN int
}

// FrameNewCharacterSuccess builds the NewCharacterSuccess packet as an owned
// frame, resolving each creation-screen profession id through class. The
// first error class returns aborts the build: no frame is returned and
// nothing needs releasing.
func FrameNewCharacterSuccess(class func(classID int) (CreationClass, error)) (wire.Frame, error) {
	w := newFrameWriter(OpcodeNewCharacterSuccess)
	if err := writeNewCharacterSuccess(w, class); err != nil {
		releaseFrameWriter(w)
		return wire.Frame{}, err
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter), nil
}

func writeNewCharacterSuccess(w *wire.Writer, class func(classID int) (CreationClass, error)) error {
	w.WriteInt32(int32(len(creationScreenClassIDs)))

	for _, id := range creationScreenClassIDs {
		row, err := class(id)
		if err != nil {
			return fmt.Errorf("serverpackets: NewCharacterSuccess: %w", err)
		}

		w.WriteInt32(row.Race)
		w.WriteInt32(row.ClassID)
		writeBaseStat(w, row.STR)
		writeBaseStat(w, row.DEX)
		writeBaseStat(w, row.CON)
		writeBaseStat(w, row.INT)
		writeBaseStat(w, row.WIT)
		writeBaseStat(w, row.MEN)
	}
	return nil
}

// writeBaseStat writes one profession-picker stat row: the profession's
// base value bracketed by two fixed values the client expects around it.
func writeBaseStat(w *wire.Writer, value int) {
	w.WriteInt32(0x46)
	w.WriteInt32(int32(value))
	w.WriteInt32(0x0a)
}
