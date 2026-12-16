// Package content loads the lesson and quiz-question JSON under data/ and
// checks it. The JSON Schema (shared/schemas) checks the shape of each file;
// the tests in this package check what a schema cannot: ids and references,
// the unlock chain, tile strings, terms used before they are taught, and that
// every tile-based answer matches what the engine computes.
package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Go note: struct tags like `json:"needs_review"` map JSON names to fields.

type Source struct {
	Kind     string `json:"kind"`
	Citation string `json:"citation"`
	URL      string `json:"url,omitempty"`
}

type Meld struct {
	Type       string `json:"type"`
	Tiles      string `json:"tiles"`
	CalledFrom string `json:"called_from,omitempty"`
}

type Step struct {
	Type        string `json:"type"`
	Markdown    string `json:"markdown,omitempty"`
	Hand        string `json:"hand,omitempty"`
	Melds       []Meld `json:"melds,omitempty"`
	Discards    string `json:"discards,omitempty"`
	Highlight   string `json:"highlight,omitempty"`
	Interactive bool   `json:"interactive,omitempty"`
	Caption     string `json:"caption,omitempty"`
	QuestionID  string `json:"question_id,omitempty"`
}

type Lesson struct {
	ID              string   `json:"id"`
	Topic           string   `json:"topic"`
	Source          Source   `json:"source"`
	NeedsReview     bool     `json:"needs_review"`
	Title           string   `json:"title"`
	Order           int      `json:"order"`
	UnlocksAfter    *string  `json:"unlocks_after"`
	IntroducesTerms []string `json:"introduces_terms"`
	Steps           []Step   `json:"steps"`
	File            string   `json:"-"`
}

type Choice struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Tiles string `json:"tiles,omitempty"`
}

type Question struct {
	ID           string   `json:"id"`
	Topic        string   `json:"topic"`
	Source       Source   `json:"source"`
	NeedsReview  bool     `json:"needs_review"`
	Prompt       string   `json:"prompt"`
	PromptTiles  string   `json:"prompt_tiles,omitempty"`
	Choices      []Choice `json:"choices"`
	Correct      string   `json:"correct"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Tags         []string `json:"tags,omitempty"`
	GlossaryRefs []string `json:"glossary_refs,omitempty"`
}

// decodeStrict rejects unknown fields, so a typo in a JSON key is an error
// even where the schema is not run.
func decodeStrict(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// LoadLessons reads every data/lessons/*.json (one lesson per file) in
// unlock order.
func LoadLessons(dir string) ([]Lesson, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Lesson
	for _, f := range files {
		var l Lesson
		if err := decodeStrict(f, &l); err != nil {
			return nil, err
		}
		l.File = f
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out, nil
}

// LoadQuestions reads every data/questions/*.json (each file is an array).
func LoadQuestions(dir string) ([]Question, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Question
	for _, f := range files {
		var qs []Question
		if err := decodeStrict(f, &qs); err != nil {
			return nil, err
		}
		out = append(out, qs...)
	}
	return out, nil
}

// Term is one glossary entry (data/glossary.json is an array of these).
type Term struct {
	ID           string   `json:"id"`
	Topic        string   `json:"topic"`
	Source       Source   `json:"source"`
	NeedsReview  bool     `json:"needs_review"`
	Term         string   `json:"term"`
	Native       string   `json:"native"`
	Aliases      []string `json:"aliases"`
	Definition   string   `json:"definition"`
	ExampleTiles string   `json:"example_tiles"`
	SeeAlso      []string `json:"see_also"`
}

// LoadGlossary reads data/glossary.json with strict decoding.
func LoadGlossary(path string) ([]Term, error) {
	var ts []Term
	if err := decodeStrict(path, &ts); err != nil {
		return nil, err
	}
	return ts, nil
}
