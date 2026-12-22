package logging

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/config"
)

// TestConfigAppendValueNotBoolWarns: an .append value that is neither true
// nor false reads false and is reported with its key (#4705).
func TestConfigAppendValueNotBoolWarns(t *testing.T) {
	const key = "net.sf.l2j.commons.logging.handler.ChatLogHandler.append"
	props, err := config.ParseString(key + " = yes\n")
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	cfg, err := ConfigFromProperties(props.WithLogger(zerolog.New(&logged)))
	if err != nil {
		t.Fatal(err)
	}
	for sink, appending := range cfg.Append {
		if appending {
			t.Errorf("Append[%v] = true, want false", sink)
		}
	}
	want := `{"level":"warn","key":"` + key + `","value":"yes","msg":"config value is neither true nor false; reading it as false"}`
	if !strings.Contains(logged.String(), want) {
		t.Fatalf("logged %q, want it to hold %s", logged.String(), want)
	}
}
