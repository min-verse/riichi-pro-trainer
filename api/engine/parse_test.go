package engine

import "testing"

func TestParseValid(t *testing.T) {
	cases := []struct {
		in        string
		canonical string // String() of the counts
		total     int
	}{
		{"123m456p789s1122z", "123m456p789s1122z", 13}, // CLAUDE.md example
		{"1112345678999m", "1112345678999m", 13},       // nine gates tenpai shape
		{"19m19p19s1234567z", "19m19p19s1234567z", 13},
		{"321m", "123m", 3},       // sorted on output
		{"1m2m3m", "123m", 3},     // per-tile suffixes
		{"7z 1z  5p", "5p17z", 3}, // spaces ignored, suit order m p s z
		{"9s1s9s", "199s", 3},     //
		{"1111m", "1111m", 4},     // four copies is fine
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			got, err := ParseCounts(c.in)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if got.String() != c.canonical || got.Total() != c.total {
				t.Errorf("got %q (%d tiles), want %q (%d)", got.String(), got.Total(), c.canonical, c.total)
			}
		})
	}
}

func TestParseInputOrderAndRedFives(t *testing.T) {
	p, err := Parse("0m55p")
	if err != nil {
		t.Fatal(err)
	}
	m5 := MustTile(Man, 5)
	if len(p.Tiles) != 3 || p.Tiles[0] != m5 || len(p.RedFives) != 1 || p.RedFives[0] != m5 {
		t.Errorf("got %+v", p)
	}
	// WRC has no red fives, so ParseCounts refuses them.
	if _, err := ParseCounts("0m"); err == nil {
		t.Error("ParseCounts accepted a red five")
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		"",           // no tiles
		"   ",        // no tiles
		"123",        // digits without suit
		"m",          // suit without digits
		"12m3",       // trailing digits
		"8z",         // honors only go to 7
		"0z",         // no red honors
		"123x",       // unknown letter
		"11111m",     // five copies
		"1m1m1m1m1m", // five copies across groups
	}
	for _, in := range bad {
		if c, err := ParseCounts(in); err == nil {
			t.Errorf("%q accepted as %v", in, c)
		}
	}
}

// Round trip: formatting then parsing returns the same counts for every kind.
func TestFormatRoundTrip(t *testing.T) {
	var all Counts
	for _, k := range AllKinds() {
		all[k] = 4
	}
	back, err := ParseCounts(all.String())
	if err != nil || back != all {
		t.Fatalf("round trip failed: %v", err)
	}
	if FormatTiles([]Tile{Red, MustTile(Man, 2)}) != "2m7z" {
		t.Error("FormatTiles order")
	}
}
