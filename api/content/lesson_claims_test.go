package content

import (
	"testing"

	"riichi-pro-trainer/api/engine"
)

// Checks the claims lesson captions make about the tiles they show.

func lessonByID(t *testing.T, id string) Lesson {
	t.Helper()
	ls, _ := load(t)
	for _, l := range ls {
		if l.ID == id {
			return l
		}
	}
	t.Skipf("lesson %s not written yet", id)
	return Lesson{}
}

func tileSteps(l Lesson) []Step {
	var out []Step
	for _, s := range l.Steps {
		if s.Type == "tiles" {
			out = append(out, s)
		}
	}
	return out
}

// Every shown hand with melds has 13 (tenpai) or 14 tiles (a quad counts as 3).
func TestMeldHandsHave14Tiles(t *testing.T) {
	ls, _ := load(t)
	for _, l := range ls {
		for _, s := range tileSteps(l) {
			if len(s.Melds) == 0 {
				continue
			}
			n := countsOf(t, s.Hand).Total() + 3*len(s.Melds)
			if n != 13 && n != 14 { // 13: a tenpai hand; 14: a complete hand
				t.Errorf("%s: %q with %d melds is %d tiles, want 13 or 14", l.ID, s.Hand, len(s.Melds), n)
			}
		}
	}
}

func TestLesson22And23Hands(t *testing.T) {
	l := lessonByID(t, "learn-2-2-complete-hand")
	st := tileSteps(l)
	if !engine.IsComplete(countsOf(t, st[0].Hand)) || engine.IsComplete(countsOf(t, st[1].Hand)) {
		t.Errorf("2.2: first hand must be complete and the second not")
	}
	l = lessonByID(t, "learn-2-3-chiitoitsu-kokushi")
	st = tileSteps(l)
	want := []bool{true, false, true}
	for i, w := range want {
		if got := engine.IsComplete(countsOf(t, st[i].Hand)); got != w {
			t.Errorf("2.3 hand %d %q: complete=%v, want %v", i, st[i].Hand, got, w)
		}
	}
}

func TestLesson31Hands(t *testing.T) {
	st := tileSteps(lessonByID(t, "learn-3-1-the-wall-and-draws"))
	if n := countsOf(t, st[0].Hand).Total(); n != 13 {
		t.Errorf("3.1 first hand has %d tiles", n)
	}
	if n := countsOf(t, st[1].Hand).Total(); n != 14 {
		t.Errorf("3.1 second hand has %d tiles", n)
	}
}

func TestLesson33Pile(t *testing.T) {
	st := tileSteps(lessonByID(t, "learn-3-3-reading-the-discards"))
	if n := len(tilesOf(t, st[0].Discards)); n != 12 {
		t.Errorf("3.3 pile has %d tiles, caption says two rows of six", n)
	}
	// The counting example: two 7s held, one in the pile.
	held, seen := countsOf(t, st[1].Hand), countsOf(t, st[1].Discards)
	if held[tile1(t, "7s")] != 2 || seen[tile1(t, "7s")] != 1 {
		t.Errorf("3.3 example: held %d, seen %d of 7s", held[tile1(t, "7s")], seen[tile1(t, "7s")])
	}
}

func TestLesson41And43Hands(t *testing.T) {
	win := func(s Step, indicators ...engine.Tile) (engine.Result, error) {
		m := s.Melds[0]
		kind := map[string]engine.MeldKind{"pon": engine.Pon, "chi": engine.Chi}[m.Type]
		return engine.Score(engine.Win{Concealed: countsOf(t, s.Hand), Melds: []engine.Meld{{Kind: kind, Tile: tilesOf(t, m.Tiles)[0]}},
			WinTile: tile1(t, "4p"), SeatWind: engine.South, RoundWind: engine.East, DoraIndicators: indicators}, engine.WRC2025)
	}
	// 4.1: the first hand has no yaku, the second has one.
	st := tileSteps(lessonByID(t, "learn-4-1-complete-vs-winning"))
	if _, err := win(st[0]); err != engine.ErrNoYaku {
		t.Errorf("4.1 first hand: %v, want no yaku", err)
	}
	if r, err := win(st[1]); err != nil || !r.HasYaku(engine.YYakuhaiDragon) {
		t.Errorf("4.1 second hand: %v %v", r.Yaku, err)
	}
	// 4.3: dora indicator 4s makes 5s the dora; three in hand.
	st = tileSteps(lessonByID(t, "learn-4-3-dora-is-not-a-yaku"))
	if _, err := win(st[0], tile1(t, "4s")); err != engine.ErrNoYaku {
		t.Errorf("4.3 first hand: %v, want no yaku", err)
	}
	if r, err := win(st[1], tile1(t, "4s")); err != nil || r.Dora != 3 || r.Han != 4 {
		t.Errorf("4.3 second hand: dora %d han %d err %v", r.Dora, r.Han, err)
	}
}

func TestLesson42Hands(t *testing.T) {
	st := tileSteps(lessonByID(t, "learn-4-2-why-a-yaku-is-required"))
	tan := countsOf(t, st[0].Hand)
	for k, n := range tan {
		if n > 0 && !engine.Tile(k).IsSimple() {
			t.Errorf("4.2 tanyao hand has %v", engine.Tile(k))
		}
	}
	if !engine.IsComplete(tan) {
		t.Error("4.2 tanyao hand is not complete")
	}
	yh := countsOf(t, st[1].Hand)
	if !engine.IsComplete(yh) || yh[engine.Green] != 3 {
		t.Error("4.2 yakuhai hand must be complete with three Green dragons")
	}
}

func TestLesson44Pairs(t *testing.T) {
	for _, s := range tileSteps(lessonByID(t, "learn-4-4-finding-the-dora")) {
		ts := tilesOf(t, s.Hand)
		if len(ts) == 2 && s.Highlight != "" {
			if engine.DoraFromIndicator(ts[0]) != ts[1] {
				t.Errorf("4.4: indicator %v does not point to %v", ts[0], ts[1])
			}
		}
	}
}
