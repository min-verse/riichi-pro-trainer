package engine

import (
	"fmt"
	"strings"
)

// Parsed is the result of reading a compact tile string.
type Parsed struct {
	// Tiles in input order. A red five ("0") is stored as a normal five.
	Tiles []Tile
	// RedFives lists the fives that were written as "0". WRC has no red
	// fives (RULES.md section 1), but the content schema allows the notation,
	// so the parser reports them and lets the ruleset decide.
	RedFives []Tile
}

// Parse reads compact notation such as "123m456p789s1122z": digits followed
// by their suit letter (m = characters, p = circles, s = bamboo, z = honors
// 1-7 = E S W N White Green Red). "0" is a red five in m/p/s. Spaces are
// ignored, so "123m 456p" also works. More than four copies is an error.
func Parse(s string) (Parsed, error) {
	var p Parsed
	var pending []int // digits waiting for their suit letter
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == ' ':
			continue
		case ch >= '0' && ch <= '9':
			pending = append(pending, int(ch-'0'))
		case ch == 'm' || ch == 'p' || ch == 's' || ch == 'z':
			if len(pending) == 0 {
				return Parsed{}, fmt.Errorf("position %d: suit %q with no digits before it", i, ch)
			}
			suit := Suit(strings.IndexByte("mpsz", ch))
			for _, n := range pending {
				red := n == 0
				if red {
					if suit == Honor {
						return Parsed{}, fmt.Errorf("position %d: 0 (red five) is not valid for honors", i)
					}
					n = 5
				}
				t, err := NewTile(suit, n)
				if err != nil {
					return Parsed{}, fmt.Errorf("position %d: %w", i, err)
				}
				p.Tiles = append(p.Tiles, t)
				if red {
					p.RedFives = append(p.RedFives, t)
				}
			}
			pending = pending[:0]
		default:
			return Parsed{}, fmt.Errorf("position %d: unexpected character %q", i, ch)
		}
	}
	if len(pending) > 0 {
		return Parsed{}, fmt.Errorf("digits %v at end of %q have no suit letter", pending, s)
	}
	if len(p.Tiles) == 0 {
		return Parsed{}, fmt.Errorf("no tiles in %q", s)
	}
	if _, err := CountsOf(p.Tiles); err != nil {
		return Parsed{}, err
	}
	return p, nil
}

// ParseCounts parses a string and returns its counts. It rejects red fives,
// since the default ruleset (wrc-2025) has none.
func ParseCounts(s string) (Counts, error) {
	p, err := Parse(s)
	if err != nil {
		return Counts{}, err
	}
	if len(p.RedFives) > 0 {
		return Counts{}, fmt.Errorf("red fives %v not allowed in wrc-2025", p.RedFives)
	}
	return CountsOf(p.Tiles)
}

// MustParse is ParseCounts for tests and fixed tables; it panics on error.
func MustParse(s string) Counts {
	c, err := ParseCounts(s)
	if err != nil {
		panic(err)
	}
	return c
}

// FormatTiles writes tiles in canonical compact notation: sorted, grouped by
// suit in m, p, s, z order, e.g. "123m456p789s1122z".
func FormatTiles(tiles []Tile) string {
	c, err := CountsOf(tiles)
	if err != nil {
		// Still format something readable for error messages.
		return fmt.Sprint(tiles)
	}
	return c.String()
}

// String formats counts in canonical compact notation.
func (c Counts) String() string {
	// Go note: strings.Builder appends efficiently without re-allocating a
	// new string each time.
	var b strings.Builder
	for suit := Man; suit <= Honor; suit++ {
		wrote := false
		maxN := 9
		if suit == Honor {
			maxN = 7
		}
		for n := 1; n <= maxN; n++ {
			t := Tile(int(suit)*9 + n - 1)
			for k := uint8(0); k < c[t]; k++ {
				b.WriteByte(byte('0' + n))
				wrote = true
			}
		}
		if wrote {
			b.WriteByte(suit.Letter())
		}
	}
	return b.String()
}
