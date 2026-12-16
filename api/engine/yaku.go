package engine

import (
	"fmt"
	"strings"
)

// Yaku names, as listed in RULES.md section 2 (Japanese romanisation).
const (
	YRiichi         = "riichi"
	YIppatsu        = "ippatsu"
	YMenzenTsumo    = "menzen tsumo"
	YPinfu          = "pinfu"
	YIipeikou       = "iipeikou"
	YTanyao         = "tanyao"
	YYakuhaiDragon  = "yakuhai (dragon)"
	YYakuhaiSeat    = "yakuhai (seat wind)"
	YYakuhaiRound   = "yakuhai (round wind)"
	YChankan        = "chankan"
	YRinshan        = "rinshan kaihou"
	YHaitei         = "haitei"
	YHoutei         = "houtei"
	YDoubleRiichi   = "double riichi"
	YChiitoitsu     = "chiitoitsu"
	YIttsu          = "ittsu"
	YSanshokuDoujun = "sanshoku doujun"
	YSanshokuDoukou = "sanshoku doukou"
	YToitoi         = "toitoi"
	YSanankou       = "sanankou"
	YSankantsu      = "sankantsu"
	YChanta         = "chanta"
	YHonroutou      = "honroutou"
	YShousangen     = "shousangen"
	YRyanpeikou     = "ryanpeikou"
	YHonitsu        = "honitsu"
	YJunchan        = "junchan"
	YRenhou         = "renhou"
	YChinitsu       = "chinitsu"
)

// YakuHan is one scored yaku.
type YakuHan struct {
	Name string
	Han  int
}

type setKind uint8

const (
	kSeq setKind = iota
	kTrip
	kQuad
)

// set is a group in a reading, from either the concealed tiles or a meld.
type set struct {
	kind  setKind
	first Tile
	// open: part of a called meld (affects closed-only yaku and fu).
	open bool
	// concealed: counts as concealed for fu and sanankou. False for open
	// melds and for a triplet completed by ron (WRC Rules 2025 s11.3).
	concealed bool
}

func (s set) tiles() []Tile {
	if s.kind == kSeq {
		return []Tile{s.first, s.first + 1, s.first + 2}
	}
	return []Tile{s.first, s.first, s.first}
}

// reading is one interpretation of the hand: a decomposition plus where the
// winning tile sits. Scoring tries every reading and keeps the best
// (WRC Rules 2025 s9.1, s11.3).
type reading struct {
	kokushi    bool // thirteen orphans: only yakuman apply
	sevenPairs bool
	sets       []set
	pair       Tile   // standard form
	pairs      []Tile // seven pairs form
	wait       WaitShape
}

func (r reading) String() string {
	var parts []string
	if r.kokushi {
		return "kokushi: pair " + FormatTiles([]Tile{r.pair, r.pair}) + " [" + r.wait.String() + "]"
	}
	if r.sevenPairs {
		for _, p := range r.pairs {
			parts = append(parts, FormatTiles([]Tile{p, p}))
		}
	} else {
		for _, s := range r.sets {
			txt := FormatTiles(s.tiles())
			if s.kind == kQuad {
				txt = FormatTiles([]Tile{s.first, s.first, s.first, s.first})
			}
			if s.open {
				txt = "(" + txt + ")"
			}
			parts = append(parts, txt)
		}
		parts = append(parts, FormatTiles([]Tile{r.pair, r.pair}))
	}
	return strings.Join(parts, " ") + " [" + r.wait.String() + "]"
}

// readings lists every reading of the win.
func readings(w Win) []reading {
	var meldSets []set
	for _, m := range w.Melds {
		switch {
		case m.Kind == Chi:
			meldSets = append(meldSets, set{kSeq, m.Tile, true, false})
		case m.Kind == Pon:
			meldSets = append(meldSets, set{kTrip, m.Tile, true, false})
		case m.Kind == Ankan:
			meldSets = append(meldSets, set{kQuad, m.Tile, false, true})
		default: // Minkan, Shouminkan
			meldSets = append(meldSets, set{kQuad, m.Tile, true, false})
		}
	}
	var out []reading
	for _, d := range Decompose(w.Concealed) {
		switch d.Form {
		case ThirteenOrphans:
			out = append(out, reading{kokushi: true, pair: d.Pair, wait: Tanki})
		case SevenPairs:
			out = append(out, reading{sevenPairs: true, pairs: d.Pairs, wait: Tanki})
		case Standard:
			base := func() []set {
				s := append([]set{}, meldSets...)
				for _, g := range d.Groups {
					k := kSeq
					if g.Kind == Triplet {
						k = kTrip
					}
					s = append(s, set{k, g.First, false, true})
				}
				return s
			}
			if d.Pair == w.WinTile {
				out = append(out, reading{sets: base(), pair: d.Pair, wait: Tanki})
			}
			seen := map[string]bool{}
			for i, g := range d.Groups {
				var wait WaitShape
				switch {
				case g.Kind == Triplet && g.First == w.WinTile:
					wait = Shanpon
				case g.Kind == Sequence && w.WinTile >= g.First && w.WinTile <= g.First+2:
					switch w.WinTile - g.First {
					case 1:
						wait = Kanchan
					case 0:
						wait = Ryanmen
						if g.First.Number() == 7 { // 789 won on the 7
							wait = Penchan
						}
					case 2:
						wait = Ryanmen
						if g.First.Number() == 1 { // 123 won on the 3
							wait = Penchan
						}
					}
				default:
					continue
				}
				key := fmt.Sprint(g, wait)
				if seen[key] {
					continue // identical groups give identical readings
				}
				seen[key] = true
				sets := base()
				if g.Kind == Triplet && !w.Tsumo {
					// A triplet completed by ron counts as melded for fu and
					// sanankou, though the hand stays closed (s11.3, s11.5).
					sets[len(meldSets)+i].concealed = false
				}
				out = append(out, reading{sets: sets, pair: d.Pair, wait: wait})
			}
		}
	}
	return out
}

// isValueHonor: dragons, the seat wind and the round wind.
func isValueHonor(t Tile, w Win) bool {
	return t.IsDragon() || t == w.SeatWind || t == w.RoundWind
}

// yakuFor lists the non-yakuman yaku of one reading (RULES.md section 2).
// Renhou is handled separately in Score because it doesn't combine.
func yakuFor(w Win, r reading) []YakuHan {
	if r.kokushi {
		return nil // thirteen orphans is always a yakuman (yakumanFor)
	}
	closed := w.Closed()
	var y []YakuHan
	add := func(name string, closedHan, openHan int) {
		han := openHan
		if closed {
			han = closedHan
		}
		if han > 0 {
			y = append(y, YakuHan{name, han})
		}
	}

	// Every tile and every "unit" (set or pair) of the reading.
	var tiles []Tile
	var units [][]Tile
	if r.sevenPairs {
		for _, p := range r.pairs {
			tiles = append(tiles, p, p)
			units = append(units, []Tile{p, p})
		}
	} else {
		for _, s := range r.sets {
			tiles = append(tiles, s.tiles()...)
			units = append(units, s.tiles())
		}
		tiles = append(tiles, r.pair, r.pair)
		units = append(units, []Tile{r.pair, r.pair})
	}

	// Situational yaku.
	switch {
	case w.DoubleRiichi:
		add(YDoubleRiichi, 2, 0)
	case w.Riichi:
		add(YRiichi, 1, 0)
	}
	if w.Ippatsu {
		add(YIppatsu, 1, 0)
	}
	if w.Tsumo {
		add(YMenzenTsumo, 1, 0)
	}
	if w.Chankan {
		add(YChankan, 1, 1)
	}
	if w.Rinshan {
		add(YRinshan, 1, 1)
	} else if w.Haitei { // not combined with rinshan (s11.5.1)
		add(YHaitei, 1, 1)
	}
	if w.Houtei {
		add(YHoutei, 1, 1)
	}

	// Tile-pattern yaku shared by both forms.
	allSimple, allTermHonor, hasHonor, hasTerminal := true, true, false, false
	suits := map[Suit]bool{}
	for _, t := range tiles {
		allSimple = allSimple && t.IsSimple()
		allTermHonor = allTermHonor && t.IsTerminalOrHonor()
		hasHonor = hasHonor || t.IsHonor()
		hasTerminal = hasTerminal || t.IsTerminal()
		if !t.IsHonor() {
			suits[t.Suit()] = true
		}
	}
	if allSimple {
		add(YTanyao, 1, 1)
	}
	if allTermHonor && hasHonor && hasTerminal {
		add(YHonroutou, 2, 2)
	}
	if len(suits) == 1 && !hasHonor {
		add(YChinitsu, 6, 5)
	} else if len(suits) == 1 && hasHonor {
		add(YHonitsu, 3, 2)
	}

	if r.sevenPairs {
		add(YChiitoitsu, 2, 0)
		return y
	}

	// Standard-form yaku.
	var seqs, trips []set // trips include quads
	quads, concealedTrips := 0, 0
	for _, s := range r.sets {
		if s.kind == kSeq {
			seqs = append(seqs, s)
			continue
		}
		trips = append(trips, s)
		if s.kind == kQuad {
			quads++
		}
		if s.concealed {
			concealedTrips++
		}
	}

	if closed && len(w.Melds) == 0 && len(seqs) == 4 && !isValueHonor(r.pair, w) && r.wait == Ryanmen {
		add(YPinfu, 1, 0)
	}

	// Identical sequences: 1 pair = iipeikou, 2 pairs = ryanpeikou (s11.5).
	if closed {
		same := map[Tile]int{}
		for _, s := range seqs {
			same[s.first]++
		}
		twins := 0
		for _, n := range same {
			twins += n / 2
		}
		if twins >= 2 {
			add(YRyanpeikou, 3, 0)
		} else if twins == 1 {
			add(YIipeikou, 1, 0)
		}
	}

	for _, s := range trips {
		t := s.first
		if t.IsDragon() {
			y = append(y, YakuHan{YYakuhaiDragon, 1})
		}
		if t == w.SeatWind {
			y = append(y, YakuHan{YYakuhaiSeat, 1})
		}
		if t == w.RoundWind {
			y = append(y, YakuHan{YYakuhaiRound, 1})
		}
	}

	// Ittsu: 123, 456, 789 in one suit.
	for suit := Man; suit <= Sou; suit++ {
		have := map[int]bool{}
		for _, s := range seqs {
			if s.first.Suit() == suit {
				have[s.first.Number()] = true
			}
		}
		if have[1] && have[4] && have[7] {
			add(YIttsu, 2, 1)
		}
	}
	// Sanshoku: same number in all three suits.
	for n := 1; n <= 9; n++ {
		seqSuits, tripSuits := map[Suit]bool{}, map[Suit]bool{}
		for _, s := range seqs {
			if s.first.Number() == n {
				seqSuits[s.first.Suit()] = true
			}
		}
		for _, s := range trips {
			if !s.first.IsHonor() && s.first.Number() == n {
				tripSuits[s.first.Suit()] = true
			}
		}
		if len(seqSuits) == 3 {
			add(YSanshokuDoujun, 2, 1)
		}
		if len(tripSuits) == 3 {
			add(YSanshokuDoukou, 2, 2)
		}
	}
	if len(trips) == 4 {
		add(YToitoi, 2, 2)
	}
	// Exactly three: four is suuankou / suukantsu, yakuman added in R3b.
	if concealedTrips == 3 {
		add(YSanankou, 2, 2)
	}
	if quads == 3 {
		add(YSankantsu, 2, 2)
	}

	// Chanta / junchan: every unit has a terminal (or honor), with a sequence.
	allUnitsTermHonor, allUnitsTerm := true, true
	for _, u := range units {
		th, te := false, false
		for _, t := range u {
			th = th || t.IsTerminalOrHonor()
			te = te || t.IsTerminal()
		}
		allUnitsTermHonor = allUnitsTermHonor && th
		allUnitsTerm = allUnitsTerm && te
	}
	if len(seqs) > 0 {
		if allUnitsTerm && !hasHonor {
			add(YJunchan, 3, 2)
		} else if allUnitsTermHonor && hasHonor {
			add(YChanta, 2, 1)
		}
	}

	// Shousangen: two dragon triplets/quads and a dragon pair.
	dragonTrips := 0
	for _, s := range trips {
		if s.first.IsDragon() {
			dragonTrips++
		}
	}
	if dragonTrips == 2 && r.pair.IsDragon() {
		add(YShousangen, 2, 2)
	}
	return y
}

// YakuNames lists every non-yakuman yaku the engine can score, in the order
// of RULES.md section 2 (1 han first). Used by the drills' answer lists.
var YakuNames = []string{
	YRiichi, YIppatsu, YMenzenTsumo, YPinfu, YIipeikou, YTanyao,
	YYakuhaiDragon, YYakuhaiSeat, YYakuhaiRound, YChankan, YRinshan, YHaitei, YHoutei,
	YDoubleRiichi, YChiitoitsu, YIttsu, YSanshokuDoujun, YSanshokuDoukou, YToitoi,
	YSanankou, YSankantsu, YChanta, YHonroutou, YShousangen,
	YRyanpeikou, YHonitsu, YJunchan, YRenhou, YChinitsu,
}

// YakumanNames lists the twelve WRC yakuman.
var YakumanNames = []string{
	"tenhou", "chihou", "kokushi musou", "suuankou", "daisangen", "shousuushii",
	"daisuushii", "tsuuiisou", "chinroutou", "ryuuiisou", "chuuren poutou", "suukantsu",
}
