package content

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// R7 answer registry, module 5. init() adds to the registry in answers_test.go.
func init() {
	answers["q-learn-5-1-who-may-riichi"] = func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool {
			return strings.Contains(c.Text, "closed") && engine.IsTenpai(countsOf(t, c.Tiles))
		})
	}
	answers["q-learn-5-2-which-chi"] = func(t *testing.T, q Question) string {
		held, called := countsOf(t, q.PromptTiles), tile1(t, "5m") // "discards 5m"
		if !strings.Contains(q.Prompt, "5m") {
			t.Fatal("prompt must name the called tile")
		}
		return pick(t, q, func(c Choice) bool {
			ts := tilesOf(t, c.Tiles)
			if !isSequence(ts) {
				return false
			}
			need := countsOf(t, c.Tiles)
			need[called]--
			if need[called] < 0 {
				return false // the sequence does not contain the called tile
			}
			for k, n := range need {
				if n > held[k] {
					return false
				}
			}
			return true
		})
	}
	answers["q-learn-5-2-swap-call"] = func(t *testing.T, q Question) string {
		// Called 3p, completing 345p with 4p and 5p in hand (all stated in the prompt).
		if !strings.Contains(q.Prompt, "3p") || !strings.Contains(q.Prompt, "345p") {
			t.Fatal("prompt changed")
		}
		called, seq := tile1(t, "3p"), tilesOf(t, "345p")
		forbidden := map[engine.Tile]bool{called: true}
		lo, hi := seq[0].Number(), seq[2].Number()
		switch called.Number() {
		case lo:
			forbidden[tile1(t, string(rune('0'+hi+1))+"p")] = true
		case hi:
			forbidden[tile1(t, string(rune('0'+lo-1))+"p")] = true
		}
		return pick(t, q, func(c Choice) bool { return forbidden[tile1(t, c.Tiles)] })
	}
	answers["q-learn-5-3-which-ron"] = func(t *testing.T, q Question) string {
		waits := map[engine.Tile]bool{}
		for _, w := range engine.Waits(countsOf(t, q.PromptTiles)) {
			waits[w] = true
		}
		return pick(t, q, func(c Choice) bool { return waits[tile1(t, c.Tiles)] })
	}
	answers["q-learn-5-4-furiten-ron"] = func(t *testing.T, q Question) string {
		own := tile1(t, "1z")
		if own.Name() != "East wind" || !strings.Contains(q.Prompt, "East wind") {
			t.Fatal("prompt must say the own discard is the East wind")
		}
		furiten := false
		for _, w := range engine.Waits(countsOf(t, q.PromptTiles)) {
			furiten = furiten || w == own
		}
		return yesNo(t, q, !furiten)
	}
}

func commas(n int) string {
	s := strconv.Itoa(n)
	if len(s) > 3 {
		s = s[:len(s)-3] + "," + s[len(s)-3:]
	}
	return s
}

func closedRon(t *testing.T, conc, win string, riichi bool) engine.Win {
	return engine.Win{Concealed: countsOf(t, conc), WinTile: tile1(t, win),
		SeatWind: engine.South, RoundWind: engine.East, Riichi: riichi}
}

func chiMeld(t *testing.T, low string) engine.Meld {
	return engine.Meld{Kind: engine.Chi, Tile: tile1(t, low)}
}

// Module 6 answers.
func init() {
	answers["q-learn-6-1-kanchan"] = func(t *testing.T, q Question) string {
		w := waitsOf(t, q.PromptTiles)
		return pick(t, q, func(c Choice) bool { return w[tile1(t, c.Tiles)] })
	}
	answers["q-learn-6-1-two-waits"] = func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return len(waitsOf(t, c.Tiles)) == 2 })
	}
	answers["q-learn-6-2-count"] = func(t *testing.T, q Question) string {
		return byText(t, q, strconv.Itoa(len(waitsOf(t, q.PromptTiles))))
	}
	answers["q-learn-6-2-not-a-wait"] = func(t *testing.T, q Question) string {
		w := waitsOf(t, q.PromptTiles)
		return pick(t, q, func(c Choice) bool { return !w[tile1(t, c.Tiles)] })
	}
	answers["q-learn-6-3-tenpai"] = func(t *testing.T, q Question) string {
		return yesNo(t, q, engine.IsTenpai(countsOf(t, q.PromptTiles)))
	}
	answers["q-learn-6-3-can-ron"] = func(t *testing.T, q Question) string {
		// The prompt says: called 123p, waiting on 1m (the prompt tiles are 23m... + 1m wins).
		w := closedRon(t, "123m456p789s55z", "1m", false)
		w.Melds = []engine.Meld{chiMeld(t, "1p")}
		_, err := engine.Score(w, engine.WRC2025)
		if err != nil && err != engine.ErrNoYaku {
			t.Fatal(err)
		}
		return yesNo(t, q, err == nil)
	}
	answers["q-learn-6-4-which-yaku"] = func(t *testing.T, q Question) string {
		r, err := engine.Score(closedRon(t, q.PromptTiles, "5s", false), engine.WRC2025)
		if err != nil || len(r.Yaku) != 1 {
			t.Fatalf("%v %v", r.Yaku, err)
		}
		return pick(t, q, func(c Choice) bool { return strings.ToLower(c.Text) == r.Yaku[0].Name })
	}
	answers["q-learn-6-4-open-han"] = func(t *testing.T, q Question) string {
		w := closedRon(t, "456789m234p55s", "5s", false)
		w.Melds = []engine.Meld{chiMeld(t, "1m")}
		r, err := engine.Score(w, engine.WRC2025)
		if err != nil || !r.HasYaku(engine.YIttsu) {
			t.Fatalf("%v %v", r.Yaku, err)
		}
		return byText(t, q, strconv.Itoa(r.Han))
	}
	answers["q-learn-6-5-fu-closed"] = func(t *testing.T, q Question) string {
		r, err := engine.Score(closedRon(t, q.PromptTiles, "4s", true), engine.WRC2025)
		if err != nil {
			t.Fatal(err)
		}
		return byText(t, q, strconv.Itoa(r.Fu))
	}
	answers["q-learn-6-5-fu-open"] = func(t *testing.T, q Question) string {
		w := closedRon(t, q.PromptTiles, "8s", false)
		w.Melds = []engine.Meld{chiMeld(t, "2m")}
		r, err := engine.Score(w, engine.WRC2025)
		if err != nil {
			t.Fatal(err)
		}
		return byText(t, q, strconv.Itoa(r.Fu))
	}
	answers["q-learn-6-6-ron"] = func(t *testing.T, q Question) string {
		base, _ := engine.BaseValue(3, 40, engine.WRC2025)
		return byText(t, q, commas(engine.Pay(base, false, false, 0, 0, engine.WRC2025).Ron))
	}
	answers["q-learn-6-6-tsumo"] = func(t *testing.T, q Question) string {
		base, _ := engine.BaseValue(3, 40, engine.WRC2025)
		p := engine.Pay(base, false, true, 0, 0, engine.WRC2025)
		return byText(t, q, commas(p.TsumoNonDealer)+" each from the non-dealers, "+commas(p.TsumoDealer)+" from the dealer")
	}
	answers["q-learn-6-6-kiriage"] = func(t *testing.T, q Question) string {
		base, _ := engine.BaseValue(4, 30, engine.WRC2025)
		return byText(t, q, commas(engine.Pay(base, false, false, 0, 0, engine.WRC2025).Ron))
	}
	answers["q-learn-6-7-liable-tsumo"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(bigDragons(t, true, engine.West).Pay.ByPayer[engine.South]))
	}
	answers["q-learn-6-7-ron-split"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(bigDragons(t, false, engine.West).Pay.ByPayer[engine.West]))
	}
}

// bigDragons scores the dealer's Big Dragons hand from WRC §11.2.2 (no honba).
// South fed the last dragon; for a ron, discarder is the player who discards.
func bigDragons(t *testing.T, tsumo bool, discarder engine.Tile) engine.Result {
	w := engine.Win{Concealed: countsOf(t, "123p88s"), WinTile: tile1(t, "8s"), Tsumo: tsumo,
		Melds:    []engine.Meld{{Kind: engine.Pon, Tile: engine.Green}, {Kind: engine.Pon, Tile: engine.Red}, {Kind: engine.Pon, Tile: engine.White}},
		SeatWind: engine.East, RoundWind: engine.East,
		Liability: &engine.Liability{Yakuman: engine.YDaisangen, Liable: engine.South, Discarder: discarder}}
	r, err := engine.Score(w, engine.WRC2025)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// notenTotal is the exhaustive-draw payment, 3,000 in total (docs/RULES.md §10).
// The engine has no function for it yet, so the number is stated here.
const notenTotal = 3000

// Module 7: rules-doc answers that are plain arithmetic are recomputed.
func init() {
	answers["q-learn-7-1-dealer"] = func(t *testing.T, q Question) string {
		// Player 1 starts as dealer; the deal passes every hand. South 3 is the
		// 4+3 = 7th hand, so the dealer is player ((7-1) mod 4) + 1.
		hand := 4 + 3
		g := engine.GameState{RoundWind: engine.South, HandNumber: 3, Dealer: (hand - 1) % 4}
		if err := g.Validate(); err != nil {
			t.Fatal(err)
		}
		return byText(t, q, "Player "+strconv.Itoa(g.Dealer+1))
	}
	answers["q-learn-7-2-honba-ron"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(engine.Pay(500, false, false, 1, 0, engine.WRC2025).Total))
	}
	answers["q-learn-7-3-two-noten"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(notenTotal/2))
	}
	answers["q-learn-7-3-one-tenpai"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(notenTotal/1))
	}
}

func ordinal(n int) string { return [...]string{"", "1st", "2nd", "3rd", "4th"}[n] }

func standings(t *testing.T, scores [4]int) [4]engine.Standing {
	st, err := engine.Standings(scores, engine.WRC2025Match)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// Module 8 answers.
func init() {
	answers["q-learn-8-1-placements"] = func(t *testing.T, q Question) string {
		st := standings(t, [4]int{35000, 35000, 30000, 20000})
		var parts []string
		for _, s := range st {
			parts = append(parts, ordinal(s.Placement))
		}
		return byText(t, q, strings.Join(parts, ", "))
	}
	answers["q-learn-8-1-total"] = func(t *testing.T, q Question) string {
		return byText(t, q, commas(4*engine.WRC2025Match.StartingPoints))
	}
	// Final scores 41,200 / 33,000 / 28,300 / 17,500 (the prompts name them).
	hanchan := func(player int) func(*testing.T, Question) string {
		return func(t *testing.T, q Question) string {
			if !strings.Contains(q.Prompt, "41,200") || !strings.Contains(q.Prompt, "17,500") {
				t.Fatal("prompt must state the scores")
			}
			st := standings(t, [4]int{41200, 33000, 28300, 17500})
			return byText(t, q, strings.Replace(fmt.Sprintf("%+.1fP", st[player].Hanchan), "+-", "-", 1))
		}
	}
	answers["q-learn-8-2-first"] = hanchan(0)
	answers["q-learn-8-2-fourth"] = hanchan(3)
	answers["q-learn-8-2-tie"] = func(t *testing.T, q Question) string {
		st := standings(t, [4]int{35000, 35000, 30000, 20000})
		return byText(t, q, fmt.Sprintf("%+.0fP", st[0].UmaOka))
	}
	// South 4: p1 33,000, hero p2 30,000, p3 27,000, p4 (dealer) 30,000.
	solve := func(t *testing.T, q Question, from int) string {
		if !strings.Contains(q.Prompt, "33,000") {
			t.Fatal("prompt must state the scores")
		}
		g := engine.GameState{RoundWind: engine.South, HandNumber: 4, Dealer: 3, Scores: [4]int{33000, 30000, 27000, 30000}}
		sol, err := engine.Solve(g, 1, engine.Goal{Kind: engine.ReachPlacement, Placement: 1}, engine.WRC2025Match)
		if err != nil {
			t.Fatal(err)
		}
		r := sol.Ron(from)
		if !r.Reachable {
			t.Fatal("not reachable")
		}
		return byText(t, q, commas(r.Pay.Ron))
	}
	answers["q-learn-8-3-direct-hit"] = func(t *testing.T, q Question) string { return solve(t, q, 0) }
	answers["q-learn-8-3-other-ron"] = func(t *testing.T, q Question) string { return solve(t, q, 2) }
	answers["q-learn-8-3-uma-gap"] = func(t *testing.T, q Question) string {
		u := engine.WRC2025Match.Uma.Fixed
		return byText(t, q, fmt.Sprintf("%.0fP", u[0]-u[1]))
	}
}
