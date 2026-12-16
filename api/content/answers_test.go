package content

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// Every question whose source kind is "engine" has its answer recomputed
// here from the tiles, using the engine (CLAUDE.md working rule 6: if an
// answer can be computed, compute it). The JSON keeps the answer, because a
// quiz needs it; this test fails if the engine disagrees.

func tilesOf(t *testing.T, s string) []engine.Tile {
	t.Helper()
	p, err := engine.Parse(s)
	if err != nil {
		t.Fatalf("tiles %q: %v", s, err)
	}
	return p.Tiles
}

func countsOf(t *testing.T, s string) engine.Counts {
	t.Helper()
	c, err := engine.ParseCounts(s)
	if err != nil {
		t.Fatalf("tiles %q: %v", s, err)
	}
	return c
}

func tile1(t *testing.T, s string) engine.Tile {
	t.Helper()
	ts := tilesOf(t, s)
	if len(ts) != 1 {
		t.Fatalf("%q is not one tile", s)
	}
	return ts[0]
}

// pick returns the id of the one choice for which ok is true.
func pick(t *testing.T, q Question, ok func(Choice) bool) string {
	t.Helper()
	id := ""
	for _, c := range q.Choices {
		if ok(c) {
			if id != "" {
				t.Fatalf("%s: more than one choice matches", q.ID)
			}
			id = c.ID
		}
	}
	if id == "" {
		t.Fatalf("%s: no choice matches", q.ID)
	}
	return id
}

func byText(t *testing.T, q Question, text string) string {
	return pick(t, q, func(c Choice) bool { return c.Text == text })
}

func yesNo(t *testing.T, q Question, yes bool) string {
	if yes {
		return byText(t, q, "Yes")
	}
	return byText(t, q, "No")
}

func allTiles(t *testing.T, c Choice, pred func(engine.Tile) bool) bool {
	ts := tilesOf(t, c.Tiles)
	for _, x := range ts {
		if !pred(x) {
			return false
		}
	}
	return len(ts) > 0
}

// isSequence: three tiles of one numbered suit with consecutive numbers.
func isSequence(ts []engine.Tile) bool {
	if len(ts) != 3 || ts[0].IsHonor() {
		return false
	}
	for i := 1; i < 3; i++ {
		if ts[i].Suit() != ts[0].Suit() || ts[i].Number() != ts[i-1].Number()+1 {
			return false
		}
	}
	return true
}

func identical(ts []engine.Tile, n int) bool {
	if len(ts) != n {
		return false
	}
	for _, x := range ts {
		if x != ts[0] {
			return false
		}
	}
	return true
}

var codeInPrompt = regexp.MustCompile("`([0-9][mpsz])`")

// ronWin builds the open hand used by lessons 4.1 and 4.3: concealed
// 234567p345s55s plus one called group, won by ron on 4p (south seat, east round).
func ronWin(t *testing.T, m engine.Meld, indicators ...engine.Tile) engine.Win {
	return engine.Win{Concealed: countsOf(t, "234567p345s55s"), Melds: []engine.Meld{m},
		WinTile: tile1(t, "4p"), SeatWind: engine.South, RoundWind: engine.East, DoraIndicators: indicators}
}

var (
	pon9m   = func(t *testing.T) engine.Meld { return engine.Meld{Kind: engine.Pon, Tile: tile1(t, "9m")} }
	ponGrn  = func(t *testing.T) engine.Meld { return engine.Meld{Kind: engine.Pon, Tile: engine.Green} }
	chi123m = func(t *testing.T) engine.Meld { return engine.Meld{Kind: engine.Chi, Tile: tile1(t, "1m")} }
)

var answers = map[string]func(t *testing.T, q Question) string{
	"q-learn-1-1-honor-tile": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return tile1(t, c.Tiles).IsHonor() })
	},
	"q-learn-1-1-read-code": func(t *testing.T, q Question) string {
		m := codeInPrompt.FindStringSubmatch(q.Prompt)
		return byText(t, q, tile1(t, m[1]).Name())
	},
	"q-learn-1-2-copies": func(t *testing.T, q Question) string {
		return byText(t, q, strconv.Itoa(engine.CopiesPerKind))
	},
	"q-learn-1-2-count-left": func(t *testing.T, q Question) string {
		held := countsOf(t, q.PromptTiles)
		return byText(t, q, strconv.Itoa(engine.CopiesPerKind-int(held[tile1(t, "7s")])))
	},
	"q-learn-1-3-count-terminals": func(t *testing.T, q Question) string {
		n := 0
		for _, x := range tilesOf(t, q.PromptTiles) {
			if x.IsTerminal() {
				n++
			}
		}
		return byText(t, q, strconv.Itoa(n))
	},
	"q-learn-1-3-simple": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return tile1(t, c.Tiles).IsSimple() })
	},
	"q-learn-2-1-sequence": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return isSequence(tilesOf(t, c.Tiles)) })
	},
	"q-learn-2-1-name-it": func(t *testing.T, q Question) string {
		ts := tilesOf(t, q.PromptTiles)
		switch {
		case isSequence(ts):
			return byText(t, q, "A sequence")
		case identical(ts, 3):
			return byText(t, q, "A triplet")
		case identical(ts, 2):
			return byText(t, q, "A pair")
		}
		return byText(t, q, "None of these")
	},
	"q-learn-2-2-complete": func(t *testing.T, q Question) string {
		return yesNo(t, q, engine.IsComplete(countsOf(t, q.PromptTiles)))
	},
	"q-learn-2-2-near-miss": func(t *testing.T, q Question) string {
		return yesNo(t, q, engine.IsComplete(countsOf(t, q.PromptTiles)))
	},
	"q-learn-2-3-seven-pairs": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return engine.IsComplete(countsOf(t, c.Tiles)) })
	},
	"q-learn-2-3-thirteen-orphans": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return engine.IsComplete(countsOf(t, c.Tiles)) })
	},
	"q-learn-3-3-count-unseen": func(t *testing.T, q Question) string {
		// One 7s is face up in a discard pile: the prompt says so, and the
		// lesson's discards step shows it (checked in lesson_claims_test.go).
		held := countsOf(t, q.PromptTiles)
		return byText(t, q, strconv.Itoa(engine.CopiesPerKind-int(held[tile1(t, "7s")])-1))
	},
	"q-learn-4-1-which-wins": func(t *testing.T, q Question) string {
		melds := []engine.Meld{pon9m(t), ponGrn(t), chi123m(t)}
		wants := []string{"999m", "666z", "123m"}
		winner := ""
		for i, c := range q.Choices {
			if !regexp.MustCompile(wants[i]).MatchString(c.Text) {
				t.Fatalf("choice %s text %q should mention %s", c.ID, c.Text, wants[i])
			}
			if c.Tiles != "234567p345s55s" {
				t.Fatalf("choice %s tiles %q", c.ID, c.Tiles)
			}
			_, err := engine.Score(ronWin(t, melds[i]), engine.WRC2025)
			if err == nil {
				if winner != "" {
					t.Fatalf("two winning choices")
				}
				winner = c.ID
			} else if err != engine.ErrNoYaku {
				t.Fatal(err)
			}
		}
		return winner
	},
	"q-learn-4-2-tanyao": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool { return allTiles(t, c, engine.Tile.IsSimple) })
	},
	"q-learn-4-2-yakuhai": func(t *testing.T, q Question) string {
		return pick(t, q, func(c Choice) bool {
			ts := tilesOf(t, c.Tiles)
			return identical(ts, 3) && ts[0].IsDragon()
		})
	},
	"q-learn-4-3-can-it-win": func(t *testing.T, q Question) string {
		_, err := engine.Score(ronWin(t, pon9m(t), tile1(t, "4s")), engine.WRC2025)
		if err != engine.ErrNoYaku {
			t.Fatalf("expected no yaku, got %v", err)
		}
		return pick(t, q, func(c Choice) bool { return regexp.MustCompile(`^No`).MatchString(c.Text) })
	},
	"q-learn-4-3-total-han": func(t *testing.T, q Question) string {
		r, err := engine.Score(ronWin(t, ponGrn(t), tile1(t, "4s")), engine.WRC2025)
		if err != nil {
			t.Fatal(err)
		}
		return byText(t, q, strconv.Itoa(r.Han))
	},
	"q-learn-4-4-wrap":   doraAnswer,
	"q-learn-4-4-dragon": doraAnswer,
	"q-learn-4-4-two-indicators": func(t *testing.T, q Question) string {
		held := countsOf(t, q.PromptTiles)
		n := 0
		for _, ind := range []engine.Tile{tile1(t, "7p"), tile1(t, "7p")} {
			n += int(held[engine.DoraFromIndicator(ind)])
		}
		return byText(t, q, strconv.Itoa(n))
	},
}

func doraAnswer(t *testing.T, q Question) string {
	dora := engine.DoraFromIndicator(tile1(t, q.PromptTiles))
	return pick(t, q, func(c Choice) bool { return tile1(t, c.Tiles) == dora })
}

func TestComputedAnswers(t *testing.T) {
	_, qs := load(t)
	for _, q := range qs {
		compute, ok := answers[q.ID]
		if q.Source.Kind == "engine" && !ok && !strings.HasPrefix(q.ID, "q-waits-") && !strings.HasPrefix(q.ID, "q-defense-") && !strings.HasPrefix(q.ID, "q-rules-") && !strings.HasPrefix(q.ID, "q-placement-") { // Train banks have their own tests
			t.Errorf("%s claims an engine-computed answer but has no entry in answers_test.go", q.ID)
			continue
		}
		if !ok {
			continue
		}
		if got := compute(t, q); got != q.Correct {
			t.Errorf("%s: engine says %s, file says %s", q.ID, got, q.Correct)
		}
	}
	// A registry entry for a question that no longer exists is stale.
	have := map[string]bool{}
	for _, q := range qs {
		have[q.ID] = true
	}
	for id := range answers {
		if !have[id] && len(qs) > 0 {
			t.Logf("registry entry %s has no question yet", id)
		}
	}
}
