package content

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"riichi-pro-trainer/api/astro"
)

func loadZodiac(t *testing.T) *Zodiac {
	t.Helper()
	z, err := LoadZodiac("../../data/zodiac/yaku-zodiac.json")
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func TestZodiacData(t *testing.T) {
	z := loadZodiac(t)
	if len(z.Signs) != 38 {
		t.Fatalf("%d signs, want 38", len(z.Signs))
	}
	seen := map[string]bool{}
	total := 0
	for i, s := range z.Signs {
		total += s.Days
		if s.ID == "" || seen[s.ID] {
			t.Errorf("sign %d: empty or duplicate id %q", i, s.ID)
		}
		seen[s.ID] = true
		if s.Name == "" || s.Tier == "" || len(s.Keywords) == 0 || s.Core == "" || s.Shadow == "" {
			t.Errorf("%s: missing text", s.ID)
		}
		if s.StartLongitude < 0 || s.StartLongitude >= 360 {
			t.Errorf("%s: longitude %v", s.ID, s.StartLongitude)
		}
	}
	if total != 365 {
		t.Errorf("spans sum to %d, want 365", total)
	}
}

// Every day of a year must fall inside exactly one sign's span, and SunSign
// must return that sign. The spans are worked out here from the start dates
// alone, independently of how SunSign searches.
func TestEveryDayHasOneSign(t *testing.T) {
	z := loadZodiac(t)
	for _, year := range []int{2024, 2025} { // leap, non-leap
		date := func(m, d int) time.Time { return time.Date(year, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
		count := map[string]int{}
		days := 0
		for day := date(1, 1); day.Year() == year; day = day.AddDate(0, 0, 1) {
			days++
			var in []string
			for i, s := range z.Signs {
				end := date(13, 1) // month 13 is January 1 of the next year
				if i+1 < len(z.Signs) {
					end = date(z.Signs[i+1].StartMonth, z.Signs[i+1].StartDay)
				}
				if !day.Before(date(s.StartMonth, s.StartDay)) && day.Before(end) {
					in = append(in, s.ID)
				}
			}
			if len(in) != 1 {
				t.Fatalf("%s is in %d signs %v", day.Format(time.DateOnly), len(in), in)
			}
			got, ok := z.SunSign(int(day.Month()), day.Day())
			if !ok || got.ID != in[0] {
				t.Fatalf("%s: SunSign = %q, %v; want %q", day.Format(time.DateOnly), got.ID, ok, in[0])
			}
			count[got.ID]++
		}
		leap := days - 365
		for _, s := range z.Signs {
			want := s.Days
			if s.ID == "pinfu" {
				want += leap
			}
			if count[s.ID] != want {
				t.Errorf("%d: %s covers %d days, want %d", year, s.ID, count[s.ID], want)
			}
		}
	}
}

func TestSunSignEdges(t *testing.T) {
	z := loadZodiac(t)
	for _, c := range []struct {
		month, day int
		want       string // "" means no such date
	}{
		{1, 1, "riichi"}, {1, 18, "riichi"}, {1, 19, "tanyao"},
		{2, 23, "menzen-tsumo"}, {2, 24, "pinfu"}, {2, 28, "pinfu"}, {2, 29, "pinfu"}, {3, 1, "pinfu"}, {3, 12, "ippatsu"},
		{12, 29, "suukantsu"}, {12, 31, "tenhou"},
		{2, 30, ""}, {4, 31, ""}, {0, 1, ""}, {13, 1, ""}, {1, 0, ""}, {1, 32, ""},
	} {
		s, ok := z.SunSign(c.month, c.day)
		if s.ID != c.want || ok != (c.want != "") {
			t.Errorf("SunSign(%d, %d) = %q, %v; want %q", c.month, c.day, s.ID, ok, c.want)
		}
	}
}

func TestLoadZodiacRejectsGaps(t *testing.T) {
	const sign = `"id":"x","name":"X","tier":"t","start_longitude":0,"keywords":["k"],"core":"c","shadow":"s"`
	for name, body := range map[string]string{
		"short year": `[{` + sign + `,"start_month":1,"start_day":1,"days":364}]`,
		"gap":        `[{` + sign + `,"start_month":1,"start_day":2,"days":365}]`,
		"empty":      `[]`,
	} {
		path := filepath.Join(t.TempDir(), "z.json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadZodiac(path); err == nil {
			t.Errorf("%s: loaded without error", name)
		}
	}
}

// The stored boundaries are the Sun formula's values (cmd/genzodiac writes them).
func TestZodiacLongitudesMatchSun(t *testing.T) {
	for _, s := range loadZodiac(t).Signs {
		if want := BoundaryLongitude(s.StartMonth, s.StartDay); s.StartLongitude != want {
			t.Errorf("%s: stored %v, Sun formula %v (run go run ./cmd/genzodiac)", s.ID, s.StartLongitude, want)
		}
	}
}

func TestArcSignBoundariesAndWraparound(t *testing.T) {
	z := loadZodiac(t)
	n := len(z.Signs)
	for i, s := range z.Signs {
		prev := z.Signs[(i+n-1)%n]
		if got := z.ArcSign(s.StartLongitude); got.ID != s.ID {
			t.Errorf("start of %s (%v) -> %s", s.ID, s.StartLongitude, got.ID)
		}
		if got := z.ArcSign(s.StartLongitude - 1e-7); got.ID != prev.ID {
			t.Errorf("just before %s -> %s, want %s", s.ID, got.ID, prev.ID)
		}
	}
	// Ippatsu's arc (about 352° to 6.9°) holds 0°; Tenhou's ends at Riichi's start.
	for _, c := range []struct {
		lon  float64
		want string
	}{
		{0, "ippatsu"}, {360, "ippatsu"}, {-0.0001, "ippatsu"}, {359.9999, "ippatsu"}, {720, "ippatsu"},
		{6.88, "ippatsu"}, {6.8851, "daisangen"}, {-360 + 6.8851, "daisangen"},
		{280, "tenhou"}, {281.1443, "tenhou"}, {281.1444, "riichi"}, {277.84, "suukantsu"},
	} {
		if got := z.ArcSign(c.lon); got.ID != c.want {
			t.Errorf("ArcSign(%v) = %s, want %s", c.lon, got.ID, c.want)
		}
	}
	// Sweep the circle: each step lands in exactly one arc, and the arc widths
	// seen add up to 360°.
	count := map[string]int{}
	for k := 0; k < 360000; k++ { // every 0.001°
		count[z.ArcSign(float64(k)/1e3).ID]++
	}
	if len(count) != n {
		t.Errorf("sweep hit %d signs, want %d", len(count), n)
	}
}

// The spec promises the sun sign by date and by longitude agree to within
// about a day. In 2001 (the reference year) they agree exactly at noon UTC.
// In other years the Gregorian calendar drifts against the Sun (leap days, and
// no leap day in 1900 or 2100), so a date's Sun sits at most this many days
// away from where it sat on the same date in 2001.
func TestSunSignDateAgreesWithLongitude(t *testing.T) {
	z := loadZodiac(t)
	const maxLagDays = 1.75 // measured: 1.50 (Jan 1904, after the skipped 1900 leap day)
	worst, worstDay := 0.0, ""
	for year := 1900; year <= 2100; year++ {
		for d := time.Date(year, 1, 1, 12, 0, 0, 0, time.UTC); d.Year() == year; d = d.AddDate(0, 0, 1) {
			if year == 2001 {
				byDate, _ := z.SunSign(int(d.Month()), d.Day())
				if bySun := z.ArcSign(astro.SunLongitude(d)); bySun.ID != byDate.ID {
					t.Fatalf("%s: date sign %s, Sun longitude sign %s", d.Format(time.DateOnly), byDate.ID, bySun.ID)
				}
			}
			if d.Month() == 2 && d.Day() == 29 {
				continue // no 2001 counterpart
			}
			ref := time.Date(2001, d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)
			gap := astro.SunLongitude(d) - astro.SunLongitude(ref)
			gap = astro.Norm(gap+180) - 180
			days := gap / 0.9856 // the Sun's mean motion in degrees per day
			if math.Abs(days) > math.Abs(worst) {
				worst, worstDay = days, d.Format(time.DateOnly)
			}
		}
	}
	t.Logf("largest calendar lag 1900-2100: %.2f days (%s)", worst, worstDay)
	if math.Abs(worst) > maxLagDays {
		t.Errorf("calendar lag %.2f days on %s, more than %v", worst, worstDay, maxLagDays)
	}
}
