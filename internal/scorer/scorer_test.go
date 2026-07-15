package scorer

import (
	"math"
	"testing"

	"glove/internal/store"
	"glove/internal/word2vec"
)

// stubModel builds a tiny model so scorer tests don't need real training.
func stubModel() *word2vec.Model {
	v := word2vec.NewVocab()
	words := []string{"good", "great", "bad", "terrible", "movie"}
	for _, w := range words {
		v.Index[w] = len(v.Words)
		v.Words = append(v.Words, w)
		v.Frequency[w] = 10
	}
	// Hand-set 3-dim vectors so positives cluster, negatives oppose.
	vecs := [][]float32{
		{1, 0, 0},   // good
		{0.9, 0.1, 0}, // great
		{-1, 0, 0},  // bad
		{-0.9, -0.1, 0}, // terrible
		{0, 1, 0},   // movie (neutral axis)
	}
	return &word2vec.Model{
		Vocab: v,
		SynIn: vecs,
	}
}

func TestIDFBoundedAndDecreasing(t *testing.T) {
	v := word2vec.NewVocab()
	v.Frequency = map[string]int{"rare": 1, "common": 1000}
	v.Words = []string{"rare", "common"}
	v.Index = map[string]int{"rare": 0, "common": 1}
	synIn := [][]float32{{0}}
	m := &word2vec.Model{Vocab: v, SynIn: synIn}

	idf := BuildIDF(m)
	if idf.Get("rare") <= idf.Get("common") {
		t.Errorf("rare idf %f should exceed common %f", idf.Get("rare"), idf.Get("common"))
	}
	for _, w := range []string{"rare", "common"} {
		x := idf.Get(w)
		if x <= 0 || x > 1.0001 {
			t.Errorf("idf(%s)=%f out of (0,1]", w, x)
		}
	}
}

func TestScoreDocPicksRightGroup(t *testing.T) {
	m := stubModel()
	idf := BuildIDF(m)

	groups := []store.Group{
		{ID: 1, Name: "pos", Words: []string{"good", "great"}, Threshold: 0.2},
		{ID: 2, Name: "neg", Words: []string{"bad", "terrible"}, Threshold: 0.2},
	}

	results := ScoreDoc(m, idf, groups, "this movie is good and great", 0.5)
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if results[0].Group.Name != "pos" {
		t.Errorf("expected pos group first, got %q (scores: %+v)", results[0].Group.Name, results)
	}
	if !results[0].Fired {
		t.Errorf("expected pos group to fire (score=%f, threshold=%f)", results[0].Combined, results[0].Group.Threshold)
	}
	if results[1].Fired {
		t.Errorf("expected neg group not to fire (score=%f)", results[1].Combined)
	}
}

func TestScoreDocEmptyDoc(t *testing.T) {
	m := stubModel()
	idf := BuildIDF(m)
	groups := []store.Group{{Name: "g", Words: []string{"good"}, Threshold: 0.5}}
	results := ScoreDoc(m, idf, groups, "", 0.5)
	if results[0].Combined != 0 || results[0].Fired {
		t.Errorf("empty doc must yield zero non-fired result, got %+v", results[0])
	}
}

func TestKeywordScoreBoundedZeroToOne(t *testing.T) {
	m := stubModel()
	idf := BuildIDF(m)
	groups := []store.Group{{Name: "g", Words: []string{"good"}, Threshold: 1.0}}
	// Document is entirely "good" repeated — keyword score should saturate near 1.0.
	results := ScoreDoc(m, idf, groups, "good good good good good", 1.0) // alpha=1 → pure keyword
	if math.Abs(results[0].Keyword-1.0) > 1e-9 {
		t.Errorf("want keyword=1.0 when group covers full doc, got %f", results[0].Keyword)
	}
}
