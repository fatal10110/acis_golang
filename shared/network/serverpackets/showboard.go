package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The links of the board window's tab bar, sent ahead of every page.
var showBoardTabs = [...]string{
	"bypass _bbshome",
	"bypass _bbsgetfav",
	"bypass _bbsloc",
	"bypass _bbsclan",
	"bypass _bbsmemo",
	"bypass _maillist_0_1_0_",
	"bypass _friendlist_0_",
	"bypass _bbsgetfav_add",
}

// ShowBoard is one part of a community board window.
type ShowBoard struct {
	// Content is the part's id, a backspace and its text, in UTF-16 code
	// units: a page cut into parts may split a surrogate pair, one half
	// ending a part and the other starting the next.
	Content []uint16
}

// EncodeShowBoard writes a ShowBoard payload.
func EncodeShowBoard(w *wire.Writer, p ShowBoard) {
	writeShowBoardHead(w)
	w.WriteUTF16(p.Content)
}

// EncodeShowBoardText writes the ShowBoard payload of content held as a
// string, without converting it to code units first.
func EncodeShowBoardText(w *wire.Writer, content string) {
	writeShowBoardHead(w)
	w.WriteString(content)
}

func writeShowBoardHead(w *wire.Writer) {
	w.WriteUint8(opcode.GameServerShowBoard)
	w.WriteUint8(1)
	for _, tab := range showBoardTabs {
		w.WriteString(tab)
	}
}

// DecodeShowBoard parses a ShowBoard payload.
func DecodeShowBoard(payload []byte) (ShowBoard, error) {
	r := newReader("ShowBoard", opcode.GameServerShowBoard, payload)
	if got := r.ReadUint8(); r.Err() == nil && got != 1 {
		r.fail("fixed byte holds %d, want 1", got)
	}
	for _, tab := range showBoardTabs {
		if got := r.ReadString(); r.Err() == nil && got != tab {
			r.fail("tab link holds %q, want %q", got, tab)
		}
	}
	return decoded(&r, ShowBoard{Content: r.ReadUTF16()})
}
