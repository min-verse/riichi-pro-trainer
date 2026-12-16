package engine

import (
	"fmt"
	"testing"
)

// payOut applies a win to the scores, written independently of the
// solver's applyWin from the payment rules (RULES.md s5, s6, s7): ron = the
// discarder pays the hand + 300 per honba; tsumo = each payer pays their
// share + 100 per honba; the winner takes every riichi stick.
func payOut(g GameState, hero int, req Requirement) [4]int {
	s := g.Scores
	p := req.Pay
	if !req.Tsumo {
		s[req.RonFrom] -= p.Ron + 300*g.Honba
		s[hero] += p.Ron + 300*g.Honba
	} else {
		for k := 0; k < 4; k++ {
			if k == hero {
				continue
			}
			share := p.TsumoNonDealer
			if hero == g.Dealer {
				share = p.TsumoAll
			} else if k == g.Dealer {
				share = p.TsumoDealer
			}
			s[k] -= share + 100*g.Honba
			s[hero] += share + 100*g.Honba
		}
	}
	s[hero] += 1000 * g.RiichiSticks
	return s
}

// placeOK checks a reach-placement goal directly: count the players the
// hero doesn't beat (a tie counts against the hero unless ties count).
func placeOK(s [4]int, hero int, goal Goal) bool {
	notBeaten := 0
	for k := 0; k < 4; k++ {
		if k != hero && (s[k] > s[hero] || (s[k] == s[hero] && !goal.TiesCount)) {
			notBeaten++
		}
	}
	return notBeaten < goal.Placement
}

func checkDrill(t *testing.T, i int, d Drill, m MatchSettings) {
	t.Helper()
	g := d.State
	fail := func(format string, a ...any) {
		t.Fatalf("drill %d (%v, hero p%d, goal %+v): %s", i, g, d.Hero+1, d.Goal, fmt.Sprintf(format, a...))
	}
	if err := g.Validate(); err != nil {
		fail("invalid state: %v", err)
	}
	// Scores sum: every past transfer was zero-sum, and the sticks on the
	// table came out of the scores.
	sum := 1000 * g.RiichiSticks
	for _, s := range g.Scores {
		sum += s
		if s%100 != 0 {
			fail("score %d not in hundreds", s)
		}
	}
	if sum != 4*m.StartingPoints {
		fail("scores + sticks = %d, want %d", sum, 4*m.StartingPoints)
	}
	if d.FinalByTimeLimit != (g.RoundWind != South || g.HandNumber != 4) {
		fail("FinalByTimeLimit %v", d.FinalByTimeLimit)
	}
	if len(d.Answer.Needs) != 4 {
		fail("%d answers", len(d.Answer.Needs))
	}
	any := false
	for _, req := range d.Answer.Needs {
		if !req.Reachable {
			continue
		}
		any = true
		after := payOut(g, d.Hero, req)
		if after != req.Scores {
			fail("%+v: applying the answer gives %v, solver says %v", req.Hand, after, req.Scores)
		}
		total := 0
		for _, s := range after {
			total += s
		}
		if total != 4*m.StartingPoints {
			fail("scores after the win sum to %d", total)
		}
		st, err := Standings(after, m)
		if err != nil {
			fail("%v", err)
		}
		switch d.Goal.Kind {
		case ReachPlacement:
			// The answer reproduces the target placement...
			if !placeOK(after, d.Hero, d.Goal) {
				fail("%+v: hero ends %v %d, goal not met", req.Hand, after, st[d.Hero].Placement)
			}
			if st[d.Hero].Placement > d.Goal.Placement {
				fail("placement %d > target %d", st[d.Hero].Placement, d.Goal.Placement)
			}
			if d.Goal.MaxFu > 0 && req.Hand.Fu > d.Goal.MaxFu {
				fail("fu %d over limit", req.Hand.Fu)
			}
			// ...and it is the minimum: every cheaper hand fails.
			for _, hv := range handValues(req.Tsumo, m.Scoring, d.Goal.MaxFu) {
				if hv.Base >= req.Hand.Base {
					break
				}
				cheaper := req
				cheaper.Pay = Pay(hv.Base, d.Hero == g.Dealer, req.Tsumo, g.Honba, g.RiichiSticks, m.Scoring)
				if s := payOut(g, d.Hero, cheaper); placeOK(s, d.Hero, d.Goal) {
					fail("cheaper %v also reaches the goal (answer %v)", hv, req.Hand)
				}
			}
		case MinimizeUmaLoss:
			if st[d.Hero].UmaOka <= d.Answer.Now.UmaOka {
				fail("answer does not improve uma")
			}
		}
		if req.After.UmaOka != st[d.Hero].UmaOka {
			fail("uma after %v, standings say %v", req.After.UmaOka, st[d.Hero].UmaOka)
		}
	}
	if !any {
		fail("no reachable answer")
	}
}

func TestGenerateDrills(t *testing.T) {
	m := WRC2025Match
	drills, err := GenerateDrills(3000, 2026, 0, StateGenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var perHand [8]int
	kinds := map[GoalKind]int{}
	for i, d := range drills {
		checkDrill(t, i, d, m)
		perHand[(int(d.State.RoundWind-East))*4+d.State.HandNumber-1]++
		kinds[d.Goal.Kind]++
	}
	// Later hands are weighted: South 4 is the most common, and every
	// South hand is more common than East 1.
	for h := 0; h < 7; h++ {
		if perHand[h] >= perHand[7] {
			t.Errorf("hand %d (%d) as common as South 4 (%d)", h, perHand[h], perHand[7])
		}
	}
	if perHand[4] <= perHand[0] {
		t.Errorf("South 1 (%d) not more common than East 1 (%d)", perHand[4], perHand[0])
	}
	if kinds[MinimizeUmaLoss] < 100 || kinds[ReachPlacement] < 1000 {
		t.Errorf("goal mix %v", kinds)
	}
	t.Logf("per hand E1..S4: %v, goals %v", perHand, kinds)
}

func TestGenerateExamDrills(t *testing.T) {
	drills, err := GenerateDrills(1000, 7, 0, StateGenOptions{ExamStyle: true})
	if err != nil {
		t.Fatal(err)
	}
	for i, d := range drills {
		checkDrill(t, i, d, WRC2025Match)
		g := d.State
		if g.RoundWind != South || g.HandNumber != 4 || d.Hero == g.Dealer ||
			d.Goal != (Goal{Kind: ReachPlacement, Placement: 1, MaxFu: 60}) {
			t.Fatalf("drill %d not exam style: %v hero %d goal %+v", i, g, d.Hero, d.Goal)
		}
	}
}

func TestGenerateDrillsDeterministic(t *testing.T) {
	a, err := GenerateDrills(300, 9, 1, StateGenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateDrills(300, 9, 8, StateGenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if fmt.Sprint(a[i]) != fmt.Sprint(b[i]) {
			t.Fatalf("drill %d differs", i)
		}
	}
}
