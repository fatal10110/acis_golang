package clientpackets

import (
	"fmt"

	"github.com/fatal10110/acis_golang/shared/wire"
)

// RequestLinkHTML asks the server to send a cached datapack HTML page.
type RequestLinkHTML struct {
	Link string
}

// RequestBypassToServer asks the server to route a client bypass command.
type RequestBypassToServer struct {
	Command string
}

// DecodeRequestLinkHTML parses a raw RequestLinkHtml payload (opcode byte
// included).
func DecodeRequestLinkHTML(payload []byte) (RequestLinkHTML, error) {
	r := newReader(payload)
	req := RequestLinkHTML{Link: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestLinkHTML{}, fmt.Errorf("clientpackets: RequestLinkHtml: %w", err)
	}
	return req, nil
}

// EncodeRequestLinkHTML writes the payload DecodeRequestLinkHTML parses.
func EncodeRequestLinkHTML(w *wire.Writer, req RequestLinkHTML) {
	w.WriteUint8(OpcodeRequestLinkHtml)
	w.WriteString(req.Link)
}

// DecodeRequestBypassToServer parses a raw RequestBypassToServer payload
// (opcode byte included).
func DecodeRequestBypassToServer(payload []byte) (RequestBypassToServer, error) {
	r := newReader(payload)
	req := RequestBypassToServer{Command: r.ReadString()}
	if err := r.Err(); err != nil {
		return RequestBypassToServer{}, fmt.Errorf("clientpackets: RequestBypassToServer: %w", err)
	}
	return req, nil
}

// EncodeRequestBypassToServer writes the payload
// DecodeRequestBypassToServer parses.
func EncodeRequestBypassToServer(w *wire.Writer, req RequestBypassToServer) {
	w.WriteUint8(OpcodeRequestBypassToServer)
	w.WriteString(req.Command)
}
