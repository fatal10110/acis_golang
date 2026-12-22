package network

import (
	"testing"
	"time"
)

// TestNewSessionValidatorWaitsFiveSeconds pins the wait a production server
// gives the login server's answer.
func TestNewSessionValidatorWaitsFiveSeconds(t *testing.T) {
	t.Parallel()
	if got := NewSessionValidator().timeout; got != 5*time.Second {
		t.Fatalf("NewSessionValidator timeout = %v, want 5s", got)
	}
}
