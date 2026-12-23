package player

import "testing"

// TestIsNewbieMatchesReference pins Player.isNewbie: at most one class
// change and level 25 or lower, and with checkLowLevel level 6 or higher.
func TestIsNewbieMatchesReference(t *testing.T) {
	c, err := NewCharacter(1, humanFighterTemplate(), "acct", "newbie", 0, 0, 0, SexMale)
	if err != nil {
		t.Fatalf("NewCharacter() error: %v", err)
	}
	for _, tc := range []struct {
		class, level int
		low, any     bool
	}{
		{class: 0, level: 1, low: false, any: true},
		{class: 0, level: 5, low: false, any: true},
		{class: 0, level: 6, low: true, any: true},
		{class: 0, level: 25, low: true, any: true},
		{class: 0, level: 26, low: false, any: false},
		{class: 1, level: 20, low: true, any: true},   // warrior: first class change
		{class: 2, level: 20, low: false, any: false}, // gladiator: second class change
	} {
		c.SetClassID(tc.class)
		c.CharLevel = tc.level
		if got := c.IsNewbie(true); got != tc.low {
			t.Errorf("class %d level %d: IsNewbie(true) = %v, want %v", tc.class, tc.level, got, tc.low)
		}
		if got := c.IsNewbie(false); got != tc.any {
			t.Errorf("class %d level %d: IsNewbie(false) = %v, want %v", tc.class, tc.level, got, tc.any)
		}
	}
}

// scriptWrites counts the writes a character's scripts asked for.
type scriptWrites struct{ reputation, noble int }

func (w *scriptWrites) AddReputation(int) { w.reputation++ }
func (w *scriptWrites) ChangeClass(int)   {}
func (w *scriptWrites) SetBaseClass(int)  {}
func (w *scriptWrites) MakeNoble()        { w.noble++ }

// TestDetachingCharacterGetsNoScriptReward: a script's reputation reward and
// its noble status are gives, which a detaching character never gets.
func TestDetachingCharacterGetsNoScriptReward(t *testing.T) {
	c, err := NewCharacter(1, humanFighterTemplate(), "acct", "leader", 0, 0, 0, SexMale)
	if err != nil {
		t.Fatalf("NewCharacter() error: %v", err)
	}
	w := &scriptWrites{}
	c.SetScriptRules(ScriptRules{Class: w, Clan: w})
	reward := func() {
		c.AddScriptClanReputation(10)
		c.MakeScriptNoble()
	}
	reward()
	if want := (scriptWrites{reputation: 1, noble: 1}); *w != want {
		t.Fatalf("writes = %+v, want %+v", *w, want)
	}
	c.MarkDetaching()
	reward()
	if want := (scriptWrites{reputation: 1, noble: 1}); *w != want {
		t.Fatalf("writes after detach = %+v, want still %+v", *w, want)
	}
}

// TestScriptWriteWithoutRulesPanics: a write nothing can carry out aborts the
// script instead of being lost unseen.
func TestScriptWriteWithoutRulesPanics(t *testing.T) {
	c, err := NewCharacter(1, humanFighterTemplate(), "acct", "leader", 0, 0, 0, SexMale)
	if err != nil {
		t.Fatalf("NewCharacter() error: %v", err)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("RequestClassChange() without script rules returned")
		}
	}()
	c.RequestClassChange(1)
}
