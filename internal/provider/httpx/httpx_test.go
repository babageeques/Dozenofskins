package httpx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/overtheskins/overtheskins/internal/skin"
)

func TestGetTreatsAuthFailuresAsUnavailable(t *testing.T) {
	codes := []int{400, 401, 403, 405}
	for _, code := range codes {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		c := New("test", 0, "")
		_, err := c.GetBytes(context.Background(), srv.URL, 1024)
		srv.Close()
		if !errors.Is(err, skin.ErrUnavailable) {
			t.Fatalf("status %d: got %v, want ErrUnavailable", code, err)
		}
	}
}

func TestGetTreatsMissingAsNotFound(t *testing.T) {
	for _, code := range []int{204, 404, 410} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
		}))
		c := New("test", 0, "")
		_, err := c.GetBytes(context.Background(), srv.URL, 1024)
		srv.Close()
		if !errors.Is(err, skin.ErrNotFound) {
			t.Fatalf("status %d: got %v, want ErrNotFound", code, err)
		}
	}
}
