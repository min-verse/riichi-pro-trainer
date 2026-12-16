package astro

import (
	"errors"
	"math"
	"testing"
	"time"
)

// diff is the shortest angular distance between two longitudes.
func diff(a, b float64) float64 {
	d := math.Abs(Norm(a) - Norm(b))
	return math.Min(d, 360-d)
}

func utc(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t
}

// Worked examples printed in Meeus, Astronomical Algorithms, 2nd ed. These
// check the formulas term by term, independently of the time scale.
func TestMeeusExamples(t *testing.T) {
	near := func(name string, got, want, tol float64) {
		t.Helper()
		if math.Abs(got-want) > tol {
			t.Errorf("%s = %.7f, want %.7f (±%g)", name, got, want, tol)
		}
	}
	// Example 47.a: 1992 April 12, 0h TD (JDE 2448724.5).
	T := (2448724.5 - J2000) / 36525
	a := moonCompute(T)
	near("47.a L'", Norm(a.lp), 134.290182, 1e-6)
	near("47.a D", Norm(a.d), 113.842304, 1e-6)
	near("47.a M", Norm(a.m), 97.643514, 1e-6)
	near("47.a M'", Norm(a.mp), 5.150833, 1e-6)
	near("47.a F", Norm(a.f), 219.889721, 1e-6)
	near("47.a E", a.e, 1.000194, 1e-6)
	near("47.a Σl", a.sumL, -1127527, 2) // checks every row of Table 47.A at once
	near("47.a λ", Norm(a.lp+a.sumL/1e6), 133.162655, 2e-6)
	// The book's apparent λ (133.167265) uses the full nutation series; the
	// low-accuracy nutation here is within 0.5".
	near("47.a apparent λ", moonApparentT(T), 133.167265, 0.5/3600)

	// Example 25.a: 1992 October 13, 0h TD (JDE 2448908.5).
	T = (2448908.5 - J2000) / 36525
	near("25.a ☉", Norm(sunTrue(T)), 199.90988, 1e-5)
	near("25.a λ", sunApparentT(T), 199.90895, 1e-5)

	// Example 22.a: 1987 April 10, 0h TD: Δψ = -3.788", Δε = +9.443",
	// ε0 = 23°26'27.407". The low-accuracy nutation is good to 0.5".
	T = (2446895.5 - J2000) / 36525
	dPsi, dEps := Nutation(T)
	near("22.a Δψ", dPsi*3600, -3.788, 0.5)
	near("22.a Δε", dEps*3600, 9.443, 0.1)
	near("22.a ε0", MeanObliquity(T), 23+26.0/60+27.407/3600, 0.001/3600)

	// Examples 12.a and 12.b: mean sidereal time at Greenwich on 1987 April 10,
	// 0h UT = 13h10m46.3668s, and at 19h21m00s UT = 8h34m57.0896s.
	hms := func(h, m, s float64) float64 { return (h + m/60 + s/3600) * 15 }
	near("12.a θ0", GreenwichSiderealTime(2446895.5), hms(13, 10, 46.3668), 1e-6)
	near("12.b θ0", GreenwichSiderealTime(JulianDay(utc("1987-04-10 19:21"))), hms(8, 34, 57.0896), 1e-6)
}

// Moon and Sun: apparent geocentric ecliptic longitude of date from JPL
// Horizons (https://ssd.jpl.nasa.gov/horizons/, API, observer table, target
// 301 Moon and 10 Sun, center 500@399 geocentric, quantity 31 "ObsEcLon",
// TIME_TYPE UT; queried 2026-12-16). Horizons uses the DE440/441 ephemeris.
var horizons = []struct {
	at        string // UT
	moon, sun float64
}{
	{"1950-06-15 03:30", 77.7067872, 83.4714021},
	{"1969-07-20 20:17", 187.8737533, 117.9107303},
	{"1987-04-10 19:21", 160.3452189, 20.3916215},
	{"2000-01-01 12:00", 223.3237860, 280.3689092},
	{"2010-12-21 08:17", 89.3798377, 269.3485898},
	{"2024-02-29 22:45", 219.8496468, 340.8372056},
	{"2049-11-03 06:00", 318.7799771, 221.2575348},
}

func TestMoonAgainstHorizons(t *testing.T) {
	// The spec asks for 0.3°; the full longitude table does much better.
	for _, c := range horizons {
		if got := MoonLongitude(utc(c.at)); diff(got, c.moon) > 0.01 {
			t.Errorf("Moon %s = %.4f, Horizons %.4f (off %.4f°)", c.at, got, c.moon, diff(got, c.moon))
		}
	}
}

func TestSunAgainstHorizons(t *testing.T) {
	for _, c := range horizons {
		if got := SunLongitude(utc(c.at)); diff(got, c.sun) > 0.01 {
			t.Errorf("Sun %s = %.4f, Horizons %.4f (off %.4f°)", c.at, got, c.sun, diff(got, c.sun))
		}
	}
}

// Ascendant and ARMC from the Swiss Ephemeris (Astrodienst), version 3.01.01,
// through Astrodienst's online test page https://www.astro.com/swisseph/swetest.htm
// (swetest -b<date> -ut<time> -house<lon>,<lat>,P -eswe; queried 2026-12-16).
// It is the library behind astro.com charts, so it also fixes the quadrant
// convention: the Ascendant is the eastern, rising point.
var swetest = []struct {
	place     string
	at        string // UT
	lon, lat  float64
	asc, armc float64
}{
	{"Tokyo", "2000-01-01 12:00", 139.69, 35.69, 155.2841976, 60.1470724},
	{"London", "1985-06-15 06:30", -0.1278, 51.5074, 117.2074166, 0.8592702},
	{"New York", "1976-07-04 16:00", -74.006, 40.7128, 179.0330373, 88.7818275},
	{"Sydney", "1999-12-25 00:00", 151.2093, -33.8688, 338.3495541, 244.2740387},
	{"Reykjavik", "2010-03-21 18:45", -21.9426, 64.1466, 173.3796121, 78.4853371},
	{"Quito", "2020-10-10 03:10", -78.4678, -0.1807, 79.0949537, 348.2176958},
	{"Cape Town", "2024-02-29 14:20", 18.4241, -33.9249, 104.7792254, 32.3174224},
}

func TestAscendantAgainstSwissEphemeris(t *testing.T) {
	for _, c := range swetest {
		if got := RAMC(utc(c.at), c.lon); diff(got, c.armc) > 0.001 {
			t.Errorf("%s ARMC = %.5f, want %.5f", c.place, got, c.armc)
		}
		got, err := Ascendant(utc(c.at), c.lat, c.lon)
		if err != nil || diff(got, c.asc) > 0.01 {
			t.Errorf("%s Asc = %.5f (%v), want %.5f", c.place, got, err, c.asc)
		}
	}
}

// Swiss Ephemeris at 2000-01-01 12:00 UT (TT JD 2451545.000739): mean
// obliquity 23°26'21.4060", true 23°26'15.6362", nutation Δψ -13.9315",
// Δε -5.7698" (same swetest query as above).
func TestObliquityAgainstSwissEphemeris(t *testing.T) {
	T := centuries(utc("2000-01-01 12:00"))
	dPsi, dEps := Nutation(T)
	for _, c := range []struct {
		name            string
		got, want, tolS float64
	}{
		// Meeus uses the IAU 1976 constant (84381.448"), the Swiss Ephemeris
		// IAU 2006 (84381.406"): they differ by 0.042" at J2000.
		{"mean ε", MeanObliquity(T), 23 + 26.0/60 + 21.4060/3600, 0.05},
		{"true ε", TrueObliquity(T), 23 + 26.0/60 + 15.6362/3600, 0.5},
		{"Δψ", dPsi, -13.9315 / 3600, 0.5},
		{"Δε", dEps, -5.7698 / 3600, 0.5},
	} {
		if math.Abs(c.got-c.want)*3600 > c.tolS {
			t.Errorf("%s off by %.3f\"", c.name, (c.got-c.want)*3600)
		}
	}
}

// The Ascendant rises: it moves forward through the wheel, about one full turn
// per sidereal day, and is never on the western horizon. A wrong atan2 quadrant
// would give the Descendant (180° away) and fail the swetest cases; this checks
// the direction over one sidereal day at several latitudes, both hemispheres.
// (Over a 24 h solar day the extra 4 minutes can add tens of degrees near the
// polar circles, where the Ascendant sweeps fast.)
func TestAscendantMovesForward(t *testing.T) {
	start := utc("2026-06-21 00:00")
	const sidereal = 86164.0905 // seconds
	for _, lat := range []float64{-66, -45, -10, 0, 23.4, 51.5, 66} {
		prev, _ := Ascendant(start, lat, 0)
		total := 0.0
		for s := 10.0; s < sidereal+10; s += 10 {
			a, err := Ascendant(start.Add(time.Duration(min(s, sidereal)*float64(time.Second))), lat, 0)
			if err != nil {
				t.Fatal(err)
			}
			step := Norm(a - prev)
			if step > 180 {
				t.Fatalf("lat %v: Ascendant moved backwards at %.0f s (%.3f -> %.3f)", lat, s, prev, a)
			}
			total += step
			prev = a
		}
		if math.Abs(total-360) > 0.1 {
			t.Errorf("lat %v: Ascendant moved %.3f° in a sidereal day, want 360°", lat, total)
		}
	}
}

func TestAscendantPlaceLimits(t *testing.T) {
	at := utc("2000-01-01 12:00")
	for _, c := range []struct {
		lat, lon float64
		want     error
	}{
		{66.5, 0, nil}, {-66.5, 0, nil}, {66.6, 0, ErrPolar}, {-70, 25, ErrPolar}, {78.2, 15.6, ErrPolar},
		{90, 0, ErrPolar}, {-90, 0, ErrPolar},
		{91, 0, ErrPlace}, {0, 181, ErrPlace}, {math.NaN(), 0, ErrPlace}, {0, 180, nil}, {0, -180, nil},
	} {
		a, err := Ascendant(at, c.lat, c.lon)
		if !errors.Is(err, c.want) {
			t.Errorf("Ascendant(lat %v, lon %v) error = %v, want %v", c.lat, c.lon, err, c.want)
		}
		if err == nil && (a < 0 || a >= 360) {
			t.Errorf("Ascendant(lat %v) = %v, not in [0, 360)", c.lat, a)
		}
	}
	// Longitudes 180 and -180 are the same meridian.
	e, _ := Ascendant(at, 10, 180)
	w, _ := Ascendant(at, 10, -180)
	if diff(e, w) > 1e-9 {
		t.Errorf("lon ±180 differ: %v vs %v", e, w)
	}
}

func TestNorm(t *testing.T) {
	for in, want := range map[float64]float64{0: 0, 360: 0, 720.5: 0.5, -0.5: 359.5, -360: 0, -1e-15: 0, 359.999: 359.999} {
		if got := Norm(in); math.Abs(got-want) > 1e-9 || got >= 360 || got < 0 {
			t.Errorf("Norm(%v) = %v, want %v", in, got, want)
		}
	}
}

// ΔT spot values from the published tables (Espenak & Meeus; IERS): about
// 29.1 s in 1950, 56.9 s in 1990, 63.8 s in 2000, 69.2 s in 2024. The
// polynomials are smooth fits, so a few seconds of error is expected.
func TestDeltaT(t *testing.T) {
	for year, want := range map[int]float64{1950: 29.1, 1990: 56.9, 2000: 63.8, 2024: 69.2} {
		jd := JulianDay(time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC))
		if got := DeltaT(jd); math.Abs(got-want) > 5 {
			t.Errorf("ΔT(%d) = %.1f s, want about %.1f s", year, got, want)
		}
	}
}
