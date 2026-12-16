package engine

import "testing"

// Go note: table-driven tests are the Go convention. Each case is a struct in a
// slice; t.Run gives each a name so failures say which case broke.

func TestTileLayout(t *testing.T) {
	if got := len(AllKinds()); got != 34 {
		t.Fatalf("kinds = %d, want 34", got)
	}
	// 34 kinds x 4 copies = 136 tiles in a set.
	if NumKinds*CopiesPerKind != 136 {
		t.Fatalf("set size = %d, want 136", NumKinds*CopiesPerKind)
	}
	// Every kind round-trips through suit + number.
	for _, tile := range AllKinds() {
		back, err := NewTile(tile.Suit(), tile.Number())
		if err != nil || back != tile {
			t.Errorf("%v: round trip got %v, %v", tile, back, err)
		}
	}
}

func TestTileProperties(t *testing.T) {
	cases := []struct {
		tile                                               Tile
		str, name                                          string
		honor, wind, dragon, terminal, termOrHonor, simple bool
	}{
		{MustTile(Man, 1), "1m", "1 of characters", false, false, false, true, true, false},
		{MustTile(Pin, 5), "5p", "5 of circles", false, false, false, false, false, true},
		{MustTile(Sou, 3), "3s", "3 of bamboo", false, false, false, false, false, true},
		{MustTile(Sou, 9), "9s", "9 of bamboo", false, false, false, true, true, false},
		{East, "1z", "East wind", true, true, false, false, true, false},
		{North, "4z", "North wind", true, true, false, false, true, false},
		{White, "5z", "White dragon", true, false, true, false, true, false},
		{Red, "7z", "Red dragon", true, false, true, false, true, false},
	}
	for _, c := range cases {
		t.Run(c.str, func(t *testing.T) {
			tl := c.tile
			if tl.String() != c.str || tl.Name() != c.name {
				t.Errorf("got %q / %q", tl.String(), tl.Name())
			}
			got := []bool{tl.IsHonor(), tl.IsWind(), tl.IsDragon(), tl.IsTerminal(), tl.IsTerminalOrHonor(), tl.IsSimple()}
			want := []bool{c.honor, c.wind, c.dragon, c.terminal, c.termOrHonor, c.simple}
			for i := range got {
				if got[i] != want[i] {
					t.Errorf("predicate %d = %v, want %v", i, got[i], want[i])
				}
			}
		})
	}
}

func TestTerminalHonorCount(t *testing.T) {
	// Kokushi uses exactly 13 kinds: six terminals + seven honors.
	n := 0
	for _, tl := range AllKinds() {
		if tl.IsTerminalOrHonor() {
			n++
		}
	}
	if n != 13 {
		t.Fatalf("terminal/honor kinds = %d, want 13", n)
	}
}

func TestNewTileErrors(t *testing.T) {
	bad := []struct {
		s Suit
		n int
	}{{Man, 0}, {Man, 10}, {Honor, 8}, {Honor, 0}, {Suit(4), 1}}
	for _, b := range bad {
		if _, err := NewTile(b.s, b.n); err == nil {
			t.Errorf("NewTile(%d,%d) accepted", b.s, b.n)
		}
	}
}

// Cases from WRC Rules 2025 s8.13 (RULES.md section 8).
func TestDoraFromIndicator(t *testing.T) {
	cases := []struct{ ind, dora Tile }{
		{MustTile(Man, 1), MustTile(Man, 2)},
		{MustTile(Pin, 9), MustTile(Pin, 1)}, // wraps 9 -> 1
		{MustTile(Sou, 7), MustTile(Sou, 8)},
		{East, South}, {South, West}, {West, North}, {North, East},
		{Green, Red}, {Red, White}, {White, Green},
	}
	for _, c := range cases {
		if got := DoraFromIndicator(c.ind); got != c.dora {
			t.Errorf("indicator %v: dora %v, want %v", c.ind, got, c.dora)
		}
	}
}

func TestCountsOf(t *testing.T) {
	m1 := MustTile(Man, 1)
	c, err := CountsOf([]Tile{m1, m1, East})
	if err != nil || c[m1] != 2 || c[East] != 1 || c.Total() != 3 {
		t.Fatalf("got %v %v", c, err)
	}
	if _, err := CountsOf([]Tile{m1, m1, m1, m1, m1}); err == nil {
		t.Error("five copies accepted")
	}
	if got := c.Tiles(); len(got) != 3 || got[0] != m1 || got[2] != East {
		t.Errorf("Tiles() = %v", got)
	}
}
