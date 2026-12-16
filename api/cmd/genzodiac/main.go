// Command genzodiac recomputes the start_longitude of every Yaku Zodiac sign
// in data/zodiac/yaku-zodiac.json: the Sun's apparent ecliptic longitude at
// 12:00 UTC on the sign's start date in the non-leap reference year 2001
// (docs/ASTROLOGY.md section 2). Every other field is kept as it is.
//
//	cd api && go run ./cmd/genzodiac            (rewrites ../data/zodiac/yaku-zodiac.json)
//
// content.TestZodiacLongitudesMatchSun fails if the file and the formula drift apart.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"log"
	"os"

	"riichi-pro-trainer/api/content"
)

func main() {
	path := flag.String("file", "../data/zodiac/yaku-zodiac.json", "zodiac data file")
	flag.Parse()
	z, err := content.LoadZodiac(*path)
	if err != nil {
		log.Fatal(err)
	}
	for i := range z.Signs {
		z.Signs[i].StartLongitude = content.BoundaryLongitude(z.Signs[i].StartMonth, z.Signs[i].StartDay)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(z.Signs); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*path, buf.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	// Check the result loads (arcs in order, covering the circle once).
	if _, err := content.LoadZodiac(*path); err != nil {
		log.Fatal(err)
	}
}
