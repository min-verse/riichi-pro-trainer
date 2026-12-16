package content

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// rulesSections returns the numbers of the "## N." headings in docs/RULES.md.
func rulesSections(t *testing.T) map[string]bool {
	b, err := os.ReadFile("../../docs/RULES.md")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^## (\d+)\.`).FindAllStringSubmatch(string(b), -1) {
		out[m[1]] = true
	}
	return out
}

func hp(x float64) string { return fmt.Sprintf("%+.1fP", x) }

func parseScores(t *testing.T, q Question) [4]int {
	var sc [4]int
	for i, s := range strings.Split(tagVal(q, "scores"), ",") {
		fmt.Sscan(s, &sc[i])
	}
	return sc
}

// TestRulesQuestions checks that each of the 50 rules questions cites a real
// section of docs/RULES.md, and recomputes every arithmetic answer.
func TestRulesQuestions(t *testing.T) {
	_, all := load(t)
	sections := rulesSections(t)
	var qs []Question
	for _, q := range all {
		if strings.HasPrefix(q.ID, "q-rules-") {
			qs = append(qs, q)
		}
	}
	if len(qs) != 50 {
		t.Fatalf("%d questions, want 50", len(qs))
	}
	cite := regexp.MustCompile(`§(\d+)`)
	review, computed := 0, 0
	for _, q := range qs {
		if q.NeedsReview {
			review++
		}
		if q.Source.Kind != "rules-doc" || !strings.HasPrefix(q.Source.Citation, "docs/RULES.md §") {
			t.Errorf("%s: source %+v must cite docs/RULES.md", q.ID, q.Source)
			continue
		}
		head := strings.SplitN(q.Source.Citation, ";", 2)[0]
		nums := cite.FindAllStringSubmatch(head, -1)
		if len(nums) == 0 {
			t.Errorf("%s: no section cited", q.ID)
		}
		for _, m := range nums {
			if !sections[m[1]] {
				t.Errorf("%s: cites §%s, which is not a section of docs/RULES.md", q.ID, m[1])
			}
		}
		if !strings.HasPrefix(q.Topic, "train.t4.") && q.Topic != "train.t6.rules" {
			t.Errorf("%s: topic %s", q.ID, q.Topic)
		}
		if strings.Contains(q.Prompt, " means ") || q.Explanation == "" || len(q.GlossaryRefs) == 0 || len(q.Choices) < 3 {
			t.Errorf("%s: prompt/explanation/refs/choices", q.ID)
		}
		seen := map[string]bool{}
		for _, c := range q.Choices {
			if seen[c.Text] {
				t.Errorf("%s: duplicate choice %q", q.ID, c.Text)
			}
			seen[c.Text] = true
		}
		kind := q.Tags[0]
		if kind == "static" {
			continue
		}
		computed++
		answer := choiceText(q)
		switch kind {
		case "honba-ron", "honba-tsumo", "kiriage":
			base, _ := engine.BaseValue(tagInt(t, q, "han"), tagInt(t, q, "fu"), engine.WRC2025)
			switch kind {
			case "honba-ron":
				if want := money(engine.Pay(base, false, false, tagInt(t, q, "honba"), 0, engine.WRC2025).Total); answer != want {
					t.Errorf("%s: %s, engine %s", q.ID, answer, want)
				}
			case "kiriage":
				if want := money(engine.Pay(base, false, false, 0, 0, engine.WRC2025).Ron); answer != want {
					t.Errorf("%s: %s, engine %s", q.ID, answer, want)
				}
			default:
				h := tagInt(t, q, "honba")
				p := engine.Pay(base, false, true, h, 0, engine.WRC2025)
				// Each payer's share = base share + 100 per honba (RULES.md §6).
				want := fmt.Sprintf("%s from each non-dealer and %s from the dealer", money(p.TsumoNonDealer+100*h), money(p.TsumoDealer+100*h))
				if answer != want {
					t.Errorf("%s: %s, engine %s", q.ID, answer, want)
				}
			}
		case "hanchan", "uma-split":
			st, err := engine.Standings(parseScores(t, q), engine.WRC2025Match)
			if err != nil {
				t.Fatal(err)
			}
			who := tagInt(t, q, "player")
			want := hp(st[who].Hanchan)
			if kind == "uma-split" {
				want = hp(st[who].UmaOka)
			}
			if answer != want {
				t.Errorf("%s: %s, engine %s", q.ID, answer, want)
			}
		case "oka":
			m := engine.WRC2025Match
			m.StartingPoints, m.ReturnPoints = tagInt(t, q, "start"), tagInt(t, q, "return")
			if want := fmt.Sprintf("%.0fP", m.OkaP()); answer != want {
				t.Errorf("%s: %s, engine %s", q.ID, answer, want)
			}
		case "oka-hanchan":
			m := engine.WRC2025Match
			m.StartingPoints, m.ReturnPoints = tagInt(t, q, "start"), tagInt(t, q, "return")
			st, _ := engine.Standings(parseScores(t, q), m)
			if want := hp(st[tagInt(t, q, "player")].Hanchan); answer != want {
				t.Errorf("%s: %s, engine %s", q.ID, answer, want)
			}
		default:
			t.Errorf("%s: unknown kind %s", q.ID, kind)
		}
	}
	if computed != 10 {
		t.Errorf("%d computed questions, want 10", computed)
	}
	if review != 5 {
		t.Errorf("%d needs_review questions, want 5 (informal floating-uma table and the three-way tie)", review)
	}
}
