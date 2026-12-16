package engine

import (
	"math/rand/v2"
	"testing"
)

// Known waits. Each expected set was checked by hand by trying every tile
// against the WRC hand definitions (sets + pair, seven different pairs,
// thirteen orphans; WRC Rules 2025 s3, s11.5). The random cross-check below
// re-derives the same answers with the independent oracle.
func TestWaitsKnownHands(t *testing.T) {
	cases := []struct {
		name, hand, want string // want in compact notation; "" = noten
	}{
		{"shanpon (CLAUDE.md example)", "123m456p789s1122z", "12z"},
		{"ryanmen", "23m456789p111z22z", "14m"},
		{"kanchan", "13m456789p111z22z", "2m"},
		{"penchan", "12m456789p111z22z", "3m"},
		{"nobetan", "1234m456p789s111z", "14m"},
		{"sanmenchan", "23456m789p111z22z", "147m"},
		{"chiitoitsu tanki", "1122m3344p5566s7z", "7z"},
		{"kokushi single wait", "119m19p19s123456z", "7z"},
		{"kokushi 13-sided", "19m19p19s1234567z", "19m19p19s1234567z"},
		{"nine gates: all nine", "1112345678999m", "123456789m"},
		{"chinitsu 7-tile: 2345678", "2345678m111z222z", "258m"},
		{"chinitsu 7-tile: 4445666", "4445666m111z222z", "34567m"},
		{"open hand, 4 concealed tiles", "5567p", "58p"},
		{"open hand, single tile left", "7z", "7z"},
		{"noten", "1357m2468p13579s", ""},
		// Holds all four 1m: the only "wait" would be a fifth 1m (karaten).
		{"karaten is not a wait", "1111m234p567s789s", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FormatTiles(Waits(MustParse(c.hand))) // "" when there are no waits
			if got != c.want {
				t.Errorf("waits = %q, want %q", got, c.want)
			}
			if IsTenpai(MustParse(c.hand)) != (c.want != "") {
				t.Errorf("IsTenpai disagrees with waits")
			}
		})
	}
}

func TestStructuralWaits(t *testing.T) {
	// Same karaten hand: structurally it waits on a fifth 1m.
	got := StructuralWaits(MustParse("1111m234p567s789s"))
	if FormatTiles(got) != "1m" {
		t.Errorf("structural waits = %v, want 1m", got)
	}
	// Without four-of-a-kind, structural and real waits are identical.
	h := MustParse("1112345678999m")
	if FormatTiles(StructuralWaits(h)) != FormatTiles(Waits(h)) {
		t.Error("structural waits differ on a hand without quads-in-hand")
	}
}

func TestWaitsWrongSize(t *testing.T) {
	for _, h := range []string{"123m456p789s111z22z", "12m", "123m"} { // 14, 2, 3 tiles
		if w := Waits(MustParse(h)); w != nil {
			t.Errorf("%s: waits %v, want nil (not 3n+1 tiles)", h, w)
		}
	}
}

// Invariants and oracle cross-check, with extra weight on one-suit
// (chinitsu) hands where multi-way waits are common.
func TestWaitsInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	// 1) Remove any tile from a complete hand: that tile must be a wait.
	for i := 0; i < 3000; i++ {
		suits := []Suit{Man, Pin, Sou, Honor}
		if i%2 == 1 {
			suits = []Suit{Sou}
		}
		full := randomComplete(r, suits)
		tiles := full.Tiles()
		removed := tiles[r.IntN(len(tiles))]
		hand := full
		hand[removed]--
		found := false
		for _, w := range Waits(hand) {
			if w == removed {
				found = true
			}
		}
		if !found {
			t.Fatalf("%v minus %v: waits %v miss the removed tile", full, removed, Waits(hand))
		}
	}
	// 2) Random 13-tile hands: Waits must equal the oracle's answer exactly.
	for i := 0; i < 4000; i++ {
		var c Counts
		kinds, base := 34, 0
		if i%4 != 0 { // mostly one suit
			kinds, base = 9, 18*(i%2)
		}
		for c.Total() < 13 {
			k := Tile(base + r.IntN(kinds))
			if c[k] < 4 {
				c[k]++
			}
		}
		var want []Tile
		for t := Tile(0); t < NumKinds; t++ {
			if c[t] < 4 {
				n := c
				n[t]++
				if oracleComplete(n) {
					want = append(want, t)
				}
			}
		}
		if FormatTiles(Waits(c)) != FormatTiles(want) {
			t.Fatalf("%v: waits %v, oracle %v", c, Waits(c), want)
		}
	}
}
