// Command genplacement writes data/questions/placement.json: the R9d quiz
// questions on placement strategy (training track T5). Every game state comes
// from the R4b generator (engine.GenerateDrill) and every answer from the R3c
// solver (engine.Solve), never typed by hand (CLAUDE.md working rule 6).
// The question tags carry the whole state, so api/content/placement_questions_test.go
// can re-derive each answer from the file alone.
//
// Run from riichi-pro-trainer/api:
//
//	go run ./cmd/genplacement -out ../data/questions/placement.json
//
// The output is deterministic (fixed seed).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2" // Go note: v2 is the current package; the engine's generator takes its *Rand
	"os"
	"sort"
	"strings"

	"riichi-pro-trainer/api/engine"
)

type choice struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type source struct {
	Kind     string `json:"kind"`
	Citation string `json:"citation"`
}
type question struct {
	ID           string   `json:"id"`
	Topic        string   `json:"topic"`
	Source       source   `json:"source"`
	NeedsReview  bool     `json:"needs_review"`
	Prompt       string   `json:"prompt"`
	Choices      []choice `json:"choices"`
	Correct      string   `json:"correct"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Tags         []string `json:"tags"`
	GlossaryRefs []string `json:"glossary_refs"`
}

// The informal floating-uma table of docs/RULES.md §17 (P for 1st..4th, keyed
// by the number of players at or above the return points). Needs review.
var floatTable = map[int][4]float64{
	1: {15, -3, -5, -7},
	2: {10, 5, -5, -10},
	3: {7, 5, 3, -15},
}

func matchFor(kind string) engine.MatchSettings {
	m := engine.WRC2025Match
	switch kind {
	case "oka":
		m.StartingPoints, m.ReturnPoints = 25000, 30000
	case "float":
		m.Uma = engine.UmaSettings{Floating: true, ByFloats: floatTable}
	}
	return m
}

func matchText(kind string) string {
	switch kind {
	case "oka":
		return "Scoring: start 25,000, return 30,000, so a 20P oka goes to 1st; fixed uma +15P/+5P/-5P/-15P; tied players split the uma and oka."
	case "float":
		return "Scoring: start and return 30,000, no oka; floating uma by how many players finish at or above 30,000: one player +15P/-3P/-5P/-7P, two players +10P/+5P/-5P/-10P, three players +7P/+5P/+3P/-15P; tied players split the uma."
	}
	return "Scoring (WRC): start and return 30,000, no oka, fixed uma +15P/+5P/-5P/-15P; tied players split the uma."
}

func ju(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func hv(h engine.HandValue) string { return h.String() }
func pf(x float64) string          { return fmt.Sprintf("%+.1fP", x) }

var seatName = [4]string{"East", "South", "West", "North"}

type plan struct {
	kind  string // min-tsumo, min-ron, best-way, uma-delta
	match string // wrc, oka, float
	exam  bool
}

func label(g engine.GameState, hero, p int) string {
	n := seatName[(p-g.Dealer+4)%4]
	switch {
	case p == hero && p == g.Dealer:
		return "You (East, dealer)"
	case p == hero:
		return "You (" + n + ")"
	case p == g.Dealer:
		return n + " (dealer)"
	}
	return n
}

func goalText(goal engine.Goal) string {
	if goal.Kind == engine.MinimizeUmaLoss {
		return "Goal: lose as little uma as possible, meaning the best uma and oka any single win can give you."
	}
	t := fmt.Sprintf("Goal: finish in place %d or better", goal.Placement)
	if goal.Placement == 1 {
		t = "Goal: finish 1st"
	}
	if goal.TiesCount {
		t += "; a tie for that place counts"
	} else {
		t += "; a tie does not count"
	}
	if goal.MaxFu > 0 {
		t += fmt.Sprintf("; the hand has at most %d fu", goal.MaxFu)
	}
	return t + "."
}

func statePrompt(d engine.Drill, mk string) string {
	g := d.State
	var sc []string
	for p := 0; p < 4; p++ {
		sc = append(sc, fmt.Sprintf("%s %s", label(g, d.Hero, p), ju(g.Scores[p])))
	}
	last := "This is the last hand of the game"
	if d.FinalByTimeLimit {
		last = "The time limit has passed, so this is the last hand of the game"
	}
	return fmt.Sprintf("%s %d, honba %d, riichi sticks on the table %d. Scores: %s. %s. %s %s If you win this hand the game ends. ",
		map[engine.Tile]string{engine.East: "East", engine.South: "South"}[g.RoundWind], g.HandNumber, g.Honba, g.RiichiSticks,
		strings.Join(sc, ", "), last, matchText(mk), goalText(d.Goal))
}

// handValue formats HandValue answer choices and builds distractors with a
// different base value, nearest in size first.
func distractors(correct engine.HandValue, maxFu int, tsumo bool) []engine.HandValue {
	var c []engine.HandValue
	for han := 1; han <= 4; han++ {
		for _, fu := range []int{20, 25, 30, 40, 50, 60, 70, 80, 90, 100} {
			switch {
			case maxFu > 0 && fu > maxFu, fu == 20 && (!tsumo || han < 2), fu == 25 && (han < 2 || tsumo && han < 3):
				continue
			}
			b, l := engine.BaseValue(han, fu, engine.WRC2025)
			c = append(c, engine.HandValue{Han: han, Fu: fu, Base: b, Limit: l})
		}
	}
	for _, han := range []int{5, 6, 8, 11, 13} {
		b, l := engine.BaseValue(han, 30, engine.WRC2025)
		c = append(c, engine.HandValue{Han: han, Base: b, Limit: l})
	}
	sort.SliceStable(c, func(i, j int) bool {
		return math.Abs(float64(c[i].Base-correct.Base)) < math.Abs(float64(c[j].Base-correct.Base))
	})
	var out []engine.HandValue
	seen := map[int]bool{correct.Base: true}
	for _, h := range c {
		if !seen[h.Base] && len(out) < 3 {
			seen[h.Base] = true
			out = append(out, h)
		}
	}
	return out
}

// apply is a second, simple implementation of "hero wins for hand h".
func apply(g engine.GameState, hero, from int, tsumo bool, h engine.HandValue) [4]int {
	p := engine.Pay(h.Base, hero == g.Dealer, tsumo, g.Honba, g.RiichiSticks, engine.WRC2025)
	s := g.Scores
	if !tsumo {
		s[from] -= p.Ron + 300*g.Honba
		s[hero] += p.Ron + 300*g.Honba
	} else {
		for k := range s {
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

// gap describes how far the hero is from the goal in `s`.
func gap(s [4]int, hero int, goal engine.Goal, m engine.MatchSettings) string {
	if goal.Kind == engine.MinimizeUmaLoss {
		st, _ := engine.Standings(s, m)
		return fmt.Sprintf("you finish place %d with uma and oka %s", st[hero].Placement, pf(st[hero].UmaOka))
	}
	var o []int
	for k, v := range s {
		if k != hero {
			o = append(o, v)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(o)))
	pl := goal.Placement
	if pl < 1 {
		pl = 1
	}
	rival := o[pl-1]
	switch d := s[hero] - rival; {
	case d > 0:
		return fmt.Sprintf("you have %s against %s for the player you must beat, ahead by %s", ju(s[hero]), ju(rival), ju(d))
	case d == 0:
		return fmt.Sprintf("you tie at %s with the player you must beat", ju(rival))
	default:
		return fmt.Sprintf("you have %s against %s for the player you must beat, short by %s", ju(s[hero]), ju(rival), ju(-d))
	}
}

type builder struct{ qs []question }

func (b *builder) tags(d engine.Drill, mk, kind string, from int) []string {
	g := d.State
	goal := "place" + fmt.Sprint(d.Goal.Placement)
	if d.Goal.Kind == engine.MinimizeUmaLoss {
		goal = "uma"
	}
	ties := 0
	if d.Goal.TiesCount {
		ties = 1
	}
	return []string{"kind:" + kind, "match:" + mk,
		fmt.Sprintf("round:%s", map[engine.Tile]string{engine.East: "E", engine.South: "S"}[g.RoundWind]),
		fmt.Sprintf("hand:%d", g.HandNumber), fmt.Sprintf("dealer:%d", g.Dealer),
		fmt.Sprintf("scores:%d,%d,%d,%d", g.Scores[0], g.Scores[1], g.Scores[2], g.Scores[3]),
		fmt.Sprintf("honba:%d", g.Honba), fmt.Sprintf("sticks:%d", g.RiichiSticks),
		fmt.Sprintf("hero:%d", d.Hero), "goal:" + goal, fmt.Sprintf("ties:%d", ties),
		fmt.Sprintf("maxfu:%d", d.Goal.MaxFu), fmt.Sprintf("from:%d", from)}
}

func (b *builder) finish(q question, correct string, texts []string, r *rand.Rand) {
	q.ID = fmt.Sprintf("q-placement-%03d", len(b.qs)+1)
	for pos, i := range r.Perm(len(texts)) {
		id := string(rune('a' + pos))
		q.Choices = append(q.Choices, choice{id, texts[i]})
		if texts[i] == correct {
			q.Correct = id
		}
	}
	b.qs = append(b.qs, q)
}

func wayName(g engine.GameState, hero int, req engine.Requirement) string {
	if req.Tsumo {
		return "Tsumo"
	}
	return "Ron off " + strings.Split(label(g, hero, req.RonFrom), " ")[0]
}

func scoreList(g engine.GameState, hero int, s [4]int) string {
	var out []string
	for p := range s {
		out = append(out, fmt.Sprintf("%s %s", label(g, hero, p), ju(s[p])))
	}
	return strings.Join(out, ", ")
}

func nowText(d engine.Drill) string {
	return fmt.Sprintf("Step 1, where you stand: if the game ended now you would be %s with %s points (hanchan %s).",
		[]string{"", "1st", "2nd", "3rd", "4th"}[d.Answer.Now.Placement], ju(d.State.Scores[d.Hero]), pf(d.Answer.Now.Hanchan))
}

func main() {
	out := flag.String("out", "../data/questions/placement.json", "output file")
	flag.Parse()
	var plans []plan
	add := func(n int, p plan) {
		for range n {
			plans = append(plans, p)
		}
	}
	add(5, plan{"min-tsumo", "wrc", true})
	add(4, plan{"min-tsumo", "wrc", false})
	add(2, plan{"min-tsumo", "oka", false})
	add(1, plan{"min-tsumo", "float", false})
	add(5, plan{"min-ron", "wrc", true})
	add(5, plan{"min-ron", "wrc", false})
	add(3, plan{"min-ron", "oka", false})
	add(1, plan{"min-ron", "float", false})
	add(4, plan{"best-way", "wrc", true})
	add(4, plan{"best-way", "wrc", false})
	add(2, plan{"best-way", "oka", false})
	add(8, plan{"uma-delta", "wrc", false})
	add(3, plan{"uma-delta", "oka", false})
	add(3, plan{"uma-delta", "float", false})
	if len(plans) != 50 {
		panic(len(plans))
	}
	b := &builder{}
	for qi, pl := range plans {
		m := matchFor(pl.match)
		for try := 0; ; try++ {
			if try > 2000 {
				panic(fmt.Sprintf("no drill for plan %d %+v", qi, pl))
			}
			r := rand.New(rand.NewPCG(20260918, uint64(qi*5000+try)))
			d, err := engine.GenerateDrill(r, engine.StateGenOptions{Match: m, ExamStyle: pl.exam})
			if err != nil || (pl.match == "float" && d.Answer.Now.Placement == 0) {
				continue
			}
			if b.try(qi, pl, d, r) {
				break
			}
		}
	}
	data, _ := json.MarshalIndent(b.qs, "", "  ")
	if err := os.WriteFile(*out, append(data, '\n'), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", len(b.qs), "questions to", *out)
}

// try builds the question for d, or returns false if d doesn't suit the plan.
func (b *builder) try(qi int, pl plan, d engine.Drill, r *rand.Rand) bool {
	g := d.State
	diff := "intermediate"
	switch {
	case pl.exam:
		diff = "exam"
	case pl.match == "float":
		diff = "advanced"
	}
	src := source{"engine", "api/engine Solve (solver.go) on a state from GenerateDrill (gamegen.go); assumptions in docs/RULES.md §23; payments docs/RULES.md §5, §6, §7"}
	q := question{Topic: "train.t5.min-hand", Source: src, NeedsReview: pl.match == "float", Difficulty: diff,
		GlossaryRefs: []string{"honba", "riichi-deposit", "placement", "ron", "tsumo"}}
	prompt := statePrompt(d, pl.match)
	var reqs []engine.Requirement
	for _, n := range d.Answer.Needs {
		if n.Reachable {
			reqs = append(reqs, n)
		}
	}
	switch pl.kind {
	case "min-tsumo", "min-ron":
		var req engine.Requirement
		if pl.kind == "min-tsumo" {
			req = d.Answer.Tsumo()
		} else {
			// Ron off a reachable opponent, chosen by the generator's random source.
			var opp []engine.Requirement
			for _, n := range reqs {
				if !n.Tsumo {
					opp = append(opp, n)
				}
			}
			if len(opp) == 0 {
				return false
			}
			req = opp[r.IntN(len(opp))]
		}
		if !req.Reachable {
			return false
		}
		ds := distractors(req.Hand, d.Goal.MaxFu, req.Tsumo)
		if len(ds) < 3 {
			return false
		}
		texts := []string{hv(req.Hand)}
		var lower *engine.HandValue
		for i := range ds {
			texts = append(texts, hv(ds[i]))
			if ds[i].Base < req.Hand.Base && (lower == nil || ds[i].Base > lower.Base) {
				lower = &ds[i]
			}
		}
		how := "by tsumo"
		if !req.Tsumo {
			how = "by ron off " + label(g, d.Hero, req.RonFrom)
		}
		q.Prompt = prompt + fmt.Sprintf("What is the smallest hand (han and fu, before honba and sticks) with which you reach the goal %s?", how)
		if d.Goal.Kind == engine.MinimizeUmaLoss {
			q.Prompt = prompt + fmt.Sprintf("What is the smallest hand (han and fu, before honba and sticks) that gets you that best uma and oka %s?", how)
		}
		step3 := ""
		if lower != nil {
			from := req.RonFrom
			s := apply(g, d.Hero, from, req.Tsumo, *lower)
			step3 = fmt.Sprintf(" Step 4, a smaller hand fails: %s would leave the scores at %s, where %s.", hv(*lower), scoreList(g, d.Hero, s), gap(s, d.Hero, d.Goal, matchFor(pl.match)))
		}
		wins := "Ron: the discarder pays the hand plus 300 per honba, and you take every riichi stick."
		if req.Tsumo {
			wins = "Tsumo: each opponent pays their share plus 100 per honba, and you take every riichi stick."
		}
		q.Explanation = nowText(d) + " Step 2, what the win does: " + wins +
			fmt.Sprintf(" Step 3, the answer: %s pays %s before honba (%s points of honba and %s points of sticks are added). The scores become %s and %s.",
				hv(req.Hand), req.Pay.Exam(), ju(g.Honba*map[bool]int{true: 100, false: 300}[req.Tsumo]), ju(1000*g.RiichiSticks), scoreList(g, d.Hero, req.Scores), gap(req.Scores, d.Hero, d.Goal, matchFor(pl.match))) +
			step3 + " The solver tried every hand value in order, so no smaller hand works."
		q.Tags = b.tags(d, pl.match, pl.kind, req.RonFrom)
		b.finish(q, hv(req.Hand), texts, r)
	case "best-way":
		if len(reqs) < 2 {
			return false
		}
		best, tie := reqs[0], false
		for _, n := range reqs[1:] {
			switch {
			case n.Hand.Base < best.Hand.Base:
				best, tie = n, false
			case n.Hand.Base == best.Hand.Base:
				tie = true
			}
		}
		if tie {
			return false
		}
		var texts []string
		for _, n := range d.Answer.Needs {
			texts = append(texts, wayName(g, d.Hero, n))
		}
		q.Topic = "train.t5.target"
		q.Prompt = prompt + "Which way of winning needs the smallest hand to reach the goal (compare the hand value, before honba and sticks)? Ways that cannot reach it with any hand are not the answer."
		var parts []string
		for _, n := range d.Answer.Needs {
			if n.Reachable {
				parts = append(parts, fmt.Sprintf("%s needs %s (%s)", wayName(g, d.Hero, n), hv(n.Hand), n.Pay.Exam()))
			} else {
				parts = append(parts, wayName(g, d.Hero, n)+" cannot reach it")
			}
		}
		q.Explanation = nowText(d) + " Step 2, for each way of winning the solver finds the smallest hand that reaches the goal (honba and sticks included): " +
			strings.Join(parts, "; ") + ". Step 3, the smallest is " + wayName(g, d.Hero, best) + " with " + hv(best.Hand) + ". A ron off the player you must beat also takes points from them, which is why it is often cheapest."
		q.Tags = b.tags(d, pl.match, pl.kind, -2)
		b.finish(q, wayName(g, d.Hero, best), texts, r)
	case "uma-delta":
		if len(reqs) == 0 {
			return false
		}
		req := reqs[r.IntN(len(reqs))]
		q.Topic = "train.t5.uma"
		q.GlossaryRefs = []string{"uma", "oka", "hanchan-score", "placement"}
		how := "tsumo"
		if !req.Tsumo {
			how = "a ron off " + label(g, d.Hero, req.RonFrom)
		}
		q.Prompt = prompt + fmt.Sprintf("You win with the smallest hand that reaches the goal, by %s. How much does your uma plus oka change compared with the game ending now (raw points not counted)?", how)
		correct := pf(req.UmaDelta)
		texts := []string{correct}
		for _, dd := range []float64{5, -5, 10, -10, 15} {
			if c := pf(req.UmaDelta + dd); len(texts) < 4 && c != correct {
				texts = append(texts, c)
			}
		}
		q.Explanation = nowText(d) + fmt.Sprintf(" Step 2, the win: %s with %s (%s) makes the scores %s.", map[bool]string{true: "tsumo", false: "ron"}[req.Tsumo], hv(req.Hand), req.Pay.Exam(), scoreList(g, d.Hero, req.Scores)) +
			fmt.Sprintf(" Step 3, the new result: place %d, uma and oka %s (before %s). Step 4, the change is %s.", req.After.Placement, pf(req.After.UmaOka), pf(d.Answer.Now.UmaOka), correct)
		if pl.match == "float" {
			q.Explanation += " The floating uma table is an informal source (docs/RULES.md §17), so this question needs review."
		}
		q.Tags = b.tags(d, pl.match, pl.kind, req.RonFrom)
		b.finish(q, correct, texts, r)
	}
	return true
}
