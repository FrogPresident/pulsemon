package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPProbe_Run_BasicAndMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello OK_WORD bye"))
	}))
	defer srv.Close()

	p := &HTTPProbe{}
	ctx := context.Background()

	out, err := p.Run(ctx, Target{
		URL:     srv.URL,
		Timeout: 2 * time.Second,
		Match:   "OK_WORD",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !out.OK || !out.Matched || out.Status != 200 {
		t.Fatalf("want OK & Matched & 200, got %+v", out)
	}
}

func TestHTTPProbe_Run_MatchFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("no keyword here"))
	}))
	defer srv.Close()

	p := &HTTPProbe{}
	ctx := context.Background()

	out, err := p.Run(ctx, Target{
		URL:     srv.URL,
		Timeout: 2 * time.Second,
		Match:   "OK_WORD",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if out.OK || out.Matched {
		t.Fatalf("want OK=false & Matched=false on content mismatch, got %+v", out)
	}
	if out.Status != http.StatusOK {
		t.Fatalf("want status 200 even when content mismatched, got %d", out.Status)
	}
}

func TestHTTPProbe_Run_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
	}))
	defer srv.Close()

	p := &HTTPProbe{}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	out, err := p.Run(ctx, Target{
		URL:     srv.URL,
		Timeout: 50 * time.Millisecond,
	})
	if err == nil {
		t.Fatalf("expect timeout error, got nil")
	}
	if out.OK {
		t.Fatalf("expect OK=false on timeout, got %+v", out)
	}
	if out.Error == "" {
		t.Fatalf("expect error message, got empty")
	}
}
