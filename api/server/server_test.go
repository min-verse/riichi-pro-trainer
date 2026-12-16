package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"riichi-pro-trainer/api/content"
	"riichi-pro-trainer/api/engine"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	s, err := New("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return s.Handler()
}

func get(t *testing.T, h http.Handler, url string, out any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
	if out != nil && rec.Code == 200 {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s: %v", url, err)
		}
	}
	return rec.Code
}

func TestContentEndpoints(t *testing.T) {
	h := newTestServer(t)
	var lessons []lessonSummary
	if c := get(t, h, "/api/lessons", &lessons); c != 200 || len(lessons) != 33 {
		t.Fatalf("lessons: status %d, %d items", c, len(lessons))
	}
	for i := 1; i < len(lessons); i++ {
		if lessons[i].Order <= lessons[i-1].Order {
			t.Fatal("lessons not in order")
		}
	}
	var l content.Lesson
	if c := get(t, h, "/api/lessons/"+lessons[0].ID, &l); c != 200 || l.ID != lessons[0].ID || len(l.Steps) == 0 {
		t.Fatalf("lesson: %d %+v", c, l.ID)
	}
	if c := get(t, h, "/api/lessons/nope", nil); c != 404 {
		t.Errorf("missing lesson: %d", c)
	}
	var terms []content.Term
	if c := get(t, h, "/api/glossary", &terms); c != 200 || len(terms) != 120 {
		t.Errorf("glossary: %d, %d terms", c, len(terms))
	}
	var all, t1, none []content.Question
	get(t, h, "/api/questions", &all)
	get(t, h, "/api/questions?topic=train.t1", &t1)
	get(t, h, "/api/questions?topic=train.t", &none) // "train.t" is not a whole topic segment
	if len(all) != 424-120-33 || len(t1) != 50 || len(none) != 0 {
		t.Errorf("questions: %d total, %d t1, %d for a partial segment", len(all), len(t1), len(none))
	}
	var q content.Question
	if c := get(t, h, "/api/questions/q-waits-001", &q); c != 200 || q.ID != "q-waits-001" {
		t.Errorf("question: %d", c)
	}
	if c := get(t, h, "/api/health", nil); c != 200 {
		t.Errorf("health: %d", c)
	}
}

func TestHandDrill(t *testing.T) {
	h := newTestServer(t)
	var a, b HandDrillJSON
	if c := get(t, h, "/api/drills/hand?seed=42", &a); c != 200 {
		t.Fatalf("status %d", c)
	}
	get(t, h, "/api/drills/hand?seed=42", &b)
	if a.Concealed != b.Concealed || a.Key.Han != b.Key.Han || a.Key.Pay != b.Key.Pay {
		t.Error("same seed gave different hands")
	}
	// The key must agree with a fresh scoring of the tiles in the response.
	for seed := 1; seed <= 200; seed++ {
		var d HandDrillJSON
		get(t, h, "/api/drills/hand?seed="+longItoa(seed), &d)
		counts, err := engine.ParseCounts(d.Concealed)
		if err != nil {
			t.Fatal(err)
		}
		// A quad takes the place of three tiles (its fourth comes from the dead wall).
		if counts.Total()+3*len(d.Melds) != 14 {
			t.Fatalf("seed %d: %d concealed tiles with %d melds", seed, counts.Total(), len(d.Melds))
		}
		if d.Key.Fu < 20 && d.Key.Fu != 0 || d.Key.Pay == "" || d.WinTile == "" || !strings.Contains("ESWN", d.SeatWind) {
			t.Fatalf("seed %d: bad key %+v", seed, d.Key)
		}
		if d.Key.Han < 1 && len(d.Key.Yakuman) == 0 {
			t.Fatalf("seed %d: no han", seed)
		}
	}
	if c := get(t, h, "/api/drills/hand?seed=abc", nil); c != 400 {
		t.Errorf("bad seed: %d", c)
	}
}

func TestGameStateDrill(t *testing.T) {
	h := newTestServer(t)
	for seed := 1; seed <= 100; seed++ {
		var d GameStateDrillJSON
		exam := seed%2 == 0
		url := "/api/drills/game-state?seed=" + longItoa(seed)
		if exam {
			url += "&exam=1"
		}
		if c := get(t, h, url, &d); c != 200 {
			t.Fatalf("status %d", c)
		}
		if sum := d.Scores[0] + d.Scores[1] + d.Scores[2] + d.Scores[3] + 1000*d.RiichiSticks; sum != 120000 {
			t.Fatalf("seed %d: scores+sticks = %d", seed, sum)
		}
		if len(d.Needs) != 4 || d.Needs[0].Way != "tsumo" {
			t.Fatalf("seed %d: needs %+v", seed, d.Needs)
		}
		if exam && (d.RoundWind != "S" || d.HandNumber != 4 || d.Hero == d.Dealer || d.Goal.MaxFu != 60 || d.Goal.Placement != 1) {
			t.Fatalf("seed %d: not the exam setup: %+v", seed, d)
		}
	}
}

func longItoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}

func TestWaitDrillEndpoint(t *testing.T) {
	h := newTestServer(t)
	for _, kind := range []string{"simple", "complex", "chinitsu"} {
		for seed := 1; seed <= 40; seed++ {
			var d WaitDrillJSON
			if c := get(t, h, "/api/drills/waits?kind="+kind+"&seed="+longItoa(seed), &d); c != 200 {
				t.Fatalf("%s: status %d", kind, c)
			}
			counts, err := engine.ParseCounts(d.Hand)
			if err != nil || counts.Total() != 13 {
				t.Fatalf("%s: hand %q", kind, d.Hand)
			}
			var want []string
			for _, w := range engine.Waits(counts) {
				want = append(want, w.String())
			}
			if strings.Join(want, ",") != strings.Join(d.Waits, ",") || len(d.Waits) == 0 {
				t.Fatalf("%s %s: waits %v, engine %v", kind, d.Hand, d.Waits, want)
			}
		}
	}
	if c := get(t, h, "/api/drills/waits?kind=bogus", nil); c != 400 {
		t.Errorf("bad kind: %d", c)
	}
}

func TestScoringTableEndpoint(t *testing.T) {
	h := newTestServer(t)
	var rows []TableRow
	if c := get(t, h, "/api/scoring-table", &rows); c != 200 || len(rows) < 30 {
		t.Fatalf("status %d, %d rows", c, len(rows))
	}
	find := func(han, fu int) TableRow {
		for _, r := range rows {
			if r.Han == han && r.Fu == fu {
				return r
			}
		}
		t.Fatalf("no row %d han %d fu", han, fu)
		return TableRow{}
	}
	// Hand-checked against RULES.md section 5: 3 han 40 fu is 5200 by non-dealer ron, 1300/2600 tsumo.
	r := find(3, 40)
	if r.NonDealerRon != "5200" || r.NonDealerTsumo != "1300/2600" || r.DealerRon != "7700" || r.DealerTsumo != "2600 all" {
		t.Errorf("3 han 40 fu: %+v", r)
	}
	if r := find(1, 30); r.NonDealerRon != "1000" || r.NonDealerTsumo != "300/500" {
		t.Errorf("1 han 30 fu: %+v", r)
	}
	if r := find(5, 0); r.Limit != "mangan" || r.NonDealerRon != "8000" || r.DealerTsumo != "4000 all" {
		t.Errorf("mangan: %+v", r)
	}
	// 20 fu is possible only by tsumo.
	if r := find(2, 20); r.NonDealerRon != "" || r.NonDealerTsumo != "400/700" {
		t.Errorf("2 han 20 fu: %+v", r)
	}
	for seed := 1; seed <= 100; seed++ {
		var d TableDrillJSON
		get(t, h, "/api/drills/table?seed="+longItoa(seed), &d)
		row := find(d.Han, d.Fu)
		want := map[[2]bool]string{{false, false}: row.NonDealerRon, {false, true}: row.NonDealerTsumo, {true, false}: row.DealerRon, {true, true}: row.DealerTsumo}[[2]bool{d.Dealer, d.Tsumo}]
		if want == "" || d.Answer != want {
			t.Fatalf("seed %d: drill %+v, table %q", seed, d, want)
		}
	}
}

func TestHandDrillBreakdown(t *testing.T) {
	h := newTestServer(t)
	for seed := 1; seed <= 100; seed++ {
		var d HandDrillJSON
		get(t, h, "/api/drills/hand?seed="+longItoa(seed), &d)
		raw := 0
		for _, it := range d.Key.FuItems {
			raw += it.Fu
		}
		if d.Key.Fu != 0 && d.Key.Fu != 25 && (raw+9)/10*10 != d.Key.Fu {
			t.Fatalf("seed %d: fu items %v do not give %d", seed, d.Key.FuItems, d.Key.Fu)
		}
		ind, err := engine.ParseCounts(d.DoraIndicators)
		if err != nil || d.Key.Reading == "" || len(d.Key.DoraTiles) != ind.Total() {
			t.Fatalf("seed %d: reading or dora tiles missing (%v)", seed, err)
		}
	}
	var y map[string][]string
	get(t, h, "/api/yaku", &y)
	if len(y["yaku"]) < 29 || len(y["yakuman"]) != 12 {
		t.Errorf("yaku lists: %d, %d", len(y["yaku"]), len(y["yakuman"]))
	}
}

// Limit hands have fu 0: the field must still be present in the JSON.
func TestGameStateNeedsKeepZeroFu(t *testing.T) {
	h := newTestServer(t)
	seen := false
	for seed := 1; seed <= 60 && !seen; seed++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/drills/game-state?seed="+longItoa(seed), nil))
		var raw struct {
			Needs []map[string]any `json:"needs"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		for _, n := range raw.Needs {
			if n["reachable"] == true {
				if _, ok := n["fu"]; !ok {
					t.Fatalf("seed %d: reachable need has no fu field: %v", seed, n)
				}
				if n["fu"] == float64(0) {
					seen = true
				}
			}
		}
	}
	if !seen {
		t.Error("no limit-hand need found to check")
	}
}
