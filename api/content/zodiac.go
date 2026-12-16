package content

import (
	"fmt"
	"math"
	"time"

	"riichi-pro-trainer/api/astro"
)

// Sign is one yaku of the Yaku Zodiac wheel (data/zodiac/yaku-zodiac.json,
// specified in docs/ASTROLOGY.md). For entertainment only.
//
// Days is the length in a non-leap year. StartLongitude is where the sign's
// arc of the ecliptic begins: see BoundaryLongitude. Each arc ends where the
// next sign's begins, and Tenhou's arc ends at Riichi's.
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
	Example        *Example `json:"example,omitempty"`
}

// Example is a complete winning hand that shows a sign's yaku.
// content.TestZodiacExampleHands scores each one with the engine.
type Example struct {
	Groups []ExampleGroup `json:"groups"`
	Win    string         `json:"win"` // the winning tile
	Tsumo  bool           `json:"tsumo,omitempty"`
	// ShowWin marks yaku that depend on how the hand was won: the winning tile
	// is picked out.
	ShowWin bool   `json:"show_win,omitempty"`
	Note    string `json:"note,omitempty"`
}

// ExampleGroup is one set or pair. Key tiles are the ones the yaku needs; the
// rest are drawn greyed out.
type ExampleGroup struct {
	Tiles string `json:"tiles"`
	Meld  string `json:"meld,omitempty"` // chi, pon, minkan or ankan; "" is in hand
	Key   bool   `json:"key,omitempty"`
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
	// The arcs must run forward around the circle exactly once.
	arcs := 0.0
	for i, s := range signs {
		if s.StartLongitude < 0 || s.StartLongitude >= 360 {
			return nil, fmt.Errorf("%s: sign %q longitude %v is not in [0, 360)", path, s.ID, s.StartLongitude)
		}
		w := arcWidth(s.StartLongitude, signs[(i+1)%len(signs)].StartLongitude)
		if w == 0 || w > 30 {
			return nil, fmt.Errorf("%s: sign %q has an arc of %v degrees", path, s.ID, w)
		}
		arcs += w
	}
	if math.Abs(arcs-360) > 1e-6 {
		return nil, fmt.Errorf("%s: arcs cover %v degrees, want 360", path, arcs)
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

// BoundaryLongitude is the Sun's apparent ecliptic longitude at 12:00 UTC on a
// month and day of the non-leap reference year 2001, rounded down to 0.0001°
// (down, so that noon on the start date always falls inside the sign). It
// defines where each sign's arc starts (docs/ASTROLOGY.md section 2).
func BoundaryLongitude(month, day int) float64 {
	lon := astro.SunLongitude(time.Date(2001, time.Month(month), day, 12, 0, 0, 0, time.UTC))
	return astro.Norm(math.Floor(lon*1e4) / 1e4)
}

// arcWidth is how far it is from a forward to b, in [0, 360).
func arcWidth(a, b float64) float64 { return astro.Norm(b - a) }

// ArcSign returns the sign whose arc of the ecliptic holds a longitude (any
// angle; it is reduced to 0-360 first). A longitude exactly on a boundary
// belongs to the sign that starts there. This is the lookup for the moon and
// rising signs.
func (z *Zodiac) ArcSign(longitude float64) Sign {
	lon := astro.Norm(longitude)
	for i, s := range z.Signs {
		next := z.Signs[(i+1)%len(z.Signs)].StartLongitude
		if arcWidth(s.StartLongitude, lon) < arcWidth(s.StartLongitude, next) {
			return s
		}
	}
	panic("content: zodiac arcs do not cover the circle") // LoadZodiac rules this out
}
