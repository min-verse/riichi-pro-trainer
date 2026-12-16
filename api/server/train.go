package server

import (
	"math/rand/v2"
	"net/http"
	"sort"

	"riichi-pro-trainer/api/engine"
)

func (s *Server) yakuList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string][]string{"yaku": engine.YakuNames, "yakuman": engine.YakumanNames})
}

// WaitDrillJSON is a tenpai hand and the tiles that complete it.
type WaitDrillJSON struct {
	Seed  uint64   `json:"seed"`
	Kind  string   `json:"kind"`
	Hand  string   `json:"hand"`  // 13 tiles
	Waits []string `json:"waits"` // ascending, e.g. ["2m","5m"]
	// FourCopy: tiles that fit the hand's shape but are all in the hand.
	FourCopy []string `json:"four_copy"`
}

func (s *Server) waitDrill(w http.ResponseWriter, r *http.Request) {
	seed, err := seedParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	kind := engine.WaitKind(r.URL.Query().Get("kind"))
	if kind == "" {
		kind = engine.WaitSimple
	}
	d, err := engine.GenerateWaitDrill(rand.New(rand.NewPCG(seed, 0)), kind)
	if err != nil {
		status := http.StatusInternalServerError
		if kind != engine.WaitSimple && kind != engine.WaitComplex && kind != engine.WaitChinitsu {
			status = http.StatusBadRequest
		}
		writeError(w, status, err.Error())
		return
	}
	out := WaitDrillJSON{Seed: seed, Kind: string(kind), Hand: d.Hand.String(), Waits: []string{}, FourCopy: []string{}}
	for _, t := range d.Waits {
		out.Waits = append(out.Waits, t.String())
	}
	for _, t := range d.FourCopy {
		out.FourCopy = append(out.FourCopy, t.String())
	}
	writeJSON(w, http.StatusOK, out)
}

// TableRow is one han/fu line of the scoring table with all four payments.
// Payments are in the exam's format (RULES.md section 5, before honba and sticks).
type TableRow struct {
	Han   int    `json:"han"`
	Fu    int    `json:"fu"` // 0 for 5+ han
	Limit string `json:"limit"`
	Base  int    `json:"base"`
	// Each is empty when that way of winning cannot make this han/fu.
	NonDealerRon   string `json:"non_dealer_ron"`
	NonDealerTsumo string `json:"non_dealer_tsumo"`
	DealerRon      string `json:"dealer_ron"`
	DealerTsumo    string `json:"dealer_tsumo"`
}

func (s *Server) scoringTable(w http.ResponseWriter, r *http.Request) {
	type key struct{ han, fu int }
	rows := map[key]*TableRow{}
	rules := engine.WRC2025
	for _, tsumo := range []bool{false, true} {
		for _, hv := range engine.ListHandValues(tsumo, rules) {
			k := key{hv.Han, hv.Fu}
			row := rows[k]
			if row == nil {
				row = &TableRow{Han: hv.Han, Fu: hv.Fu, Limit: hv.Limit.String(), Base: hv.Base}
				rows[k] = row
			}
			nd := engine.Pay(hv.Base, false, tsumo, 0, 0, rules).Exam()
			d := engine.Pay(hv.Base, true, tsumo, 0, 0, rules).Exam()
			if tsumo {
				row.NonDealerTsumo, row.DealerTsumo = nd, d
			} else {
				row.NonDealerRon, row.DealerRon = nd, d
			}
		}
	}
	out := make([]TableRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Base != out[j].Base {
			return out[i].Base < out[j].Base
		}
		if out[i].Han != out[j].Han {
			return out[i].Han < out[j].Han
		}
		return out[i].Fu < out[j].Fu
	})
	writeJSON(w, http.StatusOK, out)
}

// TableDrillJSON asks for one cell of the scoring table.
type TableDrillJSON struct {
	Seed   uint64 `json:"seed"`
	Han    int    `json:"han"`
	Fu     int    `json:"fu"` // 0 for 5+ han
	Limit  string `json:"limit"`
	Dealer bool   `json:"dealer"`
	Tsumo  bool   `json:"tsumo"`
	Answer string `json:"answer"` // exam format
	Base   int    `json:"base"`
}

func (s *Server) tableDrill(w http.ResponseWriter, r *http.Request) {
	seed, err := seedParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rng := rand.New(rand.NewPCG(seed, 0))
	dealer, tsumo := rng.IntN(2) == 0, rng.IntN(2) == 0
	// The mix: low hands (where fu matters) are drawn most often, since they fill the table.
	vals := engine.ListHandValues(tsumo, engine.WRC2025)
	hv := vals[rng.IntN(len(vals))]
	p := engine.Pay(hv.Base, dealer, tsumo, 0, 0, engine.WRC2025)
	writeJSON(w, http.StatusOK, TableDrillJSON{Seed: seed, Han: hv.Han, Fu: hv.Fu, Limit: hv.Limit.String(),
		Dealer: dealer, Tsumo: tsumo, Answer: p.Exam(), Base: hv.Base})
}
