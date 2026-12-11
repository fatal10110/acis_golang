package main

import (
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"

	"github.com/fatal10110/acis_golang/internal/gameserver/app"
)

// TestStopProcessExitCodes pins the exit status an admin stop asks the app
// for: 0 for a shutdown, app.RestartExitCode for a restart, so a supervisor
// restarting on that status restarts only the latter.
func TestStopProcessExitCodes(t *testing.T) {
	for _, tc := range []struct {
		restart bool
		want    int
	}{{false, 0}, {true, app.RestartExitCode}} {
		var shutdowner fx.Shutdowner
		fxApp := fxtest.New(t, fx.Populate(&shutdowner))
		fxApp.RequireStart()
		app.StopProcess(shutdowner, zerolog.Nop())(tc.restart)
		if got := (<-fxApp.Wait()).ExitCode; got != tc.want {
			t.Errorf("stop with restart=%v exits %d, want %d", tc.restart, got, tc.want)
		}
		fxApp.RequireStop()
	}
}
