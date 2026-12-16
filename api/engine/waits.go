package engine

// Waits returns every tile kind that would complete c, in tile order.
//
// c is the concealed part of a tenpai-shaped hand: 13 tiles, or 13-3k with k
// declared melds (10, 7, 4, 1). Other sizes return nil.
//
// A tile the hand already holds all four copies of is NOT a wait: no fifth
// copy exists. This matches the WRPM exam's chinitsu instructions ("Do not
// include tiles that already have all 4 copies in the hand", EXAM.md section 2).
// Whether a hand whose only waits are such tiles counts as tenpai at an
// exhaustive draw is not settled by WRC Rules 2025 (RULES.md section 10,
// needs_review). IsTenpai follows this function, so for now such a hand is noten.
func Waits(c Counts) []Tile { return waits(c, false) }

// StructuralWaits is like Waits but also lists tiles the hand holds four of,
// treating a fifth copy as possible. WRC Rules 2025 s8.9.1 counts such
// impossible readings as part of the hand structure when judging a concealed
// quad after riichi (its example 2).
func StructuralWaits(c Counts) []Tile { return waits(c, true) }

// IsTenpai reports whether c has at least one wait (see Waits).
// Yakuless (keishiki) tenpai counts in WRC (RULES.md section 10), so no yaku
// check is needed here.
func IsTenpai(c Counts) bool { return len(Waits(c)) > 0 }

func waits(c Counts, allowFifth bool) []Tile {
	if c.Total()%3 != 1 {
		return nil
	}
	var out []Tile
	for t := Tile(0); t < NumKinds; t++ {
		if c[t] >= CopiesPerKind && !allowFifth {
			continue
		}
		withT := c // array copy
		withT[t]++
		if IsComplete(withT) {
			out = append(out, t)
		}
	}
	return out
}
