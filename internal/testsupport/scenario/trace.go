package scenario

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptcontract"
)

// renders are the opcodes a step compares: the dialog's, the quest's, the
// tutorial's and the item messages, the radar marks, the drops, the casts,
// the NPC chat lines a script makes, the player's own teleports, the camera
// shots, the social animations, the earthquakes, and the appearing, stance
// changes, dying and leaving of the NPCs a script spawns, and the warehouse withdrawal list. The rest (selection, approach, movement, the deferred
// inventory and status updates) is not the script's.
var renders = []byte{
	serverpackets.OpcodeActionFailed, serverpackets.OpcodeNpcHtmlMessage, serverpackets.OpcodeSystemMessage,
	serverpackets.OpcodePlaySound, serverpackets.OpcodeQuestList, 0xfe,
	serverpackets.OpcodeTutorialShowHTML, serverpackets.OpcodeTutorialShowQuestionMark,
	serverpackets.OpcodeTutorialEnableClientEvent, serverpackets.OpcodeTutorialCloseHTML,
	serverpackets.OpcodeRadarControl, serverpackets.OpcodeDropItem, serverpackets.OpcodeMagicSkillUse,
	serverpackets.OpcodeNpcSay, serverpackets.OpcodeTeleportToLocation,
	serverpackets.OpcodeSpecialCamera, serverpackets.OpcodeSocialAction,
	serverpackets.OpcodeNPCInfo, serverpackets.OpcodeDeleteObject, serverpackets.OpcodeChangeMoveType,
	serverpackets.OpcodeDie, serverpackets.OpcodeEarthquake, serverpackets.OpcodeWarehouseWithdrawList,
}

// renderer renders the server packets of one run or trace as S lines.
type renderer struct {
	// roles names object ids.
	roles map[int32]string
	// placed holds the objects an npc line put in the world (a fresh one
	// after each kill included): their appearing is the run's own, not a
	// script's.
	placed map[int32]bool
	// byNPC names a template by the one npc line that has it: a NPC a
	// script spawns of such a template renders under that role.
	byNPC map[int32]string
	// spawned names the script-spawned NPCs a NpcInfo has shown, by object
	// id, so their DeleteObject renders too.
	spawned map[int32]string
	// dead holds the objects a Die packet has shown dead: their decay (a
	// corpse's DeleteObject) follows the template's corpse time, which a
	// fixture template does not share with the shipped one, so it is not
	// compared. The decay of an NPC whose line names a corpse time (decays
	// holds its role) is compared: both sides run that corpse time.
	dead   map[int32]bool
	decays map[string]bool
	// off turns the NpcInfo and DeleteObject rendering off: a trace that
	// lists no npc line's object (an older, hand-made one) cannot tell the
	// script-spawned NPCs from the world's.
	off bool
	// talk marks the packets of a step that is the client talking to an
	// NPC, whose own animation (a random social action) is not the
	// script's.
	talk bool
}

// newRenderer returns a renderer naming objects by roles, with no NPC
// placed and none named by template.
func newRenderer(roles map[int32]string) *renderer {
	return &renderer{roles: roles, placed: map[int32]bool{}, byNPC: map[int32]string{}, spawned: map[int32]string{}, dead: map[int32]bool{}, decays: map[string]bool{}}
}

// nameTemplates fills byNPC from the scenario's npc lines: a template two
// lines share names none. It also notes the lines with a corpse time.
func (rd *renderer) nameTemplates(npcs []NPC) {
	dup := map[int32]bool{}
	for _, n := range npcs {
		if n.Corpse != 0 {
			rd.decays[n.Role] = true
		}
		if _, ok := rd.byNPC[n.ID]; ok {
			dup[n.ID] = true
		}
		rd.byNPC[n.ID] = n.Role
	}
	for id := range dup {
		delete(rd.byNPC, id)
	}
}

// talkVerb reports whether a step of verb is the client talking to an NPC
// (or entering the world): the NPC answers with a random animation.
func talkVerb(verb string) bool {
	switch verb {
	case "action", "bypass", "link", "mark", "enter", "relog", "restart", "create":
		return true
	}
	return false
}

// render renders a server packet payload as an S line; false for a packet a
// step does not compare. A TeleportToLocation is compared only when it moves
// the player: where it lands. Another creature's teleport is the world's. A
// SocialAction is compared when the player's, or an NPC's outside a talk
// step. An NpcInfo and a DeleteObject are compared for the NPCs a script
// spawned (not the npc lines' own) that an npc line of the same template
// names.
func (rd *renderer) render(payload []byte) (string, bool, error) {
	if len(payload) >= 5 && payload[0] == serverpackets.OpcodeDie {
		if obj := int32(binary.LittleEndian.Uint32(payload[1:5])); !rd.decays[rd.roles[obj]] {
			rd.dead[obj] = true
		}
	}
	if len(payload) == 0 || !slices.Contains(renders, payload[0]) {
		return "", false, nil
	}
	roles := rd.roles
	switch payload[0] {
	case serverpackets.OpcodeTeleportToLocation:
		if len(payload) < 5 || roles[int32(binary.LittleEndian.Uint32(payload[1:5]))] != "player" {
			return "", false, nil
		}
	case serverpackets.OpcodeSocialAction:
		if len(payload) < 5 {
			return "", false, nil
		}
		obj := int32(binary.LittleEndian.Uint32(payload[1:5]))
		if name, named := roles[obj]; !named || (name != "player" && rd.talk) {
			return "", false, nil
		}
	case serverpackets.OpcodeNPCInfo, serverpackets.OpcodeDeleteObject, serverpackets.OpcodeChangeMoveType, serverpackets.OpcodeDie:
		var named bool
		if roles, named = rd.scripted(payload); !named {
			return "", false, nil
		}
	}
	line, err := scriptcontract.Packet(payload, roles)
	if err != nil {
		if payload[0] == 0xfe {
			return "", false, nil // an extended packet other than the quest mark
		}
		return "", false, err
	}
	return strings.TrimPrefix(line, "S "), true, nil
}

// appendRendered appends line to lines. A run of DeleteObject lines is kept
// sorted: the order a teleport empties the character's view in is not the
// script's.
func appendRendered(lines []string, line string) []string {
	lines = append(lines, line)
	if strings.HasPrefix(line, "DeleteObject ") {
		for i := len(lines) - 1; i > 0 && strings.HasPrefix(lines[i-1], "DeleteObject ") && lines[i-1] > lines[i]; i-- {
			lines[i-1], lines[i] = lines[i], lines[i-1]
		}
	}
	return lines
}

// scripted decides whether an NpcInfo or a DeleteObject is a script-spawned
// NPC's, naming it: false for an NPC an npc line placed and for a template
// no npc line names. It returns the roles to render the packet with.
func (rd *renderer) scripted(payload []byte) (map[int32]string, bool) {
	if len(payload) < 5 {
		return nil, false
	}
	obj := int32(binary.LittleEndian.Uint32(payload[1:5]))
	if rd.off || (payload[0] == serverpackets.OpcodeDeleteObject && rd.dead[obj]) {
		return nil, false
	}
	if rd.placed[obj] {
		if payload[0] == serverpackets.OpcodeDeleteObject {
			return rd.roles, true
		}
		return nil, false
	}
	name, ok := rd.spawned[obj]
	if !ok {
		if payload[0] != serverpackets.OpcodeNPCInfo || len(payload) < 9 {
			return nil, false
		}
		name, ok = rd.byNPC[int32(binary.LittleEndian.Uint32(payload[5:9]))-npcNameBase]
		if !ok {
			return nil, false
		}
		rd.spawned[obj] = name
	}
	return map[int32]string{obj: name}, true
}

// npcNameBase is added to an NPC template id in the client's NPC name id.
const npcNameBase = 1000000

// expandPage replaces a trailing "page=<path>" of an NpcHtmlMessage or a
// TutorialShowHtml line with the page's text, as the rendered packet writes
// it: in an NpcHtmlMessage, %objectId% filled in with the packet's NPC.
func expandPage(line string, pages map[string]string) (string, error) {
	head, path, ok := strings.Cut(line, " page=")
	npcPage := strings.HasPrefix(line, "NpcHtmlMessage obj=")
	if !ok || !npcPage && head != "TutorialShowHtml" {
		return line, nil
	}
	text, ok := pages[path]
	if !ok {
		return "", fmt.Errorf("page %s is not a page line of the scenario", path)
	}
	if npcPage {
		obj, _, _ := strings.Cut(strings.TrimPrefix(head, "NpcHtmlMessage obj="), " ")
		text = strings.ReplaceAll(text, "%objectId%", "{"+obj+"}")
	}
	return head + " html=" + scriptcontract.Quote(text), nil
}

// expandPackets is expandPage over a step's packets.
func expandPackets(lines []string, pages map[string]string) ([]string, error) {
	out := make([]string, len(lines))
	for i, l := range lines {
		var err error
		if out[i], err = expandPage(l, pages); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// traceStep is one client packet (or probe action) of a reference trace
// with what the server answered: the rendered packets, the journal
// statements, the memo writes and the pinned script draws, each
// "<bound>:<value>".
type traceStep struct {
	client string
	tasks  []traceTask
	stmts  []string
	memos  []string
	draws  []string
	heard  []string
	makers []string
	lives  []string
	spawns []string
	checks []string
}

// traceTask is the rendered packets one task of a trace sent, in the
// reference's order: the client packet's (or probe action's) own run, or a
// tick's. sent are those sent to the player, mates those sent to each mate
// by name. own reports a client packet's own run, which runs on the
// player's own queue.
type traceTask struct {
	sent  []string
	mates map[string][]string
	own   bool
}

var (
	traceAction   = regexp.MustCompile(`^C(?:@\S+)? Action (\d+) \(object (\d+)\)$`)
	tracePickup   = regexp.MustCompile(`^C Action item (\d+) \(object \d+\)$`)
	traceMate     = regexp.MustCompile(`^# mate (\S+) object (\d+)$`)
	traceKill     = regexp.MustCompile(`^# kill (\d+) \(object (\d+)\)$`)
	traceHit      = regexp.MustCompile(`^# hit (\d+) \(object (\d+)\) (\d+)$`)
	traceEvent    = regexp.MustCompile(`^# event (\d+) \(object (\d+)\) (\d+) (\S+) (\S+)$`)
	traceMakerEv  = regexp.MustCompile(`^# makerevent (\S+) (\S+) (-?\d+) (-?\d+)$`)
	traceAdvance  = regexp.MustCompile(`^# advance (\d+)$`)
	traceHall     = regexp.MustCompile(`^# hallstatus (\d+) (registering|waiting|siege)$`)
	traceApproach = regexp.MustCompile(`^# approach (\d+) \(object (\d+)\)$`)
	traceNPC      = regexp.MustCompile(`^# npc (\S+) (\d+) \(object (\d+)\)$`)
	traceDraw     = regexp.MustCompile(`^# draw (\d+:\d+) \S+$`)
	traceHeard    = regexp.MustCompile(`^# heard (\d+) \(object (\d+)\) (-?\d+) (-?\d+) (-?\d+)$`)
	traceMaker    = regexp.MustCompile(`^# maker (\S+) (\S+) (-?\d+) (-?\d+)$`)
	traceStarted  = regexp.MustCompile(`^# started (\S+) (\S+) (-?\d+) (-?\d+)$`)
	traceStance   = regexp.MustCompile(`^# stance (on|off)$`)
	traceCheck    = regexp.MustCompile(`^# check (open|dungeon|standing|stance) (\S+( \S+)*)$`)
	traceLive     = regexp.MustCompile(`^# live (\d+) (\d+)$`)
	traceSpawned  = regexp.MustCompile(`^# spawned (\d+) (-|-?\d+,-?\d+( -?\d+,-?\d+)*)$`)
)

// probeTraces is the directory, below the module root, of the reference
// probe's plays of the scenarios themselves.
const probeTraces = "internal/gameserver/script/testdata/oracle/scenarios/"

// Player memo statements, as the reference writes them.
const (
	memoSet   = "INSERT INTO character_memo (charId, var, val) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE val = VALUES(val)"
	memoUnset = "DELETE FROM character_memo WHERE charId = ? AND var = ?"
)

// traceStatement sorts one Q line of a trace: a journal statement, as a
// Q line writes it, or a memo write, as an M line does; neither for a
// read or a statement on another table, an error for an unknown write on
// the journal or memo table.
func traceStatement(line string) (stmt, memo string, err error) {
	sql, params, _ := strings.Cut(strings.TrimPrefix(line, "Q "), " | ")
	if strings.HasPrefix(strings.ToUpper(sql), "SELECT ") {
		return "", "", nil
	}
	st, err := scriptcontract.ParseStatement(line)
	if err == nil {
		return string(st.Kind) + " " + strings.Join(st.Params[1:], " | "), "", nil
	}
	switch {
	case strings.Contains(sql, "character_quests"):
		// A journal statement must be one the format knows.
		return "", "", err
	case sql == memoSet:
		// charId | var | val
		if p := strings.SplitN(params, " | ", 3); len(p) == 3 {
			return "", "set " + p[1] + " | " + p[2], nil
		}
	case sql == memoUnset:
		if p := strings.SplitN(params, " | ", 2); len(p) == 2 {
			return "", "unset " + p[1], nil
		}
	case strings.Contains(sql, "character_memo"):
	default:
		// Another table's statement (raid points, the character's own
		// rows) is not compared.
		return "", "", nil
	}
	return "", "", fmt.Errorf("statement %q is not a memo write", sql)
}

// isClientLine reports whether a trace line is a client packet: the
// player's (C) or a mate's (C@<mate>).
func isClientLine(line string) bool {
	return strings.HasPrefix(line, "C ") || strings.HasPrefix(line, "C@")
}

// mateOf returns the mate an S@<mate> line was sent to.
func mateOf(line string) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(line, "S@"), " ")
	return name
}

// readTrace reads a reference trace (format: the oracle directory's
// README), naming the player "player", each mate by its name and each NPC
// by the role its spawn line names, else by the scenario role of its NPC id.
func readTrace(sc *Scenario, data []byte) (steps []traceStep, npcObjs map[string]int32, err error) {
	type rawStep struct {
		client string
		lines  []string
	}
	var (
		raw       []rawStep
		playerObj int32
		mateObjs  = map[string]int32{}
		// started are the script events the makers sent each other as the
		// reference booted them, before the first client packet.
		started []string
	)
	// seen pairs each NPC object of the trace with its NPC id; actioned
	// holds those the client acted on, which a bypass can name; spawned
	// names the NPCs the probe spawned for an NPC line by its role.
	seen, actioned, spawned := map[int32]int32{}, map[int32]bool{}, map[int32]string{}
	sb := bufio.NewScanner(bytes.NewReader(data))
	sb.Buffer(make([]byte, 1<<20), 1<<20)
	for sb.Scan() {
		line := sb.Text()
		switch {
		case strings.HasPrefix(line, "# player object "):
			obj, _, _ := strings.Cut(strings.TrimPrefix(line, "# player object "), ";")
			n, err := strconv.ParseInt(obj, 10, 32)
			if err != nil {
				return nil, nil, fmt.Errorf("trace player object %q: %w", obj, err)
			}
			playerObj = int32(n)
		case traceMate.MatchString(line):
			m := traceMate.FindStringSubmatch(line)
			if _, ok := sc.mate(m[1]); !ok {
				return nil, nil, fmt.Errorf("trace line %q names no mate line of the scenario", line)
			}
			mateObjs[m[1]] = atoi32(m[2])
		case tracePickup.MatchString(line):
			raw = append(raw, rawStep{client: "pickup " + tracePickup.FindStringSubmatch(line)[1]})
		case isClientLine(line):
			if m := traceAction.FindStringSubmatch(line); m != nil {
				seen[atoi32(m[2])] = atoi32(m[1])
				actioned[atoi32(m[2])] = true
			}
			raw = append(raw, rawStep{client: line})
		case traceApproach.MatchString(line):
			m := traceApproach.FindStringSubmatch(line)
			seen[atoi32(m[2])] = atoi32(m[1])
			raw = append(raw, rawStep{client: "approach " + m[1]})
		case line == "# tick":
			raw = append(raw, rawStep{client: "tick"})
		case line == "# away":
			raw = append(raw, rawStep{client: "away"})
		case traceStance.MatchString(line):
			raw = append(raw, rawStep{client: "stance " + traceStance.FindStringSubmatch(line)[1]})
		case strings.HasPrefix(line, "# check "):
			if !traceCheck.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a check open|dungeon|standing|stance <what> <value>", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case traceNPC.MatchString(line):
			m := traceNPC.FindStringSubmatch(line)
			if !slices.ContainsFunc(sc.NPCs, func(n NPC) bool { return n.Role == m[1] && n.ID == atoi32(m[2]) }) {
				return nil, nil, fmt.Errorf("trace line %q names no NPC line of the scenario", line)
			}
			seen[atoi32(m[3])] = atoi32(m[2])
			spawned[atoi32(m[3])] = m[1]
		case traceKill.MatchString(line):
			m := traceKill.FindStringSubmatch(line)
			seen[atoi32(m[2])] = atoi32(m[1])
			raw = append(raw, rawStep{client: "kill " + m[1]})
		case traceEvent.MatchString(line):
			m := traceEvent.FindStringSubmatch(line)
			seen[atoi32(m[2])] = atoi32(m[1])
			raw = append(raw, rawStep{client: "event " + strings.Join([]string{m[1], m[3], m[4], m[5]}, " ")})
		case traceMakerEv.MatchString(line):
			m := traceMakerEv.FindStringSubmatch(line)
			raw = append(raw, rawStep{client: "makerevent " + strings.Join(m[1:], " ")})
		case traceHit.MatchString(line):
			m := traceHit.FindStringSubmatch(line)
			seen[atoi32(m[2])] = atoi32(m[1])
			raw = append(raw, rawStep{client: "hit " + m[1] + " " + m[3]})
		case traceHall.MatchString(line):
			m := traceHall.FindStringSubmatch(line)
			raw = append(raw, rawStep{client: "hallstatus " + m[1] + " " + m[2]})
		case traceAdvance.MatchString(line):
			raw = append(raw, rawStep{client: "advance " + traceAdvance.FindStringSubmatch(line)[1]})
		case (strings.HasPrefix(line, "S ") || strings.HasPrefix(line, "S@") || strings.HasPrefix(line, "Q ") || strings.HasPrefix(line, "T ")) && len(raw) > 0:
			// A T line ends the packets one task sent: the client
			// packet's own run, then each tick's.
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case strings.HasPrefix(line, "# live "):
			if !traceLive.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a live <npc id> <count>", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case strings.HasPrefix(line, "# spawned "):
			if !traceSpawned.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a spawned <npc id> <x>,<y> ... | -", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case strings.HasPrefix(line, "# started "):
			m := traceStarted.FindStringSubmatch(line)
			if m == nil {
				return nil, nil, fmt.Errorf("trace line %q is not a started <name> <event> <int1> <int2>", line)
			}
			if len(raw) > 0 {
				return nil, nil, fmt.Errorf("trace line %q comes after the first client packet", line)
			}
			started = append(started, makerLine(m[1], m[2], atoi32(m[3]), atoi32(m[4])))
		case strings.HasPrefix(line, "# maker "):
			if !traceMaker.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a maker <name> <event> <int1> <int2>", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case strings.HasPrefix(line, "# heard "):
			if !traceHeard.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a heard <npc id> (object <id>) <event id> <arg1> <arg2>", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		case strings.HasPrefix(line, "# draw "):
			if !traceDraw.MatchString(line) {
				return nil, nil, fmt.Errorf("trace line %q is not a draw <bound>:<value> <class>", line)
			}
			if len(raw) == 0 {
				return nil, nil, fmt.Errorf("trace line %q comes before the first client packet", line)
			}
			raw[len(raw)-1].lines = append(raw[len(raw)-1].lines, line)
		}
	}
	if err := sb.Err(); err != nil {
		return nil, nil, err
	}
	// The boot's sends are the scenario's started lines: the run compares its own with them.
	wantStarted := make([]string, len(sc.Started))
	for i, e := range sc.Started {
		wantStarted[i] = makerLine(e.Maker, e.Event, e.Int1, e.Int2)
	}
	if d := FirstDiff("started", wantStarted, started); d != "" {
		return nil, nil, fmt.Errorf("scenario %s (got: the started lines, want: the trace)", d)
	}
	roles := map[int32]string{playerObj: "player"}
	for name, obj := range mateObjs {
		roles[obj] = name
	}
	npcObjs = map[string]int32{}
	for obj, id := range seen {
		var named []string
		if role, ok := spawned[obj]; ok {
			named = []string{role}
		} else {
			for _, n := range sc.NPCs {
				if n.ID == id {
					named = append(named, n.Role)
				}
			}
		}
		switch len(named) {
		case 0:
			continue
		case 1:
		default:
			return nil, nil, fmt.Errorf("NPC id %d has roles %v; a traced scenario names one NPC per id", id, named)
		}
		roles[obj] = named[0]
		if actioned[obj] {
			npcObjs[named[0]] = obj
		}
	}
	rd := newRenderer(roles)
	for obj := range spawned {
		rd.placed[obj] = true
	}
	rd.nameTemplates(sc.NPCs)
	rd.off = len(spawned) == 0
	for _, r := range raw {
		step := traceStep{client: r.client}
		rd.talk = isClientLine(r.client)
		// task holds the rendered packets the task running now sent to the
		// player, mates those it sent to each mate; own reports that it is a
		// client packet's own run, which runs on the player's own queue.
		var task []string
		mates := map[string][]string{}
		own := isClientLine(r.client)
		endTask := func() {
			if len(task) > 0 || len(mates) > 0 {
				step.tasks = append(step.tasks, traceTask{sent: task, mates: mates, own: own})
			}
			task, mates, own = nil, map[string][]string{}, false
		}
		for _, line := range r.lines {
			if strings.HasPrefix(line, "T ") {
				endTask()
				continue
			}
			if m := traceDraw.FindStringSubmatch(line); m != nil {
				step.draws = append(step.draws, m[1])
				continue
			}
			if m := traceMaker.FindStringSubmatch(line); m != nil {
				step.makers = append(step.makers, makerLine(m[1], m[2], atoi32(m[3]), atoi32(m[4])))
				continue
			}
			if m := traceHeard.FindStringSubmatch(line); m != nil {
				step.heard = append(step.heard, heardLine(roles, atoi32(m[2]), atoi32(m[1]), atoi32(m[3]), atoi32(m[4]), atoi32(m[5])))
				continue
			}
			if m := traceLive.FindStringSubmatch(line); m != nil {
				step.lives = append(step.lives, m[1]+"="+m[2])
				continue
			}
			if m := traceCheck.FindStringSubmatch(line); m != nil {
				step.checks = append(step.checks, strings.TrimPrefix(m[0], "# check "))
				continue
			}
			if m := traceSpawned.FindStringSubmatch(line); m != nil {
				step.spawns = append(step.spawns, strings.TrimPrefix(m[0], "# spawned "))
				continue
			}
			if strings.HasPrefix(line, "Q ") {
				stmt, memo, err := traceStatement(line)
				switch {
				case err != nil:
					return nil, nil, fmt.Errorf("trace line %q: %w", line, err)
				case stmt != "":
					step.stmts = append(step.stmts, stmt)
				case memo != "":
					step.memos = append(step.memos, memo)
				}
				continue
			}
			fields := strings.Fields(line)
			payload, err := hex.DecodeString(fields[len(fields)-1])
			if err != nil {
				return nil, nil, fmt.Errorf("trace line %q: %w", line, err)
			}
			rendered, ok, err := rd.render(payload)
			if err != nil {
				return nil, nil, fmt.Errorf("trace line %q: %w", line, err)
			}
			switch {
			case !ok:
			case strings.HasPrefix(line, "S@"):
				name := mateOf(line)
				mates[name] = appendRendered(mates[name], rendered)
			default:
				task = appendRendered(task, rendered)
			}
		}
		endTask()
		steps = append(steps, step)
	}
	return steps, npcObjs, nil
}

// stepPackets joins the rendered packets of tasks, the tasks one step of
// the trace ran, in the order the Go run sends them. A script's teleport of
// the player, or its cast with the player as caster, from a hook on
// another queue than the player's runs on the player's queue once the
// hook's task is done, so the packets the rest of the hook sends go out
// before it (script engine plan, section 9, item 4); from a hook on the
// player's own queue it runs inside the call, as in the reference. queues
// names, in order, the queue of each task that teleports or casts with the
// player ("own", "other" or "other+n", the step's queue line); nil leaves a
// client packet's own run on the player's queue and every other task on
// another.
func stepPackets(tasks []traceTask, queues []string) ([]string, error) {
	moving := 0
	for _, t := range tasks {
		if slices.ContainsFunc(t.sent, movesPlayer) {
			moving++
		}
	}
	if queues != nil && len(queues) != moving {
		return nil, fmt.Errorf("the queue line names %d tasks, the trace has %d that teleport the player or make it cast", len(queues), moving)
	}
	var sent []string
	for _, t := range tasks {
		lines := t.sent
		if slices.ContainsFunc(lines, movesPlayer) {
			own, effects := t.own, 0
			if queues != nil {
				own, effects, _ = queueTask(queues[0])
				queues = queues[1:]
			}
			if !own {
				var err error
				if lines, err = deferPlayerActions(lines, effects); err != nil {
					return nil, err
				}
			}
		}
		sent = append(sent, lines...)
	}
	return sent, nil
}

// movesPlayer reports whether a rendered packet is a script's teleport of
// the player or its cast with the player as caster.
func movesPlayer(line string) bool {
	return isPlayerTeleport(line) || isPlayerCast(line)
}

func isPlayerTeleport(line string) bool {
	return strings.HasPrefix(line, "TeleportToLocation obj=player ")
}

func isDeleteObject(line string) bool {
	return strings.HasPrefix(line, "DeleteObject ")
}

func isPlayerCast(line string) bool {
	return strings.HasPrefix(line, "MagicSkillUse caster=player ")
}

// deferPlayerActions moves each teleport of the player among task, the
// rendered packets of a task whose hook ran on another queue than the
// player's, to the end of task, with the ActionFailed lines right before it
// (its aborts') and the DeleteObject lines right after it (the view it
// empties), and each cast with the player as caster with what the Go run
// sends right after it, in their order. That is the teleport that follows it
// (the skill's, after its aborts) or, when effects is above 0, exactly the
// effects lines after the cast: the cast's effect packets, which the trace
// does not tell from the hook's own, so the scenario counts them. A cast
// followed by fewer lines than that is an error.
func deferPlayerActions(task []string, effects int) ([]string, error) {
	var rest, moved []string
	for i := 0; i < len(task); i++ {
		line := task[i]
		switch {
		case isPlayerTeleport(line):
			start := len(rest)
			for start > 0 && rest[start-1] == "ActionFailed" {
				start--
			}
			moved = append(moved, rest[start:]...)
			moved = append(moved, line)
			rest = rest[:start]
			for i+1 < len(task) && isDeleteObject(task[i+1]) {
				i++
				moved = append(moved, task[i])
			}
		case isPlayerCast(line):
			var end int
			if effects > 0 {
				if end = i + effects; end >= len(task) {
					return nil, fmt.Errorf("the queue line moves %d lines with the cast %q, the task has %d after it", effects, line, len(task)-i-1)
				}
			} else {
				end = i + 1
				for end < len(task) && task[end] == "ActionFailed" {
					end++
				}
				if end == len(task) || !isPlayerTeleport(task[end]) {
					end = i
				}
				for end > i && end+1 < len(task) && isDeleteObject(task[end+1]) {
					end++
				}
			}
			moved = append(moved, task[i:end+1]...)
			i = end
		default:
			rest = append(rest, line)
		}
	}
	return append(rest, moved...), nil
}

// checkTrace requires the scenario's steps to replay the trace: the same
// client packets, and S, Q and M lines equal to the trace's rendered
// packets, journal statements and memo writes. A step that is several
// client packets or probe actions of the trace (a kill of N kills, N ticks,
// a relog, an enter) replays them all, its lines theirs in order; a relog's
// packets are not compared, as the run does not compare them. It returns
// the script draws the reference pinned in each traced step, each
// "<bound>:<value>", and the script events its NPCs heard from a script's
// send or broadcast (see heardLine), for the run to compare with its own; a trace that pins
// draws needs a random line. A trace of the reference probe's own play of
// the scenario (under probeTraces) covers every step.
func checkTrace(sc *Scenario, data []byte, pages map[string]string) (draws [][]string, seen []traceSeen, err error) {
	steps, objs, err := readTrace(sc, data)
	if err != nil {
		return nil, nil, err
	}
	for i, next := 0, 0; next < len(steps); i++ {
		if i >= len(sc.Steps) {
			return nil, nil, fmt.Errorf("the trace has %d client packets, the scenario %d steps", len(steps), len(sc.Steps))
		}
		st := sc.Steps[i]
		clients, err := traceClients(st, objs, sc)
		where := fmt.Sprintf("step %d (line %d) %q against trace %q", i+1, st.Line, st, steps[next].client)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		var ts traceStep
		for j, client := range clients {
			if next+j >= len(steps) {
				return nil, nil, fmt.Errorf("%s: the trace ends after %d of its %d client packets", where, j, len(clients))
			}
			s := steps[next+j]
			if client != s.client {
				return nil, nil, fmt.Errorf("%s: the step sends %q", where, client)
			}
			ts.tasks = append(ts.tasks, s.tasks...)
			ts.stmts = append(ts.stmts, s.stmts...)
			ts.memos = append(ts.memos, s.memos...)
			ts.draws = append(ts.draws, s.draws...)
			ts.heard = append(ts.heard, s.heard...)
			ts.makers = append(ts.makers, s.makers...)
			ts.lives = append(ts.lives, s.lives...)
			ts.spawns = append(ts.spawns, s.spawns...)
			ts.checks = append(ts.checks, s.checks...)
		}
		next += len(clients)
		sent, err := stepPackets(ts.tasks, st.Queues)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		if st.Verb != "relog" {
			if err := checkClients(st, sc, sent, ts.tasks, pages); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", where, err)
			}
		}
		if d := FirstDiff("statement", st.Statements, ts.stmts); d != "" {
			return nil, nil, fmt.Errorf("%s: scenario %s (got: the scenario, want: the trace)", where, d)
		}
		if d := FirstDiff("memo", st.Memos, ts.memos); d != "" {
			return nil, nil, fmt.Errorf("%s: scenario %s (got: the scenario, want: the trace)", where, d)
		}
		if d := FirstDiff("live", st.Lives, ts.lives); d != "" {
			return nil, nil, fmt.Errorf("%s: scenario %s (got: the scenario, want: the trace)", where, d)
		}
		if d := FirstDiff("spawned", st.Spawns, ts.spawns); d != "" {
			return nil, nil, fmt.Errorf("%s: scenario %s (got: the scenario, want: the trace)", where, d)
		}
		if d := FirstDiff("check", sc.seedChecks(st), ts.checks); d != "" {
			return nil, nil, fmt.Errorf("%s: scenario %s (got: the scenario, want: the trace)", where, d)
		}
		draws = append(draws, ts.draws)
		seen = append(seen, traceSeen{heard: ts.heard, makers: ts.makers})
	}
	// The probe plays every step of a scenario it traces.
	if strings.HasPrefix(sc.Trace, probeTraces) && len(draws) < len(sc.Steps) {
		st := sc.Steps[len(draws)]
		return nil, nil, fmt.Errorf("the trace ends before step %d (line %d) %q", len(draws)+1, st.Line, st)
	}
	// The run pins and records its script draws only with a random line.
	if sc.Random == nil && slices.ContainsFunc(draws, func(d []string) bool { return len(d) > 0 }) {
		return nil, nil, fmt.Errorf("the trace pins script draws and the scenario has no random line")
	}
	return draws, seen, nil
}

// checkClients compares what each client was sent in a step with the
// trace's: the step's own packets are those of the client that played it
// (the mate of an as step, else the player), each to line those of that
// character. sent is what the player was sent, tasks hold what each mate
// was. A mate that enters the world in the step is sent its enter burst,
// which neither the run nor the scenario compares.
func checkClients(st Step, sc *Scenario, sent []string, tasks []traceTask, pages map[string]string) error {
	actor := "player"
	if st.As != "" {
		actor = st.As
	}
	entering := ""
	if st.Verb == "enter" && len(st.Args) == 1 {
		entering = st.Args[0]
	}
	got := map[string][]string{"player": sent}
	for _, t := range tasks {
		for name, lines := range t.mates {
			got[name] = append(got[name], lines...)
		}
	}
	names := []string{"player"}
	for _, m := range sc.Mates {
		names = append(names, m.Name)
	}
	for _, name := range names {
		if name == entering {
			continue
		}
		scenarioLines := st.To[name]
		label := "packet to " + name
		if name == actor {
			scenarioLines, label = st.Packets, "packet"
		}
		want, err := expandPackets(scenarioLines, pages)
		if err != nil {
			return err
		}
		// A wanted teleport box (loc=x,y,z+-n) takes the trace's landing inside it: the offset is no
		// script draw, so the trace's own source drew a different one.
		if d := FirstDiff(label, want, matchNearTeleports(got[name], want)); d != "" {
			return fmt.Errorf("scenario %s (got: the scenario, want: the trace)", d)
		}
	}
	return nil
}

// heardLine renders a script event an NPC heard as "<receiver> <event id>
// <arg1> <arg2>": the receiver by its role, by its template id when none
// names its object, and an argument that is the object id of a role by
// that role.
func heardLine(roles map[int32]string, object, npcID, eventID, arg1, arg2 int32) string {
	name := func(obj int32, orElse string) string {
		if role, ok := roles[obj]; ok {
			return role
		}
		return orElse
	}
	return strings.Join([]string{
		name(object, strconv.Itoa(int(npcID))), strconv.Itoa(int(eventID)),
		name(arg1, strconv.Itoa(int(arg1))), name(arg2, strconv.Itoa(int(arg2))),
	}, " ")
}

// traceSeen is what the reference's scripts did in one traced step besides
// the packets they sent: the script events its NPCs heard (see heardLine)
// and the ones its npcmakers were sent (see makerLine), each in the order
// the trace lists them.
type traceSeen struct {
	heard, makers []string
}

// makerLine renders a script event an npcmaker was sent as "<maker>
// <event> <int1> <int2>".
func makerLine(maker, event string, int1, int2 int32) string {
	return strings.Join([]string{maker, event, strconv.Itoa(int(int1)), strconv.Itoa(int(int2))}, " ")
}

// traceHeardDiff compares the script events the NPCs heard in step i, as
// heardLine renders them, with those the reference's NPCs heard in that
// step. They are compared sorted: the order the NPCs around a broadcast
// hear it in follows each side's known list. A step past the trace is not
// compared.
func traceHeardDiff(seen []traceSeen, i int, heard []string) string {
	if i >= len(seen) {
		return ""
	}
	return FirstDiff("script event heard", slices.Sorted(slices.Values(heard)), slices.Sorted(slices.Values(seen[i].heard)))
}

// traceMakerDiff compares the script events the npcmakers were sent in
// step i, as makerLine renders them, with those the reference's npcmakers
// were sent in that step, in order: a maker told to delete its NPCs and
// then to spawn them is not one told the other way round. A step past the
// trace is not compared.
func traceMakerDiff(seen []traceSeen, i int, sent []string) string {
	if i >= len(seen) {
		return ""
	}
	return FirstDiff("npcmaker script event", sent, seen[i].makers)
}

// traceDrawDiff compares the script draws step i made, each
// "<bound>:<value>", with those the reference made in that step: a traced
// step draws the same bounds in the same order. A step past the trace is
// not compared.
func traceDrawDiff(traceDraws [][]string, i int, drawn []string) string {
	if i >= len(traceDraws) {
		return ""
	}
	return FirstDiff("script draw", drawn, traceDraws[i])
}

// traceClients writes the client packets (and probe actions) of st the
// way a trace records them, with the trace's object ids.
func traceClients(st Step, objs map[string]int32, sc *Scenario) ([]string, error) {
	npcID := func(role string) (int32, bool) {
		for _, n := range sc.NPCs {
			if n.Role == role {
				return n.ID, true
			}
		}
		return 0, false
	}
	// times is a kill's or tick's xN: N of them, 1 without.
	times := func(args []string) int {
		if len(args) == 1 {
			n, _ := killCount(args[0])
			return n
		}
		return 1
	}
	if st.As != "" {
		// A mate's step is the same client packet, from the mate's client.
		inner := st
		inner.As = ""
		lines, err := traceClients(inner, objs, sc)
		for i, l := range lines {
			lines[i] = "C@" + st.As + strings.TrimPrefix(l, "C")
		}
		return lines, err
	}
	enter := []string{"C RequestGameStart 0", "C EnterWorld"}
	switch st.Verb {
	case "action":
		if id, ok := npcID(st.Args[0]); ok {
			return []string{fmt.Sprintf("C Action %d (object %d)", id, objs[st.Args[0]])}, nil
		}
	case "bypass":
		return []string{"C RequestBypassToServer " + expandRoles(st.Args[0], objs)}, nil
	case "link":
		return []string{"C RequestLinkHtml " + st.Args[0]}, nil
	case "appear":
		return []string{"C Appearing"}, nil
	case "hit":
		if id, ok := npcID(st.Args[0]); ok {
			return []string{fmt.Sprintf("hit %d %s", id, st.Args[1])}, nil
		}
	case "kill":
		// A trace records each kill alone: a kill step of N kills is N of
		// them.
		if id, ok := npcID(st.Args[0]); ok {
			return slices.Repeat([]string{fmt.Sprintf("kill %d", id)}, times(st.Args[1:])), nil
		}
	case "approach":
		if id, ok := npcID(st.Args[0]); ok {
			return []string{fmt.Sprintf("approach %d", id)}, nil
		}
	case "event":
		if id, ok := npcID(st.Args[0]); ok {
			return []string{fmt.Sprintf("event %d %s %s %s", id, st.Args[1], st.Args[2], st.Args[3])}, nil
		}
	case "killspawn":
		// The maker's NPC has no role: the trace's kill names its template.
		if m := sc.maker(st.Args[0]); m != nil && m.Spawn != nil {
			return []string{fmt.Sprintf("kill %d", m.Spawn.NPC)}, nil
		}
	case "makerevent":
		return []string{"makerevent " + strings.Join(st.Args, " ")}, nil
	case "tick":
		return slices.Repeat([]string{"tick"}, times(st.Args)), nil
	case "away":
		return []string{"away"}, nil
	case "stance":
		if st.Args[0] == "player" {
			return []string{"stance " + st.Args[1]}, nil
		}
	case "hallstatus":
		return []string{"hallstatus " + st.Args[0] + " " + st.Args[1]}, nil
	case "advance":
		d, _ := time.ParseDuration(st.Args[0])
		return []string{"advance " + strconv.FormatInt(d.Milliseconds(), 10)}, nil
	case "pickup":
		return []string{"pickup " + st.Args[0]}, nil
	case "mark":
		return []string{"C RequestTutorialQuestionMark " + st.Args[0]}, nil
	case "create":
		return []string{"C RequestCharacterCreate " + sc.Character}, nil
	case "restart":
		return []string{"C RequestRestart"}, nil
	case "enter":
		if len(st.Args) == 1 {
			// A mate selects its character and enters the world: its client's pair.
			return []string{"C@" + st.Args[0] + " RequestGameStart 0", "C@" + st.Args[0] + " EnterWorld"}, nil
		}
		return enter, nil
	case "relog":
		return append([]string{"C RequestRestart"}, enter...), nil
	}
	return nil, fmt.Errorf("a %s step is not a client packet a trace records", st.Verb)
}

// expandRoles replaces each {role} of s with that role's object id.
func expandRoles(s string, objs map[string]int32) string {
	for role, obj := range objs {
		s = strings.ReplaceAll(s, "{"+role+"}", strconv.Itoa(int(obj)))
	}
	return s
}

func atoi32(s string) int32 {
	n, _ := strconv.ParseInt(s, 10, 32)
	return int32(n)
}
