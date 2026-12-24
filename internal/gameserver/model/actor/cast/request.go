package cast

import (
	"time"

	skilltarget "github.com/fatal10110/acis_golang/internal/gameserver/handler/target"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// Definitions resolves loaded skill definitions.
type Definitions interface {
	Definition(modelskill.Ref) (*modelskill.Definition, bool)
}

// PlayerCaster is the player a skill request is made for: its state decides
// whether the request may start at all, and an accepted one turns it to its
// target.
type PlayerCaster interface {
	LaunchCaster

	// SkillLevel is the level the player knows skill id at, 0 for none.
	SkillLevel(id int) int
	CurrentLocation() location.Location
	SetHeading(heading int)
	// AcceptGroundTarget hands the recorded signet point to the accepted cast.
	AcceptGroundTarget()
	ClearRecentFakeDeath()

	FakeDead() bool
	Seated() bool
	WearingFormalWear() bool
	Fishing() bool
	ObserverMode() bool
	InDuel() bool

	ActiveSiegeAttacker() bool
	InCastleZone() bool
	StrifeForbidsSummoning() bool
}

// StartHooks are the phase callbacks StartPlayerSkill / StartItemSkill
// invoke while accepting a cast. Schedule uses Hooks for Launch / Hit /
// Finish after the cast has already started.
type StartHooks struct {
	ResolveTarget func(Target, world.Tracked, *modelskill.Definition, bool) (Target, skilltarget.CastRejection)
	// StopMovement cancels an in-flight walk before final cast validation
	// when the skill's template hit time is long enough to freeze the caster.
	StopMovement func()
	// AfterCanCast runs after cost/reuse validation succeeds and before the
	// caster faces a non-self target. Ground skills use it for signet LOS,
	// peace-zone, heading, and ValidateLocation.
	AfterCanCast func() error
	// ConsumeCarrier consumes the item carrying the cast, once the cast is
	// claimed and before its start-of-cast costs (Controller.StartCarried).
	// Nil for a cast no item carries.
	ConsumeCarrier func() error
}

// PlayerSkillRequest is one live player skill-cast request after the network
// packet has been decoded. Ctrl and Shift are the client's cast modifiers,
// carried through unconsumed for the domain cast-condition check and the
// post-cast offensive-follow decision to read once those rules exist; today
// neither consumer exists, so StartPlayerSkill only copies them onto
// StartedSkill.
type PlayerSkillRequest struct {
	Now         time.Time
	Controller  *Controller
	Caster      PlayerCaster
	Selected    world.Tracked
	SkillID     int
	Definitions Definitions
	Ctrl        bool
	Shift       bool
	Hooks       StartHooks
}

// fakeDeathSkillID is the Fake Death toggle skill. Recasting it while
// faking must be let through even though the caster is FakeDead(): every
// cast during fake death is rejected except this one skill id, so the
// player can un-toggle it.
const fakeDeathSkillID = 60

// StartedSkill is a player skill request accepted by the cast controller.
type StartedSkill struct {
	Definition     *modelskill.Definition
	Target         Target
	Rejection      skilltarget.CastRejection
	CanCastFailure bool
	Plan           Plan
	Ctrl           bool
	Shift          bool
}

// StartPlayerSkill validates and starts a live player skill cast.
func StartPlayerSkill(req PlayerSkillRequest) (StartedSkill, error) {
	if req.Caster == nil || req.Caster.AlikeDead() || req.SkillID <= 0 || req.Definitions == nil || req.Controller == nil {
		return StartedSkill{}, ErrSkillUnavailable
	}

	level := req.Caster.SkillLevel(req.SkillID)
	if level <= 0 {
		return StartedSkill{}, ErrSkillUnavailable
	}

	def, ok := req.Definitions.Definition(modelskill.Ref{ID: modelskill.ID(req.SkillID), Level: level})
	if !ok || def.Activation != modelskill.ActivationActive {
		return StartedSkill{}, ErrSkillUnavailable
	}

	started, err := startResolvedSkill(req.Now, req.Controller, req.Caster, req.Selected, def, req.Ctrl, req.Hooks)
	started.Ctrl = req.Ctrl
	started.Shift = req.Shift
	return started, err
}

// ItemSkillRequest is one item-carried skill cast request, routed through
// the AI cast path rather than the instant-cast (potion) path: Skill names
// the definition directly (an item's own attached-skill entry), instead of
// being looked up from the caster's learned skill list.
type ItemSkillRequest struct {
	Now         time.Time
	Controller  *Controller
	Caster      PlayerCaster
	Selected    world.Tracked
	Skill       modelskill.Ref
	Definitions Definitions
	// Ctrl is the item use's force-use modifier.
	Ctrl  bool
	Hooks StartHooks
}

// StartItemSkill validates and starts an item-carried skill cast: the same
// cost/reuse/target machinery as StartPlayerSkill, but the skill definition
// comes from Skill directly rather than the caster's own skill level.
func StartItemSkill(req ItemSkillRequest) (StartedSkill, error) {
	if req.Caster == nil || req.Caster.AlikeDead() || req.Definitions == nil || req.Controller == nil {
		return StartedSkill{}, ErrSkillUnavailable
	}

	def, ok := req.Definitions.Definition(req.Skill)
	if !ok || def.Activation != modelskill.ActivationActive {
		return StartedSkill{}, ErrSkillUnavailable
	}

	return startResolvedSkill(req.Now, req.Controller, req.Caster, req.Selected, def, req.Ctrl, req.Hooks)
}

// startResolvedSkill runs the shared target-resolution and cost/reuse start
// sequence once a caller has already resolved def, regardless of whether
// def came from the caster's own skill list or an item's attached skill.
func startResolvedSkill(now time.Time, controller *Controller, caster PlayerCaster, selected world.Tracked, def *modelskill.Definition, ctrl bool, hooks StartHooks) (StartedSkill, error) {
	var target Target
	var rejection skilltarget.CastRejection
	var ok bool
	if hooks.ResolveTarget != nil {
		target, rejection = hooks.ResolveTarget(caster, selected, def, ctrl)
		ok = target != nil
	} else {
		target, ok = SelectTarget(caster, selected, def)
	}
	started := StartedSkill{Definition: def, Target: target, Rejection: rejection}
	if !ok {
		return started, ErrInvalidTarget
	}
	if err := controller.CanAttemptCast(target, def); err != nil {
		return started, err
	}
	stopForCast(def, hooks.StopMovement)
	if err := controller.CanCastSighted(caster, target, def); err != nil {
		started.CanCastFailure = true
		return started, err
	}
	if rejection != skilltarget.CastRejectNone {
		// The target conditions are the last part of the can-cast checks, so
		// a refusal there hands on to a nextActionAttack attack like any
		// other can-cast refusal.
		started.CanCastFailure = true
		return started, ErrInvalidTarget
	}
	if hooks.AfterCanCast != nil {
		if err := hooks.AfterCanCast(); err != nil {
			return started, err
		}
	}
	faceCastTarget(caster, target, def)

	if now.IsZero() {
		now = controller.Now()
	}
	plan, err := controller.StartCarried(now, target, def, hooks.ConsumeCarrier)
	if err != nil {
		return started, err
	}
	started.Plan = plan
	if def.Target == modelskill.TargetGround {
		caster.AcceptGroundTarget()
	}

	// A successfully started cast clears the post-fake-death grace
	// unconditionally, right after committing. That never happens for an
	// instant cast (potions) or a toggle cast, which startResolvedSkill's
	// ActivationActive-only callers already exclude. FUSION and
	// SIGNET_CASTTIME never take that path at all — they go through the
	// fusion cast path instead, which never clears the grace — so they're
	// excluded here too.
	if !FusionTimeline(def) {
		caster.ClearRecentFakeDeath()
	}
	return started, nil
}

// stopForCast cancels an in-flight walk when the skill's template hit time
// is long enough that the caster must stand still. Callers must already
// have passed the pre-movement reuse and disable gates.
func stopForCast(def *modelskill.Definition, stopMovement func()) {
	if def.HitTime <= 50 || stopMovement == nil {
		return
	}
	stopMovement()
}

// faceCastTarget orients the caster toward a non-self target after the
// cast has been accepted.
func faceCastTarget(caster PlayerCaster, target Target, def *modelskill.Definition) {
	if caster == nil || target == nil || def.HitTime <= 50 || target.ObjectID() == caster.ObjectID() {
		return
	}
	tx, ty, _ := target.Position()
	caster.SetHeading(caster.CurrentLocation().HeadingTo(location.Location{X: tx, Y: ty}))
}

// PlayerToggleRequest is one live player toggle-skill request after the
// network packet has been decoded.
type PlayerToggleRequest struct {
	Caster      PlayerCaster
	Selected    world.Tracked
	SkillID     int
	Definitions Definitions
}

// ResolvePlayerToggle validates skillID against caster's known skills and
// resolves it to a toggle definition and target, without consuming any
// resource or touching effect state. ApplyToggle is the typical caller — it
// looks up the caster's live effect list to decide the on/off branch and
// drives Controller.CastToggle with the result.
func ResolvePlayerToggle(req PlayerToggleRequest) (*modelskill.Definition, Target, error) {
	if req.Caster == nil || req.Caster.Dead() || (req.Caster.FakeDead() && req.SkillID != fakeDeathSkillID) || req.SkillID <= 0 || req.Definitions == nil {
		return nil, nil, ErrSkillUnavailable
	}

	level := req.Caster.SkillLevel(req.SkillID)
	if level <= 0 {
		return nil, nil, ErrSkillUnavailable
	}

	def, ok := req.Definitions.Definition(modelskill.Ref{ID: modelskill.ID(req.SkillID), Level: level})
	if !ok || def.Activation != modelskill.ActivationToggle {
		return nil, nil, ErrSkillUnavailable
	}

	target, ok := SelectTarget(req.Caster, req.Selected, def)
	if !ok {
		return def, nil, ErrInvalidTarget
	}
	return def, target, nil
}
