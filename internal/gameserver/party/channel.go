package party

// channel is a command channel: parties joined under the leader of the one
// that formed it. Registry.mu guards it.
type channel[M Member] struct {
	leader  M
	parties []*group[M]
	level   int
}

// ChannelInviteStatus is the outcome of ChannelInvite.
type ChannelInviteStatus uint8

// Channel invitation statuses.
const (
	// ChannelInviteIgnored: either side has no party, or both are in the
	// same one.
	ChannelInviteIgnored ChannelInviteStatus = iota
	// ChannelInviteNotLeader: the requester leads neither its party nor its
	// party's channel.
	ChannelInviteNotLeader
	// ChannelInviteTargetInChannel: the target's party is already in a
	// channel.
	ChannelInviteTargetInChannel
	// ChannelInviteReady: the invitation goes to the returned leader of the
	// target's party.
	ChannelInviteReady
)

// ChannelInvite checks an invitation from requesterID's party to
// targetID's party into a command channel.
func (r *Registry[M]) ChannelInvite(requesterID, targetID int32) (ChannelInviteStatus, M) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var zero M
	rp, tp := r.byMember[requesterID], r.byMember[targetID]
	if rp == nil || tp == nil || rp.leader.ObjectID() == tp.leader.ObjectID() {
		return ChannelInviteIgnored, zero
	}
	if rp.leader.ObjectID() != requesterID || (rp.channel != nil && rp.channel.leader.ObjectID() != requesterID) {
		return ChannelInviteNotLeader, zero
	}
	if tp.channel != nil {
		return ChannelInviteTargetInChannel, zero
	}
	return ChannelInviteReady, tp.leader
}

// ChannelAnswerForms reports, for an answered channel invitation, whether
// it still stands (ok) and whether an acceptance would form a new channel
// rather than join the requester's, which the caller must authorize first.
// It stands while both parties exist, the requester still leads its party
// and any channel that party is in, and the target still leads its own
// party (#5106): a former leader's answer must not move a party it no
// longer leads, nor form a channel under whoever leads now.
func (r *Registry[M]) ChannelAnswerForms(requesterID, targetID int32) (forms, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rp, tp := r.byMember[requesterID], r.byMember[targetID]
	if !leadersStand(rp, tp, requesterID, targetID) {
		return false, false
	}
	return rp.channel == nil, true
}

// leadersStand reports whether a channel invitation from requesterID's
// party rp to targetID's party tp still stands: both parties exist and
// each side still leads as ChannelInvite required. Registry.mu is held.
func leadersStand[M Member](rp, tp *group[M], requesterID, targetID int32) bool {
	return rp != nil && tp != nil && rp.leader.ObjectID() == requesterID &&
		(rp.channel == nil || rp.channel.leader.ObjectID() == requesterID) && tp.leader.ObjectID() == targetID
}

// JoinChannel puts target's party into requester's party's channel,
// forming one when there is none. A target party already in a channel, the
// requester's own, or an invitation ChannelAnswerForms no longer finds
// standing, joins nothing.
//
// pay takes what forming a channel costs. It is asked only as one is about
// to form, every other condition holding, and when it reports false nothing
// forms; joining a standing channel asks nothing. The registry stays locked
// from those conditions through pay to the formation, so a party that broke
// up meanwhile costs nothing and of two answers racing to form one, one
// pays. pay must not call back into the registry. A nil pay forms free.
func (r *Registry[M]) JoinChannel(requester, target M, pay func() bool) []Notice {
	return r.joinChannel(requester, target, true, pay)
}

// JoinFormedChannel puts target's party into requester's party's channel
// as JoinChannel does, but never forms one: an answer ChannelAnswerForms
// found joining an existing channel was not authorized to form one should
// that channel disband before it lands.
func (r *Registry[M]) JoinFormedChannel(requester, target M) []Notice {
	return r.joinChannel(requester, target, false, nil)
}

func (r *Registry[M]) joinChannel(requester, target M, mayForm bool, pay func() bool) []Notice {
	r.mu.Lock()
	defer r.mu.Unlock()
	rp, tp := r.byMember[requester.ObjectID()], r.byMember[target.ObjectID()]
	if !leadersStand(rp, tp, requester.ObjectID(), target.ObjectID()) || rp == tp || tp.channel != nil || (rp.channel == nil && !mayForm) {
		return nil
	}
	var out notices
	switch {
	case rp.channel != nil:
		rp.channel.add(&out, tp)
	case pay == nil || pay():
		formChannel(&out, rp, tp)
	}
	return out
}

// OustStatus is the outcome of Oust.
type OustStatus uint8

// Oust statuses.
const (
	OustDone OustStatus = iota
	// OustInvalidTarget: either side has no party, or the target's party is
	// not in the requester's channel.
	OustInvalidTarget
	// OustNotAuthorized: the requester leads no channel.
	OustNotAuthorized
)

// Oust dismisses targetID's party from the channel requester leads.
func (r *Registry[M]) Oust(requester M, targetID int32) (OustStatus, []Notice) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rp, tp := r.byMember[requester.ObjectID()], r.byMember[targetID]
	if rp == nil || tp == nil {
		return OustInvalidTarget, nil
	}
	c := rp.channel
	if c == nil || c.leader.ObjectID() != requester.ObjectID() {
		return OustNotAuthorized, nil
	}
	var out notices
	if !c.remove(&out, tp) {
		return OustInvalidTarget, nil
	}
	out.add(Msg[M]{To: tp.members, ID: MsgDismissedFromChannel})
	if rp.channel != nil {
		out.add(Msg[M]{To: rp.channel.members(), ID: MsgPartyDismissedFromChannel, Name: tp.leader.CharacterName()})
	}
	return OustDone, out
}

func formChannel[M Member](out *notices, requester, target *group[M]) {
	c := &channel[M]{leader: requester.leader, parties: []*group[M]{requester, target}}
	requester.channel = c
	target.channel = c
	c.recalculateLevel()
	out.add(Msg[M]{To: requester.members, ID: MsgChannelFormed})
	out.add(ChannelOpen[M]{To: requester.members})
	out.add(Msg[M]{To: target.members, ID: MsgJoinedChannel})
	out.add(ChannelOpen[M]{To: target.members})
}

func (c *channel[M]) add(out *notices, g *group[M]) {
	out.add(ChannelPartyUpdate[M]{To: c.members(), Leader: g.leader, Count: len(g.members), Added: true})
	c.parties = append(c.parties, g)
	if g.level > c.level {
		c.level = g.level
	}
	g.channel = c
	out.add(Msg[M]{To: g.members, ID: MsgJoinedChannel})
	out.add(ChannelOpen[M]{To: g.members})
}

// remove takes g out of c, disbanding c when only two parties were in it,
// and reports whether g was in c.
func (c *channel[M]) remove(out *notices, g *group[M]) bool {
	i := c.index(g)
	if i < 0 {
		return false
	}
	if len(c.parties) == 2 {
		c.disband(out)
		return true
	}
	c.parties = append(c.parties[:i:i], c.parties[i+1:]...)
	g.channel = nil
	out.add(ChannelClose[M]{To: g.members})
	c.recalculateLevel()
	out.add(ChannelPartyUpdate[M]{To: c.members(), Leader: g.leader, Count: len(g.members)})
	return true
}

func (c *channel[M]) disband(out *notices) {
	for _, g := range c.parties {
		g.channel = nil
		out.add(ChannelClose[M]{To: g.members})
		out.add(Msg[M]{To: g.members, ID: MsgChannelDisbanded})
	}
	c.parties = nil
}

func (c *channel[M]) members() []M {
	var out []M
	for _, g := range c.parties {
		out = append(out, g.members...)
	}
	return out
}

func (c *channel[M]) index(g *group[M]) int {
	for i, p := range c.parties {
		if p == g {
			return i
		}
	}
	return -1
}

func (c *channel[M]) recalculateLevel() {
	level := 0
	for _, g := range c.parties {
		if g.level > level {
			level = g.level
		}
	}
	c.level = level
}
