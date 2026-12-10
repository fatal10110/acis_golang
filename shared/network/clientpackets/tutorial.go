package clientpackets

import (
	"fmt"
	"strconv"

	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The tutorial window's opcodes.
const (
	// OpcodeRequestTutorialLinkHTML follows a link of the tutorial window.
	OpcodeRequestTutorialLinkHTML = opcode.GameClientRequestTutorialLinkHTML
	// OpcodeRequestTutorialPassCmdToServer sends a command of the
	// tutorial window.
	OpcodeRequestTutorialPassCmdToServer = opcode.GameClientRequestTutorialPassCmdToServer
	// OpcodeRequestTutorialQuestionMark reports a clicked question mark.
	OpcodeRequestTutorialQuestionMark = opcode.GameClientRequestTutorialQuestionMark
	// OpcodeRequestTutorialClientEvent reports a client event the server
	// enabled.
	OpcodeRequestTutorialClientEvent = opcode.GameClientRequestTutorialClientEvent
)

// TutorialEvent is one of the four tutorial requests, as the event name it
// hands the player's tutorial quest.
type TutorialEvent struct {
	Name string
}

// DecodeRequestTutorialLinkHTML parses RequestTutorialLinkHtml (opcode byte
// included): the event is the link as sent.
func DecodeRequestTutorialLinkHTML(payload []byte) (TutorialEvent, error) {
	return decodeTutorialString(payload, "RequestTutorialLinkHtml")
}

// EncodeRequestTutorialLinkHTML writes the payload
// DecodeRequestTutorialLinkHTML parses.
func EncodeRequestTutorialLinkHTML(w *wire.Writer, req TutorialEvent) {
	w.WriteUint8(OpcodeRequestTutorialLinkHTML)
	w.WriteString(req.Name)
}

// DecodeRequestTutorialPassCmdToServer parses RequestTutorialPassCmdToServer
// (opcode byte included): the event is the command as sent.
func DecodeRequestTutorialPassCmdToServer(payload []byte) (TutorialEvent, error) {
	return decodeTutorialString(payload, "RequestTutorialPassCmdToServer")
}

// EncodeRequestTutorialPassCmdToServer writes the payload
// DecodeRequestTutorialPassCmdToServer parses.
func EncodeRequestTutorialPassCmdToServer(w *wire.Writer, req TutorialEvent) {
	w.WriteUint8(OpcodeRequestTutorialPassCmdToServer)
	w.WriteString(req.Name)
}

// DecodeRequestTutorialQuestionMark parses RequestTutorialQuestionMark
// (opcode byte included): the event is "QM" and the mark's number.
func DecodeRequestTutorialQuestionMark(payload []byte) (TutorialEvent, error) {
	return decodeTutorialNumber(payload, "RequestTutorialQuestionMark", "QM")
}

// EncodeRequestTutorialQuestionMark writes the payload
// DecodeRequestTutorialQuestionMark parses for mark number: the decoded event
// is "QM" followed by it.
func EncodeRequestTutorialQuestionMark(w *wire.Writer, number int32) {
	w.WriteUint8(OpcodeRequestTutorialQuestionMark)
	w.WriteInt32(number)
}

// DecodeRequestTutorialClientEvent parses RequestTutorialClientEvent
// (opcode byte included): the event is "CE" and the client event's number.
func DecodeRequestTutorialClientEvent(payload []byte) (TutorialEvent, error) {
	return decodeTutorialNumber(payload, "RequestTutorialClientEvent", "CE")
}

// EncodeRequestTutorialClientEvent writes the payload
// DecodeRequestTutorialClientEvent parses for client event number: the decoded
// event is "CE" followed by it.
func EncodeRequestTutorialClientEvent(w *wire.Writer, number int32) {
	w.WriteUint8(OpcodeRequestTutorialClientEvent)
	w.WriteInt32(number)
}

func decodeTutorialString(payload []byte, packet string) (TutorialEvent, error) {
	r := newReader(payload)
	e := TutorialEvent{Name: r.ReadString()}
	if err := r.Err(); err != nil {
		return TutorialEvent{}, fmt.Errorf("clientpackets: %s: %w", packet, err)
	}
	return e, nil
}

func decodeTutorialNumber(payload []byte, packet, prefix string) (TutorialEvent, error) {
	r := newReader(payload)
	if r.Remaining() < 4 {
		return TutorialEvent{}, fmt.Errorf("clientpackets: %s: need 4 bytes, got %d: %w", packet, r.Remaining(), wire.ErrShortPacket)
	}
	return TutorialEvent{Name: prefix + strconv.Itoa(int(r.ReadInt32()))}, nil
}
