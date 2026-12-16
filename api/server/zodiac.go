package server

import (
	"net/http"
	"strconv"
)

// sunSign: GET /api/zodiac/sun-sign?month=2&day=29. No year is needed, because
// the boundaries are fixed by month and day.
func (s *Server) sunSign(w http.ResponseWriter, r *http.Request) {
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
