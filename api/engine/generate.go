package engine

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// Hand is a generated winning hand with its answer key. The key is always
// computed by Score: nothing here is hand-written (CLAUDE.md working rule 6).
type Hand struct {
	Win Win
	Key Result
}

// String shows the hand compactly: concealed tiles, then melds in brackets
// (ankan as [1111m*]), the winning tile and the situation.
func (h Hand) String() string {
	w := h.Win
	var b strings.Builder
	b.WriteString(w.Concealed.String())
	for _, m := range w.Melds {
		txt := FormatTiles(m.Tiles())
		if m.Kind == Ankan {
			txt += "*"
		}
		fmt.Fprintf(&b, " [%s]", txt)
	}
	how := "ron"
	if w.Tsumo {
		how = "tsumo"
	}
	fmt.Fprintf(&b, " %s %s, seat %s round %s", how, w.WinTile, w.SeatWind, w.RoundWind)
	if w.Riichi {
		b.WriteString(", riichi")
	}
	if w.Ippatsu {
		b.WriteString(", ippatsu")
	}
	fmt.Fprintf(&b, ", dora ind %s", FormatTiles(w.DoraIndicators))
	if len(w.UraIndicators) > 0 {
		fmt.Fprintf(&b, ", ura ind %s", FormatTiles(w.UraIndicators))
	}
	return b.String()
}

// GenOptions tune the generator. The zero value is a sensible mix.
type GenOptions struct {
	Rules Rules // zero value = WRC2025
	// OpenRate is the chance a hand has called melds (default 0.4).
	OpenRate float64
}

func (o GenOptions) rules() Rules {
	if o.Rules == (Rules{}) {
		return WRC2025
	}
	return o.Rules
}

// maxAttempts bounds the retry loop: most random shapes have a yaku within
// a few tries (riichi alone makes any closed hand valid).
const maxAttempts = 1000

// GenerateHand returns one random valid winning hand and its answer key.
// The same r state always gives the same hand.
func GenerateHand(r *rand.Rand, opt GenOptions) (Hand, error) {
	rules := opt.rules()
	openRate := opt.OpenRate
	if openRate == 0 {
		openRate = 0.4
	}
	for range maxAttempts {
		w, ok := randomWin(r, openRate)
		if !ok {
			continue
		}
		res, err := Score(w, rules)
		if err != nil {
			continue // usually ErrNoYaku: try another hand
		}
		return Hand{Win: w, Key: res}, nil
	}
	return Hand{}, fmt.Errorf("no valid hand after %d attempts", maxAttempts)
}

// tilePool picks which tiles a hand may use, so that flush, all-simples and
// honor hands appear often enough to practice (uniform tiles rarely make
// them). Returns nil for "any tile".
func tilePool(r *rand.Rand) func(Tile) bool {
	suit := Suit(r.IntN(3))
	switch r.IntN(10) {
	case 0: // full flush
		return func(t Tile) bool { return t.Suit() == suit }
	case 1: // half flush
		return func(t Tile) bool { return t.Suit() == suit || t.IsHonor() }
	case 2, 3: // all simples
		return Tile.IsSimple
	}
	return nil
}

// supply tracks the physical tiles left: at most four of each kind across
// the hand, its melds and the dora indicators.
type supply Counts

func (s *supply) take(t Tile, n int) bool {
	if int(s[t])+n > CopiesPerKind {
		return false
	}
	s[t] += uint8(n)
	return true
}

// randomWin builds one random complete hand with a random situation. It
// may fail (ok=false) when the tile supply runs out; the caller retries.
func randomWin(r *rand.Rand, openRate float64) (w Win, ok bool) {
	allowed := tilePool(r)
	pick := func() Tile {
		for {
			t := Tile(r.IntN(NumKinds))
			if allowed == nil || allowed(t) {
				return t
			}
		}
	}
	var used supply
	winds := []Tile{East, South, West, North}
	w.SeatWind = winds[r.IntN(4)]
	w.RoundWind = winds[r.IntN(2)] // WRC: East and South rounds only

	if r.IntN(12) == 0 { // seven pairs: closed only
		pairs := map[Tile]bool{}
		for len(pairs) < 7 {
			t := pick()
			if !pairs[t] && used.take(t, 2) {
				pairs[t] = true
				w.Concealed[t] += 2
			}
		}
	} else {
		open := r.Float64() < openRate
		for g := 0; g < 4; g++ {
			first, seq := pick(), r.IntN(4) > 0 // mostly sequences, as in play
			if seq && (first.IsHonor() || first.Number() > 7) {
				seq = false
			}
			if seq && (allowed != nil && !(allowed(first+1) && allowed(first+2))) {
				return w, false
			}
			if seq {
				if !used.take(first, 1) || !used.take(first+1, 1) || !used.take(first+2, 1) {
					return w, false
				}
			} else if !used.take(first, 3) {
				return w, false
			}
			// Turn the set into a meld: called if the hand is open, and
			// sometimes a quad (a concealed quad keeps the hand closed).
			quad := !seq && r.IntN(10) == 0 && used.take(first, 1)
			switch {
			case quad && (!open || r.IntN(3) == 0):
				w.Melds = append(w.Melds, Meld{Ankan, first})
			case quad:
				w.Melds = append(w.Melds, Meld{[]MeldKind{Minkan, Shouminkan}[r.IntN(2)], first})
			case open && r.IntN(2) == 0 && seq:
				w.Melds = append(w.Melds, Meld{Chi, first})
			case open && !seq && r.IntN(2) == 0:
				w.Melds = append(w.Melds, Meld{Pon, first})
			case seq:
				w.Concealed[first]++
				w.Concealed[first+1]++
				w.Concealed[first+2]++
			default:
				w.Concealed[first] += 3
			}
		}
		pair := pick()
		if !used.take(pair, 2) {
			return w, false
		}
		w.Concealed[pair] += 2
	}

	// Winning tile: any concealed tile (melds were completed earlier).
	var tiles []Tile
	for t, n := range w.Concealed {
		for range n {
			tiles = append(tiles, Tile(t))
		}
	}
	w.WinTile = tiles[r.IntN(len(tiles))]
	w.Tsumo = r.IntN(2) == 0
	if w.Closed() && r.IntN(2) == 0 {
		w.Riichi = true
		w.Ippatsu = r.IntN(6) == 0
	}

	// One dora indicator, plus one per quad (kan dora); as many ura
	// indicators for a riichi winner. Indicators are physical tiles too.
	quads := 0
	for _, m := range w.Melds {
		if m.Kind.IsQuad() {
			quads++
		}
	}
	indicator := func() (Tile, bool) {
		for range 100 {
			if t := Tile(r.IntN(NumKinds)); used.take(t, 1) {
				return t, true
			}
		}
		return 0, false
	}
	for range 1 + quads {
		t, ok := indicator()
		if !ok {
			return w, false
		}
		w.DoraIndicators = append(w.DoraIndicators, t)
		if w.Riichi {
			if t, ok = indicator(); !ok {
				return w, false
			}
			w.UraIndicators = append(w.UraIndicators, t)
		}
	}

	w.Honba = []int{0, 0, 0, 1, 1, 2, 3}[r.IntN(7)]
	w.RiichiSticks = r.IntN(3)
	if w.Riichi {
		w.RiichiSticks++ // the winner's own deposit is on the table
	}
	return w, w.Validate() == nil
}
