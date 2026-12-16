package engine

import (
	"sort"
	"strings"
)

// GroupKind is a set of three tiles inside a decomposition.
type GroupKind uint8

const (
	Sequence GroupKind = iota // three consecutive numbers in one suit, e.g. 123m
	Triplet                   // three identical tiles
)

// Group is one set. For a sequence, First is its lowest tile.
// (Quads are declared melds; they are handled with melds in R3, so they
// never appear inside the concealed-tile decomposition.)
type Group struct {
	Kind  GroupKind
	First Tile
}

func (g Group) String() string {
	if g.Kind == Triplet {
		return FormatTiles([]Tile{g.First, g.First, g.First})
	}
	return FormatTiles([]Tile{g.First, g.First + 1, g.First + 2})
}

// Form is the overall shape of a complete hand.
type Form uint8

const (
	Standard        Form = iota // sets and one pair
	SevenPairs                  // chiitoitsu
	ThirteenOrphans             // kokushi musou
)

func (f Form) String() string {
	return [...]string{"standard", "seven-pairs", "thirteen-orphans"}[f]
}

// Decomposition is one way to read a complete set of concealed tiles.
type Decomposition struct {
	Form Form
	// Pair is the pair (Standard), or the duplicated tile (ThirteenOrphans).
	Pair Tile
	// Groups are the sets (Standard only), sorted.
	Groups []Group
	// Pairs are the seven pairs (SevenPairs only), sorted.
	Pairs []Tile
}

func (d Decomposition) String() string {
	parts := []string{d.Form.String() + ":"}
	switch d.Form {
	case Standard:
		for _, g := range d.Groups {
			parts = append(parts, g.String())
		}
		parts = append(parts, FormatTiles([]Tile{d.Pair, d.Pair}))
	case SevenPairs:
		for _, p := range d.Pairs {
			parts = append(parts, FormatTiles([]Tile{p, p}))
		}
	case ThirteenOrphans:
		parts = append(parts, "pair "+d.Pair.String())
	}
	return strings.Join(parts, " ")
}

// Decompose returns every distinct reading of c as a complete hand.
//
// c holds the concealed tiles only. With k declared melds it has 14-3k tiles,
// so any total of the form 3n+2 is accepted (14, 11, 8, 5, 2). Seven pairs and
// thirteen orphans are only possible with all 14 tiles concealed.
// A hand that reads several ways returns all of them; scoring later picks
// the highest-value one (WRC Rules 2025 s11, RULES.md section 2).
func Decompose(c Counts) []Decomposition {
	var out []Decomposition
	if c.Total()%3 != 2 {
		return out
	}
	out = append(out, standardDecompositions(c)...)
	if d, ok := sevenPairs(c); ok {
		out = append(out, d)
	}
	if d, ok := thirteenOrphans(c); ok {
		out = append(out, d)
	}
	return out
}

// IsComplete reports whether c reads as a complete hand in any form.
// It ignores yaku: a complete hand is not necessarily a valid (winning) one.
func IsComplete(c Counts) bool { return len(Decompose(c)) > 0 }

func standardDecompositions(c Counts) []Decomposition {
	var out []Decomposition
	seen := map[string]bool{}
	for p := Tile(0); p < NumKinds; p++ {
		if c[p] < 2 {
			continue
		}
		rest := c // array copy: changes below don't touch c
		rest[p] -= 2
		var found [][]Group
		findGroups(&rest, 0, nil, &found)
		for _, groups := range found {
			sort.Slice(groups, func(i, j int) bool {
				if groups[i].First != groups[j].First {
					return groups[i].First < groups[j].First
				}
				return groups[i].Kind < groups[j].Kind
			})
			d := Decomposition{Form: Standard, Pair: p, Groups: groups}
			// Different search paths can reach the same set of groups
			// (e.g. 1111234m: sequence-then-triplet or triplet-then-sequence),
			// so keep only distinct results.
			if key := d.String(); !seen[key] {
				seen[key] = true
				out = append(out, d)
			}
		}
	}
	return out
}

// findGroups splits c entirely into sequences and triplets, always taking the
// lowest remaining tile first. Every complete split is appended to out.
//
// Go note: c is a pointer so the recursion edits one array in place and undoes
// each change after trying it (backtracking), instead of copying 34 bytes per
// call. acc is a slice: append may share its backing array between branches,
// so a finished result is copied before it is stored.
func findGroups(c *Counts, start Tile, acc []Group, out *[][]Group) {
	i := start
	for i < NumKinds && c[i] == 0 {
		i++
	}
	if i == NumKinds {
		done := make([]Group, len(acc))
		copy(done, acc)
		*out = append(*out, done)
		return
	}
	if c[i] >= 3 {
		c[i] -= 3
		findGroups(c, i, append(acc, Group{Triplet, i}), out)
		c[i] += 3
	}
	if !i.IsHonor() && i.Number() <= 7 && c[i+1] > 0 && c[i+2] > 0 {
		c[i]--
		c[i+1]--
		c[i+2]--
		findGroups(c, i, append(acc, Group{Sequence, i}), out)
		c[i]++
		c[i+1]++
		c[i+2]++
	}
}

// sevenPairs: 14 tiles forming seven DIFFERENT pairs. Four of a kind is not
// two pairs (WRC Rules 2025 s11.5.2).
func sevenPairs(c Counts) (Decomposition, bool) {
	if c.Total() != 14 {
		return Decomposition{}, false
	}
	var pairs []Tile
	for t := Tile(0); t < NumKinds; t++ {
		switch c[t] {
		case 0:
		case 2:
			pairs = append(pairs, t)
		default:
			return Decomposition{}, false
		}
	}
	return Decomposition{Form: SevenPairs, Pairs: pairs}, len(pairs) == 7
}

// thirteenOrphans: one of each of the 13 terminal/honor kinds plus one extra
// of them (WRC Rules 2025 s11.5.6).
func thirteenOrphans(c Counts) (Decomposition, bool) {
	if c.Total() != 14 {
		return Decomposition{}, false
	}
	var pair Tile
	pairs := 0
	for t := Tile(0); t < NumKinds; t++ {
		if !t.IsTerminalOrHonor() {
			if c[t] > 0 {
				return Decomposition{}, false
			}
			continue
		}
		switch c[t] {
		case 1:
		case 2:
			pair = t
			pairs++
		default:
			return Decomposition{}, false
		}
	}
	return Decomposition{Form: ThirteenOrphans, Pair: pair}, pairs == 1
}
