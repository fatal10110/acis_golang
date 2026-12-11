package player

import "testing"

// The stat finals allocate nothing: the chain and the facts a player hands
// them each box one pointer.
func TestStatFinalsDoNotAllocate(t *testing.T) {
	c := liveCharacter(1, combatTemplate(), combatItems())
	self := c.ConditionActor()
	read := func() {
		c.pAtk(self)
		c.mAtk(self, nil)
		c.pDef(self)
		c.mDef(self, nil)
		c.AttackSpeed()
		c.MagicAttackSpeed()
		c.Accuracy()
		c.evasion(self)
		c.criticalRate(self)
		c.MagicCriticalRate()
		c.RunSpeed()
		c.PhysicalAttackRange()
		c.STR()
		c.WeightLimit()
		c.HPRegenRate()
		characterStatActor{c: c}.HasEquipped(-1)
		characterStatActor{c: c}.HasWeaponEquipped()
	}
	read() // creates the calculator slots

	if n := testing.AllocsPerRun(100, read); n != 0 {
		t.Errorf("stat finals allocate %v times, want 0", n)
	}
}
