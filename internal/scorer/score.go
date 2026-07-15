package scorer

import (
	"sort"

	"glove/internal/store"
	"glove/internal/word2vec"
)

type Result struct {
	Group        store.Group
	Keyword      float64
	Centroid     float64
	Combined     float64
	MatchedWords []string
	Fired        bool
}

// ScoreDoc scores a document against every group and flags those whose combined
// score crosses the group's threshold. alpha weights keyword vs centroid in [0,1].
//
// Keyword score: the fraction of the document's TF·IDF weight that comes from
// tokens belonging to the group (∈ [0,1]).
// Centroid score: cosine similarity of the IDF-weighted document centroid to
// the mean of the group's member vectors, clipped to [0,1].
func ScoreDoc(m *word2vec.Model, idf *IDF, groups []store.Group, doc string, alpha float64) []Result {
	tokens := word2vec.Tokenize(doc)

	tf := make(map[string]int, len(tokens))
	for _, t := range tokens {
		tf[t]++
	}

	docWeights := make(map[string]float64, len(tf))
	var totalWeight float64
	for w, c := range tf {
		dw := float64(c) * idf.Get(w)
		if dw == 0 {
			continue
		}
		docWeights[w] = dw
		totalWeight += dw
	}

	docCentroid, hasDoc := DocCentroid(m, idf, tokens)

	out := make([]Result, len(groups))
	for i, g := range groups {
		r := Result{Group: g}

		groupSet := make(map[string]struct{}, len(g.Words))
		for _, w := range g.Words {
			groupSet[w] = struct{}{}
		}

		var matched []string
		var hit float64
		for w := range groupSet {
			if dw, ok := docWeights[w]; ok {
				matched = append(matched, w)
				hit += dw
			}
		}
		sort.Strings(matched)
		r.MatchedWords = matched

		if totalWeight > 0 {
			r.Keyword = clamp(hit / totalWeight)
		}

		if hasDoc {
			if gc, ok := GroupCentroid(m, g.Words); ok {
				sim := Cosine(docCentroid, gc)
				if sim < 0 {
					sim = 0
				}
				r.Centroid = sim
			}
		}

		r.Combined = clamp(alpha*r.Keyword + (1-alpha)*r.Centroid)
		r.Fired = r.Combined >= g.Threshold
		out[i] = r
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Combined > out[j].Combined
	})
	return out
}

func clamp(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
