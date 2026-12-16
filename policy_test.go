package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestLabPolicy(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(503)
		case 3:
			fmt.Fprint(w, "{}")
		case 4:
			fmt.Fprint(w, "bad")
		case 5:
			http.Redirect(w, r, "/other", 302)
		default:
			fmt.Fprintf(w, `{"target":"private","privateUpstreamUrl":"http://%s","privateModelId":"p3-local","fallbackModelId":"p3-company","allowLocalFallback":%t}`, r.Host, calls.Load() > 5)
		}
	}))
	defer s.Close()
	if !waitPolicy(s.URL, time.Second, time.Millisecond) || calls.Load() != 2 {
		t.Fatal("startup")
	}
	hc := s.Client()
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	for _, want := range []string{"MISSING_TARGET", "JSON", "HTTP_302", "MISMATCH_FALLBACK_FLAG"} {
		if code, retry := policyAttempt(context.Background(), hc, s.URL); code != want || retry {
			t.Fatal(code, retry)
		}
	}
}
