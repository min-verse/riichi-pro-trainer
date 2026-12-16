package server

import (
	"math/rand/v2"
	"net/http"

	"riichi-pro-trainer/api/engine"
)

var windLetter = map[engine.Tile]string{engine.East: "E", engine.South: "S", engine.West: "W", engine.North: "N"}

type meldJSON struct {
	Type  string `json:"type"`
	Tiles string `json:"tiles"`
}

var meldType = [...]string{"chi", "pon", "minkan", "ankan", "shouminkan"}

type fuItemJSON struct {
	Name string `json:"name"`
	Fu   int    `json:"fu"`
}

type yakuJSON struct {
	Name string `json:"name"`
	Han  int    `json:"han"`
}

// HandDrillJSON is one generated winning hand. "key" is the answer key: the
// client shows it only after the learner answers.
type HandDrillJSON struct {
	Seed           uint64     `json:"seed"`
	Concealed      string     `json:"concealed"` // includes the winning tile
	Melds          []meldJSON `json:"melds"`
	WinTile        string     `json:"win_tile"`
	Tsumo          bool       `json:"tsumo"`
	SeatWind       string     `json:"seat_wind"`
	RoundWind      string     `json:"round_wind"`
	Riichi         bool       `json:"riichi"`
	DoubleRiichi   bool       `json:"double_riichi"`
	Ippatsu        bool       `json:"ippatsu"`
	Haitei         bool       `json:"haitei"`
	Houtei         bool       `json:"houtei"`
	Rinshan        bool       `json:"rinshan"`
	Chankan        bool       `json:"chankan"`
	DoraIndicators string     `json:"dora_indicators"`
	UraIndicators  string     `json:"ura_indicators,omitempty"`
	Honba          int        `json:"honba"`
	RiichiSticks   int        `json:"riichi_sticks"`
	Key            struct {
		Yaku      []yakuJSON   `json:"yaku"`
		Yakuman   []string     `json:"yakuman"`
		Dora      int          `json:"dora"`
		Ura       int          `json:"ura"`
		Han       int          `json:"han"`
		Fu        int          `json:"fu"`
		Base      int          `json:"base"`
		Limit     string       `json:"limit"`
		Wait      string       `json:"wait"`
		Pay       string       `json:"pay"` // exam format: "3900", "2000 all", "1300/2600"
		FuItems   []fuItemJSON `json:"fu_items"`
		Reading   string       `json:"reading"`
		DoraTiles []string     `json:"dora_tiles"` // the tiles the dora indicators point to
		UraTiles  []string     `json:"ura_tiles"`
		Total     int          `json:"total"` // everything the winner receives
	} `json:"key"`
}

func (s *Server) handDrill(w http.ResponseWriter, r *http.Request) {
	seed, err := seedParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h, err := engine.GenerateHand(rand.New(rand.NewPCG(seed, 0)), engine.GenOptions{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	x := h.Win
	out := HandDrillJSON{Seed: seed, Concealed: x.Concealed.String(), Melds: []meldJSON{}, WinTile: x.WinTile.String(),
		Tsumo: x.Tsumo, SeatWind: windLetter[x.SeatWind], RoundWind: windLetter[x.RoundWind],
		Riichi: x.Riichi, DoubleRiichi: x.DoubleRiichi, Ippatsu: x.Ippatsu, Haitei: x.Haitei, Houtei: x.Houtei,
		Rinshan: x.Rinshan, Chankan: x.Chankan, DoraIndicators: engine.FormatTiles(x.DoraIndicators),
		Honba: x.Honba, RiichiSticks: x.RiichiSticks}
	if len(x.UraIndicators) > 0 {
		out.UraIndicators = engine.FormatTiles(x.UraIndicators)
	}
	for _, m := range x.Melds {
		out.Melds = append(out.Melds, meldJSON{meldType[m.Kind], engine.FormatTiles(m.Tiles())})
	}
	k := h.Key
	out.Key.Yaku = []yakuJSON{}
	for _, y := range k.Yaku {
		out.Key.Yaku = append(out.Key.Yaku, yakuJSON{y.Name, y.Han})
	}
	out.Key.Yakuman = append([]string{}, k.Yakuman...)
	out.Key.Dora, out.Key.Ura, out.Key.Han, out.Key.Fu, out.Key.Base = k.Dora, k.Ura, k.Han, k.Fu, k.Base
	out.Key.FuItems = []fuItemJSON{}
	for _, it := range k.FuItems {
		out.Key.FuItems = append(out.Key.FuItems, fuItemJSON{it.Name, it.Fu})
	}
	out.Key.Reading = k.Reading
	out.Key.DoraTiles, out.Key.UraTiles = []string{}, []string{}
	for _, ind := range x.DoraIndicators {
		out.Key.DoraTiles = append(out.Key.DoraTiles, engine.DoraFromIndicator(ind).String())
	}
	if x.Riichi || x.DoubleRiichi {
		for _, ind := range x.UraIndicators {
			out.Key.UraTiles = append(out.Key.UraTiles, engine.DoraFromIndicator(ind).String())
		}
	}
	out.Key.Limit, out.Key.Wait, out.Key.Pay, out.Key.Total = k.Limit.String(), k.Wait.String(), k.Pay.Exam(), k.Pay.Total
	writeJSON(w, http.StatusOK, out)
}

type needJSON struct {
	Way        string  `json:"way"` // "tsumo" or "ron"
	RonFrom    *int    `json:"ron_from,omitempty"`
	Reachable  bool    `json:"reachable"`
	Han        int     `json:"han"`
	Fu         int     `json:"fu"` // 0 for 5+ han (no omitempty: zero is a real value here)
	Hand       string  `json:"hand,omitempty"`
	Base       int     `json:"base"`
	Pay        string  `json:"pay,omitempty"` // exam format, before honba and sticks
	Scores     [4]int  `json:"scores_after,omitempty"`
	Placement  int     `json:"placement_after,omitempty"`
	UmaDelta   float64 `json:"uma_delta"`
	Improves   bool    `json:"improves"`
	HanchanNew float64 `json:"hanchan_after,omitempty"`
}

// GameStateDrillJSON is one generated game state and the solver's answers.
type GameStateDrillJSON struct {
	Seed         uint64 `json:"seed"`
	RoundWind    string `json:"round_wind"`
	HandNumber   int    `json:"hand_number"`
	Dealer       int    `json:"dealer"`
	Scores       [4]int `json:"scores"`
	Honba        int    `json:"honba"`
	RiichiSticks int    `json:"riichi_sticks"`
	Hero         int    `json:"hero"`
	Goal         struct {
		Kind      string `json:"kind"` // "placement" or "minimize_uma_loss"
		Placement int    `json:"placement,omitempty"`
		TiesCount bool   `json:"ties_count"`
		MaxFu     int    `json:"max_fu"`
	} `json:"goal"`
	// The scoring system the answers assume (WRC 2025, RULES.md section 14).
	Uma              [4]float64 `json:"uma"`
	StartingPoints   int        `json:"starting_points"`
	ReturnPoints     int        `json:"return_points"`
	OkaP             float64    `json:"oka"`
	FinalByTimeLimit bool       `json:"final_by_time_limit"`
	Now              struct {
		Placement int     `json:"placement"`
		Hanchan   float64 `json:"hanchan"`
	} `json:"now"`
	Needs []needJSON `json:"needs"`
}

func (s *Server) gameStateDrill(w http.ResponseWriter, r *http.Request) {
	seed, err := seedParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// ?exam=1 gives the WRPM exam setup: South 4, non-dealer, sole 1st, at most 60 fu.
	exam := r.URL.Query().Get("exam") == "1"
	d, err := engine.GenerateDrill(rand.New(rand.NewPCG(seed, 0)), engine.StateGenOptions{ExamStyle: exam})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	g := d.State
	out := GameStateDrillJSON{Seed: seed, RoundWind: windLetter[g.RoundWind], HandNumber: g.HandNumber, Dealer: g.Dealer,
		Scores: g.Scores, Honba: g.Honba, RiichiSticks: g.RiichiSticks, Hero: d.Hero,
		Uma: engine.WRC2025Match.Uma.Fixed, StartingPoints: engine.WRC2025Match.StartingPoints,
		ReturnPoints: engine.WRC2025Match.ReturnPoints, OkaP: engine.WRC2025Match.OkaP(),
		FinalByTimeLimit: d.FinalByTimeLimit, Needs: []needJSON{}}
	out.Goal.Kind, out.Goal.Placement = "placement", d.Goal.Placement
	if d.Goal.Kind == engine.MinimizeUmaLoss {
		out.Goal.Kind, out.Goal.Placement = "minimize_uma_loss", 0
	}
	out.Goal.TiesCount, out.Goal.MaxFu = d.Goal.TiesCount, d.Goal.MaxFu
	out.Now.Placement, out.Now.Hanchan = d.Answer.Now.Placement, d.Answer.Now.Hanchan
	for _, n := range d.Answer.Needs {
		j := needJSON{Way: "tsumo", Reachable: n.Reachable}
		if !n.Tsumo {
			from := n.RonFrom
			j.Way, j.RonFrom = "ron", &from
		}
		if n.Reachable {
			j.Han, j.Fu, j.Hand, j.Base = n.Hand.Han, n.Hand.Fu, n.Hand.String(), n.Hand.Base
			j.Pay, j.Scores, j.Placement = n.Pay.Exam(), n.Scores, n.After.Placement
			j.UmaDelta, j.Improves, j.HanchanNew = n.UmaDelta, n.Improves, n.After.Hanchan
		}
		out.Needs = append(out.Needs, j)
	}
	writeJSON(w, http.StatusOK, out)
}
