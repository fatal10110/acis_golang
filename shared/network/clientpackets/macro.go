package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Macro window and recommendation opcodes.
const (
	OpcodeRequestEvaluate    = opcode.GameClientRequestEvaluate
	OpcodeRequestMakeMacro   = opcode.GameClientRequestMakeMacro
	OpcodeRequestDeleteMacro = opcode.GameClientRequestDeleteMacro
	maxMakeMacroCommandsRead = 12
)

// MacroCommand is one decoded macro line. The line number the client
// sends ahead of it is read and dropped.
type MacroCommand struct {
	Type int32
	D1   int32
	D2   int32
	Text string
}

// RequestMakeMacro creates a macro (ID 0) or replaces the macro with ID.
type RequestMakeMacro struct {
	ID          int32
	Name        string
	Description string
	Acronym     string
	Icon        int32
	// Commands holds at most 12 lines: a larger count is read as 12 and
	// the lines past it are ignored.
	Commands []MacroCommand
}

// DecodeRequestMakeMacro parses a raw RequestMakeMacro payload (opcode byte
// included).
func DecodeRequestMakeMacro(payload []byte) (RequestMakeMacro, error) {
	r := newReader(payload)
	req := RequestMakeMacro{
		ID:          r.ReadInt32(),
		Name:        r.ReadString(),
		Description: r.ReadString(),
		Acronym:     r.ReadString(),
		Icon:        int32(r.ReadUint8()),
	}
	count := min(int(r.ReadUint8()), maxMakeMacroCommandsRead)
	for range count {
		if r.Err() != nil {
			break
		}
		r.ReadUint8() // line number
		req.Commands = append(req.Commands, MacroCommand{
			Type: int32(r.ReadUint8()),
			D1:   r.ReadInt32(),
			D2:   int32(r.ReadUint8()),
			Text: r.ReadString(),
		})
	}
	if err := r.Err(); err != nil {
		return RequestMakeMacro{}, fmt.Errorf("clientpackets: RequestMakeMacro: %w", err)
	}
	return req, nil
}

// EncodeRequestMakeMacro writes the payload DecodeRequestMakeMacro parses.
// Icon, a command's Type and its D2 are one byte each on the wire. Commands past
// the twelfth, which the decoder ignores, are not written.
func EncodeRequestMakeMacro(w *wire.Writer, req RequestMakeMacro) {
	w.WriteUint8(OpcodeRequestMakeMacro)
	w.WriteInt32(req.ID)
	w.WriteString(req.Name)
	w.WriteString(req.Description)
	w.WriteString(req.Acronym)
	w.WriteUint8(byte(req.Icon))
	commands := req.Commands[:min(len(req.Commands), maxMakeMacroCommandsRead)]
	w.WriteUint8(byte(len(commands)))
	for i, c := range commands {
		w.WriteUint8(byte(i + 1)) // line number
		w.WriteUint8(byte(c.Type))
		w.WriteInt32(c.D1)
		w.WriteUint8(byte(c.D2))
		w.WriteString(c.Text)
	}
}

// RequestDeleteMacro deletes the macro with ID.
type RequestDeleteMacro struct {
	ID int32
}

// DecodeRequestDeleteMacro parses a raw RequestDeleteMacro payload (opcode
// byte included).
func DecodeRequestDeleteMacro(payload []byte) (RequestDeleteMacro, error) {
	r := newReader(payload)
	req := RequestDeleteMacro{ID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestDeleteMacro{}, fmt.Errorf("clientpackets: RequestDeleteMacro: %w", err)
	}
	return req, nil
}

// EncodeRequestDeleteMacro writes the payload
// DecodeRequestDeleteMacro parses.
func EncodeRequestDeleteMacro(w *wire.Writer, req RequestDeleteMacro) {
	w.WriteUint8(OpcodeRequestDeleteMacro)
	w.WriteInt32(req.ID)
}

// RequestEvaluate recommends the player with TargetID.
type RequestEvaluate struct {
	TargetID int32
}

// DecodeRequestEvaluate parses a raw RequestEvaluate payload (opcode byte
// included).
func DecodeRequestEvaluate(payload []byte) (RequestEvaluate, error) {
	r := newReader(payload)
	req := RequestEvaluate{TargetID: r.ReadInt32()}
	if err := r.Err(); err != nil {
		return RequestEvaluate{}, fmt.Errorf("clientpackets: RequestEvaluate: %w", err)
	}
	return req, nil
}

// EncodeRequestEvaluate writes the payload DecodeRequestEvaluate parses.
func EncodeRequestEvaluate(w *wire.Writer, req RequestEvaluate) {
	w.WriteUint8(OpcodeRequestEvaluate)
	w.WriteInt32(req.TargetID)
}
