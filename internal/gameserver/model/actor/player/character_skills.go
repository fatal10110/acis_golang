package player

import (
	"sync"
	"sync/atomic"
	"time"

	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
)

type skillState struct {
	// mu is taken from other actors' queues: a killer's applies c's death
	// exp loss, which reads the Lucky skill, and a caster's target
	// conditions check c's skills. It is a leaf taken under the effect
	// list's lock (MaxBuffCount reads the Divine Inspiration level), so
	// nothing that reaches the effect list runs while it is held; see the
	// lock order in docs/agents/go-style.md.
	mu       sync.Mutex
	known    SkillLevels
	effects  []effect.ActiveEffect
	reuses   map[int32]skillReuse
	disabled map[int32]time.Time
	// unread has bit i set while class index i's saved effects and reuse
	// timers were not read this session (MarkSkillStateUnread).
	unread atomic.Uint32
}

type skillReuse struct {
	skill     modelskill.Ref
	key       int32
	delay     time.Duration
	expiresAt time.Time
}

// SkillSaveClassIndex returns the persisted class slot for this character's
// active skill state: the active class index.
func (c *Character) SkillSaveClassIndex() int32 {
	return int32(c.ClassIndex())
}

// MarkSkillStateUnread records that classIndex's saved effects and reuse
// timers could not be read this session, so they are still stored as an
// earlier session left them; SkillStateUnread then keeps every save of that
// class index from replacing them.
func (c *Character) MarkSkillStateUnread(classIndex int32) {
	if bit, ok := classBit(classIndex); ok {
		c.skills.unread.Or(bit)
	}
}

// ClearSkillStateUnread records that classIndex's saved state has been read
// after all, so saves of it write again.
func (c *Character) ClearSkillStateUnread(classIndex int32) {
	if bit, ok := classBit(classIndex); ok {
		c.skills.unread.And(^bit)
	}
}

// SkillStateUnread reports whether classIndex's saved state went unread this
// session (MarkSkillStateUnread).
func (c *Character) SkillStateUnread(classIndex int32) bool {
	bit, ok := classBit(classIndex)
	return ok && c.skills.unread.Load()&bit != 0
}

func classBit(classIndex int32) (uint32, bool) {
	if classIndex < 0 || classIndex >= 32 {
		return 0, false
	}
	return 1 << uint32(classIndex), true
}

// SetSkillLevel records the known level for skillID. A non-positive level
// removes the skill.
func (c *Character) SetSkillLevel(skillID, level int) {
	if skillID <= 0 {
		return
	}
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	if level <= 0 {
		delete(c.skills.known, skillID)
		return
	}
	if c.skills.known == nil {
		c.skills.known = make(SkillLevels)
	}
	c.skills.known[skillID] = level
}

// SkillLevel returns the known level for skillID, or 0 when unknown.
func (c *Character) SkillLevel(skillID int) int {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	return c.skills.known.Level(skillID)
}

// HasSkill reports whether the character currently knows skillID at any
// positive level.
func (c *Character) HasSkill(skillID int) bool {
	return c.SkillLevel(skillID) > 0
}

// HasDwarvenCraft reports whether the character knows Dwarven Craft, which
// gates dwarven-only fishing skills.
func (c *Character) HasDwarvenCraft() bool {
	return c.SkillLevel(int(modelskill.CreateDwarvenSkillID)) > 0
}

// SkillLevels returns a snapshot of the character's known skill levels.
func (c *Character) SkillLevels() SkillLevels {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	out := make(SkillLevels, len(c.skills.known))
	for id, level := range c.skills.known {
		out[id] = level
	}
	return out
}

// AddActiveSkillEffect records an active effect for logout persistence.
func (c *Character) AddActiveSkillEffect(e effect.ActiveEffect) {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	c.skills.effects = append(c.skills.effects, e)
}

// ActiveSkillEffects returns a snapshot of effects eligible for logout
// persistence.
func (c *Character) ActiveSkillEffects() []effect.ActiveEffect {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	return append([]effect.ActiveEffect(nil), c.skills.effects...)
}

// ClearActiveSkillEffects drops every entry staged by RestoreSkillEffect.
// Call once ReplayEffects has moved them onto the live effect list, which
// becomes the sole source Persistence.Save reads from afterward.
func (c *Character) ClearActiveSkillEffects() {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	c.skills.effects = nil
}

// RestoreSkillEffect records one effect restored from persisted skill state
// at the instant at, from which its schedule runs.
func (c *Character) RestoreSkillEffect(plan effect.EffectPlan, reuseGroup int32, at time.Time) {
	c.AddActiveSkillEffect(effect.ActiveEffect{
		Skill:      plan.Skill,
		ReuseGroup: reuseGroup,
		Count:      plan.Count,
		Time:       plan.Time,
		RestoredAt: at,
	})
}

// AddSkillReuse records a newly-started reuse timer and disables its reuse
// key until the delay elapses.
func (c *Character) AddSkillReuse(ref modelskill.Ref, key int32, delay time.Duration) {
	expiresAt := c.Now().Add(delay)
	c.SetSkillReuse(ref, key, delay, expiresAt)
	c.disableSkillUntil(key, expiresAt)
}

// HasSkillReuse reports whether a reuse timer is currently recorded for key,
// regardless of whether it has already expired. It guards against
// re-arming an equip-delay timer that is already present.
func (c *Character) HasSkillReuse(key int32) bool {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	_, ok := c.skills.reuses[key]
	return ok
}

// RedisableSkillReuse disables key again until its recorded reuse timer
// runs out, when that timer is still running. It reports whether it was:
// a skill granted back while its earlier reuse is pending keeps waiting it
// out.
func (c *Character) RedisableSkillReuse(key int32) bool {
	now := c.Now()
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	reuse, ok := c.skills.reuses[key]
	if !ok || !reuse.expiresAt.After(now) {
		return false
	}
	if c.skills.disabled == nil {
		c.skills.disabled = make(map[int32]time.Time)
	}
	c.skills.disabled[key] = reuse.expiresAt
	return true
}

// SetSkillReuse records a reuse timer with an explicit expiration time.
func (c *Character) SetSkillReuse(ref modelskill.Ref, key int32, delay time.Duration, expiresAt time.Time) {
	if delay <= 0 {
		return
	}
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	if c.skills.reuses == nil {
		c.skills.reuses = make(map[int32]skillReuse)
	}
	c.skills.reuses[key] = skillReuse{skill: ref, key: key, delay: delay, expiresAt: expiresAt}
}

// RestoreSkillReuse records a persisted reuse timer and disables its reuse
// key until the stored expiration time.
func (c *Character) RestoreSkillReuse(ref modelskill.Ref, key int32, delay time.Duration, expiresAt time.Time) {
	c.SetSkillReuse(ref, key, delay, expiresAt)
	c.disableSkillUntil(key, expiresAt)
}

// SkillReuseRemaining returns the time key's recorded reuse timer has left
// at now, zero once it ran out. A timer that ran out stays recorded until
// ClearSkillReuses, so ok reports whether one was recorded at all.
func (c *Character) SkillReuseRemaining(key int32, now time.Time) (time.Duration, bool) {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	reuse, ok := c.skills.reuses[key]
	if !ok {
		return 0, false
	}
	return max(reuse.expiresAt.Sub(now), 0), true
}

// SkillReuseTimers returns the reuse timers still running at now, as
// persistence rows and SkillCoolTime need them. Timers that ran out are
// skipped but stay recorded until ClearSkillReuses.
func (c *Character) SkillReuseTimers(now time.Time) []effect.ReuseTimer {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	if len(c.skills.reuses) == 0 {
		return nil
	}
	timers := make([]effect.ReuseTimer, 0, len(c.skills.reuses))
	for _, reuse := range c.skills.reuses {
		if !reuse.expiresAt.After(now) {
			continue
		}
		timers = append(timers, effect.ReuseTimer{
			Skill:      reuse.skill,
			ReuseGroup: reuse.key,
			Delay:      reuse.delay.Milliseconds(),
			ExpiresAt:  reuse.expiresAt.UnixMilli(),
		})
	}
	return timers
}

// SkillDisabled reports whether key is still waiting for its reuse delay.
// The AllSkillsDisabled lock only short-circuits every key when at least
// one skill is already tracked as disabled — with no skill on cooldown at all, the
// lock has no effect here.
//
// AllSkillsDisabled reads the effect list, whose lock is held while it asks
// c for its buff cap (MaxBuffCount reads skills.mu). It therefore runs with
// skills.mu released, between two short sections.
func (c *Character) SkillDisabled(key int32) bool {
	now := c.Now()
	c.skills.mu.Lock()
	tracked := len(c.skills.disabled) != 0
	c.skills.mu.Unlock()
	if !tracked {
		return false
	}
	if c.AllSkillsDisabled() {
		return true
	}
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	expiresAt, ok := c.skills.disabled[key]
	if !ok {
		return false
	}
	// The expiry instant itself still counts as disabled; the key frees
	// only once the clock has moved past it.
	if !now.After(expiresAt) {
		return true
	}
	delete(c.skills.disabled, key)
	return false
}

// DisableSkill marks key unusable until delay elapses. A non-positive delay
// is ignored rather than read as a permanent lock: every caller passes a
// positive reuse or equip delay, and no shipped skill or item carries a
// delay short enough to be mistaken for one.
func (c *Character) DisableSkill(key int32, delay time.Duration) {
	if delay <= 0 {
		return
	}
	c.disableSkillUntil(key, c.Now().Add(delay))
}

func (c *Character) disableSkillUntil(key int32, expiresAt time.Time) {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	if c.skills.disabled == nil {
		c.skills.disabled = make(map[int32]time.Time)
	}
	c.skills.disabled[key] = expiresAt
}

// ClearSkillReuses forgets every recorded reuse timer.
func (c *Character) ClearSkillReuses() {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	c.skills.reuses = nil
}

// ClearDisabledSkills re-enables every skill waiting out a reuse delay.
func (c *Character) ClearDisabledSkills() {
	c.skills.mu.Lock()
	defer c.skills.mu.Unlock()
	c.skills.disabled = nil
}
