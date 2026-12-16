// Package engine is the riichi rules engine: tiles, hand parsing,
// decomposition and waits. Later steps add yaku, fu and payments here.
// Rules follow docs/RULES.md (WRC 2025).
package engine

import "fmt"

// Suit is the tile family.
//
// Go note: Go has no enums. The usual idiom is a named integer type plus a
// block of typed constants, using iota (which counts 0, 1, 2, ... inside a
// const block).
type Suit uint8

const (
	Man   Suit = iota // characters, written "m"
	Pin               // circles, written "p"
	Sou               // bamboo, written "s"
	Honor             // winds and dragons, written "z"
)

// Letter returns the compact-notation suffix for the suit.
func (s Suit) Letter() byte { return "mpsz"[s] }

// Name returns the English suit name used in WRC rules and aria-labels.
func (s Suit) Name() string {
	return [...]string{"characters", "circles", "bamboo", "honors"}[s]
}

// Tile identifies one of the 34 tile kinds; the four physical copies of a
// kind are not distinguished (WRC has no red fives, RULES.md section 1).
//
// Layout: 0-8 = 1-9m, 9-17 = 1-9p, 18-26 = 1-9s,
// 27-33 = honors 1z-7z = East, South, West, North, White, Green, Red.
// A small integer keeps Counts (below) a fixed-size array, which is fast and
// comparable with ==.
type Tile uint8

const (
	// NumKinds is the number of distinct tile kinds.
	NumKinds = 34
	// CopiesPerKind is how many physical copies of each kind a set has.
	CopiesPerKind = 4
)

// Named honor tiles, for readability in yaku code later.
const (
	East Tile = 27 + iota
	South
	West
	North
	White
	Green
	Red
)

// NewTile builds a tile from a suit and its number (1-9 for suits, 1-7 for honors).
//
// Go note: functions that can fail return (value, error) instead of throwing;
// callers must check the error.
func NewTile(s Suit, n int) (Tile, error) {
	switch {
	case s > Honor:
		return 0, fmt.Errorf("invalid suit %d", s)
	case s == Honor && (n < 1 || n > 7):
		return 0, fmt.Errorf("honor number %d out of range 1-7", n)
	case s != Honor && (n < 1 || n > 9):
		return 0, fmt.Errorf("suit number %d out of range 1-9", n)
	}
	return Tile(int(s)*9 + n - 1), nil
}

// MustTile is NewTile for constants in tests and tables; it panics on bad input.
func MustTile(s Suit, n int) Tile {
	t, err := NewTile(s, n)
	if err != nil {
		panic(err)
	}
	return t
}

// Valid reports whether t is one of the 34 kinds.
func (t Tile) Valid() bool { return t < NumKinds }

// Suit returns the tile's suit.
func (t Tile) Suit() Suit { return Suit(t / 9) }

// Number returns 1-9 for suited tiles, 1-7 for honors.
func (t Tile) Number() int { return int(t%9) + 1 }

// IsHonor reports winds and dragons.
func (t Tile) IsHonor() bool { return t.Suit() == Honor }

// IsWind reports East, South, West, North.
func (t Tile) IsWind() bool { return t >= East && t <= North }

// IsDragon reports White, Green, Red.
func (t Tile) IsDragon() bool { return t >= White && t <= Red }

// IsTerminal reports suited 1s and 9s.
func (t Tile) IsTerminal() bool {
	return !t.IsHonor() && (t.Number() == 1 || t.Number() == 9)
}

// IsTerminalOrHonor reports the 13 kokushi tiles.
func (t Tile) IsTerminalOrHonor() bool { return t.IsHonor() || t.IsTerminal() }

// IsSimple reports suited 2-8 ("inside" tiles, tanyao).
func (t Tile) IsSimple() bool { return !t.IsTerminalOrHonor() }

// String returns compact notation such as "3p" or "7z".
//
// Go note: any type with a String() string method satisfies fmt.Stringer,
// so fmt.Println and %v print it this way automatically.
func (t Tile) String() string {
	if !t.Valid() {
		return fmt.Sprintf("Tile(%d)", uint8(t))
	}
	return fmt.Sprintf("%d%c", t.Number(), t.Suit().Letter())
}

var honorNames = [...]string{"East wind", "South wind", "West wind", "North wind",
	"White dragon", "Green dragon", "Red dragon"}

// Name returns an English name for screen readers, e.g. "3 of bamboo".
func (t Tile) Name() string {
	if t.IsHonor() {
		return honorNames[t.Number()-1]
	}
	return fmt.Sprintf("%d of %s", t.Number(), t.Suit().Name())
}

// DoraFromIndicator returns the dora indicated by t (RULES.md section 8,
// WRC Rules 2025 s8.13): next number in suit wrapping 9->1; winds
// E->S->W->N->E; dragons Green->Red->White->Green.
func DoraFromIndicator(t Tile) Tile {
	switch {
	case t.IsWind():
		return East + (t-East+1)%4
	case t.IsDragon():
		// Notation order is White(5z), Green(6z), Red(7z), so the WRC cycle
		// Green->Red->White->Green is simply "next, wrapping" in that order.
		return White + (t-White+1)%3
	default:
		return Tile(int(t.Suit())*9) + Tile(t.Number()%9)
	}
}

// AllKinds lists the 34 kinds in index order.
func AllKinds() []Tile {
	ts := make([]Tile, NumKinds)
	for i := range ts {
		ts[i] = Tile(i)
	}
	return ts
}

// Counts holds how many of each kind a hand contains.
//
// Go note: arrays (fixed size, [34]uint8) are values: assigning or passing one
// copies it. That makes "try adding a tile" cheap and side-effect free, which
// the decomposition search relies on.
type Counts [NumKinds]uint8

// CountsOf tallies tiles. It rejects more than four copies of a kind.
func CountsOf(tiles []Tile) (Counts, error) {
	var c Counts
	for _, t := range tiles {
		if !t.Valid() {
			return c, fmt.Errorf("invalid tile %d", uint8(t))
		}
		c[t]++
		if c[t] > CopiesPerKind {
			return c, fmt.Errorf("more than %d copies of %s", CopiesPerKind, t)
		}
	}
	return c, nil
}

// Total returns the number of tiles.
func (c Counts) Total() int {
	n := 0
	for _, v := range c {
		n += int(v)
	}
	return n
}

// Tiles expands the counts into a sorted tile slice.
func (c Counts) Tiles() []Tile {
	out := make([]Tile, 0, c.Total())
	for i, v := range c {
		for j := uint8(0); j < v; j++ {
			out = append(out, Tile(i))
		}
	}
	return out
}
