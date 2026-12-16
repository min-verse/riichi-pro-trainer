package engine

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestStandings(t *testing.T) {
	floating := WRC2025Match
	// Shape test only: the table is the RULES.md s17 informal example (in
	// points there; here x1/1000 as P). Not shipped as a default.
	floating.Uma = UmaSettings{Floating: true, ByFloats: map[int][4]float64{
		1: {15, -3, -5, -7}, 2: {10, 5, -5, -10}, 3: {7, 5, 3, -15}}}
	seat := WRC2025Match
	seat.Ties = SeatOrder
	withOka := WRC2025Match
	withOka.StartingPoints, withOka.ReturnPoints = 25000, 30000 // oka 20P

	cases := []struct {
		name      string
		scores    [4]int
		m         MatchSettings
		placement [4]int
		umaOka    [4]float64
		hanchan   [4]float64 // checked when non-zero
	}{
		{"WRC: no ties", [4]int{41200, 30000, 28000, 20800}, WRC2025Match,
			[4]int{1, 2, 3, 4}, [4]float64{15, 5, -5, -15},
			// RULES.md s14: 41,200 in 1st = +26.2P
			[4]float64{26.2, 5, -7, -24.2}},
		{"WRC: two tied for 1st split +15/+5 (RULES.md s15)", [4]int{35000, 35000, 30000, 20000}, WRC2025Match,
			[4]int{1, 1, 3, 4}, [4]float64{10, 10, -5, -15}, [4]float64{}},
		{"WRC: three tied for 2nd", [4]int{20000, 40000, 20000, 20000}, WRC2025Match,
			[4]int{2, 1, 2, 2}, [4]float64{-5, 15, -5, -5}, [4]float64{}},
		{"WRC: all tied", [4]int{30000, 30000, 30000, 30000}, WRC2025Match,
			[4]int{1, 1, 1, 1}, [4]float64{0, 0, 0, 0}, [4]float64{}},
		{"seat order breaks ties (non-WRC option)", [4]int{30000, 35000, 35000, 20000}, seat,
			[4]int{3, 1, 2, 4}, [4]float64{-5, 15, 5, -15}, [4]float64{}},
		{"oka 20P goes to 1st, split if tied", [4]int{40000, 40000, 20000, 20000}, withOka,
			[4]int{1, 1, 3, 3}, [4]float64{20, 20, -10, -10}, [4]float64{}},
		{"floating: one player at/above return", [4]int{51000, 29000, 21000, 19000}, floating,
			[4]int{1, 2, 3, 4}, [4]float64{15, -3, -5, -7}, [4]float64{}},
		{"floating: exactly return counts as floating", [4]int{40000, 30000, 29000, 21000}, floating,
			[4]int{1, 2, 3, 4}, [4]float64{10, 5, -5, -10}, [4]float64{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, err := Standings(c.scores, c.m)
			if err != nil {
				t.Fatal(err)
			}
			for p := range 4 { // Go 1.22+: range over an int
				if st[p].Placement != c.placement[p] || !near(st[p].UmaOka, c.umaOka[p]) {
					t.Errorf("p%d: placement %d uma %v, want %d %v", p+1, st[p].Placement, st[p].UmaOka, c.placement[p], c.umaOka[p])
				}
				if c.hanchan != [4]float64{} && !near(st[p].Hanchan, c.hanchan[p]) {
					t.Errorf("p%d: hanchan %v, want %v", p+1, st[p].Hanchan, c.hanchan[p])
				}
			}
		})
	}
	// Floating table without a row for 4 floaters.
	if _, err := Standings([4]int{30000, 30000, 30000, 30000}, floating); err == nil {
		t.Error("missing floating row accepted")
	}
}

func TestGameState(t *testing.T) {
	g := GameState{RoundWind: South, HandNumber: 4, Dealer: 3, Scores: [4]int{30000, 30000, 30000, 30000}}
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	if g.SeatWind(3) != East || g.SeatWind(0) != South || g.SeatWind(2) != North {
		t.Errorf("seat winds %v %v %v", g.SeatWind(3), g.SeatWind(0), g.SeatWind(2))
	}
	for _, bad := range []GameState{
		{RoundWind: South, HandNumber: 4, Dealer: 0},
		{RoundWind: South, HandNumber: 5, Dealer: 4},
		{RoundWind: Red, HandNumber: 1, Dealer: 0},
		{RoundWind: East, HandNumber: 1, Dealer: 0, Honba: -1},
	} {
		if bad.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
