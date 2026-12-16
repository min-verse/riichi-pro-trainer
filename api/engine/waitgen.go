package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// WaitKind chooses what a wait drill looks like.
type WaitKind string

const (
	WaitSimple   WaitKind = "simple"   // one or two waits, any suits and honors
	WaitComplex  WaitKind = "complex"  // three or more waits
	WaitChinitsu WaitKind = "chinitsu" // one suit, no honors (the exam's part 3)
)

// WaitDrill is a 13-tile tenpai hand and the tiles that complete it.
type WaitDrill struct {
	Kind  WaitKind
	Hand  Counts
	Waits []Tile // ascending; a tile held four times is not a wait
	// FourCopy lists tiles that would complete the hand but are all in the
	// hand already (docs/EXAM.md part 3). Only chinitsu drills use it.
	FourCopy []Tile
}

// GenerateWaitDrill builds a random tenpai hand by taking a complete hand
// (four groups and a pair) and removing one tile, then keeps it only if the
// number of waits fits the kind. The answer always comes from Waits.
func GenerateWaitDrill(r *rand.Rand, kind WaitKind) (WaitDrill, error) {
	suits := []Suit{Man, Pin, Sou}
	honors := true
	if kind == WaitChinitsu {
		suits, honors = []Suit{suits[r.IntN(3)]}, false
	}
	for range 200_000 {
		c, ok := randomTenpai(r, suits, honors)
		if !ok {
			continue
		}
		w := Waits(c)
		fits := false
		switch kind {
		case WaitSimple:
			fits = len(w) == 1 || len(w) == 2
		case WaitComplex:
			fits = len(w) >= 3
		case WaitChinitsu:
			fits = len(w) >= 2
		default:
			return WaitDrill{}, fmt.Errorf("unknown wait kind %q", kind)
		}
		if !fits {
			continue
		}
		d := WaitDrill{Kind: kind, Hand: c, Waits: w}
		held := map[Tile]bool{}
		for _, t := range w {
			held[t] = true
		}
		for _, t := range StructuralWaits(c) {
			if !held[t] {
				d.FourCopy = append(d.FourCopy, t)
			}
		}
		// Chinitsu drills are more useful when they sometimes carry the trap.
		if kind == WaitChinitsu && len(d.FourCopy) == 0 && r.IntN(3) == 0 {
			continue
		}
		return d, nil
	}
	return WaitDrill{}, errors.New("no wait drill found")
}

// randomTenpai returns 13 tiles forming a hand one tile short of complete.
// ok is false when the random choice would need a fifth copy of a tile.
func randomTenpai(r *rand.Rand, suits []Suit, honors bool) (c Counts, ok bool) {
	pick := func() Tile {
		if honors && r.IntN(5) == 0 {
			return East + Tile(r.IntN(7))
		}
		return Tile(int(suits[r.IntN(len(suits))])*9 + r.IntN(9))
	}
	add := func(ts ...Tile) bool {
		var need Counts
		for _, t := range ts {
			need[t]++
		}
		for t, n := range need {
			if int(c[t])+int(n) > CopiesPerKind {
				return false
			}
		}
		for t, n := range need {
			c[t] += n
		}
		return true
	}
	for range 4 {
		t := pick()
		if t.Suit() != Honor && r.IntN(3) > 0 && t.Number() <= 7 { // sequences are the common case
			if !add(t, t+1, t+2) {
				return c, false
			}
		} else if !add(t, t, t) {
			return c, false
		}
	}
	p := pick()
	if !add(p, p) {
		return c, false
	}
	tiles := c.Tiles()
	c[tiles[r.IntN(len(tiles))]]--
	return c, true
}
