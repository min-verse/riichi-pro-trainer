package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"riichi-pro-trainer/api/astro"
	"riichi-pro-trainer/api/content"
)

// Yaku Zodiac routes (docs/ASTROLOGY.md). Birth data is personal: these
// handlers keep nothing, the request logger skips /api/zodiac/ entirely, error
// messages never repeat the input, and responses are marked no-store.

// sunSign: GET /api/zodiac/sun-sign?month=2&day=29. No year is needed, because
// the boundaries are fixed by month and day.
func (s *Server) sunSign(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	month, errM := strconv.Atoi(r.URL.Query().Get("month"))
	day, errD := strconv.Atoi(r.URL.Query().Get("day"))
	if errM == nil && errD == nil {
		if sign, ok := s.zodiac.SunSign(month, day); ok {
			writeJSON(w, http.StatusOK, sign)
			return
		}
	}
	writeError(w, http.StatusBadRequest, "month and day must be a real calendar date")
}

// chartRequest is a birth date in local time. Time and place are optional:
// without a time the moon is given as a range and there is no rising sign;
// without a place there is no rising sign.
type chartRequest struct {
	Date             string   `json:"date"`               // YYYY-MM-DD, local
	Time             string   `json:"time,omitempty"`     // HH:MM, local
	UTCOffsetMinutes int      `json:"utc_offset_minutes"` // local minus UTC, e.g. 540 for Japan
	Lat              *float64 `json:"lat,omitempty"`      // degrees north
	Lon              *float64 `json:"lon,omitempty"`      // degrees east
}

type placement struct {
	Sign      content.Sign `json:"sign"`
	Longitude float64      `json:"longitude"` // ecliptic, degrees
}

type chartResponse struct {
	Sun       content.Sign   `json:"sun"`                  // by calendar date
	Moon      *placement     `json:"moon,omitempty"`       // when the time is known
	MoonRange []content.Sign `json:"moon_range,omitempty"` // when it is not: every sign the Moon is in during that local day, in order
	Rising    *placement     `json:"rising,omitempty"`
	// Why there is no rising sign: "no-time", "no-place" or "polar".
	RisingUnavailable string `json:"rising_unavailable,omitempty"`
}

const maxChartBody = 1 << 10

var errChart = errors.New(`send {"date":"YYYY-MM-DD","time":"HH:MM","utc_offset_minutes":N,"lat":D,"lon":D}; time and place are optional, lat and lon go together, the offset is -840..840 minutes`)

// chart: POST /api/zodiac/chart with a chartRequest. POST keeps the birth data
// out of URLs, which proxies and hosts tend to log.
func (s *Server) chart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req chartRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, maxChartBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, errChart.Error())
		return
	}
	resp, err := s.computeChart(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, errChart.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) computeChart(req chartRequest) (chartResponse, error) {
	var resp chartResponse
	if req.UTCOffsetMinutes < -14*60 || req.UTCOffsetMinutes > 14*60 || (req.Lat == nil) != (req.Lon == nil) {
		return resp, errChart
	}
	zone := time.FixedZone("", req.UTCOffsetMinutes*60)
	day, err := time.ParseInLocation(time.DateOnly, req.Date, zone)
	if err != nil {
		return resp, errChart
	}
	resp.Sun, _ = s.zodiac.SunSign(int(day.Month()), day.Day())

	if req.Time == "" {
		// The Moon moves about 13° a day, so it can be in two or three signs.
		// Sampling every 10 minutes cannot miss an arc: the narrowest (about
		// 1°) takes the Moon roughly 2 hours to cross.
		end := day.AddDate(0, 0, 1)
		for t := day; !t.After(end); t = t.Add(10 * time.Minute) {
			sign := s.zodiac.ArcSign(astro.MoonLongitude(t))
			if n := len(resp.MoonRange); n == 0 || resp.MoonRange[n-1].ID != sign.ID {
				resp.MoonRange = append(resp.MoonRange, sign)
			}
		}
		resp.RisingUnavailable = "no-time"
		return resp, nil
	}
	clock, err := time.Parse("15:04", req.Time)
	if err != nil {
		return resp, errChart
	}
	at := day.Add(time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute)
	moon := astro.MoonLongitude(at)
	resp.Moon = &placement{s.zodiac.ArcSign(moon), moon}

	if req.Lat == nil {
		resp.RisingUnavailable = "no-place"
		return resp, nil
	}
	asc, err := astro.Ascendant(at, *req.Lat, *req.Lon)
	switch {
	case errors.Is(err, astro.ErrPolar):
		resp.RisingUnavailable = "polar"
	case err != nil:
		return resp, errChart
	default:
		resp.Rising = &placement{s.zodiac.ArcSign(asc), asc}
	}
	return resp, nil
}
