package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"glove/internal/store"
	"glove/internal/word2vec"

	"github.com/go-chi/chi/v5"
)

const defaultThreshold = 0.35

// parseWordList splits free-text input (commas, whitespace, newlines) into a
// deduplicated list of tokens using the same tokenizer the scorer applies to
// documents — guarantees imported words can actually match at scoring time.
func parseWordList(text string) []string {
	tokens := word2vec.Tokenize(text)
	seen := make(map[string]struct{}, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}

// gloveSimilarResponse is the raw JSON payload returned by the remote API.
type gloveSimilarResponse struct {
	Target    []string `json:"target"`
	NotFound  []string `json:"not_found"`
	Similar   []gloveWord `json:"similar"`
}

type gloveWord struct {
	Word     string  `json:"word"`
	Distance float64 `json:"distance"`
}

// fetchSimilarWords calls the remote Glove API and maps L2 distance to a 0–1 score.
func (h *handler) fetchSimilarWords(ctx context.Context, seed string, limit int) ([]suggestion, error) {
	tokens := word2vec.Tokenize(seed)
	if len(tokens) == 0 {
		return nil, nil
	}

	body, err := json.Marshal(map[string]interface{}{"words": tokens, "limit": limit})
	if err != nil {
		return nil, err
	}

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(h.gloveAPI+"/similarity", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(b))
	}

	var gql gloveSimilarResponse
	if err := json.NewDecoder(resp.Body).Decode(&gql); err != nil {
		return nil, fmt.Errorf("json decode: %w", err)
	}

	// Return a clear error if the user's seed is completely unknown.
	if len(gql.NotFound) == len(tokens) {
		return nil, fmt.Errorf("none of the seed words are in the model vocabulary: %s", strings.Join(gql.NotFound, ", "))
	}

	out := make([]suggestion, 0, len(gql.Similar))
	for i, w := range gql.Similar {
		// Map L2 distance to cosine-similarity space (0~1). Distance 0 → 1.0, distance ∞ → 0.0.
		score := 1.0 / (1.0 + w.Distance)
		out = append(out, suggestion{
			Index: i,
			Word:  w.Word,
			Score: score,
		})
	}
	return out, nil
}

func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	h.render(w, "index.html", nil)
}

type groupsListData struct {
	Groups []store.Group
}

func (h *handler) groupsList(w http.ResponseWriter, r *http.Request) {
	groups, err := h.store.ListGroups(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.render(w, "groups_list.html", groupsListData{Groups: groups})
}

func (h *handler) groupForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, "group_form.html", nil)
}

type suggestData struct {
	Seed       string
	Suggestions []suggestion
	Threshold  float64
}

type suggestion struct {
	Index int
	Word  string
	Score float64
}

type suggestErr struct {
	Message string
}

func (h *handler) groupSuggest(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	seed := strings.TrimSpace(strings.ToLower(r.FormValue("seed")))
	if seed == "" {
		h.render(w, "suggest_error.html", suggestErr{Message: "Seed term is required."})
		return
	}

	tokens := word2vec.Tokenize(seed)
	if len(tokens) == 0 {
		h.render(w, "suggest_error.html", suggestErr{Message: "Seed contains no recognizable words."})
		return
	}

	// Fetch suggestions from the remote GloVe API.
	similar, err := h.fetchSimilarWords(r.Context(), seed, 20)
	if err != nil {
		log.Printf("api suggest: %v", err)
		h.render(w, "suggest_error.html", suggestErr{Message: err.Error()})
		return
	}
	if len(similar) == 0 {
		h.render(w, "suggest_error.html", suggestErr{Message: "The API returned no suggestions for this seed."})
		return
	}

	data := suggestData{
		Seed:      seed,
		Threshold: defaultThreshold,
	}
	data.Suggestions = append(data.Suggestions, similar...)

	// Always include the seed tokens themselves as pre-checked options at the top.
	preexisting := map[string]bool{}
	for _, s := range data.Suggestions {
		preexisting[s.Word] = true
	}
	for i, t := range tokens {
		if !preexisting[t] {
			data.Suggestions = append([]suggestion{{Index: -1 - i, Word: t, Score: 1.0}}, data.Suggestions...)
		}
	}

	h.render(w, "suggest_words.html", data)
}

func (h *handler) groupImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	words := parseWordList(r.FormValue("words"))
	if len(words) == 0 {
		h.render(w, "suggest_error.html", suggestErr{Message: "No words found in the imported text."})
		return
	}

	data := suggestData{
		Seed:      "(imported)",
		Threshold: defaultThreshold,
	}
	for i, w := range words {
		data.Suggestions = append(data.Suggestions, suggestion{
			Index: i,
			Word:  w,
			Score: 1.0,
		})
	}
	h.render(w, "suggest_words.html", data)
}

func (h *handler) groupCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	webhookURL := strings.TrimSpace(r.FormValue("webhook_url"))
	threshold, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("threshold")), 64)
	if err != nil || threshold < 0 || threshold > 1 {
		threshold = defaultThreshold
	}
	words := r.Form["words[]"]
	if len(words) == 0 {
		http.Error(w, "select at least one word", http.StatusBadRequest)
		return
	}

	_, err = h.store.CreateGroup(r.Context(), store.Group{
		Name:       name,
		WebhookURL: webhookURL,
		Threshold:  threshold,
		Words:      words,
	})
	if err != nil {
		log.Printf("create group: %v", err)
		http.Error(w, "create failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Redirect", "/groups")
	w.WriteHeader(http.StatusOK)
}

type groupEditData struct {
	Group store.Group
}

func (h *handler) groupEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	g, err := h.store.GetGroup(r.Context(), id)
	if err == store.ErrNotFound {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.render(w, "group_edit.html", groupEditData{Group: g})
}

func (h *handler) groupUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	webhookURL := strings.TrimSpace(r.FormValue("webhook_url"))
	threshold, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("threshold")), 64)
	if err != nil || threshold < 0 || threshold > 1 {
		threshold = defaultThreshold
	}

	// Kept words = checkbox-selected; added words = parsed from a free-text field.
	merged := append([]string{}, r.Form["words[]"]...)
	for _, w := range parseWordList(r.FormValue("add_words")) {
		merged = append(merged, w)
	}
	if len(merged) == 0 {
		http.Error(w, "at least one word required", http.StatusBadRequest)
		return
	}

	err = h.store.UpdateGroup(r.Context(), store.Group{
		ID: id, Name: name, WebhookURL: webhookURL, Threshold: threshold, Words: merged,
	})
	if err == store.ErrNotFound {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("update group %d: %v", id, err)
		http.Error(w, "update failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("HX-Redirect", "/groups")
	w.WriteHeader(http.StatusOK)
}

func (h *handler) groupDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteGroup(r.Context(), id); err != nil && err != store.ErrNotFound {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK) // empty body; HTMX swaps the row out
}
