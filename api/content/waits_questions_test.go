package content

import (
	"sort"
	"strconv"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// TestWaitsQuestions re-derives every answer in data/questions/waits.json
// from the tiles with the engine. The generator (cmd/genwaits) also uses the
// engine, so this test is deliberately written separately and works only
// from what is in the file.
func TestWaitsQuestions(t *testing.T) {
	_, all := load(t)
	var qs []Question
	for _, q := range all {
		if strings.HasPrefix(q.ID, "q-waits-") {
			qs = append(qs, q)
		}
	}
	if len(qs) != 50 {
		t.Fatalf("%d waits questions, want 50", len(qs))
	}
	counts := map[string]int{}
	traps := 0
	for _, q := range qs {
		kind := q.Tags[0]
		counts[q.Topic]++
		if !strings.HasPrefix(q.Topic, "train.t1.") || q.NeedsReview || q.Source.Kind != "engine" {
			t.Errorf("%s: topic %s, review %v, source %s", q.ID, q.Topic, q.NeedsReview, q.Source.Kind)
		}
		if q.Explanation == "" || len(q.GlossaryRefs) == 0 {
			t.Errorf("%s: needs an explanation and glossary refs", q.ID)
		}
		// Riichi terms are used without definitions in prompts.
		if strings.Contains(q.Prompt, "means") || strings.Contains(q.Prompt, "(a ") {
			t.Errorf("%s: prompt seems to define a term: %q", q.ID, q.Prompt)
		}
		correct := ""
		for _, c := range q.Choices {
			if c.ID == q.Correct {
				correct = c.Text
			}
		}
		waits := map[engine.Tile]bool{} // which-hand questions have no prompt hand
		if q.PromptTiles != "" {
			waits = waitsOf(t, q.PromptTiles)
		}
		hasTile := func(c Choice) bool { return waits[tile1(t, c.Tiles)] }
		switch kind {
		case "which-tile":
			for _, c := range q.Choices {
				if hasTile(c) != (c.ID == q.Correct) {
					t.Errorf("%s: choice %s wait=%v", q.ID, c.ID, hasTile(c))
				}
			}
		case "not-a-wait":
			for _, c := range q.Choices {
				if hasTile(c) == (c.ID == q.Correct) {
					t.Errorf("%s: choice %s wait=%v", q.ID, c.ID, hasTile(c))
				}
			}
		case "count":
			if correct != itoa(len(waits)) {
				t.Errorf("%s: answer %s, engine counts %d", q.ID, correct, len(waits))
			}
		case "which-hand":
			var target engine.Tile
			for _, tag := range q.Tags {
				if strings.HasPrefix(tag, "tile:") {
					target = tile1(t, strings.TrimPrefix(tag, "tile:"))
				}
			}
			if !strings.Contains(q.Prompt, target.Name()) {
				t.Errorf("%s: prompt does not name %s", q.ID, target.Name())
			}
			for _, c := range q.Choices {
				if waitsOf(t, c.Tiles)[target] != (c.ID == q.Correct) {
					t.Errorf("%s: hand %s wrong", q.ID, c.ID)
				}
			}
		case "waits-set":
			digits := false
			for _, tag := range q.Tags {
				digits = digits || tag == "format:digits"
			}
			var ws []engine.Tile
			for w := range waits {
				ws = append(ws, w)
			}
			sort.Slice(ws, func(i, j int) bool { return ws[i] < ws[j] })
			want := ""
			for i, w := range ws {
				if digits {
					want += itoa(w.Number())
				} else {
					if i > 0 {
						want += " "
					}
					want += itoa(w.Number()) + string(rune(w.Suit().Letter()))
				}
			}
			if correct != want {
				t.Errorf("%s: answer %q, engine says %q", q.ID, correct, want)
			}
			seen := map[string]bool{}
			for _, c := range q.Choices {
				if seen[c.Text] {
					t.Errorf("%s: duplicate choice %q", q.ID, c.Text)
				}
				seen[c.Text] = true
			}
			if digits {
				// Single suit, exam format.
				suits := map[engine.Suit]bool{}
				for _, x := range tilesOf(t, q.PromptTiles) {
					suits[x.Suit()] = true
				}
				if len(suits) != 1 {
					t.Errorf("%s: chinitsu hand uses %d suits", q.ID, len(suits))
				}
			}
			// The four-copy trap tag is right, and the trap tile is not in the answer.
			sw := engine.StructuralWaits(countsOf(t, q.PromptTiles))
			trap := len(sw) != len(waits)
			tagged := false
			for _, tag := range q.Tags {
				tagged = tagged || tag == "four-copy-trap"
			}
			if trap != tagged {
				t.Errorf("%s: trap=%v tag=%v", q.ID, trap, tagged)
			}
			if tagged {
				traps++
			}
		default:
			t.Errorf("%s: unknown kind %q", q.ID, kind)
		}
		if n := countsOf(t, q.PromptTiles+"1m").Total(); q.PromptTiles != "" && n != 14 && n != 11 && n != 8 && n != 5 && n != 2 {
			t.Errorf("%s: prompt hand has %d tiles", q.ID, n-1)
		}
	}
	if counts["train.t1.simple"] != 15 || counts["train.t1.complex"] != 15 || counts["train.t1.chinitsu"] != 20 {
		t.Errorf("topic counts %v", counts)
	}
	if traps < 6 {
		t.Errorf("only %d four-copy trap questions", traps)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
