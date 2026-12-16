package engine

import "testing"

// Every printed cell of the official WRC Scoring Table 2025
// (worldriichi.org/s/WRC-Scoring-Table-2025.pdf), transcribed from the chart.
// Values: dealer ron, dealer tsumo (each), non-dealer ron, non-dealer tsumo
// (non-dealers / dealer). 0 = cell grayed out on the chart.
// Limit rows use han 5/6/8/11/13 with fu 30 (fu is irrelevant there).
func TestOfficialScoringTable(t *testing.T) {
	type cell struct{ han, fu, eRon, eTsumo, nRon, nTsumoND, nTsumoD int }
	table := []cell{
		{1, 20, 0, 400, 0, 200, 400}, {2, 20, 2000, 700, 1300, 400, 700}, {3, 20, 3900, 1300, 2600, 700, 1300}, {4, 20, 7700, 2600, 5200, 1300, 2600},
		{2, 25, 2400, 0, 1600, 0, 0}, {3, 25, 4800, 1600, 3200, 800, 1600}, {4, 25, 9600, 3200, 6400, 1600, 3200},
		{1, 30, 1500, 500, 1000, 300, 500}, {2, 30, 2900, 1000, 2000, 500, 1000}, {3, 30, 5800, 2000, 3900, 1000, 2000}, {4, 30, 12000, 4000, 8000, 2000, 4000},
		{1, 40, 2000, 700, 1300, 400, 700}, {2, 40, 3900, 1300, 2600, 700, 1300}, {3, 40, 7700, 2600, 5200, 1300, 2600},
		{1, 50, 2400, 800, 1600, 400, 800}, {2, 50, 4800, 1600, 3200, 800, 1600}, {3, 50, 9600, 3200, 6400, 1600, 3200},
		{1, 60, 2900, 1000, 2000, 500, 1000}, {2, 60, 5800, 2000, 3900, 1000, 2000}, {3, 60, 12000, 4000, 8000, 2000, 4000},
		{1, 70, 3400, 1200, 2300, 600, 1200}, {2, 70, 6800, 2300, 4500, 1200, 2300},
		{1, 80, 3900, 1300, 2600, 700, 1300}, {2, 80, 7700, 2600, 5200, 1300, 2600},
		{1, 90, 4400, 1500, 2900, 800, 1500}, {2, 90, 8700, 2900, 5800, 1500, 2900},
		{1, 100, 4800, 1600, 3200, 800, 1600}, {2, 100, 9600, 3200, 6400, 1600, 3200},
		{2, 110, 10600, 3600, 7100, 1800, 3600},
		{5, 30, 12000, 4000, 8000, 2000, 4000}, {6, 30, 18000, 6000, 12000, 3000, 6000}, {8, 30, 24000, 8000, 16000, 4000, 8000},
		{11, 30, 36000, 12000, 24000, 6000, 12000}, {13, 30, 48000, 16000, 32000, 8000, 16000},
	}
	for _, c := range table {
		base, _ := BaseValue(c.han, c.fu, WRC2025)
		check := func(what string, got, want int) {
			if want != 0 && got != want {
				t.Errorf("%d han %d fu %s: %d, want %d", c.han, c.fu, what, got, want)
			}
		}
		check("dealer ron", Pay(base, true, false, 0, 0, WRC2025).Ron, c.eRon)
		check("dealer tsumo", Pay(base, true, true, 0, 0, WRC2025).TsumoAll, c.eTsumo)
		check("non-dealer ron", Pay(base, false, false, 0, 0, WRC2025).Ron, c.nRon)
		nt := Pay(base, false, true, 0, 0, WRC2025)
		check("non-dealer tsumo (non-dealers)", nt.TsumoNonDealer, c.nTsumoND)
		check("non-dealer tsumo (dealer)", nt.TsumoDealer, c.nTsumoD)
	}
}

// Honba and riichi sticks (WRC Rules 2025 s9.1, s11.2): +300 per counter on
// ron (discarder), +100 per counter from each payer on tsumo; the winner
// collects every riichi deposit (1,000 each).
func TestHonbaAndSticks(t *testing.T) {
	// Dealer ron 2 han 30 fu = 2900, 2 honba, 1 stick: 2900 + 600 + 1000.
	p := Pay(480, true, false, 2, 1, WRC2025)
	if p.Ron != 2900 || p.Honba != 600 || p.Sticks != 1000 || p.Total != 4500 || p.Exam() != "2900" {
		t.Errorf("dealer ron: %+v", p)
	}
	// Non-dealer tsumo 2 han 30 fu = 500/1000, 3 honba: 3 payers x 300.
	p = Pay(480, false, true, 3, 0, WRC2025)
	if p.TsumoNonDealer != 500 || p.TsumoDealer != 1000 || p.Honba != 900 || p.Total != 2900 || p.Exam() != "500/1000" {
		t.Errorf("non-dealer tsumo: %+v", p)
	}
	// Dealer tsumo mangan, 1 honba, 2 sticks: 3x4000 + 300 + 2000.
	p = Pay(2000, true, true, 1, 2, WRC2025)
	if p.TsumoAll != 4000 || p.Total != 14300 || p.Exam() != "4000 all" {
		t.Errorf("dealer tsumo: %+v", p)
	}
	// Through Score: the riichi winner's own stick is on the table too.
	w := Win{Concealed: MustParse("12333m123456789s"), WinTile: tl("9s"), Riichi: true,
		SeatWind: South, RoundWind: East, Honba: 1, RiichiSticks: 2}
	r, err := Score(w, WRC2025)
	if err != nil || r.Pay.Ron != 8000 || r.Pay.Total != 8000+300+2000 {
		t.Errorf("Score with honba/sticks: %+v %v", r.Pay, err)
	}
}

func TestBaseValueKiriageOption(t *testing.T) {
	for _, hf := range [][2]int{{4, 30}, {3, 60}} {
		if b, l := BaseValue(hf[0], hf[1], WRC2025); b != 2000 || l != Mangan {
			t.Errorf("WRC %v: %d %v", hf, b, l)
		}
		if b, l := BaseValue(hf[0], hf[1], noKiriage); b != 1920 || l != NoLimit {
			t.Errorf("no kiriage %v: %d %v", hf, b, l)
		}
	}
	// 4 han 40 fu (2560) is mangan under both.
	if b, _ := BaseValue(4, 40, noKiriage); b != 2000 {
		t.Errorf("4h40: %d", b)
	}
}
