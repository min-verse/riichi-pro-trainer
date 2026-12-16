package engine

// Yakuman names (RULES.md section 2, WRC Rules 2025 s11.5.6).
const (
	YTenhou      = "tenhou"
	YChihou      = "chihou"
	YKokushi     = "kokushi musou"
	YChuuren     = "chuuren poutou"
	YRyuuiisou   = "ryuuiisou"
	YSuuankou    = "suuankou"
	YSuukantsu   = "suukantsu"
	YChinroutou  = "chinroutou"
	YTsuuiisou   = "tsuuiisou"
	YDaisangen   = "daisangen"
	YShousuushii = "shousuushii"
	YDaisuushii  = "daisuushii"
)

// YakumanBase is the base value of one yakuman (s11.2).
const YakumanBase = 8000

// yakumanFor lists the yakuman of one reading. Each one counts once: WRC has
// no double yakuman for special waits (13-sided kokushi, pure nine gates,
// suuankou tanki) or for big winds, but different yakuman stack (s11.2).
func yakumanFor(w Win, r reading) []string {
	var y []string
	if w.Tenhou {
		y = append(y, YTenhou)
	}
	if w.Chihou {
		y = append(y, YChihou)
	}
	if r.kokushi {
		return append(y, YKokushi)
	}

	all := w.AllTiles()
	only := func(ok func(Tile) bool) bool {
		for t, n := range all {
			if n > 0 && !ok(Tile(t)) {
				return false
			}
		}
		return true
	}
	if len(w.Melds) == 0 && isNineGates(w.Concealed) {
		y = append(y, YChuuren) // invalid once a quad is declared (s11.5.6)
	}
	if only(func(t Tile) bool {
		switch t {
		case Green:
			return true
		}
		switch t.Number() {
		case 2, 3, 4, 6, 8:
			return t.Suit() == Sou
		}
		return false
	}) {
		y = append(y, YRyuuiisou)
	}
	if only(Tile.IsTerminal) {
		y = append(y, YChinroutou)
	}
	if only(Tile.IsHonor) {
		y = append(y, YTsuuiisou) // includes seven pairs of honors (RULES.md s22)
	}
	if r.sevenPairs {
		return y
	}

	concealedTrips, quads, dragons, winds := 0, 0, 0, 0
	for _, s := range r.sets {
		if s.kind == kSeq {
			continue
		}
		if s.concealed {
			concealedTrips++ // a triplet completed by ron is not concealed
		}
		if s.kind == kQuad {
			quads++
		}
		if s.first.IsDragon() {
			dragons++
		}
		if s.first.IsWind() {
			winds++
		}
	}
	if concealedTrips == 4 {
		y = append(y, YSuuankou)
	}
	if quads == 4 {
		y = append(y, YSuukantsu)
	}
	if dragons == 3 {
		y = append(y, YDaisangen)
	}
	switch {
	case winds == 4:
		y = append(y, YDaisuushii)
	case winds == 3 && r.pair.IsWind():
		y = append(y, YShousuushii)
	}
	return y
}

// isNineGates: 1112345678999 of one suit plus one more tile of that suit.
func isNineGates(c Counts) bool {
	if c.Total() != 14 {
		return false
	}
	for _, s := range []Suit{Man, Pin, Sou} {
		first := Tile(int(s) * 9)
		n := 0
		ok := c[first] >= 3 && c[first+8] >= 3
		for i := Tile(0); i < 9; i++ {
			n += int(c[first+i])
			ok = ok && c[first+i] >= 1
		}
		if n == 14 && ok {
			return true
		}
	}
	return false
}

// payLiability splits a yakuman payment when a player is liable (pao),
// following WRC Rules 2025 s11.2.1. count is the number of yakuman; exactly
// one of them was fed. The winner's total is unchanged; only who pays moves.
// Returns what each opponent pays, keyed by seat wind (honba included,
// riichi sticks excluded).
func payLiability(w Win, count int, r Rules) map[Tile]int {
	l := w.Liability
	mult := 4
	if w.IsDealer() {
		mult = 6
	}
	fed := mult * YakumanBase          // the fed yakuman, in full
	other := (count - 1) * YakumanBase // base of the other yakuman
	pay := map[Tile]int{}
	for _, s := range []Tile{East, South, West, North} {
		if s != w.SeatWind {
			pay[s] = 0
		}
	}
	if w.Tsumo {
		pay[l.Liable] += fed
		for s := range pay {
			if other > 0 {
				share := other
				if w.IsDealer() || s == East {
					share = 2 * other
				}
				pay[s] += share + w.Honba*r.HonbaTsumoEach
			}
		}
		if count == 1 {
			pay[l.Liable] += 3 * w.Honba * r.HonbaTsumoEach // all honba
		}
		return pay
	}
	pay[l.Liable] += fed / 2
	pay[l.Discarder] += fed/2 + (count-1)*mult*YakumanBase + w.Honba*r.HonbaRon
	return pay
}
