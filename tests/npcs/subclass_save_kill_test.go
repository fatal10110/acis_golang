package npcs

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// Fragments naming the statements of a class change, in the order they run.
const (
	killAtSubclassRow   = "INSERT INTO character_subclasses"
	killAtStartingSkill = "INSERT INTO character_skills ("
	killAtClassLeftRow  = "z = ?, online = ? WHERE"
	killAtClassLeftSave = "INSERT INTO character_skills_save"
	killAtClassRead     = "FROM character_skills_save WHERE char_obj_id = ? AND class_index = ? ORDER BY"
)

// staleSP is what the characters row holds until a save of the class left
// writes it.
const staleSP = 1

// classChangeRows is what a class change has made of a character's rows.
type classChangeRows struct {
	// slot is the class stored in slot 1, 0 for none.
	slot int
	// starting is set once slot 1 has its starting skill.
	starting bool
	// row is set once the save of the class left has written the characters
	// row.
	row bool
	// base and sub count the saved reuse timers of the base class, the one
	// left, and of slot 1. Reading a class consumes its rows.
	base, sub int
}

// bootClassChangeKill enters the world as the Gladiator, with a reuse timer
// its next save stores, and, with held set, a Spellhowler in slot 1 that has
// a saved one of its own.
func bootClassChangeKill(t *testing.T, fault *dbtest.Fault, held bool) *subclassWorld {
	t.Helper()
	timer := func(srv *gameservertest.Server, objID int32, index int) {
		exec(t, srv, `INSERT INTO character_skills_save (char_obj_id, skill_id, skill_level, effect_count, effect_cur_time, reuse_delay, systime, restore_type, class_index, buff_index) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			objID, laterSkill, 3, 0, 0, 3_600_000, gameservertest.BootTime().Add(time.Hour).UnixMilli(), 1, index, 0)
	}
	w := bootSubclassWorldWith(t, func(srv *gameservertest.Server, objID int32) {
		timer(srv, objID, 0)
		if held {
			exec(t, srv, `INSERT INTO character_subclasses (char_obj_id, class_id, exp, sp, level, class_index) VALUES (?, ?, 0, 0, 40, 1)`, objID, spellhowler)
			timer(srv, objID, 1)
		}
	}, gameservertest.WithDBFault(fault))
	w.srv.FlushPersistence(t)
	exec(t, w.srv, `UPDATE characters SET sp = ? WHERE obj_Id = ?`, staleSP, w.player)
	want := classChangeRows{}
	if held {
		want = classChangeRows{slot: spellhowler, sub: 1}
	}
	if got := w.changeRows(t); got != want {
		t.Fatalf("precondition failed: rows before the change = %+v, want %+v", got, want)
	}
	return w
}

// changeRows reads w's rows through a handle the fault never touches.
func (w *subclassWorld) changeRows(t *testing.T) classChangeRows {
	t.Helper()
	w.srv.FlushPersistence(t)
	var (
		got          classChangeRows
		sp, starting int
	)
	for _, q := range []struct {
		query string
		into  *int
	}{
		{`SELECT class_id FROM character_subclasses WHERE char_obj_id = ? AND class_index = 1`, &got.slot},
		{`SELECT COUNT(*) FROM character_skills WHERE char_obj_id = ? AND class_index = 1`, &starting},
		{`SELECT sp FROM characters WHERE obj_Id = ?`, &sp},
		{`SELECT COUNT(*) FROM character_skills_save WHERE char_obj_id = ? AND class_index = 0`, &got.base},
		{`SELECT COUNT(*) FROM character_skills_save WHERE char_obj_id = ? AND class_index = 1`, &got.sub},
	} {
		if err := w.srv.DB.QueryRowContext(context.Background(), q.query, w.player).Scan(q.into); err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("%s: %v", q.query, err)
		}
	}
	got.starting, got.row = starting > 0, sp != staleSP
	return got
}

// TestKillDuringClassChangeKeepsWhatLanded ends every database write from one
// statement of a class change on, as a process killed there would, or fails
// that statement alone. What ran before it stays, which pins the order: the
// subclass row and its starting skills, the characters row and skill state of
// the class left, then the read of the class switched to. An add whose row is
// not written saves nothing; a replace whose row is not written saves the
// class left without touching the slot, then reads the base class.
func TestKillDuringClassChangeKeepsWhatLanded(t *testing.T) {
	kill := func(statement string) func(*dbtest.Fault) {
		return func(f *dbtest.Fault) { f.ArmAtNth(statement, 1) }
	}
	fail := func(statement string) func(*dbtest.Fault) {
		return func(f *dbtest.Fault) { f.FailNth(statement, 1) }
	}
	add := func(w *subclassWorld) {
		w.command(t, "Subclass 1")
		w.command(t, "Subclass 4 "+strconv.Itoa(spellhowler))
	}
	replace := func(w *subclassWorld) {
		w.command(t, "Subclass 3")
		w.command(t, "Subclass 6 1")
		w.command(t, "Subclass 7 1 "+strconv.Itoa(phantomSummoner))
	}
	change := func(w *subclassWorld) {
		w.command(t, "Subclass 2")
		w.command(t, "Subclass 5 1")
	}
	for _, tc := range []struct {
		name string
		run  func(*subclassWorld)
		held bool
		at   func(*dbtest.Fault)
		want classChangeRows
	}{
		{"add, before the subclass row", add, false, kill(killAtSubclassRow), classChangeRows{}},
		{"add, before the starting skills", add, false, kill(killAtStartingSkill), classChangeRows{slot: spellhowler}},
		{"add, before the class left's row", add, false, kill(killAtClassLeftRow), classChangeRows{slot: spellhowler, starting: true}},
		{"add, before the class left's skill state", add, false, kill(killAtClassLeftSave), classChangeRows{slot: spellhowler, starting: true, row: true}},
		{"add, before the read", add, false, kill(killAtClassRead), classChangeRows{slot: spellhowler, starting: true, row: true, base: 1}},
		{"add, the subclass row alone fails", add, false, fail(killAtSubclassRow), classChangeRows{}},
		{"add, the starting skills alone fail", add, false, fail(killAtStartingSkill), classChangeRows{slot: spellhowler, row: true, base: 1}},

		{"replace, before the subclass row", replace, true, kill(killAtSubclassRow), classChangeRows{slot: spellhowler, sub: 1}},
		{"replace, before the starting skills", replace, true, kill(killAtStartingSkill), classChangeRows{slot: phantomSummoner}},
		{"replace, before the class left's row", replace, true, kill(killAtClassLeftRow), classChangeRows{slot: phantomSummoner, starting: true}},
		{"replace, before the class left's skill state", replace, true, kill(killAtClassLeftSave), classChangeRows{slot: phantomSummoner, starting: true, row: true}},
		{"replace, before the read", replace, true, kill(killAtClassRead), classChangeRows{slot: phantomSummoner, starting: true, row: true, base: 1}},
		// The base class is read back, which consumes what was just saved.
		{"replace, the subclass row alone fails", replace, true, fail(killAtSubclassRow), classChangeRows{slot: spellhowler, row: true, sub: 1}},

		{"switch, before the class left's row", change, true, kill(killAtClassLeftRow), classChangeRows{slot: spellhowler, sub: 1}},
		{"switch, before the class left's skill state", change, true, kill(killAtClassLeftSave), classChangeRows{slot: spellhowler, row: true, sub: 1}},
		{"switch, before the read", change, true, kill(killAtClassRead), classChangeRows{slot: spellhowler, row: true, base: 1, sub: 1}},
		{"switch, the class left's row alone fails", change, true, fail(killAtClassLeftRow), classChangeRows{slot: spellhowler, base: 1}},
		{"switch, all of it", change, true, func(*dbtest.Fault) {}, classChangeRows{slot: spellhowler, row: true, base: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fault := &dbtest.Fault{}
			w := bootClassChangeKill(t, fault, tc.held)
			tc.at(fault)
			tc.run(w)
			if got := w.changeRows(t); got != tc.want {
				t.Fatalf("rows = %+v, want %+v", got, tc.want)
			}
		})
	}
}
