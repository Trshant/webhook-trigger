package scorer

import (
	"math"

	"glove/internal/word2vec"
)

// GroupCentroid returns the L2-normalized mean of the in-vocab member vectors.
// Returns ok=false if no member words are in the vocabulary.
func GroupCentroid(m *word2vec.Model, words []string) ([]float32, bool) {
	dim := m.VectorSize()
	sum := make([]float64, dim)
	var n int
	for _, w := range words {
		idx, ok := m.Vocab.Index[w]
		if !ok {
			continue
		}
		vec := m.SynIn[idx]
		norm := vectorNorm(vec)
		if norm == 0 {
			continue
		}
		for i, v := range vec {
			sum[i] += float64(v) / norm
		}
		n++
	}
	if n == 0 {
		return nil, false
	}
	return normalize(sum), true
}

// DocCentroid returns the L2-normalized IDF-weighted mean of in-vocab token
// vectors. Returns ok=false if no tokens contribute.
func DocCentroid(m *word2vec.Model, idf *IDF, tokens []string) ([]float32, bool) {
	dim := m.VectorSize()
	sum := make([]float64, dim)
	var totalWeight float64
	for _, t := range tokens {
		idx, ok := m.Vocab.Index[t]
		if !ok {
			continue
		}
		w := idf.Get(t)
		if w == 0 {
			continue
		}
		vec := m.SynIn[idx]
		norm := vectorNorm(vec)
		if norm == 0 {
			continue
		}
		for i, v := range vec {
			sum[i] += w * float64(v) / norm
		}
		totalWeight += w
	}
	if totalWeight == 0 {
		return nil, false
	}
	return normalize(sum), true
}

// Cosine returns the cosine similarity of two equal-length vectors.
func Cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func vectorNorm(v []float32) float64 {
	var s float64
	for _, x := range v {
		s += float64(x) * float64(x)
	}
	return math.Sqrt(s)
}

func normalize(sum []float64) []float32 {
	var s float64
	for _, x := range sum {
		s += x * x
	}
	s = math.Sqrt(s)
	out := make([]float32, len(sum))
	if s == 0 {
		return out
	}
	for i, x := range sum {
		out[i] = float32(x / s)
	}
	return out
}
