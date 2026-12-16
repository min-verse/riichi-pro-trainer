package engine

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// The fu lines must add up to the fu the scorer reports, for every generated hand.
func TestFuItemsAddUp(t *testing.T) {
	hands, err := GenerateBatch(5000, 11, 0, GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range hands {
		k := h.Key
		raw := 0
		for _, it := range k.FuItems {
			raw += it.Fu
		}
		switch {
		case k.Fu == 25 && len(k.FuItems) == 1: // seven pairs
			if raw != 25 {
				t.Fatalf("hand %d: seven pairs items %v", i, k.FuItems)
			}
		case k.Fu == 0: // thirteen orphans
			if len(k.FuItems) != 0 {
				t.Fatalf("hand %d: kokushi has items %v", i, k.FuItems)
			}
		default:
			if (raw+9)/10*10 != k.Fu || k.FuItems[0] != (FuItem{"base", 20}) {
				t.Fatalf("hand %d (%v): items %v sum %d, fu %d", i, h, k.FuItems, raw, k.Fu)
			}
		}
	}
}

func TestWaitDrills(t *testing.T) {
	for _, kind := range []WaitKind{WaitSimple, WaitComplex, WaitChinitsu} {
		trap := 0
		for i := 0; i < 400; i++ {
			d, err := GenerateWaitDrill(rand.New(rand.NewPCG(5, uint64(i))), kind)
			if err != nil {
				t.Fatal(err)
			}
			if d.Hand.Total() != 13 {
				t.Fatalf("%s: %d tiles", kind, d.Hand.Total())
			}
			for _, tile := range d.Hand.Tiles() {
				if d.Hand[tile] > CopiesPerKind {
					t.Fatalf("fifth copy in %v", d.Hand)
				}
			}
			// Independent check: a tile is a wait exactly when adding it completes the hand and a fifth copy is not needed.
			var want []Tile
			for tile := Tile(0); tile < NumKinds; tile++ {
				c := d.Hand
				if c[tile] >= CopiesPerKind {
					continue
				}
				c[tile]++
				if IsComplete(c) {
					want = append(want, tile)
				}
			}
			if !slices.Equal(want, d.Waits) {
				t.Fatalf("%s %v: waits %v, brute force %v", kind, d.Hand, d.Waits, want)
			}
			switch kind {
			case WaitSimple:
				if len(d.Waits) < 1 || len(d.Waits) > 2 {
					t.Fatalf("simple with %d waits", len(d.Waits))
				}
			case WaitComplex:
				if len(d.Waits) < 3 {
					t.Fatalf("complex with %d waits", len(d.Waits))
				}
			case WaitChinitsu:
				for _, tile := range d.Hand.Tiles() {
					if tile.Suit() != d.Hand.Tiles()[0].Suit() {
						t.Fatalf("chinitsu hand mixes suits: %v", d.Hand)
					}
				}
				if len(d.FourCopy) > 0 {
					trap++
					for _, f := range d.FourCopy {
						if d.Hand[f] != CopiesPerKind {
							t.Fatalf("four-copy tile %v not held four times", f)
						}
					}
				}
			}
		}
		if kind == WaitChinitsu && trap < 40 {
			t.Errorf("only %d of 400 chinitsu drills carry the four-copy trap", trap)
		}
	}
	if _, err := GenerateWaitDrill(rand.New(rand.NewPCG(1, 1)), "bogus"); err == nil {
		t.Error("unknown kind accepted")
	}
}

func TestYakuNamesCoverGeneratedHands(t *testing.T) {
	hands, _ := GenerateBatch(5000, 3, 0, GenOptions{})
	for _, h := range hands {
		for _, y := range h.Key.Yaku {
			if !slices.Contains(YakuNames, y.Name) {
				t.Fatalf("yaku %q not in YakuNames", y.Name)
			}
		}
		for _, y := range h.Key.Yakuman {
			if !slices.Contains(YakumanNames, y) {
				t.Fatalf("yakuman %q not in YakumanNames", y)
			}
		}
	}
}

// Hand-checked from RULES.md section 3 (fu table): closed hand won by ron on a
// single-tile wait for a dragon pair, with a concealed triplet of terminals.
func TestFuBreakdownHandChecked(t *testing.T) {
	w := Win{Concealed: MustParse("111m456p789p234s55z"), WinTile: White, SeatWind: South, RoundWind: East, Riichi: true}
	res, err := Score(w, WRC2025)
	if err != nil {
		t.Fatal(err)
	}
	want := []FuItem{
		{"base", 20},
		{"closed hand, win by ron", 10},
		{"tanki wait", 2},
		{"concealed triplet of 1 of characters", 8}, // 4 (terminal) x 2 (concealed)
		{"pair of White dragon (value tiles)", 2},
	}
	if !slices.Equal(res.FuItems, want) {
		t.Errorf("items %v\nwant  %v", res.FuItems, want)
	}
	if res.Fu != 50 { // 42 rounded up
		t.Errorf("fu %d, want 50", res.Fu)
	}
}
