package engine

import (
	"errors"
	"fmt"
)

// Rules holds the scoring options that vary between rulesets. Ruleset
// options are configuration, not hard-coded (riichi-pro-trainer/CLAUDE.md).
type Rules struct {
	KiriageMangan  bool // 4 han 30 fu and 3 han 60 fu score mangan
	HonbaRon       int  // per counter, paid by the discarder
	HonbaTsumoEach int  // per counter, paid by each payer
	RiichiDeposit  int  // value of one riichi stick
	// Fu for a pair of the wind that is both seat and round wind. WRC: 2
	// (RULES.md section 3); some rules use 4.
	DoubleWindPairFu int
}

// WRC2025 is the default ruleset (RULES.md section 19).
var WRC2025 = Rules{KiriageMangan: true, HonbaRon: 300, HonbaTsumoEach: 100, RiichiDeposit: 1000,
	DoubleWindPairFu: 2}

// Limit names a capped hand value.
type Limit uint8

const (
	NoLimit Limit = iota
	Mangan
	Haneman
	Baiman
	Sanbaiman
	Yonbaiman // 13+ han without a yakuman yaku (WRC: same value as yakuman)
	Yakuman   // one or more yakuman yaku; Result.Yakuman says how many
)

func (l Limit) String() string {
	return [...]string{"", "mangan", "haneman", "baiman", "sanbaiman", "yonbaiman", "yakuman"}[l]
}

// BaseValue converts han and fu to base points (WRC Rules 2025 s11.2,
// RULES.md section 4).
func BaseValue(han, fu int, r Rules) (int, Limit) {
	switch {
	case han >= 13:
		return 8000, Yonbaiman
	case han >= 11:
		return 6000, Sanbaiman
	case han >= 8:
		return 4000, Baiman
	case han >= 6:
		return 3000, Haneman
	case han >= 5:
		return 2000, Mangan
	}
	base := fu << (han + 2) // fu * 2^(han+2); Go note: << on ints is a shift
	if base >= 2000 {
		return 2000, Mangan
	}
	if r.KiriageMangan && base == 1920 {
		return 2000, Mangan
	}
	return base, NoLimit
}

func roundUp100(x int) int { return (x + 99) / 100 * 100 }

// Payment is what the winner collects.
type Payment struct {
	Dealer bool // the winner is East
	Tsumo  bool
	// Before honba and riichi sticks (the values the exam asks for):
	Ron            int // paid by the discarder
	TsumoAll       int // dealer tsumo: paid by each opponent
	TsumoNonDealer int // non-dealer tsumo: paid by each non-dealer
	TsumoDealer    int // non-dealer tsumo: paid by the dealer
	// Extras:
	Honba  int // total honba points collected
	Sticks int // riichi deposits collected
	Total  int // everything the winner receives
	// ByPayer is set only when liability (pao) applies: what each opponent
	// pays, keyed by seat wind, honba included, riichi sticks excluded.
	ByPayer map[Tile]int
}

// Exam formats the payment like the WRPM exam answers: "xxxx" for ron,
// "xxxx all" for a dealer tsumo, "xxxx/xxxx" (non-dealers/dealer) otherwise.
func (p Payment) Exam() string {
	switch {
	case !p.Tsumo:
		return fmt.Sprint(p.Ron)
	case p.Dealer:
		return fmt.Sprintf("%d all", p.TsumoAll)
	default:
		return fmt.Sprintf("%d/%d", p.TsumoNonDealer, p.TsumoDealer)
	}
}

// Pay computes the payments for a base value (WRC Rules 2025 s9.1, s11.2).
func Pay(base int, dealer, tsumo bool, honba, sticks int, r Rules) Payment {
	p := Payment{Dealer: dealer, Tsumo: tsumo, Sticks: sticks * r.RiichiDeposit}
	switch {
	case !tsumo:
		mult := 4
		if dealer {
			mult = 6
		}
		p.Ron = roundUp100(mult * base)
		p.Honba = honba * r.HonbaRon
		p.Total = p.Ron
	case dealer:
		p.TsumoAll = roundUp100(2 * base)
		p.Honba = 3 * honba * r.HonbaTsumoEach
		p.Total = 3 * p.TsumoAll
	default:
		p.TsumoNonDealer = roundUp100(base)
		p.TsumoDealer = roundUp100(2 * base)
		p.Honba = 3 * honba * r.HonbaTsumoEach
		p.Total = 2*p.TsumoNonDealer + p.TsumoDealer
	}
	p.Total += p.Honba + p.Sticks
	return p
}

// Result is a scored hand.
type Result struct {
	Yaku    []YakuHan // non-yakuman yaku (empty when Yakuman is set)
	Yakuman []string  // yakuman yaku; each is one yakuman, and they stack
	Dora    int       // from dora and kan dora indicators
	Ura     int       // from ura indicators (riichi only)
	Han     int       // yaku + dora + ura
	Fu      int       // rounded (25 for seven pairs; 0 for thirteen orphans)
	FuItems []FuItem  // the lines that add up to Fu, before rounding
	Base    int
	Limit   Limit
	Wait    WaitShape
	Reading string
	Pay     Payment
}

// HasYaku reports whether name (a yaku or yakuman) was scored.
func (r Result) HasYaku(name string) bool {
	for _, y := range r.Yakuman {
		if y == name {
			return true
		}
	}
	for _, y := range r.Yaku {
		if y.Name == name {
			return true
		}
	}
	return false
}

// FuItem is one line of the fu calculation, for showing the working.
type FuItem struct {
	Name string
	Fu   int
}

// fuFor computes rounded fu for one reading (WRC Rules 2025 s11.3,
// RULES.md section 3).
func fuFor(w Win, r reading, pinfu bool, rules Rules) int {
	_, fu := fuBreakdown(w, r, pinfu, rules)
	return fu
}

// fuBreakdown returns the lines that add up to the fu of one reading, and the
// rounded total. Seven pairs is a flat 25 and thirteen orphans has no fu.
func fuBreakdown(w Win, r reading, pinfu bool, rules Rules) ([]FuItem, int) {
	if r.kokushi {
		return nil, 0
	}
	if r.sevenPairs {
		return []FuItem{{"seven pairs (always 25)", 25}}, 25
	}
	items := []FuItem{{"base", 20}}
	add := func(name string, fu int) { items = append(items, FuItem{name, fu}) }
	closed := w.Closed()
	if closed && !w.Tsumo {
		add("closed hand, win by ron", 10)
	}
	if w.Tsumo && !pinfu {
		add("win by tsumo", 2) // includes rinshan, which counts as tsumo (s11.5.1)
	}
	switch r.wait {
	case Kanchan, Penchan, Tanki:
		add(r.wait.String()+" wait", 2)
	}
	for _, s := range r.sets {
		if s.kind == kSeq {
			continue
		}
		v := 2
		if s.first.IsTerminalOrHonor() {
			v = 4
		}
		how := "open"
		if s.concealed {
			v *= 2
			how = "concealed"
		}
		what := "triplet"
		if s.kind == kQuad {
			v *= 4
			what = "quad"
		}
		add(fmt.Sprintf("%s %s of %s", how, what, s.first.Name()), v)
	}
	switch {
	case r.pair.IsWind() && r.pair == w.SeatWind && r.pair == w.RoundWind:
		add("pair of "+r.pair.Name()+" (seat and round wind)", rules.DoubleWindPairFu) // WRC: still 2 (s2, s11.3)
	case isValueHonor(r.pair, w):
		add("pair of "+r.pair.Name()+" (value tiles)", 2)
	}
	raw := 0
	for _, it := range items {
		raw += it.Fu
	}
	if !closed && raw == 20 {
		add("open pinfu", 10) // (s11.3)
		raw = 30
	}
	return items, (raw + 9) / 10 * 10
}

// doraCount counts dora from indicators over every tile in the hand.
// Several indicators pointing to the same tile each count (s11.4).
func doraCount(all Counts, indicators []Tile) int {
	n := 0
	for _, ind := range indicators {
		n += int(all[DoraFromIndicator(ind)])
	}
	return n
}

// ErrLiability means Win.Liability names a yakuman the hand doesn't score.
var ErrLiability = errors.New("liability names a yakuman the hand does not score")

// Score finds the highest-scoring reading of a winning hand and its payment.
func Score(w Win, rules Rules) (Result, error) {
	if err := w.Validate(); err != nil {
		return Result{}, err
	}
	rs := readings(w)
	if len(rs) == 0 {
		return Result{}, ErrNotComplete
	}
	all := w.AllTiles()
	dora := doraCount(all, w.DoraIndicators)
	ura := 0
	if w.riichi() {
		ura = doraCount(all, w.UraIndicators)
	}

	var best Result
	found := false
	better := func(c Result) bool {
		if !found {
			return true
		}
		// Highest payment wins; ties go to more han, then more fu
		// (RULES.md section 21, interpretation 3).
		cv, bv := c.Pay.Total-c.Pay.Honba-c.Pay.Sticks, best.Pay.Total-best.Pay.Honba-best.Pay.Sticks
		if cv != bv {
			return cv > bv
		}
		// A yakuman beats a 13+ han yonbaiman of the same value: it is the
		// real yakuman, which matters for liability (s11.2.2 example 5).
		if len(c.Yakuman) != len(best.Yakuman) {
			return len(c.Yakuman) > len(best.Yakuman)
		}
		if c.Han != best.Han {
			return c.Han > best.Han
		}
		return c.Fu > best.Fu
	}
	for _, r := range rs {
		if ym := yakumanFor(w, r); len(ym) > 0 {
			// Yakuman ignore other yaku and dora (s11.2).
			base := len(ym) * YakumanBase
			items, yfu := fuBreakdown(w, r, false, rules)
			c := Result{Yakuman: ym, Fu: yfu, FuItems: items, Base: base, Limit: Yakuman,
				Wait: r.wait, Reading: r.String(),
				Pay: Pay(base, w.IsDealer(), w.Tsumo, w.Honba, w.RiichiSticks, rules)}
			if better(c) {
				best, found = c, true
			}
			continue
		}
		yaku := yakuFor(w, r)
		if len(yaku) == 0 {
			continue
		}
		han := dora + ura
		pinfu := false
		for _, y := range yaku {
			han += y.Han
			pinfu = pinfu || y.Name == YPinfu
		}
		items, fu := fuBreakdown(w, r, pinfu, rules)
		base, limit := BaseValue(han, fu, rules)
		c := Result{Yaku: yaku, Dora: dora, Ura: ura, Han: han, Fu: fu, FuItems: items, Base: base, Limit: limit,
			Wait: r.wait, Reading: r.String(),
			Pay: Pay(base, w.IsDealer(), w.Tsumo, w.Honba, w.RiichiSticks, rules)}
		if better(c) {
			best, found = c, true
		}
	}
	// Renhou: mangan, not combined with other yaku or dora; use it only if
	// it beats the normal reading (WRC Rules 2025 s11.5.4).
	if w.Renhou {
		c := Result{Yaku: []YakuHan{{YRenhou, 5}}, Han: 5, Base: 2000, Limit: Mangan,
			Wait: rs[0].wait, Reading: rs[0].String(),
			Pay: Pay(2000, w.IsDealer(), false, w.Honba, w.RiichiSticks, rules)}
		if better(c) {
			best, found = c, true
		}
	}
	if !found {
		return Result{}, ErrNoYaku
	}
	if w.Liability != nil {
		if !best.HasYaku(w.Liability.Yakuman) {
			return Result{}, ErrLiability
		}
		best.Pay.ByPayer = payLiability(w, len(best.Yakuman), rules)
	}
	return best, nil
}
