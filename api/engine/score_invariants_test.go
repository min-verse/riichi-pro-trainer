package engine

import (
	"math/rand/v2"
	"testing"
)

// Invariants over generated closed riichi hands (riichi guarantees a yaku):
// scoring never fails, fu is 20, 25 or a multiple of 10 up to 110, every
// payment is a multiple of 100, and totals add up.
func TestScoreInvariants(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	winds := []Tile{East, South, West, North}
	for i := 0; i < 3000; i++ {
		suits := []Suit{Man, Pin, Sou, Honor}
		if i%3 == 0 {
			suits = []Suit{Pin}
		}
		c := randomComplete(r, suits)
		tiles := c.Tiles()
		w := Win{Concealed: c, WinTile: tiles[r.IntN(len(tiles))], Tsumo: r.IntN(2) == 0, Riichi: true,
			SeatWind: winds[r.IntN(4)], RoundWind: winds[r.IntN(2)],
			DoraIndicators: []Tile{Tile(r.IntN(NumKinds))}, Honba: r.IntN(3), RiichiSticks: 1 + r.IntN(2)}
		res, err := Score(w, WRC2025)
		if err != nil {
			t.Fatalf("%v win %v: %v", c, w.WinTile, err)
		}
		if res.Limit == Yakuman {
			if res.Base != len(res.Yakuman)*YakumanBase || len(res.Yaku) != 0 {
				t.Fatalf("%v: yakuman result %+v", c, res)
			}
		} else if res.Han < 1 || !(res.Fu == 20 || res.Fu == 25 || (res.Fu%10 == 0 && res.Fu >= 30 && res.Fu <= 110)) {
			t.Fatalf("%v: han %d fu %d", c, res.Han, res.Fu)
		}
		p := res.Pay
		for _, v := range []int{p.Ron, p.TsumoAll, p.TsumoNonDealer, p.TsumoDealer, p.Total} {
			if v%100 != 0 {
				t.Fatalf("%v: payment %+v not in hundreds", c, p)
			}
		}
		paid := p.Ron + 3*p.TsumoAll + 2*p.TsumoNonDealer + p.TsumoDealer + p.Honba + p.Sticks
		if paid != p.Total {
			t.Fatalf("%v: parts %d != total %d", c, paid, p.Total)
		}
	}
}
