package server

import (
	"bytes"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"riichi-pro-trainer/api/astro"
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

// Birth data is personal: the zodiac routes write nothing to the log, on
// success or failure. Another route still logs, so the capture works.
func TestZodiacRoutesLogNothing(t *testing.T) {
	h := newTestServer(t)
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	get(t, h, "/api/zodiac/sun-sign?month=7&day=23", nil)
	get(t, h, "/api/zodiac/sun-sign?month=7&day=99", nil)
	post(t, h, `{"date":"1990-07-23","time":"14:05","utc_offset_minutes":540,"lat":35.6,"lon":139.7}`, nil)
	post(t, h, `{"date":"1990-07-23","time":"99:99","utc_offset_minutes":540}`, nil)
	if buf.Len() != 0 {
		t.Errorf("zodiac routes logged: %q", buf.String())
	}
	get(t, h, "/api/health", nil)
	if !strings.Contains(buf.String(), "/api/health") {
		t.Errorf("control route not logged: %q", buf.String())
	}
}

func post(t *testing.T, h http.Handler, body string, out any) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/zodiac/chart", strings.NewReader(body)))
	if out != nil && rec.Code == 200 {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	return rec
}

func TestChartEndpoint(t *testing.T) {
	h := newTestServer(t)
	z, err := content.LoadZodiac("../../data/zodiac/yaku-zodiac.json")
	if err != nil {
		t.Fatal(err)
	}
	// 2000-01-01 21:00 in Tokyo (UTC+9) is 12:00 UT, a case in the astro
	// tests: Moon 223.3238° (JPL Horizons), Ascendant 155.2842° (Swiss Ephemeris).
	var c chartResponse
	rec := post(t, h, `{"date":"2000-01-01","time":"21:00","utc_offset_minutes":540,"lat":35.69,"lon":139.69}`, &c)
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, cache %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if c.Sun.ID != "riichi" || c.Moon == nil || c.Rising == nil || c.MoonRange != nil || c.RisingUnavailable != "" {
		t.Fatalf("chart: %+v", c)
	}
	if want := z.ArcSign(223.3238).ID; c.Moon.Sign.ID != want || math.Abs(c.Moon.Longitude-223.3238) > 0.01 {
		t.Errorf("moon %s %.4f, want %s", c.Moon.Sign.ID, c.Moon.Longitude, want)
	}
	if want := z.ArcSign(155.2842).ID; c.Rising.Sign.ID != want || math.Abs(c.Rising.Longitude-155.2842) > 0.01 {
		t.Errorf("rising %s %.4f, want %s", c.Rising.Sign.ID, c.Rising.Longitude, want)
	}

	// The local date decides the sun sign: 1 Jan 03:00 in Tokyo is still 31 Dec in UT.
	c = chartResponse{}
	post(t, h, `{"date":"2000-01-01","time":"03:00","utc_offset_minutes":540}`, &c)
	if c.Sun.ID != "riichi" || c.RisingUnavailable != "no-place" || c.Rising != nil {
		t.Errorf("no place: %+v", c)
	}

	// No time: a moon range covering the whole local day, no rising sign.
	c = chartResponse{}
	post(t, h, `{"date":"2024-02-29","utc_offset_minutes":-300,"lat":40.7,"lon":-74}`, &c)
	if c.Sun.ID != "pinfu" || c.Moon != nil || c.RisingUnavailable != "no-time" || len(c.MoonRange) < 1 || len(c.MoonRange) > 3 {
		t.Fatalf("no time: %+v", c)
	}
	day := time.Date(2024, 2, 29, 0, 0, 0, 0, time.FixedZone("", -300*60))
	first, last := z.ArcSign(astro.MoonLongitude(day)), z.ArcSign(astro.MoonLongitude(day.AddDate(0, 0, 1)))
	if c.MoonRange[0].ID != first.ID || c.MoonRange[len(c.MoonRange)-1].ID != last.ID {
		t.Errorf("moon range %v, want %s..%s", c.MoonRange, first.ID, last.ID)
	}

	// Inside the Arctic Circle: sun and moon, no rising sign.
	c = chartResponse{}
	post(t, h, `{"date":"1995-06-21","time":"12:00","utc_offset_minutes":60,"lat":69.65,"lon":18.96}`, &c)
	if c.Moon == nil || c.Rising != nil || c.RisingUnavailable != "polar" {
		t.Errorf("polar: %+v", c)
	}

	for _, body := range []string{
		``, `{}`, `not json`,
		`{"date":"2001-02-29","utc_offset_minutes":0}`,
		`{"date":"2001-02-28","time":"24:00","utc_offset_minutes":0}`,
		`{"date":"2001-02-28","utc_offset_minutes":900}`,
		`{"date":"2001-02-28","time":"10:00","utc_offset_minutes":0,"lat":10}`,
		`{"date":"2001-02-28","time":"10:00","utc_offset_minutes":0,"lat":95,"lon":0}`,
		`{"date":"2001-02-28","utc_offset_minutes":0,"name":"Alice"}`,
		`{"date":"2001-02-28","utc_offset_minutes":0,"pad":"` + strings.Repeat("x", 2000) + `"}`,
	} {
		rec := post(t, h, body, nil)
		if rec.Code != 400 || strings.Contains(rec.Body.String(), "2001") || strings.Contains(rec.Body.String(), "Alice") {
			t.Errorf("%.60q: status %d, body %s", body, rec.Code, rec.Body.String())
		}
	}
}
