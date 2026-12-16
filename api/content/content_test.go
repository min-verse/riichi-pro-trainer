package content

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"riichi-pro-trainer/api/engine"
)

const dataDir = "../../data"

func load(t *testing.T) ([]Lesson, []Question) {
	t.Helper()
	ls, err := LoadLessons(dataDir + "/lessons")
	if err != nil {
		t.Fatal(err)
	}
	qs, err := LoadQuestions(dataDir + "/questions")
	if err != nil {
		t.Fatal(err)
	}
	return ls, qs
}

var (
	kebab    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	lessonID = regexp.MustCompile(`^learn-([1-8])-([0-9]+)-[a-z0-9-]+$`)
	// lessonPrefix also matches the short form "learn-2-4" used in lateTerms.
	lessonPrefix = regexp.MustCompile(`^learn-([1-8])-([0-9]+)`)
)

// lessonKey turns "learn-3-2-..." into 302 so lessons compare in order.
func lessonKey(id string) int {
	m := lessonPrefix.FindStringSubmatch(id)
	if m == nil {
		return -1
	}
	var a, b int
	fmt.Sscan(m[1], &a)
	fmt.Sscan(m[2], &b)
	return a*100 + b
}

// TestStructure checks ids, references, the unlock chain and tile strings.
func TestStructure(t *testing.T) {
	ls, qs := load(t)
	if len(ls) == 0 {
		t.Skip("no lessons yet")
	}
	byQ := map[string]Question{}
	for _, q := range qs {
		if !kebab.MatchString(q.ID) || len(q.ID) > 80 {
			t.Errorf("question id %q", q.ID)
		}
		if _, dup := byQ[q.ID]; dup {
			t.Errorf("duplicate question id %s", q.ID)
		}
		byQ[q.ID] = q
		checkSource(t, q.ID, q.Source, q.NeedsReview)
		ids := map[string]bool{}
		for _, c := range q.Choices {
			if ids[c.ID] {
				t.Errorf("%s: duplicate choice id %s", q.ID, c.ID)
			}
			ids[c.ID] = true
			if c.Tiles != "" {
				checkTiles(t, q.ID, c.Tiles)
			}
		}
		if !ids[q.Correct] {
			t.Errorf("%s: correct %q is not a choice", q.ID, q.Correct)
		}
		if q.PromptTiles != "" {
			checkTiles(t, q.ID, q.PromptTiles)
		}
		if len(q.Choices) < 2 || len(q.Choices) > 6 {
			t.Errorf("%s: %d choices", q.ID, len(q.Choices))
		}
	}

	seenID := map[string]bool{}
	terms := map[string]string{}
	used := map[string]string{} // question id -> lesson id
	for i, l := range ls {
		if !lessonID.MatchString(l.ID) || seenID[l.ID] {
			t.Errorf("lesson id %q", l.ID)
		}
		seenID[l.ID] = true
		if want := strings.TrimSuffix(l.File[strings.LastIndex(l.File, "/")+1:], ".json"); want != l.ID {
			t.Errorf("%s: file name %s", l.ID, want)
		}
		if l.Order != i+1 {
			t.Errorf("%s: order %d, want %d (orders must be 1..n with no gaps)", l.ID, l.Order, i+1)
		}
		switch {
		case i == 0 && l.UnlocksAfter != nil:
			t.Errorf("%s: first lesson must unlock after null", l.ID)
		case i > 0 && (l.UnlocksAfter == nil || *l.UnlocksAfter != ls[i-1].ID):
			t.Errorf("%s: unlocks_after must be %s", l.ID, ls[i-1].ID)
		}
		if i > 0 && lessonKey(l.ID) <= lessonKey(ls[i-1].ID) {
			t.Errorf("%s: id order disagrees with unlock order", l.ID)
		}
		module := lessonID.FindStringSubmatch(l.ID)[1]
		if l.Topic != "learn."+module {
			t.Errorf("%s: topic %s", l.ID, l.Topic)
		}
		checkSource(t, l.ID, l.Source, l.NeedsReview)
		for _, term := range l.IntroducesTerms {
			if !kebab.MatchString(term) {
				t.Errorf("%s: term id %q", l.ID, term)
			}
			if prev, dup := terms[term]; dup {
				t.Errorf("%s: term %s already introduced in %s", l.ID, term, prev)
			}
			terms[term] = l.ID
		}
		checks, texts := 0, 0
		for _, s := range l.Steps {
			switch s.Type {
			case "text":
				texts++
				if len(s.Markdown) > 650 {
					t.Errorf("%s: a text step is %d characters; keep it short", l.ID, len(s.Markdown))
				}
			case "tiles":
				for _, ts := range []string{s.Hand, s.Discards, s.Highlight} {
					if ts != "" {
						checkTiles(t, l.ID, ts)
					}
				}
				for _, m := range s.Melds {
					checkTiles(t, l.ID, m.Tiles)
				}
				if s.Hand == "" && len(s.Melds) == 0 && s.Discards == "" {
					t.Errorf("%s: tiles step shows no tiles", l.ID)
				}
			case "check":
				checks++
				q, ok := byQ[s.QuestionID]
				switch {
				case !ok:
					t.Errorf("%s: check refers to missing question %s", l.ID, s.QuestionID)
				case used[s.QuestionID] != "":
					t.Errorf("%s: question %s already used by %s", l.ID, s.QuestionID, used[s.QuestionID])
				case q.Topic != l.Topic:
					t.Errorf("%s: question %s has topic %s", l.ID, q.ID, q.Topic)
				}
				used[s.QuestionID] = l.ID
			default:
				t.Errorf("%s: step type %q", l.ID, s.Type)
			}
		}
		if checks == 0 || texts == 0 {
			t.Errorf("%s: needs at least one text and one check step", l.ID)
		}
		if len(l.Steps) > 16 {
			t.Errorf("%s: %d steps", l.ID, len(l.Steps))
		}
	}
	for id, q := range byQ {
		// Learn-track questions belong to a lesson; Train-track banks stand alone.
		if used[id] == "" && !strings.HasPrefix(q.Topic, "train.") {
			t.Errorf("question %s is not used by any lesson", id)
		}
	}
	// A question may link only to glossary terms taught by then.
	for _, q := range qs {
		lesson := used[q.ID]
		if lesson == "" {
			continue // Train-track question: its glossary_refs are checked in glossary_test.go
		}
		for _, ref := range q.GlossaryRefs {
			if at, ok := terms[ref]; !ok || lessonKey(at) > lessonKey(lesson) {
				t.Errorf("%s: glossary ref %s is not introduced by %s", q.ID, ref, lesson)
			}
		}
	}
}

func checkSource(t *testing.T, id string, s Source, needsReview bool) {
	t.Helper()
	if s.Citation == "" || s.Kind == "" {
		t.Errorf("%s: source needs kind and citation", id)
	}
	if s.Kind == "unverified" && !needsReview {
		t.Errorf("%s: unverified source requires needs_review: true", id)
	}
}

func checkTiles(t *testing.T, id, s string) {
	t.Helper()
	if _, err := engine.ParseCounts(s); err != nil {
		t.Errorf("%s: tiles %q: %v", id, s, err)
	}
}

// lateTerms are words a lesson must not use before the lesson that teaches
// them (every term is defined the first time it appears). The key is the
// first lesson where the word may be used.
var lateTerms = []struct {
	pattern string
	first   string
}{
	{`\bhands?\b`, "learn-1-2"},
	{`\bgroups?\b|\bsequences?\b|\btriplets?\b|\bpairs?\b`, "learn-2-1"},
	{`\bcomplete hand`, "learn-2-2"},
	{`\bchiitoitsu\b|\bkokushi\b|\bthirteen orphans\b`, "learn-2-3"},
	{`\bdiscard(s|ed|ing)?\b|\bdraw(s|n|ing)?\b|\bdrew\b|\bcalls?\b|\bcalled\b|\bcalling\b|\bmelds?\b|\bmelded\b|\bquads?\b|\bclosed\b|\bconcealed\b`, "learn-2-4"},
	{`\bwalls?\b|\bexhaustive\b|\bwins?\b|\bwon\b|\bwinning\b`, "learn-3-1"},
	{`\bdead wall\b|\breplacement tiles?\b|\bindicators?\b|\bdora\b`, "learn-3-2"},
	{`\byaku\b|\bwinning hand\b`, "learn-4-1"},
	{`\bhan\b|\btanyao\b|\byakuhai\b`, "learn-4-2"},
	{`\bkan dora\b|\bura dora\b`, "learn-4-4"},
	{`\briichi\b|\btenpai\b|\bdama\b`, "learn-5-1"},
	{`\bchii?\b|\bpon\b|\bswap-calling\b`, "learn-5-2"},
	{`\bron\b|\btsumo\b`, "learn-5-3"},
	{`\bfuriten\b`, "learn-5-4"},
	{`\bwaits?\b|\bwaiting\b|\bryanmen\b|\bkanchan\b|\bpenchan\b|\bshanpon\b|\btanki\b`, "learn-6-1"},
	{`\bsanmenchan\b`, "learn-6-2"},
	{`\bnoten\b`, "learn-6-3"},
	{`\bseat wind\b|\bround wind\b|\bpinfu\b|\biipeikou\b|\bittsu\b|\bsanshoku\b|\btoitoi\b|\bhonitsu\b|\bchinitsu\b|\bmenzen tsumo\b`, "learn-6-4"},
	{`\bfu\b|\bminipoints\b`, "learn-6-5"},
	{`\bmangan\b|\bhaneman\b|\bbaiman\b|\byakuman\b|\bdealer\b|\bkiriage\b`, "learn-6-6"},
	{`\bliability\b|\bpao\b`, "learn-6-7"},
	{`\bhanchan\b`, "learn-7-1"},
	{`\bhonba\b|\brenchan\b`, "learn-7-2"},
	{`\buma\b|\boka\b`, "learn-8-2"},
}

// forwardMentions lists deliberate "we'll cover this later" mentions: the
// word is used before its lesson, with a pointer, in the named lesson.
var forwardMentions = map[string][]string{
	"learn-3-1": {"dead wall"},
	"learn-3-2": {"dora", "kan dora"},
	"learn-4-4": {"riichi"},
}

func TestTermsNotUsedBeforeTaught(t *testing.T) {
	ls, qs := load(t)
	if len(ls) == 0 {
		t.Skip("no lessons yet")
	}
	questions := map[string]Question{}
	for _, q := range qs {
		questions[q.ID] = q
	}
	for _, l := range ls {
		var sb strings.Builder
		sb.WriteString(l.Title + "\n")
		for _, s := range l.Steps {
			sb.WriteString(s.Markdown + "\n" + s.Caption + "\n")
			if s.Type == "check" {
				q := questions[s.QuestionID]
				sb.WriteString(q.Prompt + "\n" + q.Explanation + "\n")
				for _, c := range q.Choices {
					sb.WriteString(c.Text + "\n")
				}
			}
		}
		text := strings.ToLower(sb.String())
		for _, lt := range lateTerms {
			if lessonKey(l.ID) >= lessonKey(lt.first) {
				continue
			}
			for _, w := range regexp.MustCompile(lt.pattern).FindAllString(text, -1) {
				allowed := false
				for key, words := range forwardMentions {
					if strings.HasPrefix(l.ID, key) {
						for _, f := range words {
							allowed = allowed || strings.Contains(w, f)
						}
					}
				}
				if !allowed {
					t.Errorf("%s uses %q before %s teaches it", l.ID, w, lt.first)
				}
			}
		}
	}
}
