// Command gendefense writes data/questions/defense-push-fold.json: the R9b
// quiz questions on defense and push/fold. Where an answer can be computed it
// is computed by the engine (Waits, Pay, BaseValue, Standings), never typed by
// hand (CLAUDE.md working rule 6). The few judgment questions are written
// out below and marked needs_review.
//
// Run from riichi-pro-trainer/api:
//
//	go run ./cmd/gendefense -out ../data/questions/defense-push-fold.json
//
// The output is deterministic (fixed seed).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"

	"riichi-pro-trainer/api/engine"
)

type choice struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Tiles string `json:"tiles,omitempty"`
}

type source struct {
	Kind     string `json:"kind"`
	Citation string `json:"citation"`
	URL      string `json:"url,omitempty"`
}

type question struct {
	ID           string   `json:"id"`
	Topic        string   `json:"topic"`
	Source       source   `json:"source"`
	NeedsReview  bool     `json:"needs_review"`
	Prompt       string   `json:"prompt"`
	PromptTiles  string   `json:"prompt_tiles,omitempty"`
	Choices      []choice `json:"choices"`
	Correct      string   `json:"correct"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Tags         []string `json:"tags"`
	GlossaryRefs []string `json:"glossary_refs"`
}

const wrcURL = "https://worldriichi.org/s/WRC-Rules-2025-42fx.pdf"

var (
	srcFuriten = source{"official", "WRC Rules 2025 (v20250526) §8.11.2 Furiten; docs/RULES.md §9", wrcURL}
	srcRiichi  = source{"official", "WRC Rules 2025 (v20250526) §8.9 Declaring riichi; docs/RULES.md §7", wrcURL}
	srcCount   = source{"engine", "api/engine tile model: four copies of each tile (CopiesPerKind)", ""}
	srcWaits   = source{"engine", "api/engine Waits (waits.go) against the player's own discards; WRC Rules 2025 §8.11.2", ""}
	srcEV      = source{"engine", "api/engine BaseValue and Pay (score.go): payments; expected value = win chance × win payment − deal-in chance × loss payment", ""}
	srcPlace   = source{"engine", "api/engine Pay and Standings (gamestate.go): final scores and hanchan score (docs/RULES.md §14); expected value over the stated chances", ""}
	srcJudge   = source{"original", "Strategy judgment written for this app; not from a rulebook or textbook. Needs a strong player's review.", ""}
)

func tileStr(t engine.Tile) string { return fmt.Sprintf("%d%c", t.Number(), t.Suit().Letter()) }

func comma(n int) string {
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

type builder struct {
	r  *rand.Rand
	qs []question
}

func (b *builder) add(q question) {
	q.ID = fmt.Sprintf("q-defense-%03d", len(b.qs)+1)
	b.qs = append(b.qs, q)
}

// shuffle labels choices a-f in random order; correct is the text of the right one.
func (b *builder) shuffle(q *question, correct string, texts []string, tiles []string) {
	for pos, i := range b.r.Perm(len(texts)) {
		c := choice{ID: string(rune('a' + pos)), Text: texts[i]}
		if tiles != nil {
			c.Tiles = tiles[i]
		}
		q.Choices = append(q.Choices, c)
		if texts[i] == correct {
			q.Correct = c.ID
		}
	}
}

func ordered(q *question, correct string, texts []string) {
	for i, t := range texts {
		q.Choices = append(q.Choices, choice{ID: string(rune('a' + i)), Text: t})
		if t == correct {
			q.Correct = string(rune('a' + i))
		}
	}
}

// ---- random tiles -----------------------------------------------------------------

func randTile(r *rand.Rand) engine.Tile {
	if r.Intn(4) == 0 {
		return engine.East + engine.Tile(r.Intn(7))
	}
	return engine.Tile(r.Intn(27))
}

// randomHand builds a random tenpai hand (13 tiles): four groups and a pair, minus one tile.
func randomHand(r *rand.Rand) (engine.Counts, bool) {
	var c engine.Counts
	add := func(ts ...engine.Tile) bool {
		var need engine.Counts
		for _, t := range ts {
			need[t]++
		}
		for t, n := range need {
			if int(c[t])+int(n) > engine.CopiesPerKind {
				return false
			}
		}
		for t, n := range need {
			c[t] += n
		}
		return true
	}
	for g := 0; g < 4; g++ {
		t := randTile(r)
		if t.Suit() != engine.Honor && r.Intn(3) > 0 && t.Number() <= 7 {
			if !add(t, t+1, t+2) {
				return c, false
			}
		} else if !add(t, t, t) {
			return c, false
		}
	}
	p := randTile(r)
	if !add(p, p) {
		return c, false
	}
	ts := c.Tiles()
	c[ts[r.Intn(len(ts))]]--
	return c, true
}

// ---- A. tile safety against a riichi player (rules: furiten) ---------------------

// safeTile: the riichi player's discards are shown; exactly one of the four
// tiles was discarded by them and so cannot be ronned on by them.
func (b *builder) safeTile() {
	for {
		var pile engine.Counts
		var order []engine.Tile
		n := 11 + b.r.Intn(6)
		for len(order) < n {
			t := randTile(b.r)
			if pile[t] < 2 {
				pile[t]++
				order = append(order, t)
			}
		}
		var safe, unsafe []engine.Tile
		for t := engine.Tile(0); t < 34; t++ {
			if pile[t] > 0 {
				safe = append(safe, t)
			} else {
				unsafe = append(unsafe, t)
			}
		}
		b.r.Shuffle(len(unsafe), func(i, j int) { unsafe[i], unsafe[j] = unsafe[j], unsafe[i] })
		ts := append([]engine.Tile{safe[b.r.Intn(len(safe))]}, unsafe[:3]...)
		texts := make([]string, 4)
		tiles := make([]string, 4)
		for i, t := range ts {
			texts[i], tiles[i] = t.Name(), tileStr(t)
		}
		q := question{Topic: "train.t6.defense", Source: srcFuriten, Difficulty: "intermediate",
			Prompt:      "An opponent has declared riichi. Their discards are shown, in order. Which of these tiles can they not win on by ron?",
			PromptTiles: engine.FormatTiles(order),
			Tags:        []string{"safe-tile", "defense"}, GlossaryRefs: []string{"furiten", "safe-tile", "riichi"}}
		q.Explanation = fmt.Sprintf("The %s is among their own discards. A tile that would complete their hand and that they discarded makes them furiten, so they cannot call ron on any tile. The other three tiles are not in their discards, so they could be a winning tile.", ts[0].Name())
		b.shuffle(&q, ts[0].Name(), texts, tiles)
		b.add(q)
		return
	}
}

// unseen: how many copies of a tile can still be unseen.
func (b *builder) unseen() {
	for {
		hand, ok := randomHand(b.r)
		if !ok {
			continue
		}
		ht := hand.Tiles()
		target := ht[b.r.Intn(len(ht))]
		held := int(hand[target])
		var disc []engine.Tile
		for i := 0; i < 4+b.r.Intn(4); i++ {
			disc = append(disc, randTile(b.r))
		}
		if b.r.Intn(2) == 0 && held < 4 {
			disc = append(disc, target)
		}
		ind := randTile(b.r)
		if b.r.Intn(3) == 0 {
			ind = target
		}
		seen := held
		for _, t := range disc {
			if t == target {
				seen++
			}
		}
		if ind == target {
			seen++
		}
		if seen > engine.CopiesPerKind {
			continue
		}
		answer := engine.CopiesPerKind - seen
		codes := make([]string, len(disc))
		for i, t := range disc {
			codes[i] = tileStr(t)
		}
		q := question{Topic: "train.t6.defense", Source: srcCount, Difficulty: "beginner",
			Prompt: fmt.Sprintf("You hold the tiles shown. The visible discards are %s, and the dora indicator is %s. How many copies of the %s could still be unseen (in the wall or in other players' hands)?",
				strings.Join(codes, " "), tileStr(ind), target.Name()),
			PromptTiles:  hand.String(),
			Tags:         []string{"unseen", "defense", "target:" + tileStr(target), "indicator:" + tileStr(ind), "discards:" + strings.Join(codes, ",")},
			GlossaryRefs: []string{"discard-pile", "dora-indicator"}}
		q.Explanation = fmt.Sprintf("There are four copies. You hold %d, the discards show %d, and the indicator shows %d, so %d could be unseen.",
			held, seen-held-btoi(ind == target), btoi(ind == target), answer)
		ordered(&q, fmt.Sprint(answer), []string{"0", "1", "2", "3"})
		b.add(q)
		return
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// furitenRon: can you ron on this discard? Your own discards may make you furiten.
func (b *builder) furitenRon(scenario int) {
	for {
		hand, ok := randomHand(b.r)
		if !ok {
			continue
		}
		waits := engine.Waits(hand)
		if len(waits) == 0 {
			continue
		}
		var own []engine.Tile
		for i := 0; i < 4; i++ {
			own = append(own, randTile(b.r))
		}
		w := waits[b.r.Intn(len(waits))] // the tile an opponent discards
		switch scenario {
		case 0: // furiten: one of your waits is in your discards
			own = append(own, waits[b.r.Intn(len(waits))])
		case 1: // not furiten: no wait among your discards, discard is a wait
		case 2: // not a wait: the discard completes nothing
			for {
				w = randTile(b.r)
				isWait := false
				for _, x := range waits {
					isWait = isWait || x == w
				}
				if !isWait {
					break
				}
			}
		}
		ownSet := map[engine.Tile]bool{}
		var codes []string
		for _, t := range own {
			ownSet[t] = true
			codes = append(codes, tileStr(t))
		}
		furiten := false
		for _, x := range waits {
			furiten = furiten || ownSet[x]
		}
		isWait := false
		for _, x := range waits {
			isWait = isWait || x == w
		}
		if (scenario == 1 && furiten) || (scenario == 0 && !furiten) {
			continue
		}
		canRon := isWait && !furiten
		q := question{Topic: "train.t6.defense", Source: srcWaits, Difficulty: "intermediate",
			Prompt: fmt.Sprintf("Your tenpai hand is shown. Your own earlier discards were %s. An opponent now discards the %s. Can you win with ron?",
				strings.Join(codes, " "), w.Name()),
			PromptTiles:  hand.String(),
			Tags:         []string{"furiten-ron", "defense", "discard:" + tileStr(w), "own:" + strings.Join(codes, ",")},
			GlossaryRefs: []string{"furiten", "ron"}}
		switch {
		case canRon:
			q.Explanation = fmt.Sprintf("Your hand waits on %s, none of them is among your own discards, and the %s completes it: yes.", tilesList(waits), w.Name())
		case furiten:
			q.Explanation = fmt.Sprintf("Your hand waits on %s, and one of those tiles is among your own discards. You are furiten, so you cannot win by ron on any tile.", tilesList(waits))
		default:
			q.Explanation = fmt.Sprintf("Your hand waits on %s. The %s is not one of them.", tilesList(waits), w.Name())
		}
		ordered(&q, map[bool]string{true: "Yes", false: "No"}[canRon], []string{"Yes", "No"})
		b.add(q)
		return
	}
}

func tilesList(ts []engine.Tile) string {
	s := make([]string, len(ts))
	for i, t := range ts {
		s[i] = tileStr(t)
	}
	sort.Strings(s)
	return strings.Join(s, " ")
}

// ---- B. rules facts ---------------------------------------------------------------

type fact struct {
	prompt, explanation string
	choices             []string
	correct             int
	src                 source
	tag                 string
	refs                []string
}

var facts = []fact{
	{"An opponent in riichi discarded a 5 of circles earlier. You now discard a 5 of circles. Can that opponent win by ron on it?",
		"If the 5 of circles would complete their hand, discarding it earlier made them furiten, and a furiten player cannot win on any discard. If it would not complete their hand there is nothing to win on. Either way, no.",
		[]string{"No", "Yes, if it completes their hand", "Yes, but only if they are the dealer"}, 0, srcFuriten, "own-discard", []string{"furiten", "riichi"}},
	{"You are tenpai. You let a winning discard go by without calling ron. The next player discards another tile that would also complete your hand, before you have drawn again. Can you win on it?",
		"Passing on a win makes you temporarily furiten until your own next draw or call, so you cannot win on that second tile. After your next draw you could win again, unless you were in riichi.",
		[]string{"No", "Yes", "Only if the tile completes a different group"}, 0, srcFuriten, "temporary-furiten", []string{"temporary-furiten", "furiten"}},
	{"A player declared riichi and then passed on a winning discard. How long are they furiten?",
		"A riichi player who becomes temporarily furiten stays furiten (riichi furiten) until the end of the hand, because they cannot change their hand to escape it.",
		[]string{"Until the end of the hand", "Until their next draw", "Until the next player discards", "Not at all"}, 0, srcFuriten, "riichi-furiten", []string{"riichi-furiten", "furiten"}},
	{"A player in riichi is furiten. Which statement is true?",
		"A furiten player cannot win on any discard, but can still win by drawing the winning tile. A tile that is safe against ron is not safe against their tsumo.",
		[]string{"They can still win by tsumo", "They cannot win at all", "They can win only by robbing a quad", "They can win on a discard if it is not the tile that made them furiten"}, 0, srcFuriten, "furiten-tsumo", []string{"furiten", "tsumo"}},
	{"Another player declared riichi three turns ago. On their latest turn they discarded a tile. Where did that tile come from?",
		"After riichi a player cannot change their hand: they can only discard the tile they just drew (or win, or make an allowed concealed quad). So every tile they discard after riichi was drawn by them, and their wait does not change.",
		[]string{"It was the tile they had just drawn", "Any tile from their hand", "A tile taken from the dead wall", "The tile discarded by the previous player"}, 0, srcRiichi, "locked-hand", []string{"riichi"}},
	{"A player declared riichi, and the next turn they discard a tile they drew. Is that tile safe against their ron for the rest of the hand?",
		"Yes. A tile they discarded cannot be their winning tile without making them furiten. Because the hand cannot change after riichi, it also cannot become a wait later.",
		[]string{"Yes", "No, a different group could now use it", "Only against other players"}, 0, srcRiichi, "after-riichi-discard", []string{"riichi", "furiten"}},
}

func (b *builder) fact(f fact) {
	q := question{Topic: "train.t6.defense", Source: f.src, Difficulty: "intermediate", Prompt: f.prompt,
		Explanation: f.explanation, Tags: []string{"rules", "defense", f.tag}, GlossaryRefs: f.refs}
	b.shuffle(&q, f.choices[f.correct], f.choices, nil)
	b.add(q)
}

// ---- C. expected value in points (no placement) ----------------------------------

func ronPay(han, fu int, dealer bool) int {
	base, _ := engine.BaseValue(han, fu, engine.WRC2025)
	return engine.Pay(base, dealer, false, 0, 0, engine.WRC2025).Ron
}

type evCase struct {
	winHan, winFu, oppHan, oppFu int
	oppDealer                    bool
	pWin, pDeal                  int // percent
}

func (c evCase) win() int  { return ronPay(c.winHan, c.winFu, false) }
func (c evCase) loss() int { return ronPay(c.oppHan, c.oppFu, c.oppDealer) }
func (c evCase) ev() int   { return (c.pWin*c.win() - c.pDeal*c.loss()) / 100 }

func (b *builder) randEV() evCase {
	for {
		c := evCase{winHan: 2 + b.r.Intn(3), winFu: []int{30, 40, 50}[b.r.Intn(3)],
			oppHan: 3 + b.r.Intn(3), oppFu: []int{30, 40}[b.r.Intn(2)], oppDealer: b.r.Intn(2) == 0,
			pWin: 15 + 5*b.r.Intn(7), pDeal: 10 + 5*b.r.Intn(6)}
		if e := c.ev(); e >= 300 || e <= -300 {
			return c
		}
	}
}

func evTags(c evCase, kind string) []string {
	return []string{"push-fold", kind, fmt.Sprintf("winhan:%d", c.winHan), fmt.Sprintf("winfu:%d", c.winFu),
		fmt.Sprintf("opphan:%d", c.oppHan), fmt.Sprintf("oppfu:%d", c.oppFu), fmt.Sprintf("oppdealer:%v", c.oppDealer),
		fmt.Sprintf("pwin:%d", c.pWin), fmt.Sprintf("pdeal:%d", c.pDeal)}
}

func evPrompt(c evCase) string {
	opp := "a non-dealer"
	if c.oppDealer {
		opp = "the dealer"
	}
	return fmt.Sprintf("You are a non-dealer and tenpai for %d han %d fu by ron. %s has declared riichi with a hand worth %d han %d fu. If you keep pushing, you estimate a %d%% chance to win and a %d%% chance to pay %s for a ron. Folding costs nothing. Ignoring placement, riichi sticks, and honba, which choice has the higher expected value?",
		c.winHan, c.winFu, strings.ToUpper(opp[:1])+opp[1:], c.oppHan, c.oppFu, c.pWin, c.pDeal, opp)
}

func (b *builder) pushFoldEV() {
	c := b.randEV()
	q := question{Topic: "train.t6.push-fold", Source: srcEV, Difficulty: "advanced", Prompt: evPrompt(c),
		Tags: evTags(c, "ev-choice"), GlossaryRefs: []string{"push-fold", "riichi", "dealer"}}
	push := c.ev() > 0
	q.Explanation = fmt.Sprintf("Winning pays %s and you win %d%% of the time: %s. Paying costs %s and happens %d%% of the time: %s. Pushing is worth %s points on average; folding is 0.",
		comma(c.win()), c.pWin, comma(c.pWin*c.win()/100), comma(c.loss()), c.pDeal, comma(c.pDeal*c.loss()/100), signed(c.ev()))
	ans := map[bool]string{true: "Push", false: "Fold"}[push]
	b.shuffle(&q, ans, []string{"Push", "Fold"}, nil)
	b.add(q)
}

func signed(n int) string {
	if n > 0 {
		return "+" + comma(n)
	}
	return comma(n)
}

func (b *builder) evNumber() {
	c := b.randEV()
	prompt := strings.Replace(evPrompt(c), "which choice has the higher expected value?", "what is the expected value of pushing, in points?", 1)
	correct := signed(c.ev())
	cands := []string{correct, signed(-c.ev()), signed(c.pWin * c.win() / 100), signed(-c.pDeal * c.loss() / 100)}
	uniq := map[string]bool{}
	var texts []string
	for _, s := range cands {
		if !uniq[s] {
			uniq[s] = true
			texts = append(texts, s)
		}
	}
	if len(texts) < 4 {
		b.evNumber()
		return
	}
	q := question{Topic: "train.t6.push-fold", Source: srcEV, Difficulty: "advanced", Prompt: prompt,
		Tags: evTags(c, "ev-number"), GlossaryRefs: []string{"push-fold", "riichi"}}
	q.Explanation = fmt.Sprintf("%d%% × %s − %d%% × %s = %s − %s = %s.", c.pWin, comma(c.win()), c.pDeal, comma(c.loss()),
		comma(c.pWin*c.win()/100), comma(c.pDeal*c.loss()/100), signed(c.ev()))
	b.shuffle(&q, correct, texts, nil)
	b.add(q)
}

// ---- D. expected hanchan score with placement ---------------------------------------

type placeCase struct {
	scores                       [4]int // before the hand's outcome; the riichi stick is already deducted
	hero, from, riichi           int    // from: who you would ron; riichi: who declared
	winHan, winFu, oppHan, oppFu int
	pWin, pDeal                  int
}

func finalScores(c placeCase, outcome string) [4]int {
	s := c.scores
	dealer := 3 // South 4: player 4 deals
	switch outcome {
	case "win":
		base, _ := engine.BaseValue(c.winHan, c.winFu, engine.WRC2025)
		p := engine.Pay(base, c.hero == dealer, false, 0, 1, engine.WRC2025)
		s[c.hero] += p.Ron + p.Sticks
		s[c.from] -= p.Ron
	case "loss":
		base, _ := engine.BaseValue(c.oppHan, c.oppFu, engine.WRC2025)
		p := engine.Pay(base, c.riichi == dealer, false, 0, 1, engine.WRC2025)
		s[c.riichi] += p.Ron + p.Sticks
		s[c.hero] -= p.Ron
	}
	return s
}

func hanchan(c placeCase, outcome string) float64 {
	st, err := engine.Standings(finalScores(c, outcome), engine.WRC2025Match)
	if err != nil {
		panic(err)
	}
	return st[c.hero].Hanchan
}

func (c placeCase) gain() float64 {
	now := hanchan(c, "now")
	return float64(c.pWin)/100*(hanchan(c, "win")-now) + float64(c.pDeal)/100*(hanchan(c, "loss")-now)
}

func (b *builder) pushFoldPlacement() {
	for {
		var c placeCase
		c.scores = [4]int{30000, 30000, 30000, 30000}
		c.scores[0] -= 0
		total := 0
		for i := 0; i < 3; i++ { // random scores, the fourth makes the total 119,000 (one stick on the table)
			c.scores[i] = 18000 + 100*b.r.Intn(240)
			total += c.scores[i]
		}
		c.scores[3] = 119000 - total
		if c.scores[3] < 8000 || c.scores[3] > 55000 {
			continue
		}
		c.hero = b.r.Intn(4)
		c.riichi = (c.hero + 1 + b.r.Intn(3)) % 4
		c.from = (c.hero + 1 + b.r.Intn(3)) % 4
		c.winHan, c.winFu = 2+b.r.Intn(3), []int{30, 40, 50}[b.r.Intn(3)]
		c.oppHan, c.oppFu = 3+b.r.Intn(3), []int{30, 40}[b.r.Intn(2)]
		c.pWin, c.pDeal = 15+5*b.r.Intn(7), 10+5*b.r.Intn(6)
		g := c.gain()
		if g < 0.8 && g > -0.8 {
			continue
		}
		push := g > 0
		names := [4]string{"player 1", "player 2", "player 3", "player 4 (dealer)"}
		var sc []string
		for i, s := range c.scores {
			sc = append(sc, fmt.Sprintf("%s %s", names[i], comma(s)))
		}
		prompt := fmt.Sprintf("South 4, no honba, and one riichi stick on the table from %s (already paid). Scores: %s. You are player %d and tenpai for a ron worth %d han %d fu, which you would win from player %d. Player %d has declared riichi with a hand worth %d han %d fu. If you push, you estimate a %d%% chance to win and a %d%% chance to pay player %d for a ron. If you fold, assume the game ends with the scores unchanged. Which choice gives the higher expected hanchan score, using the WRC uma?",
			fmt.Sprintf("player %d", c.riichi+1), strings.Join(sc, ", "), c.hero+1, c.winHan, c.winFu, c.from+1, c.riichi+1, c.oppHan, c.oppFu, c.pWin, c.pDeal, c.riichi+1)
		q := question{Topic: "train.t6.push-fold", Source: srcPlace, Difficulty: "exam", Prompt: prompt,
			Tags: []string{"push-fold", "placement-ev",
				fmt.Sprintf("scores:%d,%d,%d,%d", c.scores[0], c.scores[1], c.scores[2], c.scores[3]),
				fmt.Sprintf("hero:%d", c.hero), fmt.Sprintf("from:%d", c.from), fmt.Sprintf("riichi:%d", c.riichi),
				fmt.Sprintf("winhan:%d", c.winHan), fmt.Sprintf("winfu:%d", c.winFu),
				fmt.Sprintf("opphan:%d", c.oppHan), fmt.Sprintf("oppfu:%d", c.oppFu),
				fmt.Sprintf("pwin:%d", c.pWin), fmt.Sprintf("pdeal:%d", c.pDeal)},
			GlossaryRefs: []string{"push-fold", "uma", "hanchan-score", "all-last"}}
		now, win, loss := hanchan(c, "now"), hanchan(c, "win"), hanchan(c, "loss")
		q.Explanation = fmt.Sprintf("Your hanchan score is %+.1fP now, %+.1fP if you win and %+.1fP if you pay. Pushing changes it by %.2f × %+.1f + %.2f × %+.1f = %+.2fP on average. Folding changes nothing.",
			now, win, loss, float64(c.pWin)/100, win-now, float64(c.pDeal)/100, loss-now, g)
		b.shuffle(&q, map[bool]string{true: "Push", false: "Fold"}[push], []string{"Push", "Fold"}, nil)
		b.add(q)
		return
	}
}

// ---- E. judgment questions (needs_review) ---------------------------------------------

type judge struct {
	prompt, explanation string
	choices             []string
	refs                []string
}

var judgments = []judge{
	{"Early in the hand a non-dealer declares riichi. You are three tiles from tenpai with no value yet and no tile in your hand has been discarded by them. What is the usual best plan?",
		"A hand that is far from tenpai and not valuable rarely wins before the riichi player does, while a deal-in is costly. Folding with the safest tiles is the usual choice. This is a general guideline, not a rule.",
		[]string{"Fold: discard the safest tiles", "Push with your most dangerous tiles", "Call anything to speed up the hand"}, []string{"push-fold", "riichi"}},
	{"South 4. You are 4th and only a mangan or better can lift you above 3rd. You are tenpai for a haneman. The dealer declares riichi. What is the usual best plan?",
		"When placement can only be improved by a big win, folding keeps you in 4th for sure. Pushing a tenpai haneman is usually right here, because the downside is limited by the placement you would keep anyway. Judgment: check with the exact numbers.",
		[]string{"Push", "Fold"}, []string{"push-fold", "all-last"}},
	{"South 4. You lead by 12,000 and are not tenpai. An opponent declares riichi. What is the usual best plan?",
		"A leader gains little from a win and risks a lot from a deal-in. Folding to protect the lead is the usual choice. Judgment: it depends on the margin and the riichi player's value.",
		[]string{"Fold", "Push for a quick win"}, []string{"push-fold", "all-last"}},
	{"You are tenpai on a good wait with a cheap hand (1 han 30 fu) and an opponent declares riichi. Compared with a mangan-value hand with the same wait, what changes?",
		"The cheaper the hand, the less you gain from pushing, so you should accept less danger. A mangan hand justifies more risk. This is a rule of thumb.",
		[]string{"You should accept less danger with the cheap hand", "You should accept more danger with the cheap hand", "Nothing changes"}, []string{"push-fold", "tenpai"}},
	{"Three tiles are left in the live wall. You are one tile from tenpai with no value, and an opponent is in riichi. What is the usual best plan?",
		"With so few draws left, your hand is unlikely to even reach tenpai, so the risk is usually not worth it. The exhaustive-draw payment is small compared with a deal-in.",
		[]string{"Fold", "Push"}, []string{"push-fold", "exhaustive-draw"}},
	{"You are the dealer and tenpai with a cheap hand. A non-dealer declares riichi. Which factor most favors pushing?",
		"A dealer win pays 6 × base on a ron and keeps the deal, so a dealer hand is worth more than the same non-dealer hand. That dealer bonus favors pushing. Judgment: it also depends on how safe your tiles are.",
		[]string{"You are the dealer, so a win is worth more and you keep the deal", "Nothing: the dealer should always fold", "Dealers can not be furiten"}, []string{"push-fold", "dealer", "renchan"}},
}

func (b *builder) judge(j judge) {
	q := question{Topic: "train.t6.push-fold", Source: srcJudge, NeedsReview: true, Difficulty: "advanced", Prompt: j.prompt,
		Explanation: j.explanation, Tags: []string{"judgment", "push-fold"}, GlossaryRefs: j.refs}
	b.shuffle(&q, j.choices[0], j.choices, nil)
	b.add(q)
}

func main() {
	out := flag.String("out", "../data/questions/defense-push-fold.json", "output file")
	flag.Parse()
	b := &builder{r: rand.New(rand.NewSource(20260916))}

	for i := 0; i < 8; i++ {
		b.safeTile()
	}
	for i := 0; i < 3; i++ {
		b.unseen()
	}
	for i := 0; i < 3; i++ {
		b.furitenRon(i)
	}
	for _, f := range facts {
		b.fact(f)
	}
	for i := 0; i < 6; i++ {
		b.pushFoldEV()
	}
	for i := 0; i < 6; i++ {
		b.evNumber()
	}
	for i := 0; i < 12; i++ {
		b.pushFoldPlacement()
	}
	for _, j := range judgments {
		b.judge(j)
	}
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
