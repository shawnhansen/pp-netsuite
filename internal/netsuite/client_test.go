package netsuite

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/shawnhansen/pp-netsuite/internal/config"
)

func testClient(url string) *Client {
	return New(config.Config{
		RESTBaseURL:    url,
		AccountID:      "acct",
		ConsumerKey:    "ck",
		ConsumerSecret: "cs",
		TokenID:        "tid",
		TokenSecret:    "ts",
	}, "test")
}

func TestQueryRetriesThenSucceeds(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"title":"throttled"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"items":[{"id":"1"}],"hasMore":false}`))
	}))
	defer srv.Close()

	rows, _, err := testClient(srv.URL).Query(context.Background(), "SELECT id FROM transaction", QueryOptions{Limit: 1})
	if err != nil {
		t.Fatalf("expected success after retry, got %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Fatalf("expected 2 calls (1 retry), got %d", got)
	}
}

func TestQueryDoesNotRetryClientError(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"o:errorDetails":[{"detail":"bad query"}]}`))
	}))
	defer srv.Close()

	_, _, err := testClient(srv.URL).Query(context.Background(), "SELECT id FROM transaction", QueryOptions{Limit: 1})
	var apiErr APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 {
		t.Fatalf("expected APIError 400, got %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("expected 1 call (no retry on 400), got %d", got)
	}
}
