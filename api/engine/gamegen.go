package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Drill is a generated game-state question with its solver-computed answer.
type Drill struct {
	State GameState
	Hero  int
	Goal  Goal
	// FinalByTimeLimit: the hand is before South 4 but is the last one
	// because the time limit has passed (WRC Rules 2025 s10.1, RULES.md s13).
	// The solver always treats the hand as the final one.
	FinalByTimeLimit bool
	Answer           Solution
}

// StateGenOptions tune the game-state generator.
type StateGenOptions struct {
	Match MatchSettings // zero value = WRC2025Match
	// ExamStyle: South 4, the hero is a non-dealer, goal = sole 1st with
	// at most 60 fu, as in WRPM exam part 4 (EXAM.md s2).
	ExamStyle bool
}

func (o StateGenOptions) match() MatchSettings {
	if o.Match.StartingPoints == 0 {
		return WRC2025Match
	}
	return o.Match
}

// handWeights: relative chance of each hand E1..E4, S1..S4. Later hands are
// more likely, because comeback questions are mostly about the end of a game.
var handWeights = [8]int{1, 1, 1, 2, 3, 4, 6, 12}

func weighted(r *rand.Rand, w []int) int {
	total := 0
	for _, x := range w {
		total += x
	}
	n := r.IntN(total)
	for i, x := range w {
		if n < x {
			return i
		}
		n -= x
	}
	return len(w) - 1
}

// randomScores plays `hands` random past hands from the starting points:
// wins pay real payment values (so scores stay in hundreds) and draws pay
// the noten penalty. Every transfer is zero-sum, so the scores always add
// up to 4 x starting points.
func randomScores(r *rand.Rand, hands int, m MatchSettings) [4]int {
	var s [4]int
	for i := range s {
		s[i] = m.StartingPoints
	}
	for h := range hands {
		dealer := h % 4
		if r.IntN(6) == 0 { // exhaustive draw: 3,000 split (RULES.md s10)
			var tenpai []int
			var noten []int
			for p := range 4 {
				if r.IntN(2) == 0 {
					tenpai = append(tenpai, p)
				} else {
					noten = append(noten, p)
				}
			}
			if len(tenpai) == 0 || len(noten) == 0 {
				continue
			}
			for _, p := range noten {
				s[p] -= 3000 / len(noten)
			}
			for _, p := range tenpai {
				s[p] += 3000 / len(tenpai)
			}
			continue
		}
		winner, tsumo := r.IntN(4), r.IntN(2) == 0
		values := handValues(tsumo, m.Scoring, 0)
		// Mostly cheap and mid hands; sometimes a limit hand.
		v := values[r.IntN(len(values)*3/4)]
		if r.IntN(8) == 0 {
			v = values[len(values)-5+r.IntN(4)] // mangan..sanbaiman
		}
		p := Pay(v.Base, winner == dealer, tsumo, 0, 0, m.Scoring)
		if tsumo {
			for k := range 4 {
				if k == winner {
					continue
				}
				share := p.TsumoNonDealer
				switch {
				case winner == dealer:
					share = p.TsumoAll
				case k == dealer:
					share = p.TsumoDealer
				}
				s[k] -= share
				s[winner] += share
			}
		} else {
			from := (winner + 1 + r.IntN(3)) % 4
			s[from] -= p.Ron
			s[winner] += p.Ron
		}
	}
	return s
}

// ErrNoDrill means no interesting drill was found within the attempt limit.
var ErrNoDrill = errors.New("no drill found")

// GenerateDrill returns one random realistic game state with a goal the
// hero can reach in at least one way, and the solver's answer.
func GenerateDrill(r *rand.Rand, opt StateGenOptions) (Drill, error) {
	m := opt.match()
	for range maxAttempts {
		hand := weighted(r, handWeights[:])
		if opt.ExamStyle {
			hand = 7
		}
		g := GameState{
			RoundWind:    []Tile{East, South}[hand/4],
			HandNumber:   hand%4 + 1,
			Dealer:       hand % 4,
			Honba:        weighted(r, []int{8, 5, 3, 2, 1}), // 0-4, as in the practice exam
			RiichiSticks: weighted(r, []int{6, 3, 1}),       // 0-2
		}
		// Past hands: one per hand so far, plus extra for repeats.
		g.Scores = randomScores(r, hand+g.Honba+r.IntN(3), m)
		// The sticks on the table came out of the players' scores.
		for _, p := range r.Perm(4)[:g.RiichiSticks] {
			g.Scores[p] -= m.Scoring.RiichiDeposit
		}

		hero := r.IntN(4)
		if opt.ExamStyle && hero == g.Dealer {
			hero = (hero + 1 + r.IntN(3)) % 4
		}
		now, err := Standings(g.Scores, m)
		if err != nil {
			return Drill{}, err
		}
		var goal Goal
		switch {
		case opt.ExamStyle:
			goal = Goal{Kind: ReachPlacement, Placement: 1, MaxFu: 60}
		case r.IntN(5) == 0:
			goal = Goal{Kind: MinimizeUmaLoss}
		default:
			place := 1
			if now[hero].Placement > 2 && r.IntN(3) == 0 {
				place = now[hero].Placement - 1 // climb one place
			}
			goal = Goal{Kind: ReachPlacement, Placement: place, TiesCount: r.IntN(4) == 0}
			if r.IntN(2) == 0 {
				goal.MaxFu = 60
			}
		}
		// Skip trivial drills: the hero already meets the goal outright.
		if goal.Kind == ReachPlacement && meets(g.Scores, hero, goal, m.Ties) {
			continue
		}
		sol, err := Solve(g, hero, goal, m)
		if err != nil {
			return Drill{}, err
		}
		reachable := false
		for _, n := range sol.Needs {
			reachable = reachable || n.Reachable
		}
		if !reachable {
			continue
		}
		return Drill{State: g, Hero: hero, Goal: goal, Answer: sol,
			FinalByTimeLimit: hand != 7}, nil
	}
	return Drill{}, fmt.Errorf("%w after %d attempts", ErrNoDrill, maxAttempts)
}

// GenerateDrills returns n drills, generated in parallel. Goroutines fit
// here for the same reason as GenerateBatch: every drill is independent CPU
// work (simulating scores, then running the solver over every hand value
// for each way of winning), and per-index seeds keep batches reproducible
// whatever the number of workers.
func GenerateDrills(n int, seed uint64, workers int, opt StateGenOptions) ([]Drill, error) {
	out := make([]Drill, n)
	errs := make([]error, n)
	forEach(n, workers, func(i int) {
		out[i], errs[i] = GenerateDrill(handRand(seed, i), opt)
	})
	return out, errors.Join(errs...)
}
