package polylingo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClient_Translate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/translate" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer k" {
			t.Fatalf("missing auth")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"translations": map[string]string{"es": "Hola"},
			"usage": map[string]any{
				"total_tokens": 3, "input_tokens": 1, "output_tokens": 2,
			},
		})
	}))
	defer srv.Close()

	c, err := New(Options{APIKey: "k", BaseURL: srv.URL, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	r, err := c.Translate(ctx, TranslateParams{Content: "# Hi", Targets: []string{"es"}, Format: "markdown"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Translations["es"] != "Hola" {
		t.Fatalf("got %q", r.Translations["es"])
	}
	if r.Usage.TotalTokens != 3 {
		t.Fatalf("usage")
	}
}

func TestClient_AuthError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized", "message": "bad"})
	}))
	defer srv.Close()

	c, _ := New(Options{APIKey: "k", BaseURL: srv.URL})
	_, err := c.Health(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	var ae *AuthError
	if !errors.As(err, &ae) {
		t.Fatalf("want AuthError, got %T", err)
	}
	if ae.Code != "unauthorized" {
		t.Fatal(ae.Code)
	}
}

func TestClient_RateLimitError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "rate", "message": "slow", "retry_after": 42})
	}))
	defer srv.Close()

	c, _ := New(Options{APIKey: "k", BaseURL: srv.URL})
	_, err := c.Usage(context.Background())
	var re *RateLimitError
	if !errors.As(err, &re) {
		t.Fatalf("want RateLimitError, got %v", err)
	}
	if re.RetryAfter == nil || *re.RetryAfter != 42 {
		t.Fatalf("retry_after")
	}
}

func TestJobs_Translate(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/jobs" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]string{"job_id": "j1", "status": "pending"})
		case r.URL.Path == "/jobs/j1" && r.Method == http.MethodGet:
			calls++
			if calls == 1 {
				pos := 2
				_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "j1", "status": "pending", "queue_position": pos})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"job_id":       "j1",
				"status":       "completed",
				"translations": map[string]string{"es": "Hola"},
				"usage":        map[string]any{"total_tokens": 1, "input_tokens": 1, "output_tokens": 0},
			})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c, _ := New(Options{APIKey: "k", BaseURL: srv.URL})
	var progress []*int
	done, err := c.Jobs.Translate(context.Background(), JobsTranslateParams{
		TranslateParams: TranslateParams{Content: "Hi", Targets: []string{"es"}},
		PollInterval:    1 * time.Millisecond,
		Timeout:         5 * time.Second,
		OnProgress: func(p *int) {
			progress = append(progress, p)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if done.Translations["es"] != "Hola" {
		t.Fatal(done.Translations)
	}
	if len(progress) != 1 || progress[0] == nil || *progress[0] != 2 {
		t.Fatalf("progress %v", progress)
	}
}

func TestJobs_Translate_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jobs" && r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]string{"job_id": "j1", "status": "pending"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"job_id": "j1", "status": "processing"})
	}))
	defer srv.Close()

	c, _ := New(Options{APIKey: "k", BaseURL: srv.URL})
	_, err := c.Jobs.Translate(context.Background(), JobsTranslateParams{
		TranslateParams: TranslateParams{Content: "x", Targets: []string{"es"}},
		PollInterval:    5 * time.Millisecond,
		Timeout:         20 * time.Millisecond,
	})
	var je *JobFailedError
	if !errors.As(err, &je) {
		t.Fatalf("want JobFailedError, got %v", err)
	}
	if je.Code != "timeout" {
		t.Fatal(je.Code)
	}
}
