package alerting

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type fakeTransport struct {
	mu   sync.Mutex
	sent []string
}

func (f *fakeTransport) Send(ctx context.Context, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, subject)
	return nil
}

func TestCheckDispatchesOnFailureAndRecovery(t *testing.T) {
	ok := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ft := &fakeTransport{}
	c := NewChecker([]string{srv.URL}, time.Second, ft, nil)

	c.Check(context.Background())
	if len(ft.sent) != 1 || ft.sent[0] != "ALERT: health check failing" {
		t.Fatalf("expected 1 failure alert, got %v", ft.sent)
	}

	ok = true
	c.Check(context.Background())
	if len(ft.sent) != 2 || ft.sent[1] != "RECOVERED: health check ok" {
		t.Fatalf("expected 1 recovery alert, got %v", ft.sent)
	}

	c.Check(context.Background())
	if len(ft.sent) != 2 {
		t.Fatalf("expected steady state (no new alerts), got %v", ft.sent)
	}
}

// AC-2: nil transport (no credentials) must never panic or crash.
func TestNilTransportDegradesWithoutPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewChecker([]string{srv.URL}, time.Second, nil, nil)
	c.Check(context.Background())
}
