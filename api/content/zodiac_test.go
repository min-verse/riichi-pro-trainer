package content

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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
