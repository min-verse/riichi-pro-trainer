package engine

import (
	"errors"
	"slices"
	"testing"
)

// Sourced test hands for R3b: yakuman, liability, limit edge cases and special
// fu. Same conventions as score_sourced_test.go: only what the source states
// is asserted; anything a source leaves out is marked "assumed" and cannot
// change the asserted values.
//
// Sources:
//   WRC25  = WRC Rules 2025 v20250526 (worldriichi.org), s11.2.2 "Examples of
//            scoring for liability payment" 1-5. Tiles read from the figures
//            on pp41-42 (a rotated tile is a call; orange backs are a
//            concealed quad). "Player D is East, one continuance counter."
//            Seats of A, B, C are not stated: assumed South, West, North (the
//            winner is the dealer, so every payer's share is the same).
//   EMA25  = EMA Riichi Rulebook 2025 v1.1, s4.3 scoring example 4.
//   JAWIKI = ja.wikipedia.org/wiki/麻雀の得点計算, oldid=109898369, section per case.
//   ENWIKI = en.wikipedia.org/wiki/Yaku_(Japanese_mahjong), oldid=1384889824
//            (2026-11-10). Each yaku's example ({{mj}} template; the tile
//            after the last "-" is the winning tile). The page states only
//            which yaku the hand shows, so only that is asserted. Win type,
//            seat and round are not stated: assumed ron, South seat, East
//            round unless the case says otherwise. Where the page describes a
//            double yakuman "under general rules", WRC scores one yakuman
//            (WRC25 s11.2, s11.5.6), and that is what is asserted.

type sourcedY struct {
	name, source string
	w            Win
	rules        Rules // zero value = WRC2025
	han, fu      int
	pay          string
	total        int
	yaku         []string     // must be scored (yaku or yakuman)
	notYaku      []string     // must not be scored
	yakuman      []string     // exact yakuman list, when stated
	noYakuman    bool         // the hand must not score a yakuman
	byPayer      map[Tile]int // liability split, when stated
	err          error        // expected error
}

var pair4 = Rules{KiriageMangan: true, HonbaRon: 300, HonbaTsumoEach: 100, RiichiDeposit: 1000,
	DoubleWindPairFu: 4}

func yakumanSourcedCases() []sourcedY {
	en := func(concealed, win string, melds ...Meld) Win {
		return Win{Concealed: MustParse(concealed), Melds: melds, WinTile: tl(win), SeatWind: South, RoundWind: East}
	}
	enTsumo := func(concealed, win string) Win {
		w := en(concealed, win)
		w.Tsumo = true
		return w
	}
	dragonPons := []Meld{{Pon, Green}, {Pon, Red}, {Pon, White}}
	wrc := func(concealed, win string, tsumo bool, discarder Tile) Win {
		return Win{Concealed: MustParse(concealed), Melds: dragonPons, WinTile: tl(win), Tsumo: tsumo,
			SeatWind: East, RoundWind: East, Honba: 1, // round not stated (assumed East)
			Liability: &Liability{Yakuman: YDaisangen, Liable: South, Discarder: discarder}}
	}
	const A, B, C = South, West, North
	ema4 := func(seat Tile) Win { // "eee sss fff cc ,, ," + 8s tsumo
		return Win{Concealed: MustParse("333m222444p33888s"), WinTile: tl("8s"), Tsumo: true,
			SeatWind: seat, RoundWind: East}
	}

	return []sourcedY{
		// --- WRC liability examples (dealer, 1 honba, A fed the last dragon).
		{name: "WRC25 pao ex1 tsumo", source: "WRC25 s11.2.2 example 1",
			w: wrc("123p88s", "8s", true, 0), yakuman: []string{YDaisangen}, total: 48300,
			byPayer: map[Tile]int{A: 48300, B: 0, C: 0}},
		{name: "WRC25 pao ex2 ron off B", source: "WRC25 s11.2.2 example 2",
			w: wrc("123p88s", "8s", false, B), yakuman: []string{YDaisangen}, total: 48300,
			byPayer: map[Tile]int{A: 24000, B: 24300, C: 0}},
		{name: "WRC25 pao ex3 tsumo + all honors", source: "WRC25 s11.2.2 example 3",
			w: wrc("11144z", "4z", true, 0), yakuman: []string{YDaisangen, YTsuuiisou}, total: 96300,
			byPayer: map[Tile]int{A: 64100, B: 16100, C: 16100}},
		{name: "WRC25 pao ex4 ron off B + all honors", source: "WRC25 s11.2.2 example 4",
			w: wrc("11144z", "4z", false, B), yakuman: []string{YDaisangen, YTsuuiisou}, total: 96300,
			byPayer: map[Tile]int{A: 24000, B: 72300, C: 0}},
		{name: "WRC25 pao ex5 13 han does not add a yakuman", source: "WRC25 s11.2.2 example 5",
			// Figure: 111s 88s (tsumo 8s), Green pon from A, concealed quads of
			// Red and White, "dora: 1s 8s" (read as the dora tiles themselves,
			// so indicators 9s and 7s). Either reading gives the stated result.
			w: Win{Concealed: MustParse("11188s"), Melds: []Meld{{Pon, Green}, {Ankan, Red}, {Ankan, White}},
				WinTile: tl("8s"), Tsumo: true, SeatWind: East, RoundWind: East, Honba: 1,
				DoraIndicators: []Tile{tl("9s"), tl("7s")},
				Liability:      &Liability{Yakuman: YDaisangen, Liable: A}},
			yakuman: []string{YDaisangen}, total: 48300, byPayer: map[Tile]int{A: 48300, B: 0, C: 0}},

		// --- EMA: suuankou by tsumo.
		{name: "EMA25 ex4 suuankou dealer", source: "EMA25 s4.3 example 4", w: ema4(East),
			yakuman: []string{YSuuankou}, pay: "16000 all", total: 48000},
		{name: "EMA25 ex4 suuankou non-dealer", source: "EMA25 s4.3 example 4", w: ema4(South),
			yakuman: []string{YSuuankou}, pay: "8000/16000", total: 32000},

		// --- ja.wikipedia: special fu.
		{name: "JAWIKI fu jump: kan + tsumo + penchan = 46 -> 50", source: "JAWIKI 符跳ねの例",
			// 77z 12p 666z, tsumo 3p; promoted quad 8p; pon 9m. Seat/round assumed S/E.
			w: Win{Concealed: MustParse("123p666z77z"), Melds: []Meld{{Shouminkan, tl("8p")}, {Pon, tl("9m")}},
				WinTile: tl("3p"), Tsumo: true, SeatWind: South, RoundWind: East},
			fu: 50},
		{name: "JAWIKI open pinfu shape 20 -> 30", source: "JAWIKI 食い平和の例",
			// 55s 123m 78m 234p ron 9m; chi 4m-5m-6m. Ittsu open 1 han. Seat assumed S/E.
			w:    en("123789m234p55s", "9m", Meld{Chi, tl("4m")}),
			yaku: []string{YIttsu}, han: 1, fu: 30},
		{name: "JAWIKI 110 fu 1 han dealer (4-fu double wind pair)", source: "JAWIKI 110符以上 (first figure)",
			// East round, East seat: 234s EE 77z ron Red; concealed quads 1m, 9p.
			w: Win{Concealed: MustParse("234s11777z"), Melds: []Meld{{Ankan, tl("1m")}, {Ankan, tl("9p")}},
				WinTile: Red, SeatWind: East, RoundWind: East},
			rules: pair4, han: 1, fu: 110, pay: "5300"},
		{name: "JAWIKI 110 fu hand under WRC (2-fu double wind pair)", source: "JAWIKI 110符以上 + WRC25 s11.3",
			w: Win{Concealed: MustParse("234s11777z"), Melds: []Meld{{Ankan, tl("1m")}, {Ankan, tl("9p")}},
				WinTile: Red, SeatWind: East, RoundWind: East},
			han: 1, fu: 100, pay: "4800"},
		{name: "JAWIKI 110 fu 1 han non-dealer (4-fu double wind pair)", source: "JAWIKI 110符以上 (second figure)",
			// South round, South seat: 678s SS 11m ron 1m; concealed quads 1p, Green.
			w: Win{Concealed: MustParse("111m678s22z"), Melds: []Meld{{Ankan, tl("1p")}, {Ankan, Green}},
				WinTile: tl("1m"), SeatWind: South, RoundWind: South},
			rules: pair4, han: 1, fu: 110, pay: "3600"},
		{name: "JAWIKI second 110 fu hand under WRC", source: "JAWIKI 110符以上 + WRC25 s11.3",
			w: Win{Concealed: MustParse("111m678s22z"), Melds: []Meld{{Ankan, tl("1p")}, {Ankan, Green}},
				WinTile: tl("1m"), SeatWind: South, RoundWind: South},
			han: 1, fu: 100, pay: "3200"},
		{name: "JAWIKI 4 han 140 fu (4-fu pair) is mangan", source: "JAWIKI 110符以上 (third figure)",
			// East as double wind: 234p E ron E; concealed quads 1s, 9s, 9m; dealer.
			w: Win{Concealed: MustParse("234p11z"), Melds: []Meld{{Ankan, tl("1s")}, {Ankan, tl("9s")}, {Ankan, tl("9m")}},
				WinTile: East, SeatWind: East, RoundWind: East},
			rules: pair4, yaku: []string{YSanankou, YSankantsu}, han: 4, fu: 140, pay: "12000"},
		{name: "JAWIKI 4 han hand under WRC: 130 fu, mangan", source: "JAWIKI 110符以上 + WRC25 s11.3",
			w: Win{Concealed: MustParse("234p11z"), Melds: []Meld{{Ankan, tl("1s")}, {Ankan, tl("9s")}, {Ankan, tl("9m")}},
				WinTile: East, SeatWind: East, RoundWind: East},
			yaku: []string{YSanankou, YSankantsu}, han: 4, fu: 130, pay: "12000"},
		{name: "JAWIKI suuankou + suukantsu: two yakuman, 170 fu", source: "JAWIKI 110符以上 (fourth figure)",
			// Red tanki ron; concealed quads 1s, 9p, 1m, North. Seat assumed S/E.
			w: Win{Concealed: MustParse("77z"), Melds: []Meld{{Ankan, tl("1s")}, {Ankan, tl("9p")}, {Ankan, tl("1m")}, {Ankan, North}},
				WinTile: Red, SeatWind: South, RoundWind: East},
			yakuman: []string{YSuuankou, YSuukantsu}, fu: 170},
		{name: "JAWIKI ryanpeikou beats seven pairs", source: "JAWIKI 高点法",
			// 334455m 445566p 11s; winning tile not given (assumed ron on 1s).
			w:    en("334455m445566p11s", "1s"),
			yaku: []string{YRyanpeikou}, notYaku: []string{YChiitoitsu}},

		// --- en.wikipedia yaku examples.
		{name: "ENWIKI seven pairs, 25 fu", source: "ENWIKI Seven Pairs", w: en("33m1155p1188s1177z", "8s"),
			yaku: []string{YChiitoitsu}, fu: 25},
		{name: "ENWIKI kokushi single wait", source: "ENWIKI Thirteen Orphans (single-tile wait)",
			w: en("19m19p19s12345567z", "9m"), yakuman: []string{YKokushi}},
		{name: "ENWIKI kokushi 13-way wait: one yakuman in WRC", source: "ENWIKI Thirteen Orphans (13-way) + WRC25 s11.5.6",
			w: en("19m19p19s12234567z", "2z"), yakuman: []string{YKokushi}, pay: "32000"},
		{name: "ENWIKI pinfu", source: "ENWIKI Pinfu", w: en("12355m234789p456s", "2p"), yaku: []string{YPinfu}},
		{name: "ENWIKI iipeikou", source: "ENWIKI Single Identical Sequences", w: en("234m556677p999s66z", "3m"),
			yaku: []string{YIipeikou}},
		{name: "ENWIKI sanshoku doujun", source: "ENWIKI Mixed Sequences", w: en("234m111234p234s22z", "2z"),
			yaku: []string{YSanshokuDoujun}},
		{name: "ENWIKI ittsu", source: "ENWIKI Full Straight", w: en("999m123456789s55z", "1s"), yaku: []string{YIttsu}},
		{name: "ENWIKI ryanpeikou", source: "ENWIKI Double Identical Sequences", w: en("667788m223344p11z", "4p"),
			yaku: []string{YRyanpeikou}},
		{name: "ENWIKI toitoi", source: "ENWIKI All Triplets", w: en("888m333p111777s44z", "7s"), yaku: []string{YToitoi}},
		{name: "ENWIKI sanankou", source: "ENWIKI Three Concealed Triplets", w: en("11444m123999p222s", "1m"),
			yaku: []string{YSanankou}},
		{name: "ENWIKI sanshoku doukou", source: "ENWIKI Mixed Triplets", w: en("333m333678p333s33z", "3m"),
			yaku: []string{YSanshokuDoukou}},
		{name: "ENWIKI sankantsu", source: "ENWIKI Three Quads",
			w:    en("123p22s", "1p", Meld{Minkan, North}, Meld{Minkan, tl("8m")}, Meld{Ankan, tl("1s")}),
			yaku: []string{YSankantsu}},
		{name: "ENWIKI suuankou, double wait won by tsumo", source: "ENWIKI Four Concealed Triplets (double wait)",
			w: enTsumo("444888m999p222s11z", "8m"), yakuman: []string{YSuuankou}},
		{name: "ENWIKI suuankou double wait by ron is not suuankou", source: "ENWIKI Four Concealed Triplets (\"can only be won via self-pick\")",
			w: en("444888m999p222s11z", "8m"), notYaku: []string{YSuuankou}, noYakuman: true},
		{name: "ENWIKI suuankou single wait by ron: one yakuman in WRC", source: "ENWIKI Four Concealed Triplets (single wait) + WRC25 s11.5.6",
			w: en("555m222999p444z66z", "6z"), yakuman: []string{YSuuankou}, pay: "32000"},
		{name: "ENWIKI suukantsu", source: "ENWIKI Four Quads",
			w:       en("11p", "1p", Meld{Minkan, tl("2s")}, Meld{Minkan, tl("8m")}, Meld{Minkan, tl("7p")}, Meld{Ankan, North}),
			yakuman: []string{YSuukantsu}},
		{name: "ENWIKI tanyao", source: "ENWIKI All Simples", w: en("234m222678p55678s", "5s"), yaku: []string{YTanyao}},
		{name: "ENWIKI yakuhai", source: "ENWIKI Honor Tiles", w: en("55m123567p888s777z", "7z"),
			yaku: []string{YYakuhaiDragon}},
		{name: "ENWIKI chanta", source: "ENWIKI Common Ends", w: en("789m111789p999s55z", "9p"), yaku: []string{YChanta}},
		{name: "ENWIKI junchan", source: "ENWIKI Perfect Ends", w: en("123999m99p123789s", "3s"), yaku: []string{YJunchan}},
		{name: "ENWIKI honroutou + toitoi", source: "ENWIKI All Terminals and Honors (all triplets)",
			w: en("111m999p111999s66z", "1s"), yaku: []string{YHonroutou, YToitoi}},
		{name: "ENWIKI honroutou + seven pairs", source: "ENWIKI All Terminals and Honors (seven pairs)",
			w: en("11m11p99s11225577z", "1z"), yaku: []string{YHonroutou, YChiitoitsu}},
		{name: "ENWIKI shousangen", source: "ENWIKI Little Three Dragons", w: en("234p678s55566677z", "5z"),
			yaku: []string{YShousangen}},
		{name: "ENWIKI daisangen", source: "ENWIKI Big Three Dragons", w: en("567m44s555666777z", "6z"),
			yakuman: []string{YDaisangen}},
		{name: "ENWIKI shousuushii", source: "ENWIKI Little Four Winds", w: en("678s11122233344z", "3z"),
			yakuman: []string{YShousuushii}},
		{name: "ENWIKI daisuushii: one yakuman in WRC", source: "ENWIKI Big Four Winds + WRC25 s11.5.6",
			w: en("33p111222333444z", "4z"), yakuman: []string{YDaisuushii}, pay: "32000"},
		{name: "ENWIKI tsuuiisou", source: "ENWIKI All Honors", w: en("11122233555666z", "1z"),
			yakuman: []string{YTsuuiisou}},
		{name: "ENWIKI chinroutou", source: "ENWIKI All Terminals", w: en("111m111999p11999s", "1m"),
			yakuman: []string{YChinroutou}},
		{name: "ENWIKI honitsu", source: "ENWIKI Half Flush", w: en("111345789p22555z", "5p"), yaku: []string{YHonitsu}},
		{name: "ENWIKI chinitsu", source: "ENWIKI Full Flush", w: en("12344455666789s", "2s"), yaku: []string{YChinitsu}},
		{name: "ENWIKI ryuuiisou", source: "ENWIKI All Green", w: en("223344666888s66z", "6s"),
			yakuman: []string{YRyuuiisou}},
		{name: "ENWIKI chuuren, normal wait", source: "ENWIKI Nine Gates (normal wait)", w: en("11123445678999m", "8m"),
			yakuman: []string{YChuuren}},
		{name: "ENWIKI chuuren, 9-way wait: one yakuman in WRC", source: "ENWIKI Nine Gates (9-way wait) + WRC25 s11.5.6",
			w: en("11112345678999p", "1p"), yakuman: []string{YChuuren}, pay: "32000"},
		{name: "ENWIKI chariot (local yaku) is not a yakuman in WRC", source: "ENWIKI Chariot (local rule) + WRC25 s11.5.6",
			w: en("22334455667788p", "4p"), noYakuman: true, yaku: []string{YChinitsu}},
		{name: "ENWIKI big seven stars (local) scores all honors in WRC", source: "ENWIKI Big Seven Stars + WRC25 s11.5.6 (RULES.md s22)",
			w: en("11223344556677z", "5z"), yakuman: []string{YTsuuiisou}},
		{name: "ENWIKI thirteen unconnected tiles (local) is not a win in WRC", source: "ENWIKI Thirteen Unconnected Tiles + WRC25 s11.5.6",
			w: enTsumo("269m148p269s11257z", "9m"), err: ErrNotComplete},
	}
}

func TestYakumanSourcedHands(t *testing.T) {
	cases := yakumanSourcedCases()
	if len(cases) < 25 {
		t.Fatalf("only %d sourced cases", len(cases))
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rules := c.rules
			if rules == (Rules{}) {
				rules = WRC2025
			}
			r, err := Score(c.w, rules)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("%s: error %v, want %v", c.source, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: error %v", c.source, err)
			}
			fail := func(what string, got, want any) {
				t.Errorf("%s: %s = %v, want %v\n  reading %s, yaku %v, yakuman %v", c.source, what, got, want, r.Reading, r.Yaku, r.Yakuman)
			}
			if c.han != 0 && r.Han != c.han {
				fail("han", r.Han, c.han)
			}
			if c.fu != 0 && r.Fu != c.fu {
				fail("fu", r.Fu, c.fu)
			}
			if c.pay != "" && r.Pay.Exam() != c.pay {
				fail("payment", r.Pay.Exam(), c.pay)
			}
			if c.total != 0 && r.Pay.Total != c.total {
				fail("total", r.Pay.Total, c.total)
			}
			for _, y := range c.yaku {
				if !r.HasYaku(y) {
					fail("missing yaku", y, "present")
				}
			}
			for _, y := range c.notYaku {
				if r.HasYaku(y) {
					fail("unexpected yaku", y, "absent")
				}
			}
			if c.yakuman != nil {
				got, want := slices.Clone(r.Yakuman), slices.Clone(c.yakuman)
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					fail("yakuman", got, want)
				}
				if r.Base != len(want)*YakumanBase {
					fail("base", r.Base, len(want)*YakumanBase)
				}
			}
			if c.noYakuman && len(r.Yakuman) > 0 {
				fail("yakuman", r.Yakuman, "none")
			}
			if c.byPayer != nil {
				for seat, want := range c.byPayer {
					if got := r.Pay.ByPayer[seat]; got != want {
						fail("paid by "+seat.String(), got, want)
					}
				}
			}
		})
	}
}
