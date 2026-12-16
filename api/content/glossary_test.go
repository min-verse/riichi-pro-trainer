package content

import (
	"strings"
	"testing"
)

func loadGlossary(t *testing.T) []Term {
	t.Helper()
	ts, err := LoadGlossary(dataDir + "/glossary.json")
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

// The glossary is reference only: these checks keep it consistent with the
// lessons and questions that point at it.
func TestGlossary(t *testing.T) {
	ts := loadGlossary(t)
	if len(ts) < 80 || len(ts) > 120 {
		t.Errorf("%d terms, want 80-120", len(ts))
	}
	byID := map[string]Term{}
	for _, g := range ts {
		if byID[g.ID].ID != "" {
			t.Errorf("duplicate id %s", g.ID)
		}
		byID[g.ID] = g
		if !kebab.MatchString(g.ID) || len(g.ID) > 80 {
			t.Errorf("id %q", g.ID)
		}
		if len(strings.TrimSpace(g.Definition)) < 20 || g.Term == "" {
			t.Errorf("%s: term or definition too short", g.ID)
		}
		checkSource(t, g.ID, g.Source, g.NeedsReview)
		if g.ExampleTiles != "" {
			checkTiles(t, g.ID, g.ExampleTiles)
		}
		seenAlias := map[string]bool{}
		for _, a := range g.Aliases {
			if seenAlias[a] {
				t.Errorf("%s: duplicate alias %q", g.ID, a)
			}
			seenAlias[a] = true
		}
	}
	for _, g := range ts {
		for _, s := range g.SeeAlso {
			if byID[s].ID == "" || s == g.ID {
				t.Errorf("%s: see_also %q is missing or itself", g.ID, s)
			}
		}
	}
	// Terms the user asked for by name (aliases count: kandora, uradora).
	for _, name := range []string{"yaku", "riichi", "tanyao", "ryanmen", "sanmenchan", "oya kaburi", "pao", "honba", "renchan", "kandora", "uradora", "uma", "oka", "floating uma"} {
		found := false
		for _, g := range ts {
			found = found || strings.EqualFold(g.Term, name) || strings.EqualFold(strings.ReplaceAll(g.ID, "-", " "), name)
			for _, a := range g.Aliases {
				found = found || strings.EqualFold(a, name)
			}
		}
		if !found {
			t.Errorf("requested term %q is missing", name)
		}
	}
}

// Every term a lesson introduces, and every glossary_refs id in a question,
// must have an entry; the entry's topic names the module that introduces it.
func TestGlossaryCoversLessons(t *testing.T) {
	ts := loadGlossary(t)
	byID := map[string]Term{}
	for _, g := range ts {
		byID[g.ID] = g
	}
	ls, qs := load(t)
	for _, l := range ls {
		for _, id := range l.IntroducesTerms {
			g, ok := byID[id]
			switch {
			case !ok:
				t.Errorf("%s introduces %q, which has no glossary entry", l.ID, id)
			case g.Topic != l.Topic && !(strings.HasPrefix(g.Topic, "learn.") && g.Topic <= l.Topic):
				t.Errorf("%s: glossary topic %s but introduced in %s", id, g.Topic, l.Topic)
			}
		}
	}
	for _, q := range qs {
		for _, id := range q.GlossaryRefs {
			if _, ok := byID[id]; !ok {
				t.Errorf("%s: glossary_ref %q has no entry", q.ID, id)
			}
		}
	}
}
