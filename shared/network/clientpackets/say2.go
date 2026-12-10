package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeSay2 is a chat line the player says.
const OpcodeSay2 = opcode.GameClientSay2

// say2Tell is the whisper channel, the only one whose line names a target.
const say2Tell = 2

// Say2 is a chat line: its text, the channel it is said on and, for a
// whisper, the name it is addressed to.
type Say2 struct {
	Text   string
	Type   int32
	Target string
}

// DecodeSay2 parses a raw Say2 payload (opcode byte included).
func DecodeSay2(payload []byte) (Say2, error) {
	r := newReader(payload)
	req := Say2{Text: r.ReadString()}
	req.Type = r.ReadInt32()
	if req.Type == say2Tell {
		req.Target = r.ReadString()
	}
	if err := r.Err(); err != nil {
		return Say2{}, fmt.Errorf("clientpackets: Say2: %w", err)
	}
	return req, nil
}

// EncodeSay2 writes the payload DecodeSay2 parses.
// Target is on the wire for a whisper only.
func EncodeSay2(w *wire.Writer, req Say2) {
	w.WriteUint8(OpcodeSay2)
	w.WriteString(req.Text)
	w.WriteInt32(req.Type)
	if req.Type == say2Tell {
		w.WriteString(req.Target)
	}
}
