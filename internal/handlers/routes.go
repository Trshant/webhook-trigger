package handlers

import (
	"html/template"
	"net/http"

	"glove/internal/scorer"
	"glove/internal/store"
	"glove/internal/webhook"
	"glove/internal/word2vec"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type handler struct {
	model      *word2vec.Model
	idf        *scorer.IDF
	store      *store.Store
	dispatcher *webhook.Dispatcher
	tmpl       *template.Template
	alpha      float64
	gloveAPI   string
}

func NewRouter(
	model *word2vec.Model,
	idf *scorer.IDF,
	s *store.Store,
	d *webhook.Dispatcher,
	tmpl *template.Template,
	alpha float64,
	gloveAPI string,
) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	h := &handler{
		model:      model,
		idf:        idf,
		store:      s,
		dispatcher: d,
		tmpl:       tmpl,
		alpha:      alpha,
		gloveAPI:   gloveAPI,
	}

	r.Get("/", h.index)

	r.Get("/groups", h.groupsList)
	r.Get("/groups/new", h.groupForm)
	r.Post("/groups/suggest", h.groupSuggest)
	r.Post("/groups/import", h.groupImport)
	r.Post("/groups", h.groupCreate)
	r.Get("/groups/{id}/edit", h.groupEditForm)
	r.Put("/groups/{id}", h.groupUpdate)
	r.Delete("/groups/{id}", h.groupDelete)

	r.Get("/score", h.scoreForm)
	r.Post("/score", h.score)

	return r
}

func (h *handler) render(w http.ResponseWriter, name string, data any) {
	if err := h.tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "template: "+err.Error(), http.StatusInternalServerError)
	}
}
