package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"
)

type Payload struct {
	GroupID       int64     `json:"group_id"`
	GroupName     string    `json:"group_name"`
	Score         float64   `json:"score"`
	KeywordScore  float64   `json:"keyword_score"`
	CentroidScore float64   `json:"centroid_score"`
	Threshold     float64   `json:"threshold"`
	MatchedWords  []string  `json:"matched_words"`
	DocExcerpt    string    `json:"doc_excerpt"`
	FiredAt       time.Time `json:"fired_at"`
}

type job struct {
	url     string
	payload Payload
}

type Dispatcher struct {
	jobs   chan job
	client *http.Client
}

// New starts the worker pool. queueSize bounds in-flight backlog; when full,
// Fire drops the request and logs (preferable to blocking HTTP handlers).
func New(workers, queueSize int) *Dispatcher {
	if workers <= 0 {
		workers = 4
	}
	if queueSize <= 0 {
		queueSize = 64
	}
	d := &Dispatcher{
		jobs: make(chan job, queueSize),
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
	for i := 0; i < workers; i++ {
		go d.worker()
	}
	return d
}

// Fire enqueues a webhook delivery without blocking. Empty URLs are ignored.
func (d *Dispatcher) Fire(url string, p Payload) {
	if url == "" {
		return
	}
	select {
	case d.jobs <- job{url: url, payload: p}:
	default:
		log.Printf("webhook queue full, dropping fire for group %q -> %s", p.GroupName, url)
	}
}

func (d *Dispatcher) worker() {
	for j := range d.jobs {
		d.send(j)
	}
}

func (d *Dispatcher) send(j job) {
	body, err := json.Marshal(j.payload)
	if err != nil {
		log.Printf("webhook marshal failed (group %q): %v", j.payload.GroupName, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, j.url, bytes.NewReader(body))
	if err != nil {
		log.Printf("webhook request build failed (group %q -> %s): %v", j.payload.GroupName, j.url, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		log.Printf("webhook POST failed (group %q -> %s): %v", j.payload.GroupName, j.url, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		log.Printf("webhook non-2xx (group %q -> %s): %d %s", j.payload.GroupName, j.url, resp.StatusCode, string(snippet))
	}
}
