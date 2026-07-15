package webhook

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestFireSendsPayload(t *testing.T) {
	var (
		mu   sync.Mutex
		got  Payload
		wg   sync.WaitGroup
	)
	wg.Add(1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer wg.Done()
		if r.Method != http.MethodPost {
			t.Errorf("want POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("want json content-type, got %q", ct)
		}
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		_ = json.Unmarshal(body, &got)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := New(2, 8)
	d.Fire(srv.URL, Payload{GroupID: 7, GroupName: "demo", Score: 0.9})

	waitOrTimeout(t, &wg, 2*time.Second)
	mu.Lock()
	defer mu.Unlock()
	if got.GroupID != 7 || got.GroupName != "demo" {
		t.Errorf("unexpected payload: %+v", got)
	}
}

func TestFireEmptyURLIsNoop(t *testing.T) {
	d := New(1, 4)
	d.Fire("", Payload{}) // should not panic
}

func TestFireSurvivesNon2xx(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer wg.Done()
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := New(1, 4)
	d.Fire(srv.URL, Payload{GroupName: "x"})
	waitOrTimeout(t, &wg, 2*time.Second)
	// success = no panic, logged silently
}

func waitOrTimeout(t *testing.T, wg *sync.WaitGroup, d time.Duration) {
	t.Helper()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatal("timed out waiting for webhook")
	}
}
