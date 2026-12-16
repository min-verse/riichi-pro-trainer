package engine

import (
	"errors"
	"fmt"
)

// Players are numbered 0-3 for p1-p4: p1 started as East (RULES.md s11,
// shared/schemas/game-state-drill.schema.json). Seat winds rotate from there.

// TieMode says how equal final scores are ranked.
type TieMode uint8

const (
	// SplitTies: tied players share their ranks and split the uma (and oka)
	// of those ranks equally. WRC Rules 2025 s10.3 (RULES.md s15).
	SplitTies TieMode = iota
	// SeatOrder: ties go to the player who started nearer East (p1 first).
	// Not WRC; offered because many other rulesets use it (RULES.md s15).
	SeatOrder
)

// UmaSettings is fixed uma (by rank) or floating uma (by how many players
// finish at or above the return points; RULES.md s17, s23).
type UmaSettings struct {
	Floating bool
	Fixed    [4]float64         // P for 1st..4th
	ByFloats map[int][4]float64 // floating: players at/above return -> P for 1st..4th
}

// MatchSettings are the scoring-system settings of a hanchan.
type MatchSettings struct {
	StartingPoints int
	ReturnPoints   int // break-even; oka = (return - starting) x 4, to 1st
	Uma            UmaSettings
	Ties           TieMode
	Scoring        Rules // hand scoring (kiriage, honba values, ...)
}

// WRC2025Match: 30,000 start and return, no oka, uma +15/+5/-5/-15, ties
// split (RULES.md s14, s15, s19).
var WRC2025Match = MatchSettings{
	StartingPoints: 30000, ReturnPoints: 30000,
	Uma:     UmaSettings{Fixed: [4]float64{15, 5, -5, -15}},
	Ties:    SplitTies,
	Scoring: WRC2025,
}

// OkaP is the oka in P (1P = 1,000 points), paid to 1st.
func (m MatchSettings) OkaP() float64 {
	return float64(4*(m.ReturnPoints-m.StartingPoints)) / 1000
}

// GameState is the table before a hand: what a comeback question gives.
type GameState struct {
	RoundWind    Tile   // East or South (WRC has no West round)
	HandNumber   int    // 1-4: "South 4" is RoundWind South, HandNumber 4
	Dealer       int    // player 0-3; with normal rotation HandNumber-1
	Scores       [4]int // current points, riichi sticks already deducted
	Honba        int
	RiichiSticks int // deposits on the table (go to the winner)
}

func (g GameState) String() string {
	return fmt.Sprintf("%s %d, %d honba, %d sticks, scores %v", windName(g.RoundWind), g.HandNumber, g.Honba, g.RiichiSticks, g.Scores)
}

func windName(t Tile) string {
	return [...]string{"East", "South", "West", "North"}[t-East]
}

// SeatWind is player p's seat wind this hand: the dealer is East.
func (g GameState) SeatWind(p int) Tile {
	return East + Tile((p-g.Dealer+4)%4)
}

// Validate checks the state is well formed.
func (g GameState) Validate() error {
	switch {
	case !g.RoundWind.IsWind():
		return errors.New("round wind must be a wind")
	case g.HandNumber < 1 || g.HandNumber > 4:
		return errors.New("hand number must be 1-4")
	case g.Dealer != g.HandNumber-1:
		// The deal passes p1 -> p2 -> p3 -> p4 in each round (s9.6).
		return fmt.Errorf("in hand %d the dealer is p%d", g.HandNumber, g.HandNumber)
	case g.Honba < 0 || g.RiichiSticks < 0:
		return errors.New("honba and riichi sticks can't be negative")
	}
	return nil
}

// Standing is one player's result if the game ended with these scores.
type Standing struct {
	Score     int
	Placement int     // 1-4; tied players (SplitTies) share the best rank
	Tied      bool    // another player has the same score
	UmaOka    float64 // P from uma and oka (split when tied)
	Hanchan   float64 // (score - return)/1000 + UmaOka, unrounded (s10.3)
}

// Standings ranks final scores. Leftover riichi sticks go to no one (s9.3),
// so they don't appear here.
func Standings(scores [4]int, m MatchSettings) ([4]Standing, error) {
	// order[i] = player in rank i (0-based), best first; stable by seat.
	order := [4]int{0, 1, 2, 3}
	for i := 1; i < 4; i++ { // insertion sort: 4 items, stable
		for j := i; j > 0 && scores[order[j]] > scores[order[j-1]]; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	bonus, err := m.rankBonus(scores)
	if err != nil {
		return [4]Standing{}, err
	}
	var out [4]Standing
	for i := 0; i < 4; {
		j := i // players order[i..j-1] are tied
		for j < 4 && scores[order[j]] == scores[order[i]] {
			j++
		}
		avg := 0.0
		for k := i; k < j; k++ {
			avg += bonus[k]
		}
		avg /= float64(j - i)
		for k := i; k < j; k++ {
			p := order[k]
			st := Standing{Score: scores[p], Placement: i + 1, Tied: j-i > 1, UmaOka: avg}
			if m.Ties == SeatOrder {
				st.Placement, st.UmaOka = k+1, bonus[k]
			}
			st.Hanchan = float64(scores[p]-m.ReturnPoints)/1000 + st.UmaOka
			out[p] = st
		}
		i = j
	}
	return out, nil
}

// rankBonus is uma + oka for ranks 1..4.
func (m MatchSettings) rankBonus(scores [4]int) ([4]float64, error) {
	uma := m.Uma.Fixed
	if m.Uma.Floating {
		floats := 0
		for _, s := range scores {
			if s >= m.ReturnPoints {
				floats++
			}
		}
		row, ok := m.Uma.ByFloats[floats]
		if !ok {
			return uma, fmt.Errorf("floating uma table has no row for %d players at or above return", floats)
		}
		uma = row
	}
	uma[0] += m.OkaP()
	return uma, nil
}
