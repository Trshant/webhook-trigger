package handlers

import (
	"net/http"
	"time"

	"glove/internal/scorer"
	"glove/internal/webhook"
)

type scoreResultsData struct {
	Doc     string
	Results []scorer.Result
}

func (h *handler) scoreForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, "score_form.html", nil)
}

func (h *handler) score(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	doc := r.FormValue("document")

	groups, err := h.store.ListGroups(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	results := scorer.ScoreDoc(h.model, h.idf, groups, doc, h.alpha)

	now := time.Now().UTC()
	excerpt := doc
	if len(excerpt) > 280 {
		excerpt = excerpt[:280]
	}
	for _, res := range results {
		if !res.Fired {
			continue
		}
		h.dispatcher.Fire(res.Group.WebhookURL, webhook.Payload{
			GroupID:       res.Group.ID,
			GroupName:     res.Group.Name,
			Score:         res.Combined,
			KeywordScore:  res.Keyword,
			CentroidScore: res.Centroid,
			Threshold:     res.Group.Threshold,
			MatchedWords:  res.MatchedWords,
			DocExcerpt:    excerpt,
			FiredAt:       now,
		})
	}

	h.render(w, "score_results.html", scoreResultsData{Doc: doc, Results: results})
}
