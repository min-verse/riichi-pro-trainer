package engine

import (
	"fmt"
	"testing"
)

// closedOnly are yaku that need a closed hand (RULES.md s2).
var closedOnly = map[string]bool{YRiichi: true, YIppatsu: true, YMenzenTsumo: true, YPinfu: true,
	YIipeikou: true, YChiitoitsu: true, YRyanpeikou: true, YDoubleRiichi: true}

// TestGenerate10000 generates 10,000 hands in parallel and checks that every
// one is a valid win whose answer key is self-consistent.
func TestGenerate10000(t *testing.T) {
	const n = 10000
	hands, err := GenerateBatch(n, 2026, 0, GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Independent re-check (parallel): valid Win, <= 4 of each tile with
	// indicators, re-scoring reproduces the key.
	if err := CheckBatch(hands, WRC2025, 0); err != nil {
		t.Fatal(err)
	}

	seen := map[string]int{}
	for i, h := range hands {
		w, k := h.Win, h.Key
		fail := func(format string, a ...any) {
			t.Fatalf("hand %d %v -> %+v: %s", i, h, k, fmt.Sprintf(format, a...))
		}
		// The concealed tiles plus melds form a complete hand: the
		// concealed part alone must be complete with one set per meld
		// removed (oracle from decompose_test.go, independent of Decompose).
		if !oracleComplete(w.Concealed) {
			fail("concealed tiles are not a complete shape")
		}
		if len(w.UraIndicators) > 0 && len(w.UraIndicators) != len(w.DoraIndicators) {
			fail("ura indicators %d != dora indicators %d", len(w.UraIndicators), len(w.DoraIndicators))
		}
		quads := 0
		for _, m := range w.Melds {
			if m.Kind.IsQuad() {
				quads++
			}
		}
		if len(w.DoraIndicators) != 1+quads {
			fail("%d dora indicators for %d quads", len(w.DoraIndicators), quads)
		}
		if w.Riichi && w.RiichiSticks < 1 {
			fail("riichi winner but no stick on the table")
		}

		// Answer-key consistency.
		if k.Limit == Yakuman {
			if len(k.Yaku) != 0 || k.Base != len(k.Yakuman)*YakumanBase {
				fail("yakuman key")
			}
			seen["(yakuman)"]++
		} else {
			if len(k.Yaku) == 0 {
				fail("no yaku")
			}
			han := k.Dora + k.Ura
			for _, y := range k.Yaku {
				han += y.Han
				seen[y.Name]++
				if closedOnly[y.Name] && !w.Closed() {
					fail("%s on an open hand", y.Name)
				}
			}
			if han != k.Han {
				fail("han %d != yaku + dora %d", k.Han, han)
			}
			if !(k.Fu == 20 || k.Fu == 25 || (k.Fu >= 30 && k.Fu <= 110 && k.Fu%10 == 0)) {
				fail("fu %d", k.Fu)
			}
			if b, l := BaseValue(k.Han, k.Fu, WRC2025); b != k.Base || l != k.Limit {
				fail("base %d %v, BaseValue gives %d %v", k.Base, k.Limit, b, l)
			}
		}
		if p := Pay(k.Base, w.IsDealer(), w.Tsumo, w.Honba, w.RiichiSticks, WRC2025); fmt.Sprint(p) != fmt.Sprint(k.Pay) {
			fail("payment %+v, Pay gives %+v", k.Pay, p)
		}
		p := k.Pay
		if p.Total != p.Ron+3*p.TsumoAll+2*p.TsumoNonDealer+p.TsumoDealer+p.Honba+p.Sticks {
			fail("payment parts don't add up")
		}
		for _, v := range []int{p.Ron, p.TsumoAll, p.TsumoNonDealer, p.TsumoDealer} {
			if v%100 != 0 {
				fail("payment not in hundreds")
			}
		}
		switch {
		case !w.Closed():
			seen["(open)"]++
		case w.Riichi:
			seen["(riichi)"]++
		default:
			seen["(closed dama)"]++
		}
		if w.Tsumo {
			seen["(tsumo)"]++
		}
		if quads > 0 {
			seen["(quad)"]++
		}
	}

	// Variety: the mix the trainer needs shows up often enough.
	for name, min := range map[string]int{
		"(open)": 2000, "(riichi)": 2000, "(closed dama)": 500, "(tsumo)": 4000, "(quad)": 500,
		YTanyao: 500, YPinfu: 200, YChinitsu: 200, YHonitsu: 200, YChiitoitsu: 200, YToitoi: 100,
		YYakuhaiDragon: 500, YIipeikou: 100, YSanankou: 50, YMenzenTsumo: 1000,
	} {
		if seen[name] < min {
			t.Errorf("%s: %d hands, want >= %d", name, seen[name], min)
		}
	}
	t.Logf("mix: %v", seen)
}

// The same seed gives the same batch whatever the number of workers.
func TestGenerateDeterministic(t *testing.T) {
	a, err := GenerateBatch(500, 7, 1, GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateBatch(500, 7, 8, GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if fmt.Sprint(a[i]) != fmt.Sprint(b[i]) || fmt.Sprint(a[i].Key) != fmt.Sprint(b[i].Key) {
			t.Fatalf("hand %d differs: %v vs %v", i, a[i], b[i])
		}
	}
}

// CheckHand must reject a tampered answer key and an impossible hand.
func TestCheckHandRejects(t *testing.T) {
	hs, err := GenerateBatch(1, 3, 1, GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	bad := hs[0]
	bad.Key.Han++
	if CheckHand(bad, WRC2025) == nil {
		t.Error("tampered key accepted")
	}
	bad = hs[0]
	bad.Win.DoraIndicators = []Tile{bad.Win.WinTile, bad.Win.WinTile, bad.Win.WinTile, bad.Win.WinTile}
	if CheckHand(bad, WRC2025) == nil {
		t.Error("five copies of a tile accepted")
	}
}
