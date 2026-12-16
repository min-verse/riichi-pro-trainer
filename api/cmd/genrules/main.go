// Command genrules writes data/questions/rules-match.json: the R9c quiz
// questions on rules, honba, renchan, seat selection, uma, oka and exam
// topics. Every question cites a section of docs/RULES.md. Answers that are
// arithmetic (payments, hanchan scores, oka) are computed with the engine;
// the rest restate the cited rule text and are checked against RULES.md by
// api/content/rules_questions_test.go (the cited section must exist).
//
// Run from riichi-pro-trainer/api:
//
//	go run ./cmd/genrules -out ../data/questions/rules-match.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"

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

// st is a question whose answer restates a rule. correct is listed first and
// the choices are shuffled when written.
type st struct {
	topic, sec, diff string
	prompt, correct  string
	wrong            []string
	expl             string
	refs             []string
	review           bool
}

func ju(n int) string { // thousands separator
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

var statics = []st{
	// --- honba (§6)
	{"honba", "§6", "beginner", "When is a honba added to the table?", "After a dealer win, or after any exhaustive draw",
		[]string{"Only after a dealer win", "Only after an exhaustive draw in which the dealer is tenpai", "After every hand"},
		"A honba is added each time East wins or the hand ends in a draw, whether or not East is tenpai.", []string{"honba", "exhaustive-draw"}, false},
	{"honba", "§6", "beginner", "When are all the honba removed?", "When a player other than the dealer wins",
		[]string{"When the dealer is noten at an exhaustive draw", "At the start of the South round", "When someone collects the riichi sticks"},
		"All honba are removed when a player other than East wins.", []string{"honba"}, false},
	{"honba", "§6, §10", "intermediate", "Do honba change the payments between noten and tenpai players at an exhaustive draw?", "No",
		[]string{"Yes, 300 per honba from each noten player", "Yes, 100 per honba from each noten player"},
		"Honba do not affect noten payments. They only add to a win.", []string{"honba", "tenpai-payment"}, false},
	{"honba", "§6, §11", "intermediate", "A hand ends in an exhaustive draw and the dealer is noten. What happens to the seats and to the honba?", "The seats rotate and a honba is added",
		[]string{"The dealer stays and a honba is added", "The seats rotate and the honba are removed", "The dealer stays and the honba are removed"},
		"The dealer stays only when tenpai, so the seats rotate. But every exhaustive draw adds a honba, even with the dealer noten.", []string{"honba", "renchan"}, false},
	{"honba", "§6", "intermediate", "Is there a two-han minimum when five or more honba are on the table?", "No",
		[]string{"Yes, a win needs at least 2 han", "Yes, but dora count toward it", "Yes, but only for the dealer"},
		"There is no two-han minimum at 5+ honba in WRC; it appears only as an optional rule.", []string{"honba"}, false},
	// --- renchan (§11, §13)
	{"renchan", "§11", "beginner", "When does the dealer stay as dealer (renchan)?", "When the dealer wins, or nobody wins and the dealer is tenpai",
		[]string{"Only when the dealer wins", "Whenever the hand ends in an exhaustive draw", "When the dealer is the leader"},
		"East keeps the deal if East wins, or if nobody wins and East is tenpai.", []string{"renchan", "tenpai"}, false},
	{"renchan", "§11", "beginner", "When do the seats rotate?", "When another player wins, or nobody wins and the dealer is noten",
		[]string{"After every hand", "Only when another player wins", "When the dealer loses more than 3,000 points"},
		"The seats rotate when a non-dealer wins, or when a draw ends with the dealer noten.", []string{"renchan", "noten"}, false},
	{"renchan", "§11", "beginner", "When the seats rotate, who becomes the new East?", "The South player",
		[]string{"The North player", "The player with the most points", "The player who won the hand"},
		"South becomes East, and the other players become South, West, and North in turn.", []string{"dealer", "seat-wind"}, false},
	{"renchan", "§11", "intermediate", "When does a round end?", "When the player who was East at its start becomes East again",
		[]string{"After eight hands", "After four hands, whatever happens", "When one player reaches 40,000 points"},
		"A round ends when the initial East player becomes East again. Honba are tracked separately and do not end or start a round.", []string{"round", "renchan"}, false},
	{"game-length", "§13", "intermediate", "The dealer wins the last hand of the South round while leading. What happens?", "Play continues and the dealer stays dealer",
		[]string{"The game ends at once", "The game ends only if the dealer leads by 10,000 or more", "The dealer must give up the deal and the game ends"},
		"WRC has no agari yame: a winning dealer cannot stop the game, so play continues as renchan.", []string{"agari-yame", "renchan"}, false},
	{"game-length", "§13", "beginner", "Which rounds make up a hanchan in WRC?", "An East round and a South round, with no West round",
		[]string{"East, South, and West rounds", "An East round only", "East and South rounds, plus a West round if scores are close"},
		"A hanchan is the East round plus the South round. There is no West round.", []string{"hanchan"}, false},
	// --- seat selection (§12)
	{"seat-selection", "§12", "intermediate", "Which tiles are used in the traditional seat draw?", "One of each wind plus an odd and an even number tile (usually the 1 and 2 of circles)",
		[]string{"Only the four wind tiles", "Two of each wind", "The four winds and the three dragons"},
		"The six tiles are the four winds plus one odd and one even number tile.", []string{"temporary-east"}, false},
	{"seat-selection", "§12", "intermediate", "In the traditional draw, who rolls the dice to find the temporary East seat?", "The player opposite the one who shuffled the tiles",
		[]string{"The player who shuffled the tiles", "The player on the shuffler's left", "The organizer"},
		"One player shuffles the six tiles face down; the player opposite rolls two dice and counts off as for breaking the wall.", []string{"temporary-east"}, false},
	{"seat-selection", "§12", "intermediate", "In the traditional draw the dice roll was odd. From which end of the row are the winds dealt?", "From the end with the odd number tile",
		[]string{"From the end with the even number tile", "From the left end", "From the right end"},
		"If the roll was even, deal from the even end; if odd, from the odd end.", []string{"temporary-east"}, false},
	{"seat-selection", "§12", "intermediate", "After everyone has moved to the seat of their wind, how is the first East player found?", "Temporary East rolls two dice again and counts counter-clockwise",
		[]string{"The player with the East tile stays East", "The player opposite temporary East becomes East", "The tiles are drawn again"},
		"Temporary East rolls the dice once more and counts counter-clockwise to find the first East player.", []string{"temporary-east"}, false},
	{"seat-selection", "§12", "beginner", "In the direct draw, who picks a wind tile last?", "The player who shuffled the tiles",
		[]string{"The player who will be East", "The oldest player", "The player with the highest rating"},
		"The four wind tiles are shuffled face down; each player picks one, with the shuffler picking last.", []string{"temporary-east"}, false},
	{"seat-selection", "§12", "beginner", "After the seats are drawn, where do the other winds sit relative to East?", "South on East's right, West across, North on East's left",
		[]string{"South on East's left, West across, North on East's right", "South across, West on East's right, North on East's left", "In any order the players choose"},
		"After the draw, South sits on East's right, West across, and North on East's left.", []string{"seat-wind"}, false},
	// --- uma and oka
	{"uma", "§14", "beginner", "What is the WRC uma?", "+15P, +5P, -5P, and -15P for 1st to 4th",
		[]string{"+20P, +10P, -10P, and -20P", "+30P, +10P, -10P, and -30P", "+12P, +4P, -4P, and -12P"},
		"WRC uses a fixed uma of +15P / +5P / -5P / -15P, where 1P is 1,000 points.", []string{"uma"}, false},
	{"oka", "§14", "beginner", "How much oka does WRC use?", "None: the oka is 0",
		[]string{"20P to 1st", "10P to 1st", "5P to 1st"},
		"WRC starts at 30,000 and returns at 30,000, so there is no oka.", []string{"oka", "starting-points", "return-points"}, false},
	{"oka", "§16", "advanced", "In the optional oka rule (start 25,000, goal 30,000), who receives the oka?", "The final winner; tied winners split it",
		[]string{"Every player in proportion to their score", "The player with the most points at the half-way mark", "The dealer of the last hand"},
		"The optional rule gives the 20P oka to the player who finishes first; if first place is tied, they split it.", []string{"oka"}, false},
	// --- floating uma (§17)
	{"floating-uma", "§17, §14", "intermediate", "Does WRC use a floating uma?", "No: its uma is fixed and depends only on rank",
		[]string{"Yes, it depends on how many players are above 30,000", "Yes, but only in the South round", "Only for tied players"},
		"WRC has no floating uma. Its uma is fixed by rank.", []string{"floating-uma", "uma"}, false},
	{"floating-uma", "§17", "advanced", "What does a floating uma depend on?", "How many players finish above the return points",
		[]string{"Only the placement of each player", "How many honba were played", "The dealer's final score"},
		"In a floating uma the uma depends on how many players finish above the return points (the base, usually 30,000). RULES.md takes this definition from informal sources.", []string{"floating-uma"}, true},
	{"floating-uma", "§17", "advanced", "An informal floating-uma table lists +15,000 / -3,000 / -5,000 / -7,000 when exactly one player is above the base. What does 1st place get in that row?", "+15P",
		[]string{"+10P", "+7P", "+5P"},
		"With one player above the base, the table gives 1st +15,000. The table comes from an informal page, so it is not a rule.", []string{"floating-uma"}, true},
	{"floating-uma", "§17", "advanced", "In the same informal table, with exactly two players above the base, how much uma does 2nd place get?", "+5P",
		[]string{"+10P", "-5P", "+3P"},
		"With two players above the base the row is +10,000 / +5,000 / -5,000 / -10,000. Informal source: needs review.", []string{"floating-uma"}, true},
	{"floating-uma", "§17", "advanced", "In the same informal table, with exactly three players above the base, how much uma does 4th place get?", "-15P",
		[]string{"-10P", "-7P", "-5P"},
		"With three players above the base the row is +7,000 / +5,000 / +3,000 / -15,000. Informal source: needs review.", []string{"floating-uma"}, true},
	// --- game length (§13), tie-breaks (§15)
	{"game-length", "§13", "intermediate", "The time-limit gong sounds in the middle of a hand. How many more hands are played after it?", "The current hand is finished, then one more",
		[]string{"The current hand is finished and the game ends", "The current hand is canceled", "Two more hands after the current one"},
		"When the gong sounds, finish the current hand, then play one more.", []string{"hanchan"}, false},
	{"game-length", "§13", "intermediate", "The time-limit gong sounds just after a hand has ended (and the South round is not over). How many more hands are played?", "Two more",
		[]string{"One more", "None: the game ends", "Four more"},
		"If a hand has just ended, two more hands are played.", []string{"hanchan"}, false},
	{"game-length", "§13", "intermediate", "A player's score drops below zero. What happens?", "Nothing special: play continues with negative scores",
		[]string{"The game ends at once", "The player is out and the others continue", "The player must stop declaring riichi for the rest of the game"},
		"WRC has no bankruptcy. Play continues, and the referee lends sticks and records the debt.", []string{"bankruptcy"}, false},
	{"game-length", "§13", "advanced", "A time limit is used and the gong has sounded. Hands after the gong are played only if...", "the South round is not yet over",
		[]string{"the dealer is not the leader", "a player is still below 30,000", "the players agree"},
		"Hands after the gong are played only if the South round isn't over.", []string{"hanchan"}, false},
	{"tie-break", "§15", "advanced", "The recommended first tie-breaker for tournament rankings is...", "the most first places",
		[]string{"the fewest fourth places", "the highest-scoring hanchan", "a coin toss"},
		"The recommended order: most first places, fewest fourth places, highest-scoring hanchan, then a coin toss.", []string{"placement"}, false},
	// --- exam rules topics
	{"exam", "§3", "exam", "How many fu is the pair of a double wind (the seat wind that is also the round wind) worth in WRC?", "2 fu",
		[]string{"4 fu", "0 fu", "6 fu"},
		"A value-honor pair is 2 fu, and a double-wind pair is also 2 fu, not 4.", []string{"double-wind", "fu"}, false},
	{"exam", "§1, §10", "exam", "Which abortive draws are used in WRC?", "None",
		[]string{"Four riichi and four quads", "Nine terminals only", "Four winds only"},
		"WRC has no abortive draws. A hand ends with a win or an exhaustive draw.", []string{"abortive-draw"}, false},
	{"exam", "§1, §9", "exam", "A player is tenpai for thirteen orphans and another player declares a concealed quad. Can the thirteen orphans player win by robbing it?", "No",
		[]string{"Yes, thirteen orphans is the one exception", "Yes, but only if they are the dealer", "Only if they are in riichi"},
		"A concealed quad cannot be robbed, even for thirteen orphans.", []string{"kokushi", "ron"}, false},
	{"exam", "§7", "exam", "After declaring riichi, when may a player declare a concealed quad?", "Only with the tile just drawn, if it changes neither the hand structure nor the wait",
		[]string{"Never", "With any four identical tiles in the hand", "Only if it does not change the yaku"},
		"After riichi, a concealed quad is allowed only if it uses the drawn tile and changes neither the structure nor the wait. Changing the yaku is allowed.", []string{"riichi", "quad"}, false},
	{"exam", "§7", "exam", "A player has fewer than 1,000 points. May they declare riichi?", "Yes, and their score goes negative",
		[]string{"No, they need at least 1,000 points", "Only as the dealer", "Only in the South round"},
		"Riichi is allowed below 1,000 points; the score becomes negative after the deposit.", []string{"riichi", "riichi-deposit"}, false},
	{"exam", "§7", "exam", "May a furiten player declare riichi?", "Yes",
		[]string{"No", "Only in the East round", "Only if the furiten is temporary"},
		"WRC allows riichi while furiten.", []string{"riichi", "furiten"}, false},
	{"exam", "§7, §1", "exam", "No tiles are left in the live wall. May a player still declare riichi?", "Yes, even with no tiles left (the 2025 clarification)",
		[]string{"No, never with fewer than four tiles left", "Only with exactly one tile left", "Only the dealer"},
		"Riichi is allowed with fewer than four tiles in the live wall, including none, per the clarification.", []string{"riichi", "live-wall"}, false},
	{"exam", "§7", "exam", "A player's riichi discard is called by another player for a win. What happens to that riichi?", "It is void and the deposit is returned",
		[]string{"It stands and the deposit goes to the winner", "It stands and the deposit is returned", "The deposit stays on the table for the next hand"},
		"If the riichi discard is ronned the riichi is void and the deposit is returned.", []string{"riichi", "riichi-deposit"}, false},
	{"exam", "§7", "exam", "A player's riichi discard is called by another player to make a group. What happens to that riichi?", "It stands, and their next discard goes sideways",
		[]string{"It is void and the deposit is returned", "It stands, and they do not discard sideways again", "It is void and the deposit stays on the table"},
		"If the riichi discard is called for a group, the riichi stands and the next discard goes sideways.", []string{"riichi"}, false},
	{"exam", "§7", "exam", "Riichi sticks are still on the table when the hanchan ends. Who gets them?", "No one",
		[]string{"The player in 1st place", "The last winner", "The dealer of the last hand"},
		"Leftover deposits at the end go to no one; they are recorded but not added to any score.", []string{"riichi-deposit"}, false},
}

// ---- computed questions --------------------------------------------------------

type builder struct {
	r  *rand.Rand
	qs []question
}

func (b *builder) add(q question) {
	q.ID = fmt.Sprintf("q-rules-%03d", len(b.qs)+1)
	b.qs = append(b.qs, q)
}

func (b *builder) shuffle(q *question, correct string, texts []string) {
	for pos, i := range b.r.Perm(len(texts)) {
		q.Choices = append(q.Choices, choice{ID: string(rune('a' + pos)), Text: texts[i]})
		if texts[i] == correct {
			q.Correct = string(rune('a' + pos))
		}
	}
}

func topicOf(t string) string {
	switch t {
	case "exam":
		return "train.t6.rules"
	default:
		return "train.t4." + t
	}
}

func (b *builder) static(s st) {
	q := question{Topic: topicOf(s.topic), Source: source{"rules-doc", "docs/RULES.md " + s.sec},
		NeedsReview: s.review, Prompt: s.prompt, Explanation: s.expl, Difficulty: s.diff,
		Tags: []string{"static", s.topic}, GlossaryRefs: s.refs}
	b.shuffle(&q, s.correct, append([]string{s.correct}, s.wrong...))
	b.add(q)
}

func (b *builder) honbaRon() {
	base, _ := engine.BaseValue(3, 30, engine.WRC2025)
	p := engine.Pay(base, false, false, 2, 0, engine.WRC2025)
	correct := ju(p.Total)
	q := question{Topic: "train.t4.honba", Source: source{"rules-doc", "docs/RULES.md §6, §5; value computed with api/engine Pay"}, Difficulty: "intermediate",
		Prompt: "A non-dealer wins by ron with 3 han 30 fu. Two honba are on the table and there are no riichi sticks. How many points does the discarder pay in total?",
		Tags:   []string{"honba-ron", "han:3", "fu:30", "honba:2"}, GlossaryRefs: []string{"honba", "ron"}}
	q.Explanation = fmt.Sprintf("3 han 30 fu is %s points by ron. Each honba adds 300 on a ron: %s + 2 × 300 = %s.", ju(p.Ron), ju(p.Ron), correct)
	b.shuffle(&q, correct, []string{correct, ju(p.Ron), ju(p.Ron + 2*100), ju(p.Ron + 3*300)})
	b.add(q)
}

func (b *builder) honbaTsumo() {
	base, _ := engine.BaseValue(3, 30, engine.WRC2025)
	p := engine.Pay(base, false, true, 3, 0, engine.WRC2025)
	n, d := p.TsumoNonDealer+3*100, p.TsumoDealer+3*100
	correct := fmt.Sprintf("%s from each non-dealer and %s from the dealer", ju(n), ju(d))
	q := question{Topic: "train.t4.honba", Source: source{"rules-doc", "docs/RULES.md §6, §5; value computed with api/engine Pay"}, Difficulty: "intermediate",
		Prompt: "A non-dealer wins by tsumo with 3 han 30 fu. Three honba are on the table. What does each player pay?",
		Tags:   []string{"honba-tsumo", "han:3", "fu:30", "honba:3"}, GlossaryRefs: []string{"honba", "tsumo"}}
	q.Explanation = fmt.Sprintf("3 han 30 fu by tsumo is %s/%s. On a tsumo each payer adds 100 per honba: +300 each, giving %s and %s.", ju(p.TsumoNonDealer), ju(p.TsumoDealer), ju(n), ju(d))
	wrong := []string{
		fmt.Sprintf("%s from each non-dealer and %s from the dealer", ju(p.TsumoNonDealer), ju(p.TsumoDealer)),
		fmt.Sprintf("%s from each non-dealer and %s from the dealer", ju(p.TsumoNonDealer+300), ju(p.TsumoDealer)),
		fmt.Sprintf("%s from each non-dealer and %s from the dealer", ju(p.TsumoNonDealer+900), ju(p.TsumoDealer+900)),
	}
	b.shuffle(&q, correct, append([]string{correct}, wrong...))
	b.add(q)
}

func fmtP(x float64) string { return fmt.Sprintf("%+.1fP", x) }

func (b *builder) hanchan(topic, prompt string, scores [4]int, who int, tag string, review bool) {
	s, err := engine.Standings(scores, engine.WRC2025Match)
	if err != nil {
		panic(err)
	}
	correct := fmtP(s[who].Hanchan)
	cands := []string{correct, fmtP(float64(scores[who]-30000) / 1000), fmtP(s[who].UmaOka),
		fmtP(s[who].Hanchan + 10)}
	seen := map[string]bool{}
	var texts []string
	for _, c := range cands {
		if !seen[c] {
			seen[c] = true
			texts = append(texts, c)
		}
	}
	for d := 5.0; len(texts) < 4; d += 5 {
		c := fmtP(s[who].Hanchan - d)
		if !seen[c] {
			seen[c] = true
			texts = append(texts, c)
		}
	}
	q := question{Topic: topic, Source: source{"rules-doc", "docs/RULES.md §14, §15; value computed with api/engine Standings"}, NeedsReview: review,
		Difficulty: "intermediate", Prompt: prompt,
		Tags:         []string{tag, fmt.Sprintf("scores:%d,%d,%d,%d", scores[0], scores[1], scores[2], scores[3]), fmt.Sprintf("player:%d", who)},
		GlossaryRefs: []string{"hanchan-score", "uma"}}
	q.Explanation = fmt.Sprintf("(%s − 30,000) ÷ 1,000 = %+.1f, plus uma %+.1fP = %s.", ju(scores[who]), float64(scores[who]-30000)/1000, s[who].UmaOka, correct)
	b.shuffle(&q, correct, texts)
	b.add(q)
}

func (b *builder) umaTie(prompt string, scores [4]int, who int, tag string, review bool) {
	s, _ := engine.Standings(scores, engine.WRC2025Match)
	correct := fmt.Sprintf("%+.1fP", s[who].UmaOka)
	q := question{Topic: "train.t4.uma", Source: source{"rules-doc", "docs/RULES.md §15, §14; value computed with api/engine Standings"}, NeedsReview: review,
		Difficulty: "advanced", Prompt: prompt,
		Tags:         []string{tag, fmt.Sprintf("scores:%d,%d,%d,%d", scores[0], scores[1], scores[2], scores[3]), fmt.Sprintf("player:%d", who)},
		GlossaryRefs: []string{"uma", "placement"}}
	q.Explanation = fmt.Sprintf("Tied players split the uma of the ranks they share, with no seat priority. Each gets %s.", correct)
	if review {
		q.Explanation += " RULES.md only shows a two-way tie; averaging for three players is the engine's generalization (needs review)."
	}
	opts := []string{correct}
	for _, d := range []float64{5, -5, 10, -10, 15, -15, 20} {
		c := fmt.Sprintf("%+.1fP", s[who].UmaOka+d)
		if len(opts) < 4 && c != correct && !contains(opts, c) {
			opts = append(opts, c)
		}
	}
	b.shuffle(&q, correct, opts)
	b.add(q)
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func (b *builder) oka() {
	m := engine.WRC2025Match
	m.StartingPoints, m.ReturnPoints = 25000, 30000
	correct := fmt.Sprintf("%.0fP", m.OkaP())
	q := question{Topic: "train.t4.oka", Source: source{"rules-doc", "docs/RULES.md §16, §23; value computed with api/engine OkaP"}, Difficulty: "advanced",
		Prompt: "A ruleset has everyone start at 25,000 points and return 30,000. How much oka is that, in P?",
		Tags:   []string{"oka", "start:25000", "return:30000"}, GlossaryRefs: []string{"oka", "return-points", "starting-points"}}
	q.Explanation = "Each player returns 5,000 more than they started with: 4 × 5,000 = 20,000 points, which is 20P, paid to 1st."
	b.shuffle(&q, correct, []string{correct, "5P", "10P", "30P"})
	b.add(q)
}

func (b *builder) okaHanchan() {
	m := engine.WRC2025Match
	m.StartingPoints, m.ReturnPoints = 25000, 30000
	scores := [4]int{40000, 30000, 20000, 10000}
	s, _ := engine.Standings(scores, m)
	correct := fmtP(s[0].Hanchan)
	q := question{Topic: "train.t4.oka", Source: source{"rules-doc", "docs/RULES.md §16, §14; value computed with api/engine Standings"}, Difficulty: "advanced",
		Prompt: "Optional rules: start 25,000, return 30,000, a 20P oka for 1st, uma +15P / +5P / -5P / -15P. The final scores are 40,000, 30,000, 20,000 and 10,000. What is the hanchan score of the player in 1st?",
		Tags:   []string{"oka-hanchan", "start:25000", "return:30000", "scores:40000,30000,20000,10000", "player:0"}, GlossaryRefs: []string{"oka", "uma", "hanchan-score"}}
	q.Explanation = fmt.Sprintf("(40,000 − 30,000) ÷ 1,000 = +10.0, plus uma +15P, plus oka +20P = %s.", correct)
	b.shuffle(&q, correct, []string{correct, fmtP(s[0].Hanchan - 20), fmtP(s[0].Hanchan - 15), fmtP(s[0].Hanchan + 10)})
	b.add(q)
}

func (b *builder) kiriage() {
	base, _ := engine.BaseValue(4, 30, engine.WRC2025)
	p := engine.Pay(base, false, false, 0, 0, engine.WRC2025)
	q := question{Topic: "train.t6.rules", Source: source{"rules-doc", "docs/RULES.md §4; value computed with api/engine BaseValue and Pay"}, Difficulty: "exam",
		Prompt: "A non-dealer wins by ron with 4 han 30 fu. How many points does the discarder pay in WRC?",
		Tags:   []string{"kiriage", "han:4", "fu:30"}, GlossaryRefs: []string{"kiriage", "mangan"}}
	q.Explanation = fmt.Sprintf("30 × 2^6 = 1,920, which WRC rounds up to the mangan base of 2,000: 4 × 2,000 = %s. Without kiriage it would be 7,700.", ju(p.Ron))
	b.shuffle(&q, ju(p.Ron), []string{ju(p.Ron), "7,700", "7,800", "12,000"})
	b.add(q)
}

func main() {
	out := flag.String("out", "../data/questions/rules-match.json", "output file")
	flag.Parse()
	b := &builder{r: rand.New(rand.NewSource(20260917))}
	// Order: group by topic so the file reads in order.
	pick := func(topic string) {
		for _, s := range statics {
			if s.topic == topic {
				b.static(s)
			}
		}
	}
	pick("honba")
	b.honbaRon()
	b.honbaTsumo()
	pick("renchan")
	pick("seat-selection")
	pick("uma")
	b.hanchan("train.t4.uma", "The final scores are 36,000, 33,500, 24,000 and 26,500. What is the hanchan score of the player in 3rd, with the WRC uma?", [4]int{36000, 33500, 24000, 26500}, 3, "hanchan", false)
	b.hanchan("train.t4.uma", "The final scores are 36,000, 33,500, 24,000 and 26,500. What is the hanchan score of the player in 2nd, with the WRC uma?", [4]int{36000, 33500, 24000, 26500}, 1, "hanchan", false)
	b.umaTie("Two players tie for 1st with 35,000 each; the others have 30,000 and 20,000. How much uma does each tied player get?", [4]int{35000, 35000, 30000, 20000}, 0, "uma-split", false)
	b.umaTie("Two players tie for 3rd with 20,000 each; the first two have 42,000 and 38,000. How much uma does each tied player get?", [4]int{42000, 38000, 20000, 20000}, 2, "uma-split", false)
	b.umaTie("Three players tie for 2nd with 28,000 each; the first has 36,000. How much uma does each tied player get?", [4]int{36000, 28000, 28000, 28000}, 1, "uma-split", true)
	pick("oka")
	b.oka()
	b.okaHanchan()
	pick("floating-uma")
	pick("game-length")
	pick("tie-break")
	pick("exam")
	b.kiriage()
	if len(b.qs) != 50 {
		panic(fmt.Sprint("built ", len(b.qs), " questions, want 50"))
	}
	data, err := json.MarshalIndent(b.qs, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(*out, append(data, '\n'), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", len(b.qs), "questions to", *out)
}
