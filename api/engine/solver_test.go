package engine

import "testing"

// Hand-checked comeback scenarios. Every expected answer below was worked out
// by hand from the WRC payment rules and scoring chart (RULES.md s5, s6, s14,
// s15); the arithmetic is in the comments so it can be re-checked.
// Players: p1..p4 = 0..3. South 4: the dealer is p4.

const tsumo = -1 // way key: tsumo instead of ron from a player

type want struct {
	way       int    // tsumo or the discarder
	reachable bool   //
	han, fu   int    // fu 0 = a limit hand of 5+ han
	pay       string // Pay.Exam(): before honba and sticks
	place     int    // hero's placement after (0 = not checked)
	umaDelta  float64
}

func TestSolverScenarios(t *testing.T) {
	south4 := func(scores [4]int, honba, sticks int) GameState {
		return GameState{RoundWind: South, HandNumber: 4, Dealer: 3, Scores: scores, Honba: honba, RiichiSticks: sticks}
	}
	sole1st := Goal{Kind: ReachPlacement, Placement: 1}
	exam := Goal{Kind: ReachPlacement, Placement: 1, MaxFu: 60} // WRPM part 4
	tie1st := Goal{Kind: ReachPlacement, Placement: 1, TiesCount: true}

	// "Behind 1st by 3000": p1 33,000, hero p2 30,000, p3 27,000, p4 (dealer)
	// 30,000. 0 honba, 0 sticks. Now: hero tied 2nd with p4, uma (5-5)/2 = 0.
	behind3000 := south4([4]int{33000, 30000, 27000, 30000}, 0, 0)

	// "South 4, last place": p1 33,000, p2 31,000, hero p3 23,000, p4 (dealer)
	// 32,000. 1 honba, 1 stick. Now: hero 4th, uma -15.
	last := south4([4]int{33000, 31000, 23000, 32000}, 1, 1)

	// Far behind: 1st is out of reach; minimize uma loss.
	far := south4([4]int{50000, 40000, 5000, 25000}, 0, 0)

	cases := []struct {
		name string
		g    GameState
		hero int
		goal Goal
		want []want
	}{
		{"behind 1st by 3000, sole 1st", behind3000, 1, sole1st, []want{
			// Tsumo a/b (non-dealer/dealer share): need 30000+2a+b > 33000-a,
			// i.e. 3a+b > 3000. 600/1200 gives 3000 (a tie), 700/1300 gives
			// 3400: cheapest 700/1300 is 1 han 80 fu.
			{tsumo, true, 1, 80, "700/1300", 1, 15},
			// Ron off p1: 30000+X > 33000-X, X > 1500: 1600 = 1 han 50 fu.
			{0, true, 1, 50, "1600", 1, 15},
			// Ron off p3 or p4: 30000+X > 33000, X > 3000: 3200 = 1 han 100 fu.
			{2, true, 1, 100, "3200", 1, 15},
			{3, true, 1, 100, "3200", 1, 15},
		}},
		{"behind 1st by 3000, exam rules (fu <= 60)", behind3000, 1, exam, []want{
			{tsumo, true, 2, 40, "700/1300", 1, 15}, // 1h80 not allowed
			{0, true, 1, 50, "1600", 1, 15},
			{2, true, 2, 50, "3200", 1, 15}, // 1h100 not allowed
			{3, true, 2, 50, "3200", 1, 15},
		}},
		{"behind 1st by 3000, ties count (WRC split)", behind3000, 1, tie1st, []want{
			// 600/1200: hero 32,400 = p1 32,400, shared 1st: uma (15+5)/2 = 10.
			{tsumo, true, 1, 70, "600/1200", 1, 10},
			// Ron off p1 needs X >= 1500; non-dealer ron values go 1300, 1600.
			{0, true, 1, 50, "1600", 1, 15},
			// Ron off p3: X >= 3000 -> 3200 (no 3000 ron value).
			{2, true, 1, 100, "3200", 1, 15},
		}},
		{"South 4 last place, 1 honba 1 stick, sole 1st", last, 2, sole1st, []want{
			// Tsumo: hero gets 2a+b+300+1000. Need 24300+2a+b > 33000-a-100
			// (3a+b > 8600), > 32000-b-100 (a+b > 3800), > 31000-a-100.
			// 1600/3200: 8000, fails. 1800/3600 (2 han 110 fu): 9000 and 5400, ok.
			{tsumo, true, 2, 110, "1800/3600", 1, 30},
			// Ron off p1: 24300+X > 32700-X and > 32000 (p4) -> X > 7700:
			// 8000 mangan; cheapest is 3 han 60 fu (kiriage).
			{0, true, 3, 60, "8000", 1, 30},
			// Ron off p2: 24300+X > 33000 -> X > 8700 -> haneman 12000.
			{1, true, 6, 0, "12000", 1, 30},
			// Ron off p4: 24300+X > 33000 -> haneman 12000.
			{3, true, 6, 0, "12000", 1, 30},
		}},
		{"South 4 last place, exam rules (fu <= 60)", last, 2, exam, []want{
			// 2h110 not allowed: next is 2000/4000, 3 han 60 fu.
			{tsumo, true, 3, 60, "2000/4000", 1, 30},
			{0, true, 3, 60, "8000", 1, 30},
		}},
		{"far behind: 1st unreachable", far, 2, sole1st, []want{
			// Yakuman tsumo 8000/16000: hero 37,000 < p1 42,000.
			{tsumo, false, 0, 0, "", 0, 0},
			{0, false, 0, 0, "", 0, 0}, // 37,000 < p2 40,000
			{1, false, 0, 0, "", 0, 0}, // 37,000 < p1 50,000
			{3, false, 0, 0, "", 0, 0},
		}},
		{"far behind: minimize uma loss", far, 2, Goal{Kind: MinimizeUmaLoss}, []want{
			// 2nd by tsumo needs 5000+2a+b > 40000-a: 3a+b > 35000: only a
			// yakuman-value hand (8000/16000) -> 2nd, uma -15 -> +5 = +20.
			{tsumo, true, 13, 0, "8000/16000", 2, 20},
			// Ron off p1: 2nd needs X > 22500 (beat p1) -> sanbaiman 24000.
			{0, true, 11, 0, "24000", 2, 20},
			// Ron off p2: 5000+X > 40000-X -> X > 17500 -> 24000.
			{1, true, 11, 0, "24000", 2, 20},
			// Ron off p4: 2nd impossible (37,000 < 40,000). 3rd: 5000+X >
			// 25000-X -> X > 10000 -> haneman 12000; uma -15 -> -5 = +10.
			{3, true, 6, 0, "12000", 3, 10},
		}},
		{"minimize uma loss when already 1st: no win improves it", far, 0, Goal{Kind: MinimizeUmaLoss}, []want{
			{tsumo, false, 0, 0, "", 0, 0},
			{1, false, 0, 0, "", 0, 0},
		}},
		{"hero is the dealer (all last renchan ignored), sole 1st",
			south4([4]int{31000, 31000, 30000, 28000}, 0, 0), 3, sole1st, []want{
				// Dealer tsumo t all: 28000+3t > 31000-t -> t > 750 -> 800 all = 1 han 50 fu.
				{tsumo, true, 1, 50, "800 all", 1, 30},
				// Ron off p1: must beat p2 31,000 -> X > 3000 -> 3400 = 1 han 70 fu.
				{0, true, 1, 70, "3400", 1, 30},
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sol, err := Solve(c.g, c.hero, c.goal, WRC2025Match)
			if err != nil {
				t.Fatal(err)
			}
			if len(sol.Needs) != 4 {
				t.Fatalf("%d requirements, want 4", len(sol.Needs))
			}
			for _, w := range c.want {
				r := sol.Tsumo()
				label := "tsumo"
				if w.way != tsumo {
					r = sol.Ron(w.way)
					label = "ron off p" + string(rune('1'+w.way))
				}
				if r.Reachable != w.reachable {
					t.Errorf("%s: reachable %v, want %v", label, r.Reachable, w.reachable)
					continue
				}
				if !w.reachable {
					continue
				}
				if r.Hand.Han != w.han || r.Hand.Fu != w.fu || r.Pay.Exam() != w.pay {
					t.Errorf("%s: %v pay %s, want %d han %d fu pay %s (scores after %v)",
						label, r.Hand, r.Pay.Exam(), w.han, w.fu, w.pay, r.Scores)
				}
				if w.place != 0 && r.After.Placement != w.place {
					t.Errorf("%s: placement %d, want %d", label, r.After.Placement, w.place)
				}
				if !near(r.UmaDelta, w.umaDelta) {
					t.Errorf("%s: uma change %v, want %v", label, r.UmaDelta, w.umaDelta)
				}
			}
		})
	}
}

// Points are conserved: what the hero gains is what the others pay plus the
// sticks on the table, for every way and every candidate hand.
func TestApplyWinConserves(t *testing.T) {
	g := GameState{RoundWind: South, HandNumber: 2, Dealer: 1, Scores: [4]int{25000, 32000, 28000, 34000}, Honba: 3, RiichiSticks: 2}
	for hero := range 4 {
		for from := -1; from < 4; from++ {
			if from == hero {
				continue
			}
			for _, hv := range handValues(from < 0, WRC2025, 0) {
				s, _ := applyWin(g, hero, from, from < 0, hv.Base, WRC2025)
				sum := 0
				for k := range 4 {
					sum += s[k] - g.Scores[k]
				}
				if sum != g.RiichiSticks*1000 {
					t.Fatalf("hero %d from %d %v: net %d", hero, from, hv, sum)
				}
			}
		}
	}
}

func TestHandValues(t *testing.T) {
	ron := handValues(false, WRC2025, 0)
	ts := handValues(true, WRC2025, 0)
	has := func(vs []HandValue, han, fu int) bool {
		for _, v := range vs {
			if v.Han == han && v.Fu == fu {
				return true
			}
		}
		return false
	}
	// Grayed cells of the WRC chart and impossible hands are absent.
	for _, c := range [][2]int{{1, 20}, {2, 20}, {1, 25}, {1, 110}} {
		if has(ron, c[0], c[1]) {
			t.Errorf("ron has %v", c)
		}
	}
	for _, c := range [][2]int{{1, 20}, {2, 25}, {1, 110}} {
		if has(ts, c[0], c[1]) {
			t.Errorf("tsumo has %v", c)
		}
	}
	if !has(ts, 2, 20) || !has(ts, 3, 25) || !has(ron, 2, 25) || !has(ron, 2, 110) {
		t.Error("missing a valid cell")
	}
	pair4 := WRC2025
	pair4.DoubleWindPairFu = 4
	if !has(handValues(false, pair4, 0), 1, 110) {
		t.Error("1 han 110 fu ron should exist with a 4-fu double-wind pair")
	}
	for i := 1; i < len(ron); i++ {
		if ron[i].Base < ron[i-1].Base {
			t.Fatal("not sorted by base")
		}
	}
	if top := ron[len(ron)-1]; top.Base != YakumanBase {
		t.Errorf("largest %v, want one yakuman", top)
	}
}

func TestSolveErrors(t *testing.T) {
	g := GameState{RoundWind: South, HandNumber: 4, Dealer: 3, Scores: [4]int{30000, 30000, 30000, 30000}}
	for _, c := range []struct {
		g    GameState
		hero int
		goal Goal
	}{
		{g, 4, Goal{Placement: 1}},
		{g, 0, Goal{Placement: 0}},
		{g, 0, Goal{Kind: 9}},
		{GameState{RoundWind: South, HandNumber: 4, Dealer: 0}, 0, Goal{Placement: 1}},
	} {
		if _, err := Solve(c.g, c.hero, c.goal, WRC2025Match); err == nil {
			t.Errorf("accepted %+v hero %d goal %+v", c.g, c.hero, c.goal)
		}
	}
}
