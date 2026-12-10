package clientpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// Olympiad spectating client packet sub-opcodes; neither carries a body.
const (
	// OpcodeRequestOlympiadObserverEnd leaves the stadium the player
	// watches.
	OpcodeRequestOlympiadObserverEnd = opcode.GameClientRequestOlympiadObserverEnd
	// OpcodeRequestOlympiadMatchList asks a spectator for the stadiums'
	// list.
	OpcodeRequestOlympiadMatchList = opcode.GameClientRequestOlympiadMatchList
)
