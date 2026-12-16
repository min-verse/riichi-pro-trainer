package content

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// tagVal returns the value of a "key:value" tag.
func tagVal(q Question, key string) string {
	for _, tag := range q.Tags {
		if strings.HasPrefix(tag, key+":") {
			return strings.TrimPrefix(tag, key+":")
		}
	}
	return ""
}

func tagInt(t *testing.T, q Question, key string) int {
	n, err := strconv.Atoi(tagVal(q, key))
	if err != nil {
		t.Fatalf("%s: tag %s: %v", q.ID, key, err)
	}
	return n
}

func hasTag(q Question, tag string) bool {
	for _, x := range q.Tags {
		if x == tag {
			return true
		}
	}
	return false
}

func choiceText(q Question) string {
	for _, c := range q.Choices {
		if c.ID == q.Correct {
			return c.Text
		}
	}
	return ""
}

func ron(han, fu int, dealer bool) int {
	base, _ := engine.BaseValue(han, fu, engine.WRC2025)
	return engine.Pay(base, dealer, false, 0, 0, engine.WRC2025).Ron
}

func money(n int) string {
	if n < 0 {
		return "-" + money(-n)
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// TestDefenseQuestions re-derives, from the file alone, every answer that can
// be computed. The generator (cmd/gendefense) is separate code.
func TestDefenseQuestions(t *testing.T) {
	_, all := load(t)
	var qs []Question
	for _, q := range all {
		if strings.HasPrefix(q.ID, "q-defense-") {
			qs = append(qs, q)
		}
	}
	if len(qs) != 50 {
		t.Fatalf("%d questions, want 50", len(qs))
	}
	kinds := map[string]int{}
	for _, q := range qs {
		kind := q.Tags[0]
		if kind == "push-fold" || kind == "defense" {
			kind = q.Tags[1]
		}
		kinds[kind]++
		if !strings.HasPrefix(q.Topic, "train.t6.") || q.Explanation == "" || len(q.GlossaryRefs) == 0 {
			t.Errorf("%s: topic/explanation/refs", q.ID)
		}
		judgment := hasTag(q, "judgment")
		if judgment != q.NeedsReview {
			t.Errorf("%s: needs_review=%v but judgment=%v", q.ID, q.NeedsReview, judgment)
		}
		if judgment && q.Source.Kind != "original" {
			t.Errorf("%s: judgment question must have an original source", q.ID)
		}
		if !judgment && q.Source.Kind == "original" {
			t.Errorf("%s: only judgment questions use an original source", q.ID)
		}
		if strings.Contains(q.Prompt, " means ") {
			t.Errorf("%s: prompt defines a term", q.ID)
		}
		switch kind {
		case "safe-tile":
			discards := countsOf(t, q.PromptTiles)
			for _, c := range q.Choices {
				if (discards[tile1(t, c.Tiles)] > 0) != (c.ID == q.Correct) {
					t.Errorf("%s: choice %s", q.ID, c.ID)
				}
			}
		case "unseen":
			hand := countsOf(t, q.PromptTiles)
			target := tile1(t, tagVal(q, "target"))
			seen := int(hand[target])
			if tile1(t, tagVal(q, "indicator")) == target {
				seen++
			}
			for _, code := range strings.Split(tagVal(q, "discards"), ",") {
				if !strings.Contains(q.Prompt, code) {
					t.Errorf("%s: prompt lacks discard %s", q.ID, code)
				}
				if tile1(t, code) == target {
					seen++
				}
			}
			if !strings.Contains(q.Prompt, target.Name()) || choiceText(q) != strconv.Itoa(engine.CopiesPerKind-seen) {
				t.Errorf("%s: answer %s, engine says %d", q.ID, choiceText(q), engine.CopiesPerKind-seen)
			}
		case "furiten-ron":
			hand := countsOf(t, q.PromptTiles)
			waits := waitsOf(t, q.PromptTiles)
			own := map[engine.Tile]bool{}
			for _, code := range strings.Split(tagVal(q, "own"), ",") {
				own[tile1(t, code)] = true
			}
			furiten := false
			for w := range waits {
				furiten = furiten || own[w]
			}
			d := tile1(t, tagVal(q, "discard"))
			want := "No"
			if waits[d] && !furiten {
				want = "Yes"
			}
			if !strings.Contains(q.Prompt, d.Name()) || choiceText(q) != want || hand.Total() != 13 {
				t.Errorf("%s: answer %s, engine says %s", q.ID, choiceText(q), want)
			}
		case "rules":
			if q.Source.Kind != "official" || q.Source.URL == "" {
				t.Errorf("%s: rules facts cite WRC", q.ID)
			}
		case "ev-choice", "ev-number":
			wh, wf, oh, of := tagInt(t, q, "winhan"), tagInt(t, q, "winfu"), tagInt(t, q, "opphan"), tagInt(t, q, "oppfu")
			pw, pd := tagInt(t, q, "pwin"), tagInt(t, q, "pdeal")
			ev := (pw*ron(wh, wf, false) - pd*ron(oh, of, tagVal(q, "oppdealer") == "true")) / 100
			if ev > -300 && ev < 300 {
				t.Errorf("%s: EV %d too close to call", q.ID, ev)
			}
			for _, want := range []string{fmt.Sprintf("%d%% chance to win", pw), fmt.Sprintf("%d han %d fu", wh, wf), fmt.Sprintf("%d han %d fu", oh, of)} {
				if !strings.Contains(q.Prompt, want) {
					t.Errorf("%s: prompt lacks %q", q.ID, want)
				}
			}
			if kind == "ev-choice" {
				want := "Fold"
				if ev > 0 {
					want = "Push"
				}
				if choiceText(q) != want {
					t.Errorf("%s: answer %s, EV %d", q.ID, choiceText(q), ev)
				}
			} else {
				sign := ""
				if ev > 0 {
					sign = "+"
				}
				if choiceText(q) != sign+money(ev) {
					t.Errorf("%s: answer %s, EV %d", q.ID, choiceText(q), ev)
				}
			}
		case "placement-ev":
			checkPlacement(t, q)
		case "judgment":
			if len(q.Choices) < 2 {
				t.Errorf("%s: choices", q.ID)
			}
		default:
			t.Errorf("%s: unknown kind %q", q.ID, kind)
		}
	}
	want := map[string]int{"safe-tile": 8, "unseen": 3, "furiten-ron": 3, "rules": 6, "ev-choice": 6, "ev-number": 6, "placement-ev": 12, "judgment": 6}
	for k, n := range want {
		if kinds[k] != n {
			t.Errorf("%s: %d questions, want %d", k, kinds[k], n)
		}
	}
}

// checkPlacement recomputes the expected hanchan score of pushing with the
// engine's Pay and Standings, written independently of the generator.
func checkPlacement(t *testing.T, q Question) {
	var sc [4]int
	for i, s := range strings.Split(tagVal(q, "scores"), ",") {
		sc[i], _ = strconv.Atoi(s)
		if !strings.Contains(q.Prompt, money(sc[i])) {
			t.Errorf("%s: prompt lacks score %d", q.ID, sc[i])
		}
	}
	if sc[0]+sc[1]+sc[2]+sc[3] != 119000 {
		t.Errorf("%s: scores plus the one stick must total 120,000", q.ID)
	}
	hero, from, riichi := tagInt(t, q, "hero"), tagInt(t, q, "from"), tagInt(t, q, "riichi")
	if hero == riichi || hero == from {
		t.Fatalf("%s: bad seats", q.ID)
	}
	pw, pd := tagInt(t, q, "pwin"), tagInt(t, q, "pdeal")
	const dealer = 3 // South 4: player 4 is the dealer
	score := func(s [4]int) float64 {
		st, err := engine.Standings(s, engine.WRC2025Match)
		if err != nil {
			t.Fatal(err)
		}
		return st[hero].Hanchan
	}
	win, loss := sc, sc
	w := ron(tagInt(t, q, "winhan"), tagInt(t, q, "winfu"), hero == dealer)
	win[hero] += w + 1000 // the winner also takes the stick
	win[from] -= w
	l := ron(tagInt(t, q, "opphan"), tagInt(t, q, "oppfu"), riichi == dealer)
	loss[riichi] += l + 1000
	loss[hero] -= l
	now := score(sc)
	gain := float64(pw)/100*(score(win)-now) + float64(pd)/100*(score(loss)-now)
	if gain < 0.8 && gain > -0.8 {
		t.Errorf("%s: gain %.2fP too close to call", q.ID, gain)
	}
	want := "Fold"
	if gain > 0 {
		want = "Push"
	}
	if choiceText(q) != want {
		t.Errorf("%s: answer %s, expected gain %+.2fP", q.ID, choiceText(q), gain)
	}
	for _, s := range []string{fmt.Sprintf("%d han %d fu", tagInt(t, q, "winhan"), tagInt(t, q, "winfu")), fmt.Sprintf("player %d and tenpai", hero+1)} {
		if !strings.Contains(q.Prompt, s) {
			t.Errorf("%s: prompt lacks %q", q.ID, s)
		}
	}
}
