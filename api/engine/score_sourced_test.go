package engine

import "testing"

// Sourced test hands. Each case cites where the hand and its result come from.
// Only what the source states is asserted (zero/empty fields = not stated).
// Where a source omits something scoring needs (e.g. round wind), the case
// says "assumed" and the assumption cannot change the asserted values.
//
// Sources:
//   EMA25  = EMA Riichi Rulebook 2025 v1.1 (mahjong.dk/hubfs/Mahjong%20documents/Riichi/Riichi_Rulebook_2025_v1.1.pdf)
//            s4.3 "Scoring example N" and s4.1.1 minipoint examples. Its tile font:
//            q-o = 1-9m, a-l = 1-9p, z-. = 1-9s, 1/2/3/8 = E/S/W/N, 6/7/5 = White/Green/Red
//            (decoded from the examples' own descriptions).
//   EMA16  = EMA Riichi Rules 2016, s4.3 (mahjong-mil.org/wp-content/uploads/2024/08/riichirules2016.pdf):
//            the same hands scored WITHOUT kiriage mangan.
//   JAWIKI = ja.wikipedia.org/wiki/麻雀の得点計算, oldid=109898369 (2026-06-11), section given per case.
//            Its 6.x examples do NOT round 4 han 30 fu up to mangan, so they are
//            checked with kiriage off, and again under WRC where the result differs.
//   MJST   = mj-station.net/question/pointpractice3/ problem 7.

var noKiriage = Rules{KiriageMangan: false, HonbaRon: 300, HonbaTsumoEach: 100, RiichiDeposit: 1000,
	DoubleWindPairFu: 2}

func tl(s string) Tile { return MustParse(s).Tiles()[0] }

type sourced struct {
	name, source string
	w            Win
	rules        Rules
	han, fu      int    // 0 = not stated
	limit        Limit  // checked when checkLimit
	checkLimit   bool   //
	base         int    // 0 = not stated
	pay          string // Payment.Exam(), "" = not stated
	total        int    // total received, 0 = not stated
	yaku         []string
	wait         string // WaitShape name, "" = not stated
}

func sourcedCases() []sourced {
	ema1 := func(seat Tile, tsumo bool) Win { // "ee qwe zxc vbn m, ." + 9s, riichi
		return Win{Concealed: MustParse("12333m123456789s"), WinTile: tl("9s"), Tsumo: tsumo,
			Riichi: true, SeatWind: seat, RoundWind: East}
	}
	ema3 := func(seat Tile) Win { // "ee zxc zxc Vbn m, ." + 9s ron, 7s dora
		return Win{Concealed: MustParse("33m112233789s"), Melds: []Meld{{Chi, tl("4s")}},
			WinTile: tl("9s"), SeatWind: seat, RoundWind: East, DoraIndicators: []Tile{tl("6s")}}
	}
	ema5 := func(seat Tile) Win { // "eee sss fff cc ,, ," + 8s ron, 4p dora
		return Win{Concealed: MustParse("333m222444p33888s"), WinTile: tl("8s"),
			SeatWind: seat, RoundWind: East, DoraIndicators: []Tile{tl("3p")}}
	}
	ema6 := func(seat Tile) Win { // "ww ee tt ss hh cc v v" + 4s tsumo, riichi ippatsu
		return Win{Concealed: MustParse("223355m2266p3344s"), WinTile: tl("4s"), Tsumo: true,
			Riichi: true, Ippatsu: true, SeatWind: seat, RoundWind: East}
	}
	ema7 := func(seat Tile) Win { // "77 ee tt ss hh cc v v" + 4s ron (7 = green dragon)
		return Win{Concealed: MustParse("3355m2266p3344s66z"), WinTile: tl("4s"),
			SeatWind: seat, RoundWind: East}
	}
	ema8 := func(seat Tile) Win { // "eerrtt aassdd 5 5" red dragon tsumo
		return Win{Concealed: MustParse("334455m112233p77z"), WinTile: Red, Tsumo: true,
			SeatWind: seat, RoundWind: East}
	}
	jaC := func() Win { // 6.1: dealer, riichi tsumo, dora ind 8p, ura ind 9s
		return Win{Concealed: MustParse("556677m23466p567s"), WinTile: tl("6m"), Tsumo: true, Riichi: true,
			SeatWind: East, RoundWind: East, DoraIndicators: []Tile{tl("8p")}, UraIndicators: []Tile{tl("9s")}}
	}
	jaE := func() Win { // 6.3: dealer, riichi ron 6s, dora ind 7s, ura ind 6p
		return Win{Concealed: MustParse("456789p345678s22z"), WinTile: tl("6s"), Riichi: true,
			SeatWind: East, RoundWind: East, DoraIndicators: []Tile{tl("7s")}, UraIndicators: []Tile{tl("6p")}}
	}
	jaJ2 := func(tsumo bool) Win { // 6.8 second hand (seat/round not stated; assumed S/E, no honors)
		return Win{Concealed: MustParse("11223377889999s"), WinTile: tl("9s"), Tsumo: tsumo,
			SeatWind: South, RoundWind: East}
	}

	return []sourced{
		// ---- EMA 2025, s4.3 (kiriage on, same as WRC) ----
		{name: "EMA25 ex1 dealer", source: "EMA25 s4.3 example 1", w: ema1(East, true), rules: WRC2025,
			han: 5, pay: "4000 all", total: 12000, yaku: []string{YRiichi, YMenzenTsumo, YPinfu, YIttsu}},
		{name: "EMA25 ex1 non-dealer", source: "EMA25 s4.3 example 1", w: ema1(South, true), rules: WRC2025,
			han: 5, pay: "2000/4000", total: 8000},
		{name: "EMA25 ex2 dealer", source: "EMA25 s4.3 example 2", w: ema1(East, false), rules: WRC2025,
			han: 4, fu: 30, pay: "12000", yaku: []string{YRiichi, YPinfu, YIttsu}},
		{name: "EMA25 ex2 non-dealer", source: "EMA25 s4.3 example 2", w: ema1(South, false), rules: WRC2025,
			han: 4, fu: 30, pay: "8000"},
		{name: "EMA25 ex3 dealer", source: "EMA25 s4.3 example 3", w: ema3(East), rules: WRC2025,
			han: 2, fu: 30, pay: "2900", yaku: []string{YIttsu}},
		{name: "EMA25 ex3 non-dealer", source: "EMA25 s4.3 example 3", w: ema3(South), rules: WRC2025,
			han: 2, fu: 30, pay: "2000"},
		{name: "EMA25 ex5 dealer", source: "EMA25 s4.3 example 5", w: ema5(East), rules: WRC2025,
			han: 8, limit: Baiman, checkLimit: true, pay: "24000", yaku: []string{YSanankou, YToitoi, YTanyao}},
		{name: "EMA25 ex5 non-dealer", source: "EMA25 s4.3 example 5", w: ema5(South), rules: WRC2025,
			han: 8, pay: "16000"},
		{name: "EMA25 ex6 dealer", source: "EMA25 s4.3 example 6", w: ema6(East), rules: WRC2025,
			han: 6, limit: Haneman, checkLimit: true, pay: "6000 all", total: 18000,
			yaku: []string{YRiichi, YIppatsu, YMenzenTsumo, YTanyao, YChiitoitsu}},
		{name: "EMA25 ex6 non-dealer", source: "EMA25 s4.3 example 6", w: ema6(South), rules: WRC2025,
			han: 6, pay: "3000/6000", total: 12000},
		{name: "EMA25 ex7 dealer", source: "EMA25 s4.3 example 7", w: ema7(East), rules: WRC2025,
			han: 2, fu: 25, pay: "2400", yaku: []string{YChiitoitsu}},
		{name: "EMA25 ex7 non-dealer", source: "EMA25 s4.3 example 7", w: ema7(South), rules: WRC2025,
			han: 2, fu: 25, pay: "1600"},
		{name: "EMA25 ex8 dealer", source: "EMA25 s4.3 example 8", w: ema8(East), rules: WRC2025,
			han: 4, fu: 30, pay: "4000 all", total: 12000, yaku: []string{YRyanpeikou, YMenzenTsumo}},
		{name: "EMA25 ex8 non-dealer", source: "EMA25 s4.3 example 8", w: ema8(South), rules: WRC2025,
			han: 4, fu: 30, pay: "2000/4000", total: 8000},
		{name: "EMA25 ex9", source: "EMA25 s4.3 example 9 (East seat, East round, 7s dora)",
			w: Win{Concealed: MustParse("11123789s333z"), Melds: []Meld{{Pon, East}}, WinTile: West,
				SeatWind: East, RoundWind: East, DoraIndicators: []Tile{tl("6s")}}, rules: WRC2025,
			han: 6, pay: "18000", yaku: []string{YHonitsu, YYakuhaiSeat, YYakuhaiRound, YChanta}},
		{name: "EMA25 ex10", source: "EMA25 s4.3 example 10 (South seat; round assumed East)",
			w: Win{Concealed: MustParse("11234567789p444z"), WinTile: tl("7p"), Tsumo: true,
				SeatWind: South, RoundWind: East}, rules: WRC2025,
			han: 4, fu: 40, pay: "2000/4000", total: 8000, wait: "penchan", yaku: []string{YHonitsu, YMenzenTsumo}},

		// ---- EMA 2025, s4.1.1 minipoint examples (fu/wait claims only) ----
		{name: "EMA25 fu: edge wait chosen", source: "EMA25 s4.1.1 'tt zzz m,. ghjkl winning with j' (win type not stated; tsumo assumed, the case where the edge reading scores more)",
			w: Win{Concealed: MustParse("55m567789p111789s"), WinTile: tl("7p"), Tsumo: true,
				SeatWind: South, RoundWind: East}, rules: WRC2025, fu: 40, wait: "penchan"},
		{name: "EMA25 fu: two-sided wait for pinfu", source: "EMA25 s4.1.1 'tt zxc m,. ghjkl winning with j' (tsumo assumed)",
			w: Win{Concealed: MustParse("55m567789p123789s"), WinTile: tl("7p"), Tsumo: true,
				SeatWind: South, RoundWind: East}, rules: WRC2025, wait: "ryanmen", yaku: []string{YPinfu}},
		{name: "EMA25 fu: open pinfu", source: "EMA25 s4.1.1 'ee M,. Jkl Iuo xc winning with v' (ron assumed)",
			w: Win{Concealed: MustParse("33m234s"), Melds: []Meld{{Chi, tl("7s")}, {Chi, tl("7p")}, {Chi, tl("7m")}},
				WinTile: tl("4s"), SeatWind: South, RoundWind: East}, rules: WRC2025, fu: 30},

		// ---- EMA 2016 (no kiriage): same hands, different rounding ----
		{name: "EMA16 ex2 dealer (no kiriage)", source: "EMA16 s4.3 example 2", w: ema1(East, false), rules: noKiriage,
			han: 4, fu: 30, pay: "11600"},
		{name: "EMA16 ex2 non-dealer (no kiriage)", source: "EMA16 s4.3 example 2", w: ema1(South, false), rules: noKiriage,
			han: 4, fu: 30, pay: "7700"},
		{name: "EMA16 ex8 dealer (no kiriage)", source: "EMA16 s4.3 example 8", w: ema8(East), rules: noKiriage,
			han: 4, fu: 30, pay: "3900 all", total: 11700},
		{name: "EMA16 ex8 non-dealer (no kiriage)", source: "EMA16 s4.3 example 8", w: ema8(South), rules: noKiriage,
			han: 4, fu: 30, pay: "2000/3900", total: 7900},

		// ---- Japanese Wikipedia ----
		{name: "JAWIKI 3.1.2 fu rounding", source: "JAWIKI 3.1.2 符跳ねの例 (seat/round not stated; S/E assumed, no wind tiles)",
			w: Win{Concealed: MustParse("123p666z77z"), Melds: []Meld{{Minkan, tl("8p")}, {Pon, tl("9m")}},
				WinTile: tl("3p"), Tsumo: true, SeatWind: South, RoundWind: East}, rules: WRC2025,
			fu: 50, wait: "penchan"},
		{name: "JAWIKI 3.1.3 open pinfu shape", source: "JAWIKI 3.1.3 食い平和の例 (seat/round assumed S/E)",
			w: Win{Concealed: MustParse("123789m234p55s"), Melds: []Meld{{Chi, tl("4m")}}, WinTile: tl("9m"),
				SeatWind: South, RoundWind: East}, rules: WRC2025, han: 1, fu: 30, yaku: []string{YIttsu}},
		{name: "JAWIKI 6.1 (no kiriage)", source: "JAWIKI 6.1 基本的な計算例", w: jaC(), rules: noKiriage,
			han: 4, fu: 30, pay: "3900 all", total: 11700, wait: "kanchan",
			yaku: []string{YRiichi, YMenzenTsumo, YTanyao, YIipeikou}},
		{name: "JAWIKI 6.1 under WRC (kiriage)", source: "JAWIKI 6.1 hand; WRC value from RULES.md section 4", w: jaC(), rules: WRC2025,
			han: 4, fu: 30, pay: "4000 all", total: 12000},
		{name: "JAWIKI 6.2 pinfu tsumo", source: "JAWIKI 6.2 平和の計算例",
			w: Win{Concealed: MustParse("123789p23467899s"), WinTile: tl("2s"), Tsumo: true, Riichi: true, Ippatsu: true,
				SeatWind: South, RoundWind: East, DoraIndicators: []Tile{Green}, UraIndicators: []Tile{tl("3m")}},
			rules: WRC2025, han: 4, fu: 20, pay: "1300/2600", total: 5200,
			yaku: []string{YRiichi, YIppatsu, YMenzenTsumo, YPinfu}},
		{name: "JAWIKI 6.3 (no kiriage)", source: "JAWIKI 6.3 ドラが絡む例", w: jaE(), rules: noKiriage,
			han: 4, fu: 30, pay: "11600", yaku: []string{YRiichi, YPinfu}},
		{name: "JAWIKI 6.3 under WRC (kiriage)", source: "JAWIKI 6.3 hand; WRC value from RULES.md section 4", w: jaE(), rules: WRC2025,
			han: 4, fu: 30, pay: "12000"},
		{name: "JAWIKI 6.4 open hand", source: "JAWIKI 6.4 副露している例",
			w: Win{Concealed: MustParse("123p33z"), Melds: []Meld{{Chi, tl("1s")}, {Chi, tl("4s")}, {Chi, tl("7s")}},
				WinTile: West, SeatWind: South, RoundWind: East, DoraIndicators: []Tile{tl("1s")}},
			rules: WRC2025, han: 2, fu: 30, pay: "2000", wait: "tanki", yaku: []string{YIttsu}},
		{name: "JAWIKI 6.5 seven pairs", source: "JAWIKI 6.5 七対子の例",
			w: Win{Concealed: MustParse("55m77p223344s11z77z"), WinTile: tl("5m"), Tsumo: true,
				SeatWind: East, RoundWind: South, DoraIndicators: []Tile{tl("9s")}},
			rules: WRC2025, han: 3, fu: 25, pay: "1600 all", total: 4800, yaku: []string{YChiitoitsu, YMenzenTsumo}},
		{name: "JAWIKI 6.6 baiman", source: "JAWIKI 6.6 満貫以上の例 (7p count confirmed by its 3 dora)",
			w: Win{Concealed: MustParse("333m77788p111s777z"), WinTile: Red, Riichi: true,
				SeatWind: East, RoundWind: South, DoraIndicators: []Tile{tl("6p")}, UraIndicators: []Tile{tl("8m")}},
			rules: WRC2025, han: 9, limit: Baiman, checkLimit: true, pay: "24000",
			yaku: []string{YRiichi, YYakuhaiDragon, YToitoi, YSanankou}},
		{name: "JAWIKI 6.8 counted 13 han (ron)", source: "JAWIKI 6.8 数え役満の例 (seat/round assumed S/E; WRC scores 13+ han as yonbaiman)",
			w:     Win{Concealed: MustParse("111999s555666z77z"), WinTile: tl("9s"), SeatWind: South, RoundWind: East},
			rules: WRC2025, han: 13, limit: Yonbaiman, checkLimit: true, base: 8000,
			yaku: []string{YHonitsu, YHonroutou, YToitoi, YSanankou, YShousangen}},
		{name: "JAWIKI 6.8 14 han tsumo", source: "JAWIKI 6.8 second hand (tsumo)", w: jaJ2(true), rules: WRC2025,
			han: 14, base: 8000, yaku: []string{YPinfu, YMenzenTsumo, YJunchan, YRyanpeikou, YChinitsu}},
		{name: "JAWIKI 6.8 13 han ron", source: "JAWIKI 6.8 second hand (page: ron would be 13 han)", w: jaJ2(false), rules: WRC2025,
			han: 13, base: 8000},
		{name: "JAWIKI 5.2 highest reading (sanshoku)", source: "JAWIKI 5.2 高点法 first example (ron implied by its 30/40 fu; seat/round assumed S/E)",
			w:     Win{Concealed: MustParse("22334455m234p234s"), WinTile: tl("3m"), SeatWind: South, RoundWind: East},
			rules: WRC2025, han: 4, fu: 40, yaku: []string{YTanyao, YSanshokuDoujun, YIipeikou}},
		{name: "JAWIKI 5.2 highest reading (kanchan fu)", source: "JAWIKI 5.2 高点法 third example (non-dealer per its 1300-2600; S/E assumed)",
			w: Win{Concealed: MustParse("122334m345p22s777z"), WinTile: tl("2m"), Tsumo: true, Riichi: true,
				SeatWind: South, RoundWind: East}, rules: WRC2025,
			han: 3, fu: 40, pay: "1300/2600", wait: "kanchan"},

		// ---- mj-station ----
		{name: "MJST q7 dealer haneman", source: "MJST problem 7 (winning tile not stated; 9s assumed, a two-sided win consistent with its stated pinfu; round assumed East)",
			w:     Win{Concealed: MustParse("111222333p789s99s"), WinTile: tl("9s"), Tsumo: true, SeatWind: East, RoundWind: East},
			rules: WRC2025, han: 6, pay: "6000 all", yaku: []string{YPinfu, YMenzenTsumo, YIipeikou, YJunchan}},
	}
}

func TestSourcedHands(t *testing.T) {
	cases := sourcedCases()
	if len(cases) < 25 {
		t.Fatalf("only %d sourced cases", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := Score(c.w, c.rules)
			if err != nil {
				t.Fatalf("%s: error %v", c.source, err)
			}
			fail := func(what string, got, want any) {
				t.Errorf("%s: %s = %v, want %v\n  reading %s, yaku %v", c.source, what, got, want, r.Reading, r.Yaku)
			}
			if c.han != 0 && r.Han != c.han {
				fail("han", r.Han, c.han)
			}
			if c.fu != 0 && r.Fu != c.fu {
				fail("fu", r.Fu, c.fu)
			}
			if c.checkLimit && r.Limit != c.limit {
				fail("limit", r.Limit, c.limit)
			}
			if c.base != 0 && r.Base != c.base {
				fail("base", r.Base, c.base)
			}
			if c.pay != "" && r.Pay.Exam() != c.pay {
				fail("payment", r.Pay.Exam(), c.pay)
			}
			if c.total != 0 && r.Pay.Total != c.total {
				fail("total", r.Pay.Total, c.total)
			}
			if c.wait != "" && r.Wait.String() != c.wait {
				fail("wait", r.Wait, c.wait)
			}
			for _, y := range c.yaku {
				if !r.HasYaku(y) {
					fail("missing yaku", y, "present")
				}
			}
		})
	}
}
