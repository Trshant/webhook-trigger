package scorer

import (
	"math"

	"glove/internal/word2vec"
)

type IDF struct {
	Table map[string]float64
}

// BuildIDF derives a smoothed unigram IDF table from the model's vocabulary
// frequencies, normalized so every value lies in (0, 1].
func BuildIDF(m *word2vec.Model) *IDF {
	var total int64
	for _, c := range m.Vocab.Frequency {
		total += int64(c)
	}
	if total == 0 {
		return &IDF{Table: map[string]float64{}}
	}
	maxIDF := math.Log(1.0 + float64(total)) // smallest possible freq=1 gives the max
	table := make(map[string]float64, len(m.Vocab.Frequency))
	for w, c := range m.Vocab.Frequency {
		if c <= 0 {
			continue
		}
		table[w] = math.Log(1.0+float64(total)/float64(c)) / maxIDF
	}
	return &IDF{Table: table}
}

func (i *IDF) Get(word string) float64 {
	return i.Table[word]
}
