package engine

import (
	"errors"
	"fmt"
)

// MeldKind is a declared group: called from a discard, or a concealed quad.
type MeldKind uint8

const (
	Chi        MeldKind = iota // called sequence
	Pon                        // called triplet
	Minkan                     // called quad (from a discard)
	Ankan                      // concealed quad: the hand stays closed
	Shouminkan                 // promoted quad (pon + fourth tile)
)

// IsQuad reports the three quad kinds.
func (k MeldKind) IsQuad() bool { return k == Minkan || k == Ankan || k == Shouminkan }

// Opens reports whether the meld makes the hand open. Only a concealed quad
// keeps the hand closed (WRC Rules 2025 s8.7.3, s11.5).
func (k MeldKind) Opens() bool { return k != Ankan }

// Meld is one declared group. Tile is the lowest tile for Chi, otherwise the
// repeated tile.
type Meld struct {
	Kind MeldKind
	Tile Tile
}

// Tiles lists the physical tiles of the meld (4 for quads).
func (m Meld) Tiles() []Tile {
	switch {
	case m.Kind == Chi:
		return []Tile{m.Tile, m.Tile + 1, m.Tile + 2}
	case m.Kind.IsQuad():
		return []Tile{m.Tile, m.Tile, m.Tile, m.Tile}
	default:
		return []Tile{m.Tile, m.Tile, m.Tile}
	}
}

// WaitShape is how the winning tile completed the hand. It decides wait fu
// and pinfu (RULES.md section 3).
type WaitShape uint8

const (
	Ryanmen WaitShape = iota // two-sided
	Kanchan                  // middle
	Penchan                  // edge
	Tanki                    // pair
	Shanpon                  // completes a triplet
)

func (w WaitShape) String() string {
	return [...]string{"ryanmen", "kanchan", "penchan", "tanki", "shanpon"}[w]
}

// Win describes a winning hand and its situation: everything scoring needs.
type Win struct {
	// Concealed tiles, INCLUDING the winning tile. Declared melds go in Melds.
	Concealed Counts
	Melds     []Meld
	WinTile   Tile
	Tsumo     bool // false = ron (robbing a quad is a ron)

	SeatWind, RoundWind Tile // East..North; the dealer is the East seat

	Riichi       bool
	DoubleRiichi bool // riichi on the first discard; replaces Riichi
	Ippatsu      bool
	Haitei       bool // tsumo on the last live-wall tile
	Houtei       bool // ron on the last discard
	Rinshan      bool // tsumo on a quad replacement tile
	Chankan      bool // ron by robbing a promoted quad
	// Renhou marks a ron before the winner's first draw with no calls before.
	// The caller decides whether it applies; the engine only checks closed+ron.
	Renhou bool
	// Tenhou (dealer) and Chihou (non-dealer) mark a tsumo on the winner's
	// first draw, with no calls or concealed quads before (s11.5.6).
	Tenhou, Chihou bool
	// Liability (pao) for a fed Big Dragons, Big Winds, or Four Quads.
	Liability *Liability

	DoraIndicators []Tile // initial and kan dora indicators
	UraIndicators  []Tile // only used if the winner declared riichi

	Honba        int // continuance counters on the table
	RiichiSticks int // riichi deposits on the table (incl. the winner's own)
}

// IsDealer reports whether the winner is the East seat.
func (w Win) IsDealer() bool { return w.SeatWind == East }

// Closed reports a concealed hand: no melds other than concealed quads.
func (w Win) Closed() bool {
	for _, m := range w.Melds {
		if m.Kind.Opens() {
			return false
		}
	}
	return true
}

func (w Win) riichi() bool { return w.Riichi || w.DoubleRiichi }

// AllTiles counts every tile in the hand, melds included (quads count 4).
func (w Win) AllTiles() Counts {
	c := w.Concealed
	for _, m := range w.Melds {
		for _, t := range m.Tiles() {
			c[t]++
		}
	}
	return c
}

// ErrNoYaku means the hand is complete but has no yaku, so it cannot win.
// Dora are not yaku (WRC Rules 2025 s3.5).
var ErrNoYaku = errors.New("complete hand has no yaku")

// Liability records that Liable fed the last set of a Big Dragons, Big Winds
// or Four Quads (WRC Rules 2025 s9.1.1, s11.2.1). The caller decides whether
// liability applies; the engine computes the split.
type Liability struct {
	Yakuman   string // YDaisangen, YDaisuushii or YSuukantsu
	Liable    Tile   // seat wind of the feeding player
	Discarder Tile   // ron only: seat wind of the discarder (may be Liable)
}

// ErrNotComplete means the tiles do not form a complete hand.
var ErrNotComplete = errors.New("tiles do not form a complete hand")

// Validate checks that the Win is physically possible and its flags agree.
func (w Win) Validate() error {
	if !w.WinTile.Valid() || w.Concealed[w.WinTile] == 0 {
		return fmt.Errorf("winning tile %v must be among the concealed tiles", w.WinTile)
	}
	if n := w.Concealed.Total() + 3*len(w.Melds); n != 14 {
		return fmt.Errorf("hand has %d tiles (counting quads as 3), want 14", n)
	}
	if len(w.Melds) > 4 {
		return fmt.Errorf("%d melds, at most 4", len(w.Melds))
	}
	for _, m := range w.Melds {
		if !m.Tile.Valid() || (m.Kind == Chi && (m.Tile.IsHonor() || m.Tile.Number() > 7)) {
			return fmt.Errorf("invalid meld %+v", m)
		}
	}
	for t, n := range w.AllTiles() {
		if n > CopiesPerKind {
			return fmt.Errorf("more than four %v in the hand", Tile(t))
		}
	}
	if !w.SeatWind.IsWind() || !w.RoundWind.IsWind() {
		return errors.New("seat and round wind must be wind tiles")
	}
	quads := 0
	for _, m := range w.Melds {
		if m.Kind.IsQuad() {
			quads++
		}
	}
	switch {
	case w.riichi() && !w.Closed():
		return errors.New("riichi requires a closed hand")
	case w.Ippatsu && !w.riichi():
		return errors.New("ippatsu requires riichi")
	case len(w.UraIndicators) > 0 && !w.riichi():
		return errors.New("ura dora are only revealed for a riichi winner")
	case w.Haitei && !w.Tsumo, w.Rinshan && !w.Tsumo:
		return errors.New("haitei and rinshan are tsumo wins")
	case w.Houtei && w.Tsumo, w.Chankan && w.Tsumo, w.Renhou && w.Tsumo:
		return errors.New("houtei, chankan, and renhou are ron wins")
	case w.Rinshan && quads == 0:
		return errors.New("rinshan needs a declared quad")
	case w.Renhou && !w.Closed():
		return errors.New("renhou requires a closed hand")
	case (w.Tenhou || w.Chihou) && (!w.Tsumo || len(w.Melds) > 0 || w.riichi() || w.Renhou):
		return errors.New("tenhou and chihou are tsumo wins on the first draw, with no calls, quads, or riichi")
	case w.Tenhou && !w.IsDealer(), w.Chihou && w.IsDealer():
		return errors.New("tenhou is the dealer's first-draw win; chihou a non-dealer's")
	}
	if l := w.Liability; l != nil {
		switch {
		case l.Yakuman != YDaisangen && l.Yakuman != YDaisuushii && l.Yakuman != YSuukantsu:
			return fmt.Errorf("liability applies only to big dragons, big winds, and four quads, not %q", l.Yakuman)
		case !l.Liable.IsWind() || l.Liable == w.SeatWind:
			return errors.New("the liable player must be another seat")
		case !w.Tsumo && (!l.Discarder.IsWind() || l.Discarder == w.SeatWind):
			return errors.New("a ron with liability needs the discarder's seat")
		}
	}
	return nil
}
