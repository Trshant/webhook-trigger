package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"glove/internal/handlers"
	"glove/internal/scorer"
	"glove/internal/store"
	"glove/internal/webhook"
	"glove/internal/word2vec"
)

func main() {
	port := flag.String("port", envOr("PORT", "8001"), "HTTP port")
	modelDir := flag.String("model", envOr("MODEL_DIR", "./model"), "directory containing model.bin (or vectors.txt + vocab_freq.json)")
	dbPath := flag.String("db", envOr("DB_PATH", "./groups.db"), "SQLite database path")
	templatesDir := flag.String("templates", "./templates", "templates directory")
	alpha := flag.Float64("alpha", 0.5, "weight of keyword score vs centroid (0=pure centroid, 1=pure keyword)")
	workers := flag.Int("workers", 8, "webhook worker pool size")
	queueSize := flag.Int("queue", 256, "webhook queue size")
	flag.Parse()

	model := loadModel(*modelDir)
	log.Printf("loaded model: vocab=%d dim=%d", model.VocabSize(), model.VectorSize())

	idf := scorer.BuildIDF(model)

	s, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("opening store: %v", err)
	}
	defer s.Close()

	dispatcher := webhook.New(*workers, *queueSize)

	tmpl, err := template.ParseGlob(filepath.Join(*templatesDir, "*.html"))
	if err != nil {
		log.Fatalf("parsing templates: %v", err)
	}

	router := handlers.NewRouter(model, idf, s, dispatcher, tmpl, *alpha, envOr("GLOVE_API", "https://glove-similarity-service-453262152384.europe-north1.run.app"))

	addr := ":" + *port
	log.Printf("listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}

// loadModel loads a model from vectors.txt + vocab_freq.json (text format only).
// model.bin format is no longer supported - use vectors.txt + vocab_freq.json.
func loadModel(dir string) *word2vec.Model {
	vectors := filepath.Join(dir, "vectors.txt")
	freq := filepath.Join(dir, "vocab_freq.json")
	
	if _, err := os.Stat(vectors); os.IsNotExist(err) {
		log.Fatalf("No vectors file found at %s", vectors)
	}
	
	m, err := word2vec.LoadWord2VecTextWithFreq(vectors, freq)
	if err != nil {
		log.Fatalf("loading model from %s: %v", vectors, err)
	}
	return m
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
