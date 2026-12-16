// Command genwaits writes data/questions/waits.json: the R9a quiz questions on
// waits. Every answer is computed by the engine (engine.Waits and friends),
// never typed by hand (CLAUDE.md working rule 6).
//
// Run from riichi-pro-trainer/api:   go run ./cmd/genwaits -out ../data/questions/waits.json
//
// Go note: a `cmd/<name>` folder holding `package main` is the usual layout
// for a small command-line tool inside a module. The output is deterministic
// (fixed seed), so re-running gives the same file.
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

var tileSrc = source{"engine", "api/engine Waits (waits.go); a tile whose four copies are all in the hand is not a wait (docs/EXAM.md part 3)"}

func tileStr(t engine.Tile) string { return fmt.Sprintf("%d%c", t.Number(), t.Suit().Letter()) }

func waitSet(c engine.Counts) map[engine.Tile]bool {
	m := map[engine.Tile]bool{}
	for _, w := range engine.Waits(c) {
		m[w] = true
	}
	return m
}

// --- random tenpai hands ---------------------------------------------------

// groupSpec is one group (sequence or triplet) or the pair, as tiles to add.
func randomHand(r *rand.Rand, suits []engine.Suit, honors bool) (engine.Counts, bool) {
	var c engine.Counts
	pick := func() engine.Tile { // a random numbered or honor tile
		s := suits[r.Intn(len(suits))]
		if honors && r.Intn(5) == 0 {
			return engine.East + engine.Tile(r.Intn(7))
		}
		return engine.Tile(int(s)*9 + r.Intn(9))
	}
	add := func(ts ...engine.Tile) bool {
		var add engine.Counts // count the copies this group needs, then check the limit
		for _, t := range ts {
			add[t]++
		}
		for t, n := range add {
			if int(c[t])+int(n) > engine.CopiesPerKind {
				return false
			}
		}
		for t, n := range add {
			c[t] += n
		}
		return true
	}
	for g := 0; g < 4; g++ {
		t := pick()
		if t.Suit() != engine.Honor && r.Intn(3) > 0 && t.Number() <= 7 { // sequences are the common case
			if !add(t, t+1, t+2) {
				return c, false
			}
		} else if !add(t, t, t) {
			return c, false
		}
	}
	p := pick()
	if !add(p, p) {
		return c, false
	}
	// Remove one random tile: the 13 tiles left are tenpai.
	tiles := c.Tiles()
	c[tiles[r.Intn(len(tiles))]]--
	return c, true
}

// hands draws n distinct hands satisfying ok.
func hands(r *rand.Rand, n int, suits []engine.Suit, honors bool, ok func(engine.Counts, []engine.Tile) bool, seen map[string]bool) []engine.Counts {
	var out []engine.Counts
	for tries := 0; len(out) < n && tries < 2_000_000; tries++ {
		c, good := randomHand(r, suits, honors)
		if !good {
			continue
		}
		w := engine.Waits(c)
		key := c.String()
		if len(w) == 0 || seen[key] || !ok(c, w) {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	if len(out) < n {
		panic("could not generate enough hands")
	}
	return out
}

// nearHand reports whether t is a tile worth offering as a distractor: an
// honor, or a numbered tile that the hand holds or sits next to (same suit).
// Go note: Tile is a uint8, so t-1 for tile 0 would wrap to 255; check first.
func nearHand(c engine.Counts, t engine.Tile) bool {
	if t.Suit() == engine.Honor || c[t] > 0 {
		return true
	}
	if t.Number() > 1 && c[t-1] > 0 {
		return true
	}
	return t.Number() < 9 && c[t+1] > 0
}

// --- formatting ----------------------------------------------------------------

func tilesList(ts []engine.Tile) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = tileStr(t)
	}
	return strings.Join(parts, " ")
}

// digits formats single-suit waits as ascending digits, like the exam: "2345".
func digits(ts []engine.Tile) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(fmt.Sprint(t.Number()))
	}
	return b.String()
}

func sortTiles(ts []engine.Tile) { sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] }) }

// completion shows one way the first wait completes the hand.
func completion(c engine.Counts, w engine.Tile) string {
	full := c
	full[w]++
	ds := engine.Decompose(full)
	if len(ds) == 0 {
		return ""
	}
	d := ds[0]
	var parts []string
	for _, g := range d.Groups {
		parts = append(parts, g.String())
	}
	switch d.Form {
	case engine.Standard:
		var pc engine.Counts
		pc[d.Pair] = 2
		return strings.Join(parts, " ") + " and the pair " + pc.String()
	case engine.SevenPairs:
		return "seven different pairs"
	}
	return "thirteen orphans"
}

func explain(c engine.Counts, w []engine.Tile) string {
	s := fmt.Sprintf("The tiles that complete the hand are %s. For example, adding the %s gives %s.",
		tilesList(w), w[0].Name(), completion(c, w[0]))
	return s
}

// --- question builders -----------------------------------------------------

type builder struct {
	r   *rand.Rand
	qs  []question
	idN map[string]int
}

func (b *builder) add(q question) {
	b.idN[q.Topic]++
	q.ID = fmt.Sprintf("q-waits-%03d", len(b.qs)+1)
	q.NeedsReview = false
	b.qs = append(b.qs, q)
}

// shuffled puts the correct choice at a random position and labels a-f.
func (b *builder) finish(q *question, correctText string, texts []string, tilesOf func(i int) string) {
	order := b.r.Perm(len(texts))
	for pos, i := range order {
		ch := choice{ID: string(rune('a' + pos)), Text: texts[i]}
		if tilesOf != nil {
			ch.Tiles = tilesOf(i)
		}
		q.Choices = append(q.Choices, ch)
		if texts[i] == correctText {
			q.Correct = ch.ID
		}
	}
}

func (b *builder) whichTile(c engine.Counts, diff, sub string) {
	w := waitSet(c)
	var wl []engine.Tile
	for t := range w {
		wl = append(wl, t)
	}
	sortTiles(wl)
	correct := wl[b.r.Intn(len(wl))]
	var others []engine.Tile
	for t := engine.Tile(0); t < 34; t++ { // distractors: tiles near the hand that are not waits
		if !w[t] && nearHand(c, t) && t != correct {
			others = append(others, t)
		}
	}
	b.r.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	ts := append([]engine.Tile{correct}, others[:3]...)
	texts := make([]string, 4)
	for i, t := range ts {
		texts[i] = t.Name()
	}
	q := question{Topic: "train.t1." + sub, Source: tileSrc, Prompt: "Which tile completes this hand?", PromptTiles: c.String(),
		Difficulty: diff, Tags: []string{"which-tile", "waits"}, GlossaryRefs: []string{"tenpai", "wait"}}
	q.Explanation = explain(c, wl)
	b.finish(&q, correct.Name(), texts, func(i int) string { return tileStr(ts[i]) })
	b.add(q)
}

func (b *builder) count(c engine.Counts, diff, sub string) {
	w := engine.Waits(c)
	n := len(w)
	opts := map[int]bool{n: true}
	for d := 1; len(opts) < 4; d++ {
		if n-d >= 1 && len(opts) < 4 {
			opts[n-d] = true
		}
		if len(opts) < 4 {
			opts[n+d] = true
		}
	}
	var nums []int
	for k := range opts {
		nums = append(nums, k)
	}
	sort.Ints(nums)
	texts := make([]string, len(nums))
	for i, k := range nums {
		texts[i] = fmt.Sprint(k)
	}
	q := question{Topic: "train.t1." + sub, Source: tileSrc, Prompt: "How many different tiles complete this hand?", PromptTiles: c.String(),
		Difficulty: diff, Tags: []string{"count", "waits"}, GlossaryRefs: []string{"tenpai", "wait"}}
	q.Explanation = explain(c, w)
	b.finishOrdered(&q, fmt.Sprint(n), texts)
	b.add(q)
}

// finishOrdered keeps the given order (for numbers).
func (b *builder) finishOrdered(q *question, correctText string, texts []string) {
	for i, t := range texts {
		id := string(rune('a' + i))
		q.Choices = append(q.Choices, choice{ID: id, Text: t})
		if t == correctText {
			q.Correct = id
		}
	}
}

func (b *builder) notAWait(c engine.Counts, diff, sub string) {
	w := waitSet(c)
	var wl []engine.Tile
	for t := range w {
		wl = append(wl, t)
	}
	sortTiles(wl)
	b.r.Shuffle(len(wl), func(i, j int) { wl[i], wl[j] = wl[j], wl[i] })
	var non []engine.Tile
	for t := engine.Tile(0); t < 34; t++ {
		if !w[t] && nearHand(c, t) {
			non = append(non, t)
		}
	}
	b.r.Shuffle(len(non), func(i, j int) { non[i], non[j] = non[j], non[i] })
	ts := append([]engine.Tile{non[0]}, wl[:3]...)
	texts := make([]string, 4)
	for i, t := range ts {
		texts[i] = t.Name()
	}
	all := engine.Waits(c)
	q := question{Topic: "train.t1." + sub, Source: tileSrc, Prompt: "Which of these tiles does NOT complete this hand?", PromptTiles: c.String(),
		Difficulty: diff, Tags: []string{"not-a-wait", "waits"}, GlossaryRefs: []string{"tenpai", "wait"}}
	q.Explanation = fmt.Sprintf("The tiles that complete the hand are %s, so the %s does not. %s", tilesList(all), non[0].Name(),
		"Adding it does not give four groups and a pair.")
	b.finish(&q, non[0].Name(), texts, func(i int) string { return tileStr(ts[i]) })
	b.add(q)
}

// whichHand: four hands, exactly one waits on a named tile.
func (b *builder) whichHand(hs []engine.Counts, diff, sub string) bool {
	for _, target := range engine.Waits(hs[0]) {
		ok := true
		for _, h := range hs[1:] {
			ok = ok && !waitSet(h)[target]
		}
		if !ok {
			continue
		}
		texts := make([]string, 4)
		for i := range hs {
			texts[i] = fmt.Sprintf("Hand %c", 'A'+i)
		}
		q := question{Topic: "train.t1." + sub, Source: tileSrc, Prompt: fmt.Sprintf("Which hand is waiting on the %s?", target.Name()),
			Difficulty: diff, Tags: []string{"which-hand", "waits", "tile:" + tileStr(target)}, GlossaryRefs: []string{"tenpai", "wait"}}
		var lines []string
		for i, h := range hs {
			lines = append(lines, fmt.Sprintf("Hand %c waits on %s", 'A'+i, tilesList(engine.Waits(h))))
		}
		q.Explanation = strings.Join(lines, "; ") + "."
		// hs[0] is correct; shuffle positions.
		order := b.r.Perm(4)
		for pos, i := range order {
			id := string(rune('a' + pos))
			q.Choices = append(q.Choices, choice{ID: id, Text: fmt.Sprintf("Hand %c", 'A'+pos), Tiles: hs[i].String()})
			if i == 0 {
				q.Correct = id
			}
		}
		q.Explanation = ""
		for pos, i := range order {
			q.Explanation += fmt.Sprintf("Hand %c waits on %s. ", 'A'+pos, tilesList(engine.Waits(hs[i])))
		}
		b.add(q)
		return true
	}
	return false
}

// waitsSet: "what are all the waits": the exam's chinitsu format when digits.
func (b *builder) waitsSet(c engine.Counts, diff, sub string, asDigits bool) {
	w := engine.Waits(c)
	sw := engine.StructuralWaits(c)
	trap := len(sw) != len(w)
	format := func(ts []engine.Tile) string {
		if asDigits {
			return digits(ts)
		}
		return tilesList(ts)
	}
	correct := format(w)
	cands := map[string]bool{correct: true}
	var texts []string
	texts = append(texts, correct)
	addC := func(ts []engine.Tile) {
		sortTiles(ts)
		s := format(ts)
		if len(ts) > 0 && !cands[s] && len(texts) < 4 {
			cands[s] = true
			texts = append(texts, s)
		}
	}
	if trap { // the exam trap: listing the tile whose four copies are all in the hand
		addC(append([]engine.Tile(nil), sw...))
	}
	has := waitSet(c)
	suitOf := w[0].Suit()
	for _, drop := range b.r.Perm(len(w)) { // one wait missing
		if len(w) > 1 {
			ts := append([]engine.Tile(nil), w[:drop]...)
			addC(append(ts, w[drop+1:]...))
		}
	}
	for _, near := range b.r.Perm(9) { // one extra tile next to the real waits
		t := engine.Tile(int(suitOf)*9 + near)
		if suitOf != engine.Honor && !has[t] {
			addC(append(append([]engine.Tile(nil), w...), t))
		}
	}
	for shift := 1; len(texts) < 4 && shift < 3; shift++ { // the same waits one to the right
		var ts []engine.Tile
		for _, t := range w {
			if t.Suit() != engine.Honor && t.Number()+shift <= 9 {
				ts = append(ts, t+engine.Tile(shift))
			}
		}
		addC(ts)
	}
	if len(texts) < 3 {
		panic("too few distractors for " + c.String())
	}
	q := question{Topic: "train.t1." + sub, Source: tileSrc, PromptTiles: c.String(), Difficulty: diff,
		Tags: []string{"waits-set", "waits"}, GlossaryRefs: []string{"tenpai", "wait"}}
	if asDigits {
		q.Prompt = "Which answer lists all the waits? (ascending digits, tiles with all four copies in the hand excluded)"
		q.Tags = append(q.Tags, "format:digits", "chinitsu")
		q.GlossaryRefs = append(q.GlossaryRefs, "chinitsu")
	} else {
		q.Prompt = "Which answer lists all the tiles that complete this hand?"
		q.Tags = append(q.Tags, "format:tiles")
	}
	if trap {
		q.Tags = append(q.Tags, "four-copy-trap")
	}
	q.Explanation = explain(c, w)
	if trap {
		var held []string
		for _, t := range sw {
			if !has[t] {
				held = append(held, t.Name())
			}
		}
		q.Explanation += fmt.Sprintf(" Not counted: the %s, because all four copies are already in the hand.", strings.Join(held, ", "))
	}
	b.finish(&q, correct, texts, nil)
	b.add(q)
}

func main() {
	out := flag.String("out", "../data/questions/waits.json", "output file")
	flag.Parse()
	r := rand.New(rand.NewSource(20260915))
	b := &builder{r: r, idN: map[string]int{}}
	seen := map[string]bool{}
	allSuits := []engine.Suit{engine.Man, engine.Pin, engine.Sou}

	// Simple (15): one or two waits, three suits and honors.
	simple := hands(r, 6+4+5*4, allSuits, true, func(c engine.Counts, w []engine.Tile) bool { return len(w) <= 2 }, seen)
	for i := 0; i < 6; i++ {
		b.whichTile(simple[i], "beginner", "simple")
	}
	for i := 6; i < 10; i++ {
		b.count(simple[i], "beginner", "simple")
	}
	rest := simple[10:]
	for i := 0; i < 5; i++ {
		// Retry with shuffled groups until one hand is the only one waiting on a tile.
		for shift := 0; shift < len(rest)-3; shift++ {
			g := append([]engine.Counts(nil), rest[:4]...)
			rest = rest[4:]
			if b.whichHand(g, "intermediate", "simple") {
				break
			}
		}
	}
	// Complex (15): three or more waits.
	multi := func(c engine.Counts, w []engine.Tile) bool { return len(w) >= 3 }
	complexH := hands(r, 15, allSuits, true, multi, seen)
	for i := 0; i < 4; i++ {
		b.count(complexH[i], "advanced", "complex")
	}
	for i := 4; i < 8; i++ {
		b.notAWait(complexH[i], "advanced", "complex")
	}
	for i := 8; i < 15; i++ {
		b.waitsSet(complexH[i], "advanced", "complex", false)
	}
	// Chinitsu (20): one suit, answers as ascending digits; 8 of them with the four-copy trap.
	trapH := hands(r, 8, []engine.Suit{engine.Man}, false, func(c engine.Counts, w []engine.Tile) bool {
		return len(engine.StructuralWaits(c)) != len(w) && len(w) >= 2
	}, seen)
	plain := hands(r, 12, allSuits[:3], false, func(c engine.Counts, w []engine.Tile) bool {
		// single-suit hands only, no trap
		suits := 0
		for s := engine.Man; s <= engine.Sou; s++ {
			for n := 0; n < 9; n++ {
				if c[engine.Tile(int(s)*9+n)] > 0 {
					suits++
					break
				}
			}
		}
		return suits == 1 && len(w) >= 3 && len(engine.StructuralWaits(c)) == len(w)
	}, seen)
	var chin []engine.Counts
	for i := 0; i < 8; i++ {
		chin = append(chin, trapH[i])
		if i < 12 {
			chin = append(chin, plain[i])
		}
	}
	chin = append(chin, plain[8:]...)
	r.Shuffle(len(chin), func(i, j int) { chin[i], chin[j] = chin[j], chin[i] })
	for _, c := range chin {
		b.waitsSet(c, "exam", "chinitsu", true)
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
