package content

import (
	"testing"

	"riichi-pro-trainer/api/engine"
)

func waitsOf(t *testing.T, hand string) map[engine.Tile]bool {
	m := map[engine.Tile]bool{}
	for _, w := range engine.Waits(countsOf(t, hand)) {
		m[w] = true
	}
	return m
}

func TestModule5Claims(t *testing.T) {
	// 5.1: the example hand is closed and tenpai on 1z and 2z.
	st := tileSteps(lessonByID(t, "learn-5-1-riichi-and-dama"))
	w := waitsOf(t, st[0].Hand)
	if len(w) != 2 || !w[tile1(t, "1z")] || !w[tile1(t, "2z")] {
		t.Errorf("5.1 hand waits %v, caption says 1z or 2z", w)
	}
	// 5.3: with riichi both the tsumo and the ron versions win.
	st = tileSteps(lessonByID(t, "learn-5-3-ron-and-tsumo"))
	for i, tsumo := range []bool{true, false} {
		conc := countsOf(t, st[i].Hand)
		if !tsumo {
			conc[tile1(t, "2z")]++ // the ron tile joins the hand for scoring
		}
		r, err := engine.Score(engine.Win{Concealed: conc, WinTile: tile1(t, "2z"), Tsumo: tsumo,
			SeatWind: engine.South, RoundWind: engine.East, Riichi: true}, engine.WRC2025)
		if err != nil || !r.HasYaku(engine.YRiichi) {
			t.Errorf("5.3 step %d: %v %v", i, r.Yaku, err)
		}
	}
	// 5.4: the example is tenpai on 1z/2z and its own discards hold a 1z.
	st = tileSteps(lessonByID(t, "learn-5-4-furiten-and-the-last-tile"))
	if !waitsOf(t, st[0].Hand)[tile1(t, "1z")] || countsOf(t, st[0].Discards)[tile1(t, "1z")] == 0 {
		t.Error("5.4 example is not furiten")
	}
}

// stepsWith returns a lesson's tile steps.
func steps(t *testing.T, id string) []Step { return tileSteps(lessonByID(t, id)) }

func TestModule6Waits(t *testing.T) {
	want := map[string]string{
		"23m123456p789s55z": "14m", "24m123456p789s55z": "3m", "12m123456p789s55z": "3m",
		"89m123456p789s55z": "7m", "1122m123456p789s": "12m", "5m123456p789s111z": "5m",
		"3456m123456p789s": "36m", "2345678m123p789s": "258m", "4445m123456p789s": "356m",
	}
	seen := 0
	for _, id := range []string{"learn-6-1-basic-waits", "learn-6-2-multi-sided-waits"} {
		for _, s := range steps(t, id) {
			got := engine.FormatTiles(engine.Waits(countsOf(t, s.Hand)))
			if want[s.Hand] != got {
				t.Errorf("%s: %s waits %q, expected %q", id, s.Hand, got, want[s.Hand])
			}
			seen++
		}
	}
	if seen != len(want) {
		t.Errorf("checked %d hands, table has %d", seen, len(want))
	}
}

func TestLesson63(t *testing.T) {
	s := steps(t, "learn-6-3-the-no-yaku-wait")[0]
	if !engine.IsTenpai(countsOf(t, s.Hand)) || s.Melds[0].Tiles != "123p" {
		t.Error("6.3 example must be tenpai with a called 123p")
	}
}

func TestLesson64Yaku(t *testing.T) {
	type ex struct {
		hand, win, yaku       string
		closedHan, openHan    int
		meld, openConc, shown string // open version: chi low tile, concealed tiles
	}
	exs := []ex{
		{"123m456m789p234s55p", "4s", engine.YPinfu, 1, 0, "", "", ""},
		{"112233m456p789s55p", "5p", engine.YIipeikou, 1, 0, "", "", ""},
		{"123456789m234p55s", "5s", engine.YIttsu, 2, 1, "1m", "456789m234p55s", ""},
		{"123m123p123s456p99s", "9s", engine.YSanshokuDoujun, 2, 1, "1m", "123p123s456p99s", ""},
		{"234m567m789m333z44z", "4z", engine.YHonitsu, 3, 2, "2m", "567m789m333z44z", ""},
		{"234m345m567m789m66m", "6m", engine.YChinitsu, 6, 5, "2m", "345m567m789m66m", ""},
	}
	found := map[string]bool{}
	for _, s := range steps(t, "learn-6-4-the-common-yaku") {
		for _, e := range exs {
			if s.Hand != e.hand {
				continue
			}
			found[e.hand] = true
			r, err := engine.Score(closedRon(t, e.hand, e.win, false), engine.WRC2025)
			if err != nil || len(r.Yaku) != 1 || r.Yaku[0].Name != e.yaku || r.Han != e.closedHan {
				t.Errorf("%s closed: %v han %d err %v", e.yaku, r.Yaku, r.Han, err)
			}
			if e.meld != "" {
				w := closedRon(t, e.openConc, e.win, false)
				w.Melds = []engine.Meld{chiMeld(t, e.meld)}
				r, err := engine.Score(w, engine.WRC2025)
				if err != nil || r.Han != e.openHan {
					t.Errorf("%s open: han %d err %v, want %d", e.yaku, r.Han, err, e.openHan)
				}
			}
		}
		if s.Hand == "222p333s55p" { // toitoi, shown open: two pons
			w := closedRon(t, s.Hand, "5p", false)
			w.Melds = []engine.Meld{{Kind: engine.Pon, Tile: tile1(t, "1m")}, {Kind: engine.Pon, Tile: engine.North}}
			r, err := engine.Score(w, engine.WRC2025)
			if err != nil || !r.HasYaku(engine.YToitoi) || r.Han != 2 {
				t.Errorf("toitoi: %v han %d err %v", r.Yaku, r.Han, err)
			}
			found[s.Hand] = true
		}
	}
	if len(found) != len(exs)+1 {
		t.Errorf("found %d of %d example hands in the lesson", len(found), len(exs)+1)
	}
}

func TestLesson65Fu(t *testing.T) {
	st := steps(t, "learn-6-5-han-and-fu")
	r, err := engine.Score(closedRon(t, st[0].Hand, "4s", true), engine.WRC2025)
	if err != nil || r.Fu != 40 {
		t.Errorf("6.5 closed ron: fu %d err %v", r.Fu, err)
	}
	w := closedRon(t, st[1].Hand, "4s", false)
	w.Tsumo = true
	if r, err := engine.Score(w, engine.WRC2025); err != nil || r.Fu != 20 || !r.HasYaku(engine.YPinfu) {
		t.Errorf("6.5 pinfu tsumo: %v fu %d err %v", r.Yaku, r.Fu, err)
	}
	w = closedRon(t, st[2].Hand, "8s", false)
	w.Melds = []engine.Meld{chiMeld(t, "2m")}
	if r, err := engine.Score(w, engine.WRC2025); err != nil || r.Fu != 30 {
		t.Errorf("6.5 open pinfu: fu %d err %v", r.Fu, err)
	}
}

func TestLesson66(t *testing.T) {
	st := steps(t, "learn-6-6-from-han-fu-to-payments")[0]
	w := closedRon(t, st.Hand, "3s", true)
	w.DoraIndicators = []engine.Tile{tile1(t, "4s")}
	r, err := engine.Score(w, engine.WRC2025)
	if err != nil || r.Han != 3 || r.Fu != 40 || r.Base != 1280 || r.Pay.Ron != 5200 {
		t.Errorf("6.6 example: han %d fu %d base %d ron %d err %v", r.Han, r.Fu, r.Base, r.Pay.Ron, err)
	}
	if got := engine.Pay(r.Base, false, true, 0, 0, engine.WRC2025).Exam(); got != "1300/2600" {
		t.Errorf("6.6 tsumo %s", got)
	}
}

func TestLesson67(t *testing.T) {
	st := steps(t, "learn-6-7-yakuman-and-liability")[0]
	if st.Hand != "123p88s" || len(st.Melds) != 3 {
		t.Fatal("6.7 example changed")
	}
	if r := bigDragons(t, true, engine.West); !r.HasYaku(engine.YDaisangen) || r.Pay.ByPayer[engine.South] != 48000 {
		t.Errorf("6.7: %v %v", r.Yakuman, r.Pay.ByPayer)
	}
}
