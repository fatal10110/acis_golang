// Package signstest wires a Seven Signs state for a test that does not look
// at what its period changes act on.
package signstest

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/sevensigns"
)

// Bystanders returns every collaborator a sevensigns.State requires, each
// doing nothing. A test replaces the ones it watches.
func Bystanders() sevensigns.Collaborators {
	return sevensigns.Collaborators{Festival: bystander{}, Online: bystander{}, Castles: bystander{}, Spawns: bystander{}}
}

type bystander struct{}

func (bystander) CompetitionBegun()                { /* no festival */ }
func (bystander) CompetitionEnded(then func())     { then() }
func (bystander) CycleBegun(_ int, then func())    { then() }
func (bystander) SaveStatus(context.Context) error { return nil }
func (bystander) GiveStrifeSkills(then func())     { then() }
func (bystander) RemoveStrifeSkills(then func())   { then() }
func (bystander) ExpelFromDungeons(then func())    { then() }
func (bystander) ResetCertificates()               { /* no castle */ }
func (bystander) ValidateTaxes(int)                { /* no castle */ }
func (bystander) SevenSignsChanged()               { /* no NPC group */ }
