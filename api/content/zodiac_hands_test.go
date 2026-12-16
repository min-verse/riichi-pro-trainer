package content

import (
	"slices"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

// Every example hand is scored by the engine and must show exactly its own
// sign's yaku, so that one sign's picture never also shows another's.
func TestZodiacExampleHands(t *testing.T) {
	// The engine's name where it differs from the sign's display name.
	names := map[string][]string{
		"yakuhai": {engine.YYakuhaiDragon}, "haitei-raoyue": {engine.YHaitei}, "houtei-raoyui": {engine.YHoutei},
		"chiihou": {engine.YChihou},
	}
	// Yaku that cannot be left out of a sign's hand.
	also := map[string][]string{
		"ippatsu":    {engine.YRiichi},                               // ippatsu needs riichi
		"honroutou":  {engine.YChiitoitsu},                           // always with seven pairs or all triplets
		"shousangen": {engine.YYakuhaiDragon, engine.YYakuhaiDragon}, // its two dragon triplets
	}
	melds := map[string]engine.MeldKind{"chi": engine.Chi, "pon": engine.Pon, "minkan": engine.Minkan, "ankan": engine.Ankan}

	for _, s := range loadZodiac(t).Signs {
		ex := s.Example
		if ex == nil {
			t.Errorf("%s: no example hand", s.ID)
			continue
		}
		win := engine.MustParse(ex.Win)
		w := engine.Win{
			Tsumo: ex.Tsumo, SeatWind: engine.South, RoundWind: engine.East,
			Riichi: s.ID == "riichi" || s.ID == "ippatsu", DoubleRiichi: s.ID == "double-riichi", Ippatsu: s.ID == "ippatsu",
			Haitei: s.ID == "haitei-raoyue", Houtei: s.ID == "houtei-raoyui", Rinshan: s.ID == "rinshan-kaihou",
			Chankan: s.ID == "chankan", Tenhou: s.ID == "tenhou", Chihou: s.ID == "chiihou",
		}
		if s.ID == "tenhou" {
			w.SeatWind = engine.East
		}
		anyKey := false
		for _, g := range ex.Groups {
			anyKey = anyKey || g.Key
			c := engine.MustParse(g.Tiles)
			if g.Meld == "" {
				for i, n := range c {
					w.Concealed[i] += n
				}
				continue
			}
			kind, ok := melds[g.Meld]
			first := slices.IndexFunc(c[:], func(n uint8) bool { return n > 0 })
			if !ok || first < 0 {
				t.Fatalf("%s: bad group %+v", s.ID, g)
			}
			m := engine.Meld{Kind: kind, Tile: engine.Tile(first)}
			var want engine.Counts
			for _, tile := range m.Tiles() {
				want[tile]++
			}
			if want != c {
				t.Fatalf("%s: %q is not a %s", s.ID, g.Tiles, g.Meld)
			}
			w.Melds = append(w.Melds, m)
		}
		if !anyKey && !ex.ShowWin {
			t.Errorf("%s: nothing would be drawn bright", s.ID)
		}
		w.WinTile = engine.Tile(slices.IndexFunc(win[:], func(n uint8) bool { return n > 0 }))

		res, err := engine.Score(w, engine.WRC2025)
		if err != nil {
			t.Errorf("%s: %v", s.ID, err)
			continue
		}
		got := slices.Clone(res.Yakuman)
		for _, y := range res.Yaku {
			got = append(got, y.Name)
		}
		want, ok := names[s.ID]
		if !ok {
			want = []string{strings.ToLower(s.Name)}
		}
		want = append(slices.Clone(want), also[s.ID]...)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: hand scores %v, want %v", s.ID, got, want)
		}
	}
}
