package formulas

import "testing"

func TestCastTime(t *testing.T) {
	for _, tc := range []struct {
		name              string
		magic, charged    bool
		mAtkSpd, pAtkSpd  int
		hitTime, coolTime int
		wantHit, wantCool int
	}{
		{name: "magic uses cast speed", magic: true, mAtkSpd: 666, pAtkSpd: 333, hitTime: 4000, coolTime: 1000, wantHit: 2000, wantCool: 500},
		{name: "physical uses attack speed", mAtkSpd: 666, pAtkSpd: 333, hitTime: 4000, coolTime: 1000, wantHit: 4000, wantCool: 1000},
		{name: "charged magic cast", magic: true, charged: true, mAtkSpd: 333, pAtkSpd: 333, hitTime: 4001, coolTime: 1001, wantHit: 2800, wantCool: 700},
		{name: "charge does not scale a physical cast", charged: true, mAtkSpd: 333, pAtkSpd: 333, hitTime: 4000, coolTime: 1000, wantHit: 4000, wantCool: 1000},
		{name: "floor", mAtkSpd: 333, pAtkSpd: 1500, hitTime: 500, coolTime: 500, wantHit: 500, wantCool: 111},
		{name: "floor after the charge", magic: true, charged: true, mAtkSpd: 333, pAtkSpd: 333, hitTime: 600, wantHit: 500},
		{name: "no floor under a 500 ms template", mAtkSpd: 333, pAtkSpd: 666, hitTime: 499, wantHit: 249},
	} {
		hit, cool := CastTime(tc.magic, tc.charged, tc.mAtkSpd, tc.pAtkSpd, tc.hitTime, tc.coolTime)
		if hit != tc.wantHit || cool != tc.wantCool {
			t.Errorf("%s: CastTime = %d, %d, want %d, %d", tc.name, hit, cool, tc.wantHit, tc.wantCool)
		}
	}
}

func TestSwingTiming(t *testing.T) {
	for _, tc := range []struct {
		attackMillis         int
		dual                 bool
		wantStep, wantFinish int
	}{
		{attackMillis: 1003, wantStep: 501, wantFinish: 1002},
		{attackMillis: 1003, dual: true, wantStep: 250, wantFinish: 750},
	} {
		step, finish := SwingTiming(tc.attackMillis, tc.dual)
		if step != tc.wantStep || finish != tc.wantFinish {
			t.Errorf("SwingTiming(%d, %v) = %d, %d, want %d, %d", tc.attackMillis, tc.dual, step, finish, tc.wantStep, tc.wantFinish)
		}
	}
}

func TestBowReuseWithoutReuseDelay(t *testing.T) {
	for _, reuse := range []int{0, -1500} {
		if got := BowReuse(reuse, 300); got != 0 {
			t.Errorf("BowReuse(%d, 300) = %d, want 0", reuse, got)
		}
	}
}
