package engine

import (
	"errors"
	"fmt"
	"sort"
)

// GoalKind is what the hero wants from the next (final) hand.
type GoalKind uint8

const (
	// ReachPlacement: finish at Goal.Placement or better.
	ReachPlacement GoalKind = iota
	// MinimizeUmaLoss: the best uma + oka any single win can give; the
	// answer is the cheapest win reaching it.
	MinimizeUmaLoss
)

// Goal of a requirements question.
type Goal struct {
	Kind      GoalKind
	Placement int  // ReachPlacement: 1-4
	TiesCount bool // false: a tie at the target fails (WRPM exam: "ties do not count")
	MaxFu     int  // 0 = no limit; the WRPM exam uses 60 ("no 70 fu+ hands")
}

// HandValue is a han/fu combination with its base points.
type HandValue struct {
	Han, Fu int // Fu is 0 for hands of 5+ han (fu doesn't matter)
	Base    int
	Limit   Limit
}

func (h HandValue) String() string {
	if h.Fu == 0 {
		return fmt.Sprintf("%d han (%s)", h.Han, h.Limit)
	}
	if h.Limit != NoLimit {
		return fmt.Sprintf("%d han %d fu (%s)", h.Han, h.Fu, h.Limit)
	}
	return fmt.Sprintf("%d han %d fu", h.Han, h.Fu)
}

// Requirement answers one way of winning: tsumo, or ron from one opponent.
type Requirement struct {
	Tsumo   bool
	RonFrom int // opponent 0-3 for ron; -1 for tsumo

	Reachable bool      // false: no hand (up to a yakuman) meets the goal
	Hand      HandValue // the cheapest hand that does
	// Pay before honba and sticks: what the exam asks for (Pay.Exam()).
	Pay Payment

	Scores   [4]int   // scores after the win
	After    Standing // the hero's result if the game ends there
	UmaDelta float64  // After.UmaOka minus the hero's uma + oka now
	Improves bool     // UmaDelta > 0
}

// Solution lists the requirement for tsumo first, then ron from each
// opponent in player order.
type Solution struct {
	Hero  int
	Now   Standing // the hero's result if the game ended now
	Goal  Goal
	Needs []Requirement
}

// Ron returns the requirement for a ron from player p.
func (s Solution) Ron(p int) Requirement {
	for _, r := range s.Needs {
		if !r.Tsumo && r.RonFrom == p {
			return r
		}
	}
	return Requirement{}
}

// Tsumo returns the tsumo requirement.
func (s Solution) Tsumo() Requirement { return s.Needs[0] }

// handValues lists every hand value a win can have, cheapest first; equal
// base values list fewer han, then fewer fu, first. Combinations that
// can't happen are left out (RULES.md s23):
//   - 20 fu needs pinfu + tsumo: tsumo only, 2+ han.
//   - 25 fu is seven pairs: 2+ han by ron, 3+ by tsumo (menzen tsumo).
//   - 1 han 110 fu needs a 4-fu double-wind pair, so only by ron with that rule.
//
// Hands of 5+ han are listed once per limit, with fu 0. The largest is one
// yakuman (or 13+ han): multiple yakuman are not considered.
func handValues(tsumo bool, r Rules, maxFu int) []HandValue {
	var out []HandValue
	for han := 1; han <= 4; han++ {
		for fu := 20; fu <= 110; fu += 10 {
			for _, f := range []int{fu, 25} {
				if f == 25 && fu != 30 {
					continue // add 25 once, between 20 and 30
				}
				switch {
				case maxFu > 0 && f > maxFu,
					f == 20 && (!tsumo || han < 2),
					f == 25 && (han < 2 || tsumo && han < 3),
					f == 110 && han == 1 && (tsumo || r.DoubleWindPairFu < 4):
					continue
				}
				base, lim := BaseValue(han, f, r)
				out = append(out, HandValue{han, f, base, lim})
			}
		}
	}
	for _, han := range []int{5, 6, 8, 11, 13} {
		base, lim := BaseValue(han, 30, r)
		out = append(out, HandValue{han, 0, base, lim})
	}
	sort.SliceStable(out, func(i, j int) bool { // Go note: a stable sort keeps equal items in order
		a, b := out[i], out[j]
		if a.Base != b.Base {
			return a.Base < b.Base
		}
		if a.Han != b.Han {
			return a.Han < b.Han
		}
		return a.Fu < b.Fu
	})
	return out
}

// applyWin returns the scores after the hero wins for base points: by tsumo,
// or by ron from `from`. Honba and riichi sticks are included (s11.2).
func applyWin(g GameState, hero, from int, tsumo bool, base int, r Rules) ([4]int, Payment) {
	dealer := hero == g.Dealer
	p := Pay(base, dealer, tsumo, g.Honba, g.RiichiSticks, r)
	s := g.Scores
	if tsumo {
		for k := range 4 {
			if k == hero {
				continue
			}
			share := p.TsumoNonDealer
			switch {
			case dealer:
				share = p.TsumoAll
			case k == g.Dealer:
				share = p.TsumoDealer
			}
			share += g.Honba * r.HonbaTsumoEach
			s[k] -= share
			s[hero] += share
		}
	} else {
		s[from] -= p.Ron + p.Honba
		s[hero] += p.Ron + p.Honba
	}
	s[hero] += p.Sticks
	return s, p
}

// meets reports whether the hero's scores satisfy a ReachPlacement goal.
func meets(scores [4]int, hero int, goal Goal, ties TieMode) bool {
	ahead := 0 // players the hero does not beat
	for k, s := range scores {
		if k == hero {
			continue
		}
		switch {
		case s > scores[hero]:
			ahead++
		case s == scores[hero]:
			if !goal.TiesCount || (ties == SeatOrder && k < hero) {
				ahead++
			}
		}
	}
	return ahead < goal.Placement
}

// ErrBadGoal is returned for an invalid goal.
var ErrBadGoal = errors.New("invalid goal")

// Solve finds, for each way the hero can win the next hand, the cheapest
// hand meeting the goal. The game is assumed to end after that hand (all
// last); see RULES.md s23 for the other assumptions.
func Solve(g GameState, hero int, goal Goal, m MatchSettings) (Solution, error) {
	if err := g.Validate(); err != nil {
		return Solution{}, err
	}
	if hero < 0 || hero > 3 {
		return Solution{}, fmt.Errorf("%w: hero must be 0-3", ErrBadGoal)
	}
	if goal.Kind == ReachPlacement && (goal.Placement < 1 || goal.Placement > 4) {
		return Solution{}, fmt.Errorf("%w: placement must be 1-4", ErrBadGoal)
	}
	now, err := Standings(g.Scores, m)
	if err != nil {
		return Solution{}, err
	}
	sol := Solution{Hero: hero, Now: now[hero], Goal: goal}

	ways := []int{-1} // -1 = tsumo, then ron from each opponent
	for k := range 4 {
		if k != hero {
			ways = append(ways, k)
		}
	}
	for _, from := range ways {
		tsumo := from < 0
		values := handValues(tsumo, m.Scoring, goal.MaxFu)
		// Every candidate's outcome, cheapest first.
		type outcome struct {
			hv     HandValue
			scores [4]int
			pay    Payment
			st     Standing
		}
		var outs []outcome
		for _, hv := range values {
			s, p := applyWin(g, hero, from, tsumo, hv.Base, m.Scoring)
			st, err := Standings(s, m)
			if err != nil {
				return Solution{}, err
			}
			outs = append(outs, outcome{hv, s, p, st[hero]})
		}
		pick := -1
		switch goal.Kind {
		case ReachPlacement:
			for i, o := range outs {
				if meets(o.scores, hero, goal, m.Ties) {
					pick = i
					break
				}
			}
		case MinimizeUmaLoss:
			best := outs[0].st.UmaOka
			for _, o := range outs {
				best = max(best, o.st.UmaOka) // Go 1.21+ built-in max
			}
			if best > sol.Now.UmaOka {
				for i, o := range outs {
					if o.st.UmaOka == best {
						pick = i
						break
					}
				}
			}
		default:
			return Solution{}, fmt.Errorf("%w: unknown kind %d", ErrBadGoal, goal.Kind)
		}
		req := Requirement{Tsumo: tsumo, RonFrom: from}
		if pick >= 0 {
			o := outs[pick]
			req.Reachable = true
			req.Hand, req.Pay, req.Scores, req.After = o.hv, o.pay, o.scores, o.st
			req.UmaDelta = o.st.UmaOka - sol.Now.UmaOka
			req.Improves = req.UmaDelta > 0
		}
		sol.Needs = append(sol.Needs, req)
	}
	return sol, nil
}

// ListHandValues returns every han/fu combination that can occur for the
// given way of winning, cheapest first (the same list the solver searches).
func ListHandValues(tsumo bool, r Rules) []HandValue { return handValues(tsumo, r, 0) }
