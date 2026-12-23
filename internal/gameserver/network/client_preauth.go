package network

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/data/manager"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// noPayload decodes a frame whose opcode carries no fields: whatever
// follows the opcode is ignored, so it never fails.
func noPayload([]byte) (struct{}, error) { return struct{}{}, nil }

// handleProtocolVersion answers a supported protocol revision with
// VersionCheck, which carries the cipher key, and closes the connection on
// any other.
//
// Every accepted ProtocolVersion takes a fresh key and restarts both
// rolling keys from it before VersionCheck goes out. A repeated one thus
// answers with a VersionCheck already encrypted with the new key, and every
// later frame in either direction crosses under it.
func (l *GameClientLink) handleProtocolVersion(_ context.Context, cs *connState, req clientpackets.ProtocolVersion) error {
	session := cs.client.Session
	if !validProtocolRevision(req.Revision) {
		return errDisconnect
	}
	key, err := randomCipherKey()
	if err == nil {
		err = session.SetCipherKey(key)
	}
	if err != nil {
		l.log.Error().Err(err).Msg("game client: set cipher key")
		return errDisconnect
	}
	if !session.SendFrame(serverpackets.FrameVersionCheck(key, !l.flow.noCipher)) {
		return errDisconnect
	}
	// The key is out; every later frame crosses encrypted: crypt
	// starts only after VersionCheck.
	if !l.flow.noCipher {
		session.EnableCrypt()
	}
	return nil
}

// handleAuthLogin validates the session key with the login server and, once
// accepted, sends the account's character list.
func (l *GameClientLink) handleAuthLogin(ctx context.Context, cs *connState, req clientpackets.AuthLogin) error {
	client, session := cs.client, cs.client.Session
	ok, err := l.authenticate(ctx, client, req)
	if err != nil || !ok {
		// A rejection already answered AuthLoginFail; it also closes
		// with ServerClose. A canceled wait, a lost login link or a
		// login server silent past the validation timeout closes
		// silently, a deliberate divergence documented at Validate.
		if err == nil {
			client.closeNow()
		}
		return errDisconnect
	}
	session.CompleteHandshake()
	cs.chars = l.sendCharSelectInfo(ctx, client, highlightLastPlayed)
	return nil
}

// handleRequestCharacterCreate creates a character on the account and
// answers with the outcome and the refreshed character list.
func (l *GameClientLink) handleRequestCharacterCreate(ctx context.Context, cs *connState, req clientpackets.RequestCharacterCreate) error {
	client, session := cs.client, cs.client.Session
	// The sex byte is passed on as is, a negative one wrapping past
	// SexEtc: the roster checks it in its place among the other fields.
	created, outcome, err := l.roster.Create(ctx, client.AccountName(), manager.CreateRequest{
		Name: req.Name, ClassID: int(req.ClassID), Race: int(req.Race), Sex: player.Sex(req.Sex),
		HairStyle: req.HairStyle, HairColor: req.HairColor, Face: req.Face,
		AccessLevel: l.playerConfig().DefaultAccessLevel,
	})
	if err != nil {
		// A character the database could not store fails like any other
		// refused creation; the client stays at character creation.
		l.log.Error().Err(err).Str("account", client.AccountName()).Msg("create character")
		session.SendFrame(serverpackets.FrameCharCreateFail(serverpackets.CharCreateFailReasonCreationFailed))
		return nil
	}
	if outcome != manager.CreateOK {
		session.SendFrame(serverpackets.FrameCharCreateFail(createFailReason(outcome)))
		return nil
	}
	session.SendFrame(serverpackets.FrameCharCreateOk())
	if l.scripts != nil {
		l.scripts.CharacterCreated(created)
	}
	cs.chars = l.sendCharSelectInfo(ctx, client, highlightLastPlayed)
	return nil
}

// handleRequestCharacterDelete marks the character in the addressed slot
// for deletion, or refuses it, and always ends with the refreshed character
// list unless the reuse gate refused the request.
func (l *GameClientLink) handleRequestCharacterDelete(ctx context.Context, cs *connState, req clientpackets.RequestCharacterDelete) error {
	client, session := cs.client, cs.client.Session
	// The character-select reuse gate answers a refused delete
	// with the deletion-failed reply; nothing else runs.
	if !client.performFloodProtected(floodProtectorCharacterSelect, l.playerConfig().CharacterSelectDelay, time.Now()) {
		session.SendFrame(serverpackets.FrameCharDeleteFail(serverpackets.CharDeleteFailReasonDeletionFailed))
		return nil
	}
	c, ok := slotCharacter(cs.chars, req.Slot)
	if !ok {
		// An unknown slot sends no failure reply — only the
		// refreshed character list every delete attempt ends with.
		cs.chars = l.sendCharSelectInfo(ctx, client, highlightFirst)
		return nil
	}
	// A clan's members and leader may not be deleted. The roster
	// held in memory is the stored one plus every change since,
	// fresher than the character list read above.
	if cl, member := l.clanService().Table().MemberClan(c.ID); member {
		reason := serverpackets.CharDeleteFailReasonClanMemberMayNotDelete
		if cl.IsLeader(c.ID) {
			reason = serverpackets.CharDeleteFailReasonClanLeaderMayNotDelete
		}
		session.SendFrame(serverpackets.FrameCharDeleteFail(reason))
	} else if l.roster.PurgesOnDelete() && l.awaitPersistence(cs.conn) != nil {
		// An immediate purge deletes the character's rows, and its
		// pets rows, inline. A save still queued, such as the pets
		// row of a pet returned just before, would write its row back
		// after them, so the purge waits for every lane first: a
		// returned pet's row is on its collar's lane, which nothing
		// the character's restart waited on. A wait that gave up
		// fails the delete rather than purge under those saves.
		session.SendFrame(serverpackets.FrameCharDeleteFail(serverpackets.CharDeleteFailReasonDeletionFailed))
	} else if err := l.roster.MarkForDeletion(ctx, c.ID); errors.Is(err, manager.ErrPurgePostponed) {
		// A write of the character's rows that keeps failing would land
		// after an immediate purge as well (settlePurge).
		session.SendFrame(serverpackets.FrameCharDeleteFail(serverpackets.CharDeleteFailReasonDeletionFailed))
	} else if err != nil {
		// A database fault, scheduling or purging alike, sends no
		// failure reply: the refreshed list below shows the character
		// still there.
		l.log.Error().Err(err).Msg("mark character for deletion")
	} else {
		session.SendFrame(serverpackets.FrameCharDeleteOk())
	}
	cs.chars = l.sendCharSelectInfo(ctx, client, highlightFirst)
	return nil
}

// handleCharacterRestore cancels the pending deletion of the character in
// the addressed slot and sends the refreshed character list.
func (l *GameClientLink) handleCharacterRestore(ctx context.Context, cs *connState, req clientpackets.CharacterRestore) error {
	client := cs.client
	// The character-select reuse gate refuses a restore silently,
	// leaving the client's character list untouched.
	if !client.performFloodProtected(floodProtectorCharacterSelect, l.playerConfig().CharacterSelectDelay, time.Now()) {
		return nil
	}
	if c, ok := slotCharacter(cs.chars, req.Slot); ok {
		if err := l.roster.Restore(ctx, c.ID); err != nil {
			l.log.Error().Err(err).Msg("restore character")
		}
	}
	cs.chars = l.sendCharSelectInfo(ctx, client, highlightFirst)
	return nil
}

// handleRequestPledgeCrest answers with the requested clan crest.
func (l *GameClientLink) handleRequestPledgeCrest(_ context.Context, cs *connState, req clientpackets.RequestPledgeCrest) error {
	cs.client.Session.SendFrame(l.framePledgeCrest(req))
	return nil
}

// handleRequestAllyCrest answers an in-world player with the requested
// alliance crest, when there is one.
func (l *GameClientLink) handleRequestAllyCrest(_ context.Context, cs *connState, req clientpackets.RequestAllyCrest) error {
	if cs.live == nil {
		return nil
	}
	if frame, ok := l.frameAllyCrest(req); ok {
		cs.client.Session.SendFrame(frame)
	}
	return nil
}

// handleRequestNewCharacter answers with the creatable class templates.
func (l *GameClientLink) handleRequestNewCharacter(_ context.Context, cs *connState, _ struct{}) error {
	frame, err := serverpackets.FrameNewCharacterSuccess(l.creationClass)
	if err != nil {
		l.log.Error().Err(err).Msg("build NewCharacterSuccess")
		return errDisconnect
	}
	cs.client.Session.SendFrame(frame)
	return nil
}

// creationClass resolves one creation-screen profession from the loaded
// class templates.
func (l *GameClientLink) creationClass(id int) (serverpackets.CreationClass, error) {
	tmpl, ok := l.templates.Get(id)
	if !ok {
		return serverpackets.CreationClass{}, fmt.Errorf("profession %d not loaded", id)
	}
	race, ok := player.ClassRace(tmpl.ID)
	if !ok {
		return serverpackets.CreationClass{}, fmt.Errorf("profession %d has no known race", tmpl.ID)
	}
	return serverpackets.CreationClass{
		Race: int32(race), ClassID: int32(tmpl.ID),
		STR: tmpl.STR, DEX: tmpl.DEX, CON: tmpl.CON, INT: tmpl.INT, WIT: tmpl.WIT, MEN: tmpl.MEN,
	}, nil
}

// handleRequestGameStart selects the character in the addressed slot and
// readies it for EnterWorld.
func (l *GameClientLink) handleRequestGameStart(ctx context.Context, cs *connState, req clientpackets.RequestGameStart) error {
	client := cs.client
	// The character-select reuse gate refuses a selection silently.
	if !client.performFloodProtected(floodProtectorCharacterSelect, l.playerConfig().CharacterSelectDelay, time.Now()) {
		return nil
	}
	c, ok := slotCharacter(cs.chars, req.Slot)
	// An unknown slot, a banned character (AccessLevel < 0) or one
	// pending deletion (#4766) aborts the selection silently; the
	// connection stays open.
	if !ok || c.AccessLevel < 0 || c.DeleteAt > 0 {
		return nil
	}
	switch l.selectCharacter(ctx, cs, req.Slot, c) {
	case selectionStopped:
		return errDisconnect
	case selectionFailed:
		// No packet of the protocol reports a failed selection, and a client
		// left without an answer stays waiting on it. The character list is
		// what returns a client to character select after a restart or a
		// delete, so it answers here too: the player is back at the list and
		// can retry. With the database down the list goes out empty.
		cs.chars = l.sendCharSelectInfo(ctx, client, highlightLastPlayed)
	}
	return nil
}

// handleEnterWorld spawns the selected character and moves the client in
// game.
func (l *GameClientLink) handleEnterWorld(ctx context.Context, cs *connState, _ struct{}) error {
	client := cs.client
	// Unreachable while the state gate admits EnterWorld only in
	// StateEntering, which character selection enters together with
	// entering; closed like any other failed entry if that changes.
	if cs.entering == nil {
		client.closeNow()
		return errDisconnect
	}
	// A failed entry leaves live attached and registered; Handle's
	// deferred detachLivePlayer is what releases it.
	cs.live, cs.entering = cs.entering, nil
	if !l.enterWorld(ctx, client, cs.live) {
		client.closeNow()
		return errDisconnect
	}
	client.SetState(StateInGame)
	return nil
}
