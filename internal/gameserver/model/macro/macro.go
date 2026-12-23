// Package macro holds a player's client macros: the ordered macro list, the
// rules a client macro edit must pass, and the persisted command format.
package macro

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/fatal10110/acis_golang/internal/commons/utf16"
)

// ErrRowRefused reports a macro the database refuses for its data however
// often it is written.
var ErrRowRefused = errors.New("macro: row refused")

// Command types a macro line can carry.
const (
	CommandSkill    = 1
	CommandAction   = 3
	CommandShortcut = 4
)

const (
	// maxCommandText is the most UTF-16 code units of command text, summed
	// over the decoded lines, an edit may carry.
	maxCommandText = 255
	// maxMacros is the macro count past which an edit is refused: the
	// refusal is for a list already holding more than this many, so a
	// list may grow to one past it.
	maxMacros = 24
	// maxDescription is the most UTF-16 code units a description may hold.
	maxDescription = 32
	// maxName and maxAcronym are the most characters the name and acronym
	// columns hold, counted as the database counts them: a character is one
	// whatever its UTF-16 length.
	maxName    = 40
	maxAcronym = 4
	// maxStoredCommands is the most UTF-16 code units the persisted command
	// column receives; a longer serialization is cut there.
	maxStoredCommands = 255
	// firstID is where new macro ids start.
	firstID = 1000
	// firstRevision is a new list's revision; every update the client is
	// sent advances it first.
	firstRevision = 1
)

// Command is one macro line. Lines are numbered by position: the line
// number a client edit carries is not kept.
type Command struct {
	Type int32
	// D1 is the skill id, or the shortcut page.
	D1 int32
	// D2 is the shortcut slot.
	D2   int32
	Text string
}

// Macro is one client macro.
type Macro struct {
	ID          int32
	Icon        int32
	Name        string
	Description string
	Acronym     string
	Commands    []Command
}

// Refusal is why a macro edit was refused.
type Refusal int

// Edit refusals, in the order they are checked.
const (
	Accepted Refusal = iota
	// CommandsTooLong: the decoded lines carry more than 255 code units of
	// command text.
	CommandsTooLong
	// TooMany: the list already holds more than 24 macros.
	TooMany
	// NameMissing: the macro has no name.
	NameMissing
	// NameTaken: another macro of the list has the same name, ignoring
	// case.
	NameTaken
	// DescriptionTooLong: the description is longer than 32 code units.
	DescriptionTooLong
	// LabelTooLong: the name is longer than 40 characters or the acronym
	// longer than 4, so the macro could not be stored (parity exception,
	// #4671).
	LabelTooLong
)

// Row is one character_macroses row as read back.
type Row struct {
	ID          int32
	Icon        int32
	Name        string
	Description string
	Acronym     string
	// Commands is the persisted command text; Valid is false when the
	// column is NULL.
	Commands      string
	CommandsValid bool
}

// List is a player's macros in insertion order. It is owned by the player's
// queue; callers serialize access the same way they serialize the player's
// packet handling.
type List struct {
	order    []int32
	byID     map[int32]Macro
	revision int32
	nextID   int32
}

// NewList returns an empty list.
func NewList() *List {
	return &List{byID: make(map[int32]Macro), revision: firstRevision, nextID: firstID}
}

// Restore fills an empty list from rows, in row order. A row whose command
// column is NULL or does not decode is left out and every later row is
// still restored; the error names each row left out.
func Restore(rows []Row) (*List, error) {
	l := NewList()
	var errs []error
	for _, row := range rows {
		if !row.CommandsValid {
			errs = append(errs, errNullCommands(row.ID))
			continue
		}
		cmds, err := DecodeCommands(row.Commands)
		if err != nil {
			errs = append(errs, fmt.Errorf("macro %d: %w", row.ID, err))
			continue
		}
		l.put(Macro{ID: row.ID, Icon: row.Icon, Name: row.Name, Description: row.Description, Acronym: row.Acronym, Commands: cmds})
	}
	return l, errors.Join(errs...)
}

// Len reports how many macros the list holds.
func (l *List) Len() int {
	if l == nil {
		return 0
	}
	return len(l.order)
}

// Has reports whether the list holds a macro with id.
func (l *List) Has(id int32) bool {
	if l == nil {
		return false
	}
	_, ok := l.byID[id]
	return ok
}

// All returns the macros in list order.
func (l *List) All() []Macro {
	if l == nil {
		return nil
	}
	out := make([]Macro, 0, len(l.order))
	for _, id := range l.order {
		out = append(out, l.byID[id])
	}
	return out
}

// Check reports whether m, decoded from a client edit whose lines carried
// commandText code units of command text, may be registered.
func (l *List) Check(m Macro, commandText int) Refusal {
	switch {
	case commandText > maxCommandText:
		return CommandsTooLong
	case l.Len() > maxMacros:
		return TooMany
	case m.Name == "":
		return NameMissing
	case l.nameTaken(m):
		return NameTaken
	case utf16.Len(m.Description) > maxDescription:
		return DescriptionTooLong
	case utf8.RuneCountInString(m.Name) > maxName, utf8.RuneCountInString(m.Acronym) > maxAcronym:
		return LabelTooLong
	}
	return Accepted
}

func (l *List) nameTaken(m Macro) bool {
	for _, id := range l.order {
		other := l.byID[id]
		if other.ID != m.ID && equalFoldUTF16(other.Name, m.Name) {
			return true
		}
	}
	return false
}

// Register adds m, or replaces the macro with its id, and returns it as
// stored. A macro with id 0 gets the next free id from 1000 upward.
func (l *List) Register(m Macro) Macro {
	if m.ID == 0 {
		m.ID = l.nextID
		l.nextID++
		for l.Has(m.ID) {
			m.ID = l.nextID
			l.nextID++
		}
	}
	l.put(m)
	return m
}

func (l *List) put(m Macro) {
	if _, ok := l.byID[m.ID]; !ok {
		l.order = append(l.order, m.ID)
	}
	l.byID[m.ID] = m
}

// Delete removes the macro with id and reports whether there was one.
func (l *List) Delete(id int32) bool {
	if !l.Has(id) {
		return false
	}
	delete(l.byID, id)
	for i, have := range l.order {
		if have == id {
			l.order = append(l.order[:i], l.order[i+1:]...)
			break
		}
	}
	return true
}

// NextRevision advances the list's revision and returns it: every macro
// list the client is sent carries a fresh one.
func (l *List) NextRevision() int32 {
	l.revision++
	return l.revision
}

// EncodeCommands serializes cmds into the persisted command text: each line
// as type,d1,d2 then ",text" when it has text, closed by ';', and the whole
// cut to 255 UTF-16 code units. In the text, ',' and ';' are written as
// "\," and "\;", and a backslash that would read as an escape (one before
// '\', ',' or ';', or ending the text) as "\\"; text without them is
// written as is. A cut never keeps the backslash of an escape without the
// character it escapes. A cut through a surrogate pair leaves U+FFFD in its
// place.
func EncodeCommands(cmds []Command) string {
	var sb strings.Builder
	for _, c := range cmds {
		sb.WriteString(strconv.Itoa(int(c.Type)))
		sb.WriteByte(',')
		sb.WriteString(strconv.Itoa(int(c.D1)))
		sb.WriteByte(',')
		sb.WriteString(strconv.Itoa(int(c.D2)))
		if c.Text != "" {
			sb.WriteByte(',')
			writeEscaped(&sb, c.Text)
		}
		sb.WriteByte(';')
	}
	full := sb.String()
	return trimSplitEscape(utf16.Cut(full, maxStoredCommands), full)
}

// writeEscaped writes text with its separators escaped. A backslash is
// escaped only where it would otherwise start an escape, so the stored
// form of text that holds no separator does not change.
func writeEscaped(sb *strings.Builder, text string) {
	for i := 0; i < len(text); i++ {
		b := text[i]
		switch {
		case b == ',' || b == ';':
			sb.WriteByte(escape)
		case b == escape && (i+1 == len(text) || escapable(text[i+1])):
			sb.WriteByte(escape)
		}
		sb.WriteByte(b)
	}
}

// trimSplitEscape drops the last byte of cut, a prefix of full, when it is
// the backslash of an escape whose escaped character the cut left out.
func trimSplitEscape(cut, full string) string {
	if len(cut) == len(full) || !strings.HasSuffix(cut, string(escape)) {
		return cut
	}
	for i := 0; i < len(cut); i++ {
		if cut[i] == escape && i+1 < len(full) && escapable(full[i+1]) {
			if i+1 == len(cut) {
				return cut[:i]
			}
			i++
		}
	}
	return cut
}

// escape starts a two-byte escape of the next byte when that byte is
// escapable; anywhere else it is a literal backslash.
const escape = '\\'

func escapable(b byte) bool {
	return b == escape || b == ',' || b == ';'
}

// DecodeCommands parses persisted command text. Lines are split on ';' and
// fields on ','; an escaped separator splits nothing, and empty pieces are
// skipped either way. A line with fewer than three fields is skipped; its
// fourth field, if any, is its text, unescaped, and any later field is
// lost. A type, d1 or d2 that is not a decimal int32 fails the whole
// decode.
func DecodeCommands(s string) ([]Command, error) {
	var out []Command
	for _, line := range tokens(s, ';') {
		fields := tokens(line, ',')
		if len(fields) < 3 {
			continue
		}
		var nums [3]int32
		for i := range nums {
			n, err := strconv.ParseInt(fields[i], 10, 32)
			if err != nil {
				return nil, errBadCommand(line, err)
			}
			nums[i] = int32(n)
		}
		c := Command{Type: nums[0], D1: nums[1], D2: nums[2]}
		if len(fields) > 3 {
			c.Text = unescape(fields[3])
		}
		out = append(out, c)
	}
	return out, nil
}

// unescape replaces each escape in s with the byte it escapes.
func unescape(s string) string {
	if !strings.ContainsRune(s, escape) {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == escape && i+1 < len(s) && escapable(s[i+1]) {
			i++
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func errNullCommands(id int32) error {
	return fmt.Errorf("macro %d: no command text", id)
}

func errBadCommand(line string, err error) error {
	return fmt.Errorf("macro command %q: %w", line, err)
}

// tokens splits s on every sep that is not escaped and drops the empty
// pieces. Escapes stay in the pieces.
func tokens(s string, sep byte) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		switch {
		case i == len(s) || s[i] == sep:
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		case s[i] == escape && i+1 < len(s) && escapable(s[i+1]):
			i++
		}
	}
	return out
}

// equalFoldUTF16 compares a and b ignoring case code point by code point,
// matching on equal code points, equal upper cases, or equal lower cases
// of the upper cases; strings of different UTF-16 length never match.
func equalFoldUTF16(a, b string) bool {
	if utf16.Len(a) != utf16.Len(b) {
		return false
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return false
	}
	for i := range ra {
		c1, c2 := ra[i], rb[i]
		if c1 == c2 {
			continue
		}
		u1, u2 := unicode.ToUpper(c1), unicode.ToUpper(c2)
		if u1 == u2 || unicode.ToLower(u1) == unicode.ToLower(u2) {
			continue
		}
		return false
	}
	return true
}
