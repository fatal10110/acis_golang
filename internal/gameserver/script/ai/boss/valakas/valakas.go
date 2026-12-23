package valakas

import (
	"strings"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/ai/boss/bossmemo"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/ai/boss/bossrank"
	"github.com/fatal10110/acis_golang/internal/gameserver/script/ai/defaultnpc"
	"github.com/fatal10110/acis_golang/shared/model/skill"
)

// lavasaurusID is the Lavasaurus Elder Valakas raises against a creature
// that hits it.
const lavasaurusID = 29029

// The NPC's script memory as Valakas uses it.
const (
	slotHighDamage   = script.SlotIntAI0 // damage taken from above, toward its flight
	slotGroundDamage = script.SlotIntAI1 // damage taken from its ground, toward its flight
	slotFlying       = script.SlotIntAI2 // 1 while it moves to a flee point
	slotRearDamage   = script.SlotIntAI3 // ground damage taken from behind, toward its rear attack
	slotNearDamage   = script.SlotIntAI4 // ground damage taken, toward its rear attack
	slotRearReady    = npc.IntQuest0     // 1 once it readied its rear attack
	slotLastHit      = npc.IntQuest1     // tick of its last hit, or of its awakening
)

// Valakas's db value is its stage.
const (
	stageAsleep    = 0 // asleep, or reset out of its lair
	stageWoken     = 1 // woken, appearing once its wait time has passed
	stageAppearing = 2 // appearing in its lair
	stageFighting  = 3
)

// idleLimit is how long, in ticks, a fight goes on without a hit before
// the boss resets: 15 minutes.
const idleLimit = 15 * 60

// parked is where a reset boss waits, out of its lair.
func parked() script.Loc { return script.Loc{X: -105200, Y: -253104, Z: -15264} }

// targets are the three targets Valakas ranks.
func targets() bossrank.Targets {
	return bossrank.Targets{
		Points: [3]script.IntSlot{npc.IntQuest2, npc.IntQuest3, npc.IntQuest4},
		Who:    [3]script.CreatureSlot{npc.CreatureQuest2, npc.CreatureQuest3, npc.CreatureQuest4},
	}
}

// appear brings Valakas into its lair with its music and, 2 s later,
// starts the camera sequence that ends at db value 3 with its fight.
func appear(s *script.Script, n *script.NPC) {
	n.TeleportTo(script.Loc{X: 212852, Y: -114842, Z: -1632})
	n.PlayMusic("B03_A")

	s.StartTimer(timer1004, n, nil, 2000*time.Millisecond)
}

// Valakas is the grand boss Valakas. A fresh spawn stores db value 0; one
// restored from its row resumes where it stood: at 1 it appears 10 minutes
// later, at 2 it appears again at once (#5133), at 3 it fights. Asleep at
// 0, a script event wakes it: once the ValakasWaitTime has passed it stores
// 2, appears in its lair with its music and a camera sequence that ends at
// 3 with its fight. Fighting, it ranks
// up to three targets by the hits and the creatures it sees and casts its
// skills at the best by its HP and where the target stands; it may raise
// Lavasaurus Elders around a creature that hits it, flies to its nearest
// flee point once enough damage reaches it, readies its rear attack once
// enough of it comes from behind, and keeps up its regeneration by its HP
// every minute. A player hitting it while it sleeps is sent out of its
// lair; 15 minutes without a hit send the players of its lair away and
// reset it to 0 out of its lair. Dying, it clears its memo key, stores 0
// and plays its music and death cameras.
func Valakas() script.Script {
	base := defaultnpc.New().Hooks
	return script.Script{Dir: "ai/boss/valakas", Behavior: true, NPCs: []int32{29028}, Hooks: base.With(script.Hooks{
		OnNoDesire: func(_ *script.Script, e script.NoDesire) {
			n := e.NPC
			switch n.DBValue() {
			case stageFighting:
				n.AddWanderDesire(5, 5)
			case stageAsleep:
				n.RemoveAllDesire()
			}
		},
		OnCreated: func(s *script.Script, e script.Created) {
			n := e.NPC
			if s.GlobalMemo().Int(bossmemo.Valakas, -1) == -1 {
				s.GlobalMemo().Set(bossmemo.Valakas, int(n.ObjectID()))
			}

			if !n.DBLoaded() {
				n.SetDBValue(stageAsleep)
			} else if n.DBValue() == stageWoken {
				s.StartTimer(timer1001, n, nil, 600000*time.Millisecond)
			}

			n.SetInt(slotHighDamage, 0)
			n.SetInt(slotGroundDamage, 0)
			n.SetInt(slotFlying, 0)
			n.SetInt(slotRearDamage, 0)
			n.SetInt(slotNearDamage, 0)
			n.SetInt(slotRearReady, 0)
			n.SetInt(slotLastHit, s.CurrentTick())

			switch n.DBValue() {
			case stageAppearing:
				// Restored while it appeared: nothing else leaves 2, so the
				// appearance runs again and ends at 3 with the fight (#5133).
				appear(s, n)
			case stageFighting:
				n.AddWanderDesire(5, 5)

				s.StartTimer(timer1002, n, nil, 60000*time.Millisecond)
			}

			s.StartTimer(timer1003, n, nil, 600000*time.Millisecond)

			base.Created(s, e)
		},
		OnAttacked: func(s *script.Script, e script.Attacked) {
			n, attacker, damage := e.NPC, e.Attacker, e.Damage
			// An attacker sent away is measured where it lands, as its
			// teleport only runs once this task is done.
			stands := script.LocOf(attacker)
			if p, ok := attacker.(*script.Player); ok && n.DBValue() == stageAsleep && !n.Dead() {
				out := script.Loc{X: 150037, Y: -57255, Z: -2976}
				p.TeleportTo(out, 0)
				stands = out
			}

			n.SetInt(slotLastHit, s.CurrentTick())

			if stands.Z < script.LocOf(n).Z+200 {
				if n.Int(slotFlying) == 0 {
					n.AddInt(slotGroundDamage, damage)
				}

				if n.Int(slotRearReady) == 0 {
					n.AddInt(slotNearDamage, damage)
				}

				if angle := script.AngleFrom(n, stands); angle > 180-30 && angle < 180+30 {
					if n.Int(slotRearReady) == 0 {
						n.AddInt(slotRearDamage, damage)
					}
				}
			} else if n.Int(slotFlying) == 0 {
				n.AddInt(slotHighDamage, damage)
			}

			if s.Rnd(100) < 2 {
				raisePrivates(s, n, attacker, script.Farthest(stands, firstPrivateSpots(), 2))
				raisePrivates(s, n, attacker, script.Farthest(stands, secondPrivateSpots(), 2))
			}

			maxHP := n.MaxHP()
			if n.Int(slotFlying) == 0 {
				high, ground := n.Int(slotHighDamage), n.Int(slotGroundDamage)
				share := ((high + ground) / maxHP) * 100

				if (share > 3 && high > ground*2) || share > 5 {
					n.SetInt(slotHighDamage, 0)
					n.SetInt(slotGroundDamage, 0)
					n.SetInt(slotFlying, 1)

					n.RemoveAllAttackDesire()

					if at, ok := script.Closest(n, fleePoints()); ok {
						if s.Rnd(3) == 2 {
							s.Rnd(3)
						}

						n.AddMoveToDesire(at, 100000000)
					}
				}
			}

			if n.Int(slotRearReady) == 0 {
				if (n.Int(slotNearDamage)/maxHP)*100 > 1 {
					if rear, near := n.Int(slotRearDamage), n.Int(slotNearDamage); rear > near-rear {
						n.SetInt(slotRearDamage, 0)
						n.SetInt(slotNearDamage, 0)
						n.AddCastDesire(n, skill.Ref{ID: 4687, Level: 1}, 1000000)
						n.SetInt(slotRearReady, 1)
					}
				}
			}

			hinderStrider := skill.Ref{ID: 4258, Level: 1}
			if script.Riding(attacker) && s.AbnormalLevel(attacker, hinderStrider) <= 0 {
				n.AddCastDesire(attacker, hinderStrider, 1000000)
			}

			// A hit that gave the attacker a new slot ranks it once more, on
			// the standings it just changed, with the points of a spell at
			// high HP: that second pass may move it to another slot, so it
			// can hold two. A spell at high HP ranks it only once.
			hp, maxHPf := n.HP(), float64(maxHP)
			high := bossrank.Scaled(float64(damage) / 150.0 * 1000)
			switch {
			case e.Skill.ID == 0:
				targets().Settle(s, n, attacker, targets().Rank(s, n, attacker, bossrank.Int(damage*1000)), high)
			case hp < (maxHPf*1.0)/4.0:
				targets().Settle(s, n, attacker, targets().Rank(s, n, attacker, bossrank.Scaled(float64(damage)/30.0*1000)), high)
			case hp < (maxHPf*2.0)/4.0:
				targets().Settle(s, n, attacker, targets().Rank(s, n, attacker, bossrank.Scaled(float64(damage)/50.0*1000)), high)
			case hp < (maxHPf*3.0)/4.0:
				targets().Settle(s, n, attacker, targets().Rank(s, n, attacker, bossrank.Scaled(float64(damage)/100.0*1000)), high)
			default:
				targets().Rank(s, n, attacker, high)
			}

			if n.DBValue() == stageFighting && idleOrWandering(n) {
				castAtBest(s, n)
			}
		},
		OnMoveToFinished: func(_ *script.Script, e script.MoveToFinished) {
			n := e.NPC
			if n.Int(slotFlying) == 1 {
				n.SetInt(slotFlying, 0)

				n.AddCastDesire(n, skill.Ref{ID: 4680, Level: 1}, 1000000)
			}
		},
		OnScriptEvent: func(s *script.Script, e script.ScriptEvent) {
			n := e.NPC
			if n.DBValue() == stageAsleep {
				s.StartTimer(timer1001, n, nil, s.BossWaitTimes().Valakas)

				n.SetDBValue(stageWoken)
			}

			base.ScriptEvent(s, e)
		},
		OnTimer: func(s *script.Script, e script.Timer) string {
			n, name, p := e.NPC, e.Name, e.Player
			camera := func(distance, yaw, pitch, at, duration, turn, rise, unknown int32, next string, after time.Duration) {
				n.SpecialCamera(script.CameraShot{Distance: distance, Yaw: yaw, Pitch: pitch, Time: at, Duration: duration, Turn: turn, Rise: rise, Widescreen: 1, Unknown: unknown})
				if next != "" {
					s.StartTimer(next, n, p, after)
				}
			}
			switch {
			case strings.EqualFold(name, timer1001):
				n.SetInt(slotLastHit, s.CurrentTick())

				n.SetDBValue(stageAppearing)
				appear(s, n)
			case strings.EqualFold(name, timer1002):
				if n.DBValue() == stageFighting {
					hp, maxHP := n.HP(), float64(n.MaxHP())
					regen := func(level int, below int32) {
						if ref := (skill.Ref{ID: 4691, Level: level}); s.AbnormalLevel(n, ref) < below {
							n.AddCastDesire(n, ref, 4000000)
						}
					}
					switch {
					case s.ElapsedTicks(n.Int(slotLastHit)) > idleLimit:
						n.SetDBValue(stageAsleep)
						n.RemoveAllDesire()
						s.TeleportPlayersInTerritory(n, script.Loc{X: 150037, Y: -57255, Z: -2976}, 150)
						n.TeleportTo(parked())

						pts := targets().Points
						for _, slot := range pts {
							n.SetInt(slot, 0)
						}
					case hp < (maxHP*1.0)/4.0:
						regen(4, 14)
					case hp < (maxHP*2.0)/4.0:
						regen(3, 13)
					case hp < (maxHP*3.0)/4.0:
						regen(2, 12)
					default:
						regen(1, 11)
					}

					s.StartTimer(timer1002, n, p, 60000*time.Millisecond)
				}
			case strings.EqualFold(name, timer1003):
				if n.DBValue() == stageFighting && idleOrWandering(n) {
					castAtBest(s, n)
				}

				s.StartTimer(timer1003, n, p, 60000*time.Millisecond)
			case strings.EqualFold(name, timer1004):
				camera(1800, 180, -1, 1500, 10000, 0, 0, 0, timer1102, 1500*time.Millisecond)
			case strings.EqualFold(name, timer1102):
				camera(1300, 180, -5, 3000, 10000, 0, -5, 0, timer1103, 3300*time.Millisecond)
			case strings.EqualFold(name, timer1103):
				camera(500, 180, -8, 600, 10000, 0, 60, 0, timer1104, 2900*time.Millisecond)
			case strings.EqualFold(name, timer1104):
				camera(800, 180, -8, 2700, 10000, 0, 30, 0, timer1105, 2700*time.Millisecond)
			case strings.EqualFold(name, timer1105):
				camera(200, 250, 70, 0, 10000, 30, 80, 0, timer1106, 1*time.Millisecond)
			case strings.EqualFold(name, timer1106):
				camera(1100, 250, 70, 2500, 10000, 30, 80, 0, timer1107, 3200*time.Millisecond)
			case strings.EqualFold(name, timer1107):
				camera(700, 150, 30, 0, 10000, -10, 60, 0, timer1108, 1400*time.Millisecond)
			case strings.EqualFold(name, timer1108):
				camera(1200, 150, 20, 2900, 10000, -10, 30, 0, timer1109, 6700*time.Millisecond)
			case strings.EqualFold(name, timer1109):
				camera(750, 170, -10, 3400, 4000, 10, -15, 0, timer1110, 5700*time.Millisecond)
			case strings.EqualFold(name, timer1110):
				n.AddCastDesire(n, skill.Ref{ID: 4691, Level: 1}, 4000000)
				n.SetDBValue(stageFighting)

				s.StartTimer(timer1002, n, p, 60000*time.Millisecond)

				if hero := s.NeighborHero(n, 4000); hero != nil {
					n.BroadcastOnScreen(3000, script.NpcString(1000519))
				}

				castAtBest(s, n)
			case strings.EqualFold(name, timer1111):
				camera(1100, 210, -5, 3000, 10000, -13, 0, 1, timer1112, 3500*time.Millisecond)
			case strings.EqualFold(name, timer1112):
				camera(1300, 200, -8, 3000, 10000, 0, 15, 1, timer1113, 4500*time.Millisecond)
			case strings.EqualFold(name, timer1113):
				camera(1000, 190, 0, 500, 10000, 0, 10, 1, timer1114, 500*time.Millisecond)
			case strings.EqualFold(name, timer1114):
				camera(1700, 120, 0, 2500, 10000, 12, 40, 1, timer1115, 4600*time.Millisecond)
			case strings.EqualFold(name, timer1115):
				camera(1700, 20, 0, 700, 10000, 10, 10, 1, timer1116, 750*time.Millisecond)
			case strings.EqualFold(name, timer1116):
				camera(1700, 10, 0, 1000, 10000, 20, 70, 1, timer1117, 2500*time.Millisecond)
			case strings.EqualFold(name, timer1117):
				camera(1700, 10, 0, 300, 250, 20, -20, 1, "", 0)
			}

			return base.Timer(s, e)
		},
		OnSeeCreature: func(s *script.Script, e script.SeeCreature) {
			n, c := e.NPC, e.Creature
			p := script.ActingPlayer(c)
			if p == nil {
				return
			}

			// No class is the occupation "@cleric_group", a class group: the
			// sighting always takes the last branch.
			if n.DBValue() == stageFighting && p.SameOccupation("@cleric_group") {
				switch hpRatio := n.HPRatio(); {
				case hpRatio < 0.25:
					targets().Rank(s, n, c, bossrank.Int(10*1000))
				case hpRatio < 0.5:
					targets().Rank(s, n, c, bossrank.Int(6*1000))
				case hpRatio < 0.75:
					targets().Rank(s, n, c, bossrank.Int(3*1000))
				default:
					targets().Rank(s, n, c, bossrank.Int(2*1000))
				}
			} else {
				targets().Rank(s, n, c, bossrank.Int(1*1000))
			}

			if n.DBValue() == stageFighting && idleOrWandering(n) {
				castAtBest(s, n)
			}
		},
		OnUseSkillFinished: func(s *script.Script, e script.UseSkillFinished) {
			castAtBest(s, e.NPC)
		},
		OnMyDying: func(s *script.Script, e script.MyDying) {
			n := e.NPC
			s.GlobalMemo().Remove(bossmemo.Valakas)

			n.SetDBValue(stageAsleep)
			n.PlayMusic("B03_D")
			n.SpecialCamera(script.CameraShot{Distance: 2000, Yaw: 130, Pitch: -1, Time: 0, Duration: 10000, Turn: 0, Rise: 0, Widescreen: 1, Unknown: 1})

			s.StartTimer(timer1111, n, nil, 500*time.Millisecond)
		},
	})}
}

// raisePrivates raises a Lavasaurus Elder against attacker at the first of
// the two spots picked, and on an even draw a second one at the other, each
// told who attacker is.
func raisePrivates(s *script.Script, n *script.NPC, attacker script.Creature, picked []script.Loc) {
	if len(picked) == 0 {
		return
	}
	s.Spawner().CreateOnePrivateEx(n, lavasaurusID, picked[0], 0, script.Params{P1: attacker.ObjectID()})

	if s.Rnd(100) < 50 {
		s.Spawner().CreateOnePrivateEx(n, lavasaurusID, picked[1], 0, script.Params{P1: attacker.ObjectID()})
	}
}

// idleOrWandering reports whether Valakas's AI is idle or wandering.
func idleOrWandering(n *script.NPC) bool {
	switch n.Intention() {
	case script.IntentionWander, script.IntentionIdle:
		return true
	}
	return false
}

// castAtBest drops the targets Valakas can no longer rank, empty, over 5000
// away in 3D or dead, and casts one of its skills at the best of the
// others, if any: the lower its HP, the likelier its stronger skills.
func castAtBest(s *script.Script, n *script.NPC) {
	pts, who := targets().Points, targets().Who
	for i := range pts {
		if c := n.Slot(who[i]); c == nil || n.Distance3D(c) > 5000 || c.Dead() {
			n.SetInt(pts[i], 0)
		}
	}

	var i1 int
	var i2 int32
	var c2 script.Creature
	if q0, q1 := n.Int(pts[0]), n.Int(pts[1]); q0 > q1 {
		i1, i2, c2 = 0, q0, n.Slot(who[0])
	} else {
		i1, i2, c2 = 1, q1, n.Slot(who[1])
	}

	if q2 := n.Int(pts[2]); q2 > i2 {
		i1, i2, c2 = 2, q2, n.Slot(who[2])
	}

	if i2 <= 0 {
		return
	}

	if s.Rnd(100) < 70 {
		n.SetInt(pts[i1], 500)
	}

	switch hpRatio := n.HPRatio(); {
	case hpRatio < 0.25:
		castSkills(s, n, c2, chances{20, 15, 15, 10, 35, 20, 15})
	case hpRatio < 0.5:
		castSkills(s, n, c2, chances{5, 10, 10, 10, 20, 5, 10})
	case hpRatio < 0.75:
		castSkills(s, n, c2, chances{0, 5, 5, 10, 15, 0, 5})
	default:
		castSkills(s, n, c2, chances{0, 10, 5, 10, 15, 0, 10})
	}
}

// chances are the percent chances of Valakas's skills against a target on
// its ground (meteor, fear, rear strike, rear throw, low breath) and above
// it (meteor, fear).
type chances struct {
	meteor, fear, rearStrike, rearThrow, breath, highMeteor, highFear int
}

// castSkills makes Valakas cast one skill at or around target by chance:
// against a target on its ground, its meteor, fear, its rear strike (once
// readied) or rear throw while the target stands behind it, its low
// breath, else a strike by the side the target stands on; against one
// above it, its meteor, fear, else its high breath.
func castSkills(s *script.Script, n *script.NPC, target script.Creature, ch chances) {
	if target == nil {
		return
	}

	direction := script.AngleFrom(n, target)
	distance := n.Distance3D(target)

	behind := (distance < 1423 && direction < 180+8 && direction > 180-8) || (distance < 802 && direction < 180+14 && direction > 180-14)

	at := func(id skill.ID) { n.AddCastDesire(target, skill.Ref{ID: id, Level: 1}, 1000000) }
	self := func(id skill.ID) { n.AddCastDesire(n, skill.Ref{ID: id, Level: 1}, 1000000) }

	if script.LocOf(target).Z < script.LocOf(n).Z+200 {
		switch {
		case s.Rnd(100) < ch.meteor:
			self(4690)
		case s.Rnd(100) < ch.fear:
			at(4689)
		case s.Rnd(100) < ch.rearStrike && behind && n.Int(slotRearReady) == 1:
			at(4685)
		case s.Rnd(100) < ch.rearThrow && behind:
			at(4688)
		case s.Rnd(100) < ch.breath:
			at(4683)
		case direction > 0 && direction <= 180:
			at(4682)
		default:
			at(4681)
		}
		return
	}

	switch {
	case s.Rnd(100) < ch.highMeteor:
		self(4690)
	case s.Rnd(100) < ch.highFear:
		at(4689)
	default:
		at(4684)
	}
}
