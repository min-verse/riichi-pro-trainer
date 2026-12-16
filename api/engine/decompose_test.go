package engine

import (
	"math/rand/v2"
	"testing"
)

// Known hands. Expected readings were worked out by hand from the WRC
// definitions (WRC Rules 2025 s3.2-3.3, s11.5); the oracle test below
// cross-checks the same logic with an independent algorithm.
func TestDecomposeKnownHands(t *testing.T) {
	cases := []struct {
		name string
		hand string
		want []string // Decomposition.String() values, in output order
	}{
		{"simple", "123m456p789s111z22z", []string{
			"standard: 123m 456p 789s 111z 22z"}},
		{"triplets or sequences", "111222333m456p11z", []string{
			"standard: 111m 222m 333m 456p 11z",
			"standard: 123m 123m 123m 456p 11z"}},
		{"ryanpeikou shape also reads as seven pairs", "11223344556677m", []string{
			"standard: 234m 234m 567m 567m 11m",
			"standard: 123m 123m 567m 567m 44m",
			"standard: 123m 123m 456m 456m 77m",
			"seven-pairs: 11m 22m 33m 44m 55m 66m 77m"}},
		{"seven pairs only", "1122m3344p5566s77z", []string{
			"seven-pairs: 11m 22m 33p 44p 55s 66s 77z"}},
		{"four of a kind is not two pairs", "1111m223344p5566s", nil},
		{"thirteen orphans", "119m19p19s1234567z", []string{
			"thirteen-orphans: pair 1m"}},
		{"nine gates completed on 9m", "11123456789999m", []string{
			"standard: 123m 456m 789m 999m 11m"}},
		// 1m x4: triplet-then-sequence and sequence-then-triplet reach the same
		// reading; it must be reported once.
		{"same reading via two search paths", "111123m456p789s11z", []string{
			"standard: 123m 111m 456p 789s 11z"}}, // same first tile: sequence sorts before triplet
		{"13 tiles is not complete", "123m456p789s1122z", nil},
		{"open hand: closed part of 5 tiles", "234m55p", []string{
			"standard: 234m 55p"}},
		{"open hand: four melds called, pair left", "55p", []string{
			"standard: 55p"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Decompose(MustParse(c.hand))
			if len(got) != len(c.want) {
				t.Fatalf("%d readings %v, want %d %v", len(got), got, len(c.want), c.want)
			}
			for i := range got {
				if got[i].String() != c.want[i] {
					t.Errorf("reading %d = %q, want %q", i, got[i].String(), c.want[i])
				}
			}
		})
	}
}

// --- Independent oracle ------------------------------------------------------
//
// oracleComplete decides "complete standard hand" by brute force: remove ANY
// set anywhere (not lowest-first), with memoisation. It is slow but simple and
// shares no code with findGroups, so agreement is real evidence.
func oracleComplete(c Counts) bool {
	if c.Total()%3 != 2 {
		return false
	}
	memo := map[Counts]bool{}
	var solve func(c Counts, pairUsed bool) bool
	solve = func(c Counts, pairUsed bool) bool {
		if c.Total() == 0 {
			return pairUsed
		}
		key := c
		if pairUsed {
			key[0] += 100 // fold the flag into the key
		}
		if v, ok := memo[key]; ok {
			return v
		}
		res := false
		for t := Tile(0); t < NumKinds && !res; t++ {
			if c[t] >= 3 {
				n := c
				n[t] -= 3
				res = solve(n, pairUsed)
			}
			if !res && !pairUsed && c[t] >= 2 {
				n := c
				n[t] -= 2
				res = solve(n, true)
			}
			if !res && !t.IsHonor() && t.Number() <= 7 && c[t] > 0 && c[t+1] > 0 && c[t+2] > 0 {
				n := c
				n[t]--
				n[t+1]--
				n[t+2]--
				res = solve(n, pairUsed)
			}
		}
		memo[key] = res
		return res
	}
	if solve(c, false) {
		return true
	}
	if _, ok := sevenPairsOracle(c); ok {
		return true
	}
	return kokushiOracle(c)
}

func sevenPairsOracle(c Counts) (int, bool) {
	pairs := 0
	for _, v := range c {
		if v == 2 {
			pairs++
		} else if v != 0 {
			return 0, false
		}
	}
	return pairs, pairs == 7
}

func kokushiOracle(c Counts) bool {
	if c.Total() != 14 {
		return false
	}
	for _, t := range AllKinds() {
		if t.IsTerminalOrHonor() != (c[t] > 0) {
			return false
		}
	}
	return true
}

// randomComplete builds a complete 14-tile standard hand from random sets.
func randomComplete(r *rand.Rand, suits []Suit) Counts {
	for {
		var c Counts
		ok := true
		for g := 0; g < 4 && ok; g++ {
			s := suits[r.IntN(len(suits))]
			if s != Honor && r.IntN(2) == 0 {
				first := MustTile(s, 1+r.IntN(7))
				for k := Tile(0); k < 3; k++ {
					c[first+k]++
				}
			} else {
				max := 9
				if s == Honor {
					max = 7
				}
				c[MustTile(s, 1+r.IntN(max))] += 3
			}
		}
		s := suits[r.IntN(len(suits))]
		max := 9
		if s == Honor {
			max = 7
		}
		c[MustTile(s, 1+r.IntN(max))] += 2
		for _, v := range c {
			if v > 4 {
				ok = false
			}
		}
		if ok {
			return c
		}
	}
}

// Invariants over thousands of generated hands (fixed seed = reproducible).
func TestDecomposeInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	all := []Suit{Man, Pin, Sou, Honor}
	oneSuit := []Suit{Pin} // chinitsu-heavy: many overlapping readings
	for i := 0; i < 3000; i++ {
		suits := all
		if i%2 == 1 {
			suits = oneSuit
		}
		c := randomComplete(r, suits)
		ds := Decompose(c)
		if len(ds) == 0 {
			t.Fatalf("built-complete hand %v has no reading", c)
		}
		// Every reading must use exactly the hand's tiles.
		for _, d := range ds {
			var back Counts
			switch d.Form {
			case Standard:
				back[d.Pair] += 2
				for _, g := range d.Groups {
					if g.Kind == Triplet {
						back[g.First] += 3
					} else {
						back[g.First]++
						back[g.First+1]++
						back[g.First+2]++
					}
				}
			case SevenPairs:
				for _, p := range d.Pairs {
					back[p] += 2
				}
			case ThirteenOrphans:
				back = c // checked by the oracle comparison below
			}
			if back != c {
				t.Fatalf("%v: reading %v rebuilds %v", c, d, back)
			}
		}
	}
	// Random 14-tile hands (mostly incomplete): IsComplete must agree with the oracle.
	for i := 0; i < 5000; i++ {
		var c Counts
		kinds := 34
		base := 0
		if i%2 == 1 { // one suit, so complete hands are common
			kinds, base = 9, 9
		}
		for c.Total() < 14 {
			k := Tile(base + r.IntN(kinds))
			if c[k] < 4 {
				c[k]++
			}
		}
		if IsComplete(c) != oracleComplete(c) {
			t.Fatalf("%v: IsComplete=%v oracle=%v", c, IsComplete(c), oracleComplete(c))
		}
	}
}
