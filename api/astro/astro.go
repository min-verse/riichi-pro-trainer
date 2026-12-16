// Package astro computes the three positions the Yaku Zodiac needs
// (docs/ASTROLOGY.md): the Sun's and Moon's apparent geocentric ecliptic
// longitude and the Ascendant. All angles are in degrees, longitudes 0-360.
//
// The functions are pure: no state, no I/O, no logging. Birth data passed in
// never leaves the call.
//
// Sources: Jean Meeus, Astronomical Algorithms, 2nd ed. (1998), chapters 12
// (sidereal time), 22 (nutation and obliquity, low-accuracy form), 25 (Sun,
// low accuracy) and 47 (Moon); ΔT from Espenak & Meeus, "Polynomial
// expressions for Delta T" (NASA eclipse web site, 2006).
//
// Accuracy, measured by the tests against JPL Horizons and the Swiss
// Ephemeris: Sun about 0.01°, Moon about 0.01°, Ascendant about 0.01°
// (for an exact birth time; a birth time off by 4 minutes moves the
// Ascendant by about a degree).
package astro

import (
	"errors"
	"math"
	"time"
)

const deg = math.Pi / 180

// J2000 is the Julian Day of 2000 January 1, 12:00 TT.
const J2000 = 2451545.0

// JulianDay returns the Julian Day (UT) of an instant.
func JulianDay(t time.Time) float64 {
	return 2440587.5 + float64(t.Unix())/86400 + float64(t.Nanosecond())/86400e9
}

// DeltaT returns TT − UT in seconds for a Julian Day (UT), from the Espenak &
// Meeus polynomials. Between 1900 and 2050 it is within a few seconds, which
// moves the Moon by under 0.002°. Outside 1900-2150 it uses their long-term
// parabola, which is rougher but still far inside the wheel's needs.
func DeltaT(jd float64) float64 {
	y := 2000 + (jd-J2000)/365.25
	switch {
	case y >= 1900 && y < 1920:
		t := y - 1900
		return -2.79 + 1.494119*t - 0.0598939*t*t + 0.0061966*t*t*t - 0.000197*t*t*t*t
	case y >= 1920 && y < 1941:
		t := y - 1920
		return 21.20 + 0.84493*t - 0.076100*t*t + 0.0020936*t*t*t
	case y >= 1941 && y < 1961:
		t := y - 1950
		return 29.07 + 0.407*t - t*t/233 + t*t*t/2547
	case y >= 1961 && y < 1986:
		t := y - 1975
		return 45.45 + 1.067*t - t*t/260 - t*t*t/718
	case y >= 1986 && y < 2005:
		t := y - 2000
		return 63.86 + 0.3345*t - 0.060374*t*t + 0.0017275*t*t*t + 0.000651814*t*t*t*t + 0.00002373599*t*t*t*t*t
	case y >= 2005 && y < 2050:
		t := y - 2000
		return 62.92 + 0.32217*t + 0.005589*t*t
	case y >= 2050 && y < 2150:
		u := (y - 1820) / 100
		return -20 + 32*u*u - 0.5628*(2150-y)
	default:
		u := (y - 1820) / 100
		return -20 + 32*u*u
	}
}

// centuries returns Julian centuries of TT since J2000 for an instant (UT).
func centuries(t time.Time) float64 {
	jd := JulianDay(t)
	return (jd + DeltaT(jd)/86400 - J2000) / 36525
}

// Norm returns an angle reduced to [0, 360).
func Norm(a float64) float64 {
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	if a == 360 { // -tiny + 360 rounds up to 360
		a = 0
	}
	return a
}

func sin(a float64) float64 { return math.Sin(a * deg) }
func cos(a float64) float64 { return math.Cos(a * deg) }

// Nutation returns the nutation in longitude and in obliquity, in degrees, for
// T in Julian centuries TT (Meeus ch. 22, low-accuracy form, about 0.5").
func Nutation(T float64) (dPsi, dEps float64) {
	om := 125.04452 - 1934.136261*T
	l := 280.4665 + 36000.7698*T   // Sun's mean longitude
	lm := 218.3165 + 481267.8813*T // Moon's mean longitude
	dPsi = -17.20*sin(om) - 1.32*sin(2*l) - 0.23*sin(2*lm) + 0.21*sin(2*om)
	dEps = 9.20*cos(om) + 0.57*cos(2*l) + 0.10*cos(2*lm) - 0.09*cos(2*om)
	return dPsi / 3600, dEps / 3600
}

// MeanObliquity returns the mean obliquity of the ecliptic (Meeus 22.2).
func MeanObliquity(T float64) float64 {
	return 23 + 26.0/60 + (21.448-46.8150*T-0.00059*T*T+0.001813*T*T*T)/3600
}

// TrueObliquity is the mean obliquity plus nutation in obliquity.
func TrueObliquity(T float64) float64 {
	_, dEps := Nutation(T)
	return MeanObliquity(T) + dEps
}

// sunTrue returns the Sun's true geometric longitude (Meeus ch. 25), not
// reduced to 0-360.
func sunTrue(T float64) float64 {
	l0 := 280.46646 + 36000.76983*T + 0.0003032*T*T
	m := 357.52911 + 35999.05029*T - 0.0001537*T*T
	c := (1.914602-0.004817*T-0.000014*T*T)*sin(m) + (0.019993-0.000101*T)*sin(2*m) + 0.000289*sin(3*m)
	return l0 + c
}

// sunApparentT is Meeus 25: true longitude corrected for nutation and
// aberration (-0.00569 - 0.00478 sin Ω).
func sunApparentT(T float64) float64 {
	om := 125.04 - 1934.136*T
	return Norm(sunTrue(T) - 0.00569 - 0.00478*sin(om))
}

// SunLongitude returns the Sun's apparent geocentric ecliptic longitude.
func SunLongitude(t time.Time) float64 { return sunApparentT(centuries(t)) }

// moonTerm is one row of Meeus Table 47.A (longitude column only): the
// multiples of D, M, M', F and the coefficient in millionths of a degree.
type moonTerm struct{ d, m, mp, f, l float64 }

// Meeus Table 47.A, every row with a non-zero longitude coefficient. The
// latitude and distance series are left out: the wheel needs longitude only.
var moonTerms = []moonTerm{
	{0, 0, 1, 0, 6288774}, {2, 0, -1, 0, 1274027}, {2, 0, 0, 0, 658314}, {0, 0, 2, 0, 213618},
	{0, 1, 0, 0, -185116}, {0, 0, 0, 2, -114332}, {2, 0, -2, 0, 58793}, {2, -1, -1, 0, 57066},
	{2, 0, 1, 0, 53322}, {2, -1, 0, 0, 45758}, {0, 1, -1, 0, -40923}, {1, 0, 0, 0, -34720},
	{0, 1, 1, 0, -30383}, {2, 0, 0, -2, 15327}, {0, 0, 1, 2, -12528}, {0, 0, 1, -2, 10980},
	{4, 0, -1, 0, 10675}, {0, 0, 3, 0, 10034}, {4, 0, -2, 0, 8548}, {2, 1, -1, 0, -7888},
	{2, 1, 0, 0, -6766}, {1, 0, -1, 0, -5163}, {1, 1, 0, 0, 4987}, {2, -1, 1, 0, 4036},
	{2, 0, 2, 0, 3994}, {4, 0, 0, 0, 3861}, {2, 0, -3, 0, 3665}, {0, 1, -2, 0, -2689},
	{2, 0, -1, 2, -2602}, {2, -1, -2, 0, 2390}, {1, 0, 1, 0, -2348}, {2, -2, 0, 0, 2236},
	{0, 1, 2, 0, -2120}, {0, 2, 0, 0, -2069}, {2, -2, -1, 0, 2048}, {2, 0, 1, -2, -1773},
	{2, 0, 0, 2, -1595}, {4, -1, -1, 0, 1215}, {0, 0, 2, 2, -1110}, {3, 0, -1, 0, -892},
	{2, 1, 1, 0, -810}, {4, -1, -2, 0, 759}, {0, 2, -1, 0, -713}, {2, 2, -1, 0, -700},
	{2, 1, -2, 0, 691}, {2, -1, 0, -2, 596}, {4, 0, 1, 0, 549}, {0, 0, 4, 0, 537},
	{4, -1, 0, 0, 520}, {1, 0, -2, 0, -487}, {2, 1, 0, -2, -399}, {0, 0, 2, -2, -381},
	{1, 1, 1, 0, 351}, {3, 0, -2, 0, -340}, {4, 0, -3, 0, 330}, {2, -1, 2, 0, 327},
	{0, 2, 1, 0, -323}, {1, 1, -1, 0, 299}, {2, 0, 3, 0, 294},
}

// moonArgs holds the fundamental arguments of Meeus 47.1-47.6.
type moonArgs struct{ lp, d, m, mp, f, e, sumL float64 }

func moonCompute(T float64) moonArgs {
	T2, T3, T4 := T*T, T*T*T, T*T*T*T
	a := moonArgs{
		lp: 218.3164477 + 481267.88123421*T - 0.0015786*T2 + T3/538841 - T4/65194000,
		d:  297.8501921 + 445267.1114034*T - 0.0018819*T2 + T3/545868 - T4/113065000,
		m:  357.5291092 + 35999.0502909*T - 0.0001536*T2 + T3/24490000,
		mp: 134.9633964 + 477198.8675055*T + 0.0087414*T2 + T3/69699 - T4/14712000,
		f:  93.2720950 + 483202.0175233*T - 0.0036539*T2 - T3/3526000 + T4/863310000,
		e:  1 - 0.002516*T - 0.0000074*T2,
	}
	for _, t := range moonTerms {
		c := t.l
		switch math.Abs(t.m) { // terms with the Sun's anomaly shrink with Earth's eccentricity
		case 1:
			c *= a.e
		case 2:
			c *= a.e * a.e
		}
		a.sumL += c * sin(t.d*a.d+t.m*a.m+t.mp*a.mp+t.f*a.f)
	}
	a1 := 119.75 + 131.849*T   // Venus
	a2 := 53.09 + 479264.290*T // Jupiter
	a.sumL += 3958*sin(a1) + 1962*sin(a.lp-a.f) + 318*sin(a2)
	return a
}

// moonApparentT is the Moon's geometric longitude plus nutation in longitude.
func moonApparentT(T float64) float64 {
	dPsi, _ := Nutation(T)
	a := moonCompute(T)
	return Norm(a.lp + a.sumL/1e6 + dPsi)
}

// MoonLongitude returns the Moon's apparent geocentric ecliptic longitude.
func MoonLongitude(t time.Time) float64 { return moonApparentT(centuries(t)) }

// GreenwichSiderealTime returns the mean sidereal time at Greenwich (Meeus
// 12.4) for a Julian Day (UT), in degrees.
func GreenwichSiderealTime(jd float64) float64 {
	T := (jd - J2000) / 36525
	return Norm(280.46061837 + 360.98564736629*(jd-J2000) + 0.000387933*T*T - T*T*T/38710000)
}

// RAMC returns the right ascension of the midheaven (local apparent sidereal
// time) in degrees for an instant and an east longitude.
func RAMC(t time.Time, eastLon float64) float64 {
	T := centuries(t)
	dPsi, _ := Nutation(T)
	// The equation of the equinoxes (Δψ cos ε) turns mean into apparent time.
	return Norm(GreenwichSiderealTime(JulianDay(t)) + dPsi*cos(TrueObliquity(T)) + eastLon)
}

// ErrPolar means the place is inside a polar circle, where the Ascendant can
// jump or stand still and the formula is not meaningful.
var ErrPolar = errors.New("astro: no rising sign inside the polar circles")

// ErrPlace means the latitude or longitude is out of range.
var ErrPlace = errors.New("astro: latitude must be -90..90 and longitude -180..180")

// Ascendant returns the ecliptic longitude rising on the eastern horizon at an
// instant, for a place given in degrees (north latitude, east longitude), with
// the formula in docs/ASTROLOGY.md section 5:
//
//	ASC = atan2(cos RAMC, -(sin RAMC cos ε + tan φ sin ε))
//
// It returns ErrPolar when |latitude| exceeds 90° - ε (about 66.56°).
func Ascendant(t time.Time, lat, eastLon float64) (float64, error) {
	if math.IsNaN(lat) || math.IsNaN(eastLon) || math.Abs(lat) > 90 || math.Abs(eastLon) > 180 {
		return 0, ErrPlace
	}
	eps := TrueObliquity(centuries(t))
	if math.Abs(lat) > 90-eps {
		return 0, ErrPolar
	}
	r := RAMC(t, eastLon)
	y := cos(r)
	x := -(sin(r)*cos(eps) + math.Tan(lat*deg)*sin(eps))
	return Norm(math.Atan2(y, x) / deg), nil
}
