package engine

import (
	"errors"
	"slices"
	"testing"
)

// Rule-definition tests for yaku and situations the sourced hands don't
// cover. Each expectation is hand-checked against WRC Rules 2025 (section
// cited per case). These are not textbook hands; see score_sourced_test.go.
func TestYakuDefinitions(t *testing.T) {
	cases := []struct {
		name    string
		w       Win
		has     []string
		hasNot  []string
		han, fu int // 0 = not checked
	}{
		{name: "sanshoku doukou (s11.5.2)",
			w:   Win{Concealed: MustParse("222345m222p22299s"), WinTile: tl("9s"), SeatWind: South, RoundWind: East},
			has: []string{YSanshokuDoukou, YSanankou}},
		{name: "sankantsu, quad fu, open hand (s11.5.2, s11.3)",
			// 20 + tanki 2 + ankan 2m 16 + minkan 5p 8 + ankan 8s 16 + red pair 2 = 64 -> 70
			w: Win{Concealed: MustParse("345s77z"), Melds: []Meld{{Ankan, tl("2m")}, {Minkan, tl("5p")}, {Ankan, tl("8s")}},
				WinTile: Red, SeatWind: South, RoundWind: East},
			has: []string{YSankantsu}, han: 2, fu: 70},
		{name: "chankan counts as ron (s8.11.1, s11.5.1)",
			w:   Win{Concealed: MustParse("123m456678p12355s"), WinTile: tl("1s"), Chankan: true, SeatWind: South, RoundWind: East},
			has: []string{YChankan, YPinfu}, fu: 30},
		{name: "rinshan scores tsumo fu, not with haitei (s11.5.1)",
			// 20 + tsumo 2 + ankan 9m 32 = 54 -> 60; ankan blocks pinfu
			w: Win{Concealed: MustParse("234567p345s55s"), Melds: []Meld{{Ankan, tl("9m")}}, WinTile: tl("4p"),
				Tsumo: true, Rinshan: true, Haitei: true, SeatWind: South, RoundWind: East},
			has: []string{YRinshan, YMenzenTsumo}, hasNot: []string{YHaitei, YPinfu}, han: 2, fu: 60},
		{name: "haitei (s11.5.1)",
			w:   Win{Concealed: MustParse("111m234567p345s55s"), WinTile: tl("4p"), Tsumo: true, Haitei: true, SeatWind: South, RoundWind: East},
			has: []string{YHaitei, YMenzenTsumo}},
		{name: "houtei on an open hand (s11.5.1)",
			w: Win{Concealed: MustParse("234567p345s55s"), Melds: []Meld{{Pon, tl("7m")}}, WinTile: tl("4p"),
				Houtei: true, SeatWind: South, RoundWind: East},
			has: []string{YHoutei, YTanyao}, han: 2},
		{name: "double riichi replaces riichi; ura applies (s11.5.2, s11.4)",
			w: Win{Concealed: MustParse("12355m456p234789s"), WinTile: tl("4s"), DoubleRiichi: true,
				SeatWind: South, RoundWind: East, UraIndicators: []Tile{tl("1s")}},
			has: []string{YDoubleRiichi, YPinfu}, hasNot: []string{YRiichi}, han: 4},
		{name: "double wind triplet scores twice (s11.5.1)",
			w:   Win{Concealed: MustParse("123m456p789s11155z"), WinTile: tl("9s"), SeatWind: East, RoundWind: East},
			has: []string{YYakuhaiSeat, YYakuhaiRound}, han: 2},
		{name: "double wind pair is 2 fu, not 4 (s2, s11.3)",
			// Open: 20 + tsumo 2 + kanchan 2 + White pon 4 = 28, + East pair 2 = 30.
			// A 4-fu pair would make 32 -> 40, so the rounded result shows the rule.
			w: Win{Concealed: MustParse("123m123p789s11z"), Melds: []Meld{{Pon, White}}, WinTile: tl("2p"),
				Tsumo: true, SeatWind: East, RoundWind: East},
			has: []string{YYakuhaiDragon}, fu: 30},
		{name: "chinitsu open 5 han (s11.5.5)",
			w:   Win{Concealed: MustParse("11112345699p"), Melds: []Meld{{Chi, tl("7p")}}, WinTile: tl("9p"), SeatWind: South, RoundWind: East},
			has: []string{YChinitsu}, hasNot: []string{YHonitsu}},
		{name: "chiitoitsu honroutou (s11.5.2)",
			w:   Win{Concealed: MustParse("1199m99p11s112277z"), WinTile: Red, SeatWind: South, RoundWind: East},
			has: []string{YChiitoitsu, YHonroutou}, han: 4, fu: 25},
		{name: "two dora indicators on the same tile count twice (s11.4)",
			w: Win{Concealed: MustParse("12355m456p234789s"), WinTile: tl("4s"), Riichi: true, SeatWind: South, RoundWind: East,
				DoraIndicators: []Tile{tl("4m"), tl("4m")}},
			han: 2 + 4}, // riichi + pinfu + 2x two 5m
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Score(c.w, WRC2025)
			if err != nil {
				t.Fatal(err)
			}
			for _, y := range c.has {
				if !r.HasYaku(y) {
					t.Errorf("missing %s; got %v (%s)", y, r.Yaku, r.Reading)
				}
			}
			for _, y := range c.hasNot {
				if r.HasYaku(y) {
					t.Errorf("unexpected %s; got %v", y, r.Yaku)
				}
			}
			if c.han != 0 && r.Han != c.han {
				t.Errorf("han %d, want %d (%v)", r.Han, c.han, r.Yaku)
			}
			if c.fu != 0 && r.Fu != c.fu {
				t.Errorf("fu %d, want %d (%s)", r.Fu, c.fu, r.Reading)
			}
		})
	}
}

func TestRenhou(t *testing.T) {
	// Otherwise worth 1 han (pinfu): renhou mangan wins (s11.5.4).
	w := Win{Concealed: MustParse("123m456p123789s11z"), WinTile: tl("1s"), Renhou: true,
		SeatWind: South, RoundWind: South, DoraIndicators: []Tile{tl("3m")}}
	r, err := Score(w, WRC2025)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Yaku) != 1 || !r.HasYaku(YRenhou) || r.Dora != 0 || r.Pay.Exam() != "8000" {
		t.Errorf("got %v dora %d pay %s", r.Yaku, r.Dora, r.Pay.Exam())
	}
	// A closed chinitsu is worth more than mangan, so renhou is not used.
	w2 := Win{Concealed: MustParse("22234566678999p"), WinTile: tl("9p"), Renhou: true, SeatWind: South, RoundWind: East}
	r2, err := Score(w2, WRC2025)
	if err != nil || r2.HasYaku(YRenhou) || !r2.HasYaku(YChinitsu) {
		t.Errorf("got %v, %v", r2.Yaku, err)
	}
}

func TestScoreErrors(t *testing.T) {
	cases := []struct {
		name string
		w    Win
		want error // nil = any error
	}{
		{"no yaku (open, terminal pon)", Win{Concealed: MustParse("234567p345s55s"), Melds: []Meld{{Pon, tl("9m")}},
			WinTile: tl("4p"), SeatWind: South, RoundWind: East}, ErrNoYaku},
		{"not complete", Win{Concealed: MustParse("123m456p789s13579p"), WinTile: tl("1m"), Tsumo: true,
			SeatWind: South, RoundWind: East}, ErrNotComplete},
		{"13 tiles", Win{Concealed: MustParse("123m456p789s1122z"), WinTile: tl("1m"), SeatWind: South, RoundWind: East}, nil},
		{"winning tile not in hand", Win{Concealed: MustParse("123m456p789s11122z"), WinTile: tl("9m"), SeatWind: South, RoundWind: East}, nil},
		{"ippatsu without riichi", Win{Concealed: MustParse("123m456p789s11122z"), WinTile: tl("1m"), Ippatsu: true, SeatWind: South, RoundWind: East}, nil},
		{"riichi with an open hand", Win{Concealed: MustParse("234567p55s"), Melds: []Meld{{Pon, tl("7m")}}, WinTile: tl("4p"),
			Riichi: true, SeatWind: South, RoundWind: East}, nil},
		{"haitei on ron", Win{Concealed: MustParse("123m456p789s11122z"), WinTile: tl("1m"), Haitei: true, SeatWind: South, RoundWind: East}, nil},
		{"five of a tile", Win{Concealed: MustParse("11m456p789s222z"), Melds: []Meld{{Pon, tl("1m")}}, WinTile: South,
			SeatWind: South, RoundWind: East}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Score(c.w, WRC2025)
			if err == nil {
				t.Fatal("no error")
			}
			if c.want != nil && !errors.Is(err, c.want) {
				t.Errorf("error %v, want %v", err, c.want)
			}
		})
	}
}

// Yakuman rule-definition tests (WRC Rules 2025 s11.2, s11.2.1, s11.5.6).
// Hand-checked from the rule text; the textbook hands are in
// yakuman_sourced_test.go.
func TestYakumanDefinitions(t *testing.T) {
	kokushi := MustParse("119m19p19s1234567z")
	cases := []struct {
		name    string
		w       Win
		yakuman []string
		pay     string
		byPayer map[Tile]int
	}{
		{name: "tenhou + kokushi stack: double yakuman",
			w:       Win{Concealed: kokushi, WinTile: tl("1m"), Tsumo: true, Tenhou: true, SeatWind: East, RoundWind: East},
			yakuman: []string{YTenhou, YKokushi}, pay: "32000 all"},
		{name: "chihou alone on an ordinary hand",
			w:       Win{Concealed: MustParse("123m456p789s11122z"), WinTile: tl("1m"), Tsumo: true, Chihou: true, SeatWind: West, RoundWind: East},
			yakuman: []string{YChihou}, pay: "8000/16000"},
		{name: "kokushi by robbing a promoted quad",
			w:       Win{Concealed: kokushi, WinTile: tl("9s"), Chankan: true, SeatWind: South, RoundWind: East},
			yakuman: []string{YKokushi}, pay: "32000"},
		{name: "chuuren is void after a declared quad (s11.5.6): chinitsu instead",
			w: Win{Concealed: MustParse("23455678999m"), Melds: []Meld{{Ankan, tl("1m")}}, WinTile: tl("5m"), Tsumo: true,
				SeatWind: South, RoundWind: East},
			yakuman: nil},
		{name: "yakuman beats an equal-value 13+ han reading",
			// 111222333444p 55p tsumo: suuankou, or 123p x3 + 444p chinitsu with
			// enough dora for 13 han. Both are 8000 base; the yakuman is used.
			w: Win{Concealed: MustParse("11122233344455p"), WinTile: tl("5p"), Tsumo: true, SeatWind: South, RoundWind: East,
				DoraIndicators: []Tile{tl("9p"), tl("9p")}},
			yakuman: []string{YSuuankou}},
		{name: "liability, non-dealer tsumo, two yakuman: dealer pays double share",
			// Big winds (fed by West) + all honors; North wins. 1 honba.
			w: Win{Concealed: MustParse("11155z"), Melds: []Meld{{Pon, South}, {Pon, West}, {Pon, North}}, WinTile: East,
				Tsumo: true, SeatWind: North, RoundWind: East, Honba: 1,
				Liability: &Liability{Yakuman: YDaisuushii, Liable: West}},
			yakuman: []string{YDaisuushii, YTsuuiisou}, pay: "16000/32000",
			// fed 32,000 by West; other yakuman: East 16,000, others 8,000; +100 each.
			byPayer: map[Tile]int{East: 16100, South: 8100, West: 40100}},
		{name: "liability, ron where the liable player also discards: pays all",
			w: Win{Concealed: MustParse("123p88s"), Melds: []Meld{{Pon, Green}, {Pon, Red}, {Pon, White}}, WinTile: tl("8s"),
				SeatWind: South, RoundWind: East, Honba: 2,
				Liability: &Liability{Yakuman: YDaisangen, Liable: West, Discarder: West}},
			yakuman: []string{YDaisangen}, pay: "32000",
			byPayer: map[Tile]int{East: 0, West: 32600, North: 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Score(c.w, WRC2025)
			if err != nil {
				t.Fatal(err)
			}
			got := slices.Sorted(slices.Values(r.Yakuman))
			if !slices.Equal(got, slices.Sorted(slices.Values(c.yakuman))) {
				t.Errorf("yakuman %v, want %v (%s, yaku %v)", r.Yakuman, c.yakuman, r.Reading, r.Yaku)
			}
			if c.pay != "" && r.Pay.Exam() != c.pay {
				t.Errorf("pay %s, want %s", r.Pay.Exam(), c.pay)
			}
			sum := 0
			for seat, want := range c.byPayer {
				if r.Pay.ByPayer[seat] != want {
					t.Errorf("%v pays %d, want %d", seat, r.Pay.ByPayer[seat], want)
				}
				sum += want
			}
			if c.byPayer != nil && sum+r.Pay.Sticks != r.Pay.Total {
				t.Errorf("liability split %d does not add up to total %d", sum, r.Pay.Total)
			}
		})
	}
	if r, _ := Score(cases[3].w, WRC2025); !r.HasYaku(YChinitsu) {
		t.Errorf("quad chuuren shape should score chinitsu, got %v", r.Yaku)
	}
}

func TestYakumanErrors(t *testing.T) {
	ord := MustParse("123m456p789s11122z")
	cases := []struct {
		name string
		w    Win
		want error
	}{
		{"tenhou by a non-dealer", Win{Concealed: ord, WinTile: tl("1m"), Tsumo: true, Tenhou: true, SeatWind: South, RoundWind: East}, nil},
		{"chihou by the dealer", Win{Concealed: ord, WinTile: tl("1m"), Tsumo: true, Chihou: true, SeatWind: East, RoundWind: East}, nil},
		{"tenhou on ron", Win{Concealed: ord, WinTile: tl("1m"), Tenhou: true, SeatWind: East, RoundWind: East}, nil},
		{"liability for a yakuman not in pao list", Win{Concealed: ord, WinTile: tl("1m"), Tsumo: true, SeatWind: South, RoundWind: East,
			Liability: &Liability{Yakuman: YTsuuiisou, Liable: West}}, nil},
		{"liability on ron without discarder", Win{Concealed: MustParse("123p88s"), Melds: []Meld{{Pon, Green}, {Pon, Red}, {Pon, White}},
			WinTile: tl("8s"), SeatWind: South, RoundWind: East, Liability: &Liability{Yakuman: YDaisangen, Liable: West}}, nil},
		{"liability for a yakuman the hand lacks", Win{Concealed: ord, WinTile: tl("1m"), Tsumo: true, SeatWind: South, RoundWind: East,
			Liability: &Liability{Yakuman: YDaisangen, Liable: West}}, ErrLiability},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Score(c.w, WRC2025)
			if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
				t.Errorf("error %v, want %v", err, c.want)
			}
		})
	}
}
