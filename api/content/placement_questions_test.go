package content

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// placementState rebuilds the game state, hero, goal and match from a
// question's tags, so the answer can be re-derived from the file alone.
func placementState(t *testing.T, q Question) (engine.GameState, int, engine.Goal, engine.MatchSettings) {
	t.Helper()
	g := engine.GameState{RoundWind: engine.East, HandNumber: tagInt(t, q, "hand"),
		Dealer: tagInt(t, q, "dealer"), Honba: tagInt(t, q, "honba"), RiichiSticks: tagInt(t, q, "sticks")}
	if tagVal(q, "round") == "S" {
		g.RoundWind = engine.South
	}
	for i, s := range strings.Split(tagVal(q, "scores"), ",") {
		fmt.Sscan(s, &g.Scores[i])
	}
	goal := engine.Goal{Kind: engine.MinimizeUmaLoss, TiesCount: tagInt(t, q, "ties") == 1, MaxFu: tagInt(t, q, "maxfu")}
	if gv := tagVal(q, "goal"); gv != "uma" {
		goal.Kind = engine.ReachPlacement
		fmt.Sscan(strings.TrimPrefix(gv, "place"), &goal.Placement)
	}
	m := engine.WRC2025Match
	switch tagVal(q, "match") {
	case "oka":
		m.StartingPoints, m.ReturnPoints = 25000, 30000
	case "float":
		m.Uma = engine.UmaSettings{Floating: true, ByFloats: map[int][4]float64{
			1: {15, -3, -5, -7}, 2: {10, 5, -5, -10}, 3: {7, 5, 3, -15}}}
	}
	return g, tagInt(t, q, "hero"), goal, m
}

var handRe = regexp.MustCompile(`^(\d+) han(?: (\d+) fu)?`)

// winScores applies a win written separately from the solver (RULES.md §5-§7).
func winScores(g engine.GameState, hero, from int, tsumo bool, base int) [4]int {
	p := engine.Pay(base, hero == g.Dealer, tsumo, g.Honba, g.RiichiSticks, engine.WRC2025)
	s := g.Scores
	for k := range s {
		if k == hero {
			continue
		}
		var pay int
		switch {
		case tsumo && hero == g.Dealer:
			pay = p.TsumoAll + 100*g.Honba
		case tsumo && k == g.Dealer:
			pay = p.TsumoDealer + 100*g.Honba
		case tsumo:
			pay = p.TsumoNonDealer + 100*g.Honba
		case k == from:
			pay = p.Ron + 300*g.Honba
		}
		s[k] -= pay
		s[hero] += pay
	}
	s[hero] += 1000 * g.RiichiSticks
	return s
}

func wayLabel(g engine.GameState, req engine.Requirement) string {
	if req.Tsumo {
		return "Tsumo"
	}
	return "Ron off " + [4]string{"East", "South", "West", "North"}[(req.RonFrom-g.Dealer+4)%4]
}

func TestPlacementQuestions(t *testing.T) {
	_, all := load(t)
	var qs []Question
	for _, q := range all {
		if strings.HasPrefix(q.ID, "q-placement-") {
			qs = append(qs, q)
		}
	}
	if len(qs) != 50 {
		t.Fatalf("%d questions, want 50", len(qs))
	}
	kinds := map[string]int{}
	for _, q := range qs {
		kind := tagVal(q, "kind")
		kinds[kind]++
		g, hero, goal, m := placementState(t, q)
		if err := g.Validate(); err != nil {
			t.Errorf("%s: %v", q.ID, err)
			continue
		}
		sum := 1000 * g.RiichiSticks
		for _, s := range g.Scores {
			sum += s
			if s%100 != 0 {
				t.Errorf("%s: score %d is not in hundreds", q.ID, s)
			}
		}
		if sum != 4*m.StartingPoints {
			t.Errorf("%s: scores plus sticks = %d, want %d", q.ID, sum, 4*m.StartingPoints)
		}
		if q.NeedsReview != (tagVal(q, "match") == "float") {
			t.Errorf("%s: needs_review must be true exactly for the informal floating uma table", q.ID)
		}
		if !strings.HasPrefix(q.Explanation, "Step 1") || !strings.Contains(q.Explanation, "Step 3") || len(q.Choices) != 4 || q.Source.Kind != "engine" {
			t.Errorf("%s: explanation, choices or source", q.ID)
		}
		seen := map[string]bool{}
		for _, c := range q.Choices {
			if seen[c.Text] {
				t.Errorf("%s: duplicate choice %q", q.ID, c.Text)
			}
			seen[c.Text] = true
		}
		sol, err := engine.Solve(g, hero, goal, m)
		if err != nil {
			t.Fatalf("%s: %v", q.ID, err)
		}
		answer := choiceText(q)
		from := tagInt(t, q, "from")
		switch kind {
		case "min-tsumo", "min-ron":
			req := sol.Tsumo()
			if kind == "min-ron" {
				req = sol.Ron(from)
			}
			if !req.Reachable || answer != req.Hand.String() {
				t.Errorf("%s: answer %q, solver %q", q.ID, answer, req.Hand)
				continue
			}
			// Independent check: apply each listed hand with separate code.
			for _, c := range q.Choices {
				m := handRe.FindStringSubmatch(c.Text)
				han, fu := 0, 30
				fmt.Sscan(m[1], &han)
				if m[2] != "" {
					fmt.Sscan(m[2], &fu)
				}
				base, _ := engine.BaseValue(han, fu, engine.WRC2025)
				s := winScores(g, hero, req.RonFrom, req.Tsumo, base)
				st, _ := engine.Standings(s, matchOf(t, q))
				switch {
				case c.Text == answer:
					if goal.Kind == engine.ReachPlacement && !placeOK(s, hero, goal) {
						t.Errorf("%s: the answer %s does not reach the goal (%v)", q.ID, c.Text, s)
					}
					if goal.Kind == engine.MinimizeUmaLoss && st[hero].UmaOka < req.After.UmaOka {
						t.Errorf("%s: the answer does not give the best uma", q.ID)
					}
				case base < req.Hand.Base:
					if goal.Kind == engine.ReachPlacement && placeOK(s, hero, goal) {
						t.Errorf("%s: smaller hand %s also reaches the goal", q.ID, c.Text)
					}
					if goal.Kind == engine.MinimizeUmaLoss && st[hero].UmaOka >= req.After.UmaOka {
						t.Errorf("%s: smaller hand %s gives the same uma", q.ID, c.Text)
					}
				case base == req.Hand.Base:
					t.Errorf("%s: choice %s is worth the same as the answer", q.ID, c.Text)
				}
			}
		case "best-way":
			var best *engine.Requirement
			for i, n := range sol.Needs {
				if n.Reachable && (best == nil || n.Hand.Base < best.Hand.Base) {
					best = &sol.Needs[i]
				}
			}
			for i, n := range sol.Needs {
				if n.Reachable && &sol.Needs[i] != best && n.Hand.Base == best.Hand.Base {
					t.Errorf("%s: tie between ways", q.ID)
				}
			}
			if answer != wayLabel(g, *best) {
				t.Errorf("%s: answer %q, solver %q", q.ID, answer, wayLabel(g, *best))
			}
		case "uma-delta":
			req := sol.Tsumo()
			if from >= 0 {
				req = sol.Ron(from)
			}
			if want := fmt.Sprintf("%+.1fP", req.UmaDelta); !req.Reachable || answer != want {
				t.Errorf("%s: answer %q, solver %q", q.ID, answer, want)
			}
		default:
			t.Errorf("%s: unknown kind %q", q.ID, kind)
		}
	}
	for k, want := range map[string]int{"min-tsumo": 12, "min-ron": 14, "best-way": 10, "uma-delta": 14} {
		if kinds[k] != want {
			t.Errorf("%d %s questions, want %d", kinds[k], k, want)
		}
	}
}

func matchOf(t *testing.T, q Question) engine.MatchSettings {
	_, _, _, m := placementState(t, q)
	return m
}

// placeOK checks a placement goal directly: count the players the hero does
// not beat (a tie counts against the hero unless ties count).
func placeOK(s [4]int, hero int, goal engine.Goal) bool {
	notBeaten := 0
	for k := range s {
		if k != hero && (s[k] > s[hero] || (s[k] == s[hero] && !goal.TiesCount)) {
			notBeaten++
		}
	}
	return notBeaten < goal.Placement
}
