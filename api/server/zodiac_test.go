package server

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"riichi-pro-trainer/api/content"
)

func TestSunSignEndpoint(t *testing.T) {
	h := newTestServer(t)
	var sign content.Sign
	if c := get(t, h, "/api/zodiac/sun-sign?month=2&day=29", &sign); c != 200 || sign.ID != "pinfu" || sign.Core == "" {
		t.Errorf("Feb 29: %d %q", c, sign.ID)
	}
	for _, q := range []string{"", "?month=2", "?month=2&day=30", "?month=a&day=1"} {
		if c := get(t, h, "/api/zodiac/sun-sign"+q, nil); c != 400 {
			t.Errorf("%q: status %d, want 400", q, c)
		}
	}
}

// A birth date is personal data: it must not reach the request log.
func TestSunSignDateNotLogged(t *testing.T) {
	h := newTestServer(t)
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	get(t, h, "/api/zodiac/sun-sign?month=7&day=23", nil)
	if got := buf.String(); !strings.Contains(got, "/api/zodiac/sun-sign") || strings.Contains(got, "month") || strings.Contains(got, "23 ") {
		t.Errorf("log line: %q", got)
	}
}
