package botswarm

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/botclient"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// TestBotSwarmPlaysThroughLoginAndGameServer runs a few bots over real
// sockets: login-server handshake with account auto-creation, game-server
// crypt, character creation (or selection of an existing one), EnterWorld,
// then the full behavior cycle against a visible monster.
func TestBotSwarmPlaysThroughLoginAndGameServer(t *testing.T) {
	spawn := location.Location{X: 10, Y: 20, Z: gameservertest.SpawnZ}
	// In sight but never in reach, however long the run takes: an attack
	// that lands, or a hit taken, leaves the bot in attack stance, where the
	// server rightly refuses its logout. The wall between them, farther from
	// the monster than any attack reaches, stops every walk across it.
	geo := walledGeo{FlatGeo: gameservertest.FlatGeo{Z: spawn.Z}, x: spawn.X + 500}
	srv := gameservertest.Boot(t, gameservertest.WithProductionTickers(), gameservertest.WithGeo(geo))
	// swarm0 already has a character and selects it; the others create one.
	srv.SeedCharacterFor(t, "swarm0", "Swarm0", 1, 0)
	monster := location.Location{X: spawn.X + 1000, Y: spawn.Y, Z: spawn.Z}
	srv.SpawnMovingHostileNPCTemplateAtGeo(t, gameservertest.MovingHostileTemplate("Monster"), monster, monster, geo)

	cfg := botclient.DefaultConfig()
	cfg.LoginAddr = srv.StartLoginClients(t)
	cfg.GameAddr = srv.Addr()
	cfg.Bots = 3
	cfg.Prefix = "swarm"
	cfg.Rate = 0
	cfg.Duration = 0
	cfg.Actions = 2 * len(botclient.DefaultBehaviors)
	cfg.ActionInterval = 0 // back to back: the run is bounded by the action budget

	report, err := botclient.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if report.Started != 3 || report.Entered != 3 || len(report.Errors) != 0 || report.Disconnects != 0 || report.Aborted != 0 {
		t.Fatalf("report = %+v", report)
	}
	for name, l := range map[string]botclient.Latency{"connect": report.Connect, "login": report.Login, "enter world": report.EnterWorld} {
		if l.Count != 3 || l.P50ms <= 0 || l.P99ms < l.P50ms {
			t.Errorf("%s latency = %+v", name, l)
		}
	}
	if report.PacketsSent == 0 || report.PacketsReceived == 0 || report.PacketsRecvPerSec <= 0 {
		t.Errorf("packets sent %d, received %d (%.1f/s)", report.PacketsSent, report.PacketsReceived, report.PacketsRecvPerSec)
	}
	for _, b := range []botclient.Behavior{botclient.BehaviorMove, botclient.BehaviorValidate, botclient.BehaviorChat, botclient.BehaviorIdle} {
		if report.Actions[string(b)] != 6 {
			t.Errorf("%s actions = %d, want 6 (actions %v)", b, report.Actions[string(b)], report.Actions)
		}
	}
	if report.Actions[string(botclient.BehaviorAttack)] == 0 {
		t.Errorf("no bot attacked the monster in sight (actions %v)", report.Actions)
	}
	if report.Actions["logout"] != 3 || report.Actions["logout_refused"] != 0 || report.Actions["logout_timeout"] != 0 {
		t.Errorf("logouts: want 3 answered with LeaveWorld (actions %v)", report.Actions)
	}

	var accounts, created int
	if err := srv.DB.QueryRow("SELECT COUNT(*) FROM accounts WHERE login IN ('swarm0', 'swarm1', 'swarm2')").Scan(&accounts); err != nil {
		t.Fatal(err)
	}
	if err := srv.DB.QueryRow("SELECT COUNT(*) FROM characters WHERE account_name = char_name AND char_name IN ('swarm1', 'swarm2')").Scan(&created); err != nil {
		t.Fatal(err)
	}
	if accounts != 3 || created != 2 {
		t.Fatalf("auto-created accounts = %d (want 3), created characters = %d (want 2)", accounts, created)
	}
	var online int
	if err := srv.DB.QueryRow("SELECT COUNT(*) FROM characters WHERE account_name IN ('swarm0', 'swarm1', 'swarm2') AND online <> 0").Scan(&online); err != nil {
		t.Fatal(err)
	}
	if online != 0 {
		t.Errorf("%d swarm characters still online after logout", online)
	}
}

// walledGeo is a flat floor cut in two by a wall at x that no walk crosses.
type walledGeo struct {
	gameservertest.FlatGeo
	x int
}

func (g walledGeo) CanMove(ox, _, _, tx, _, _ int) bool { return (ox < g.x) == (tx < g.x) }

func (g walledGeo) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	if g.CanMove(ox, oy, oz, tx, ty, tz) {
		return location.Location{X: tx, Y: ty, Z: tz}
	}
	return location.Location{X: ox, Y: oy, Z: oz}
}
