package content

import (
	"fmt"
	"time"
)

// Sign is one yaku of the Yaku Zodiac wheel (data/zodiac/yaku-zodiac.json,
// specified in docs/ASTROLOGY.md). For entertainment only.
//
// Days is the length in a non-leap year. StartLongitude is the doc's
// approximate Sun longitude in degrees.
type Sign struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	StartMonth     int      `json:"start_month"`
	StartDay       int      `json:"start_day"`
	Days           int      `json:"days"`
	Tier           string   `json:"tier"`
	StartLongitude float64  `json:"start_longitude"`
	Keywords       []string `json:"keywords"`
	Core           string   `json:"core"`
	Shadow         string   `json:"shadow"`
}

// Zodiac is the loaded wheel, in calendar order from January 1.
type Zodiac struct{ Signs []Sign }

// LoadZodiac reads the wheel and checks that the signs cover a non-leap year
// with no gap or overlap, so SunSign has one answer for every date.
func LoadZodiac(path string) (*Zodiac, error) {
	var signs []Sign
	if err := decodeStrict(path, &signs); err != nil {
		return nil, err
	}
	// 2001 is a non-leap reference year.
	next := time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC)
	total := 0
	for _, s := range signs {
		if s.Days < 1 || s.StartMonth != int(next.Month()) || s.StartDay != next.Day() {
			return nil, fmt.Errorf("%s: sign %q must start on %s and last at least one day", path, s.ID, next.Format("Jan 2"))
		}
		next = next.AddDate(0, 0, s.Days)
		total += s.Days
	}
	if total != 365 {
		return nil, fmt.Errorf("%s: sign spans sum to %d days, want 365", path, total)
	}
	return &Zodiac{Signs: signs}, nil
}

// SunSign returns the sign for a calendar date; ok is false if the date does
// not exist. Boundaries are fixed by month and day, so February 29 falls in the
// sign that is running at the end of February (Pinfu).
func (z *Zodiac) SunSign(month, day int) (sign Sign, ok bool) {
	// Check the date in a leap year, so that February 29 is accepted.
	d := time.Date(2000, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if int(d.Month()) != month || d.Day() != day {
		return Sign{}, false
	}
	// The answer is the last sign that starts on or before the date.
	for _, s := range z.Signs {
		if s.StartMonth > month || (s.StartMonth == month && s.StartDay > day) {
			break
		}
		sign = s
	}
	return sign, true
}
