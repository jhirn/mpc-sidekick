package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebPathServesTheSameUnderTheGatewayPath(t *testing.T) {
	h := withWebPath(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, req.URL.Path+"?"+req.URL.RawQuery)
	}))
	for in, want := range map[string]string{
		"/":                    "/?",
		"/state":               "/state?",
		"/sidekick/":           "/?",
		"/sidekick/state":      "/state?",
		"/sidekick/pair/mode":  "/pair/mode?",
		"/sidekick/events?x=1": "/events?x=1",
		"/sidekickish":         "/sidekickish?",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:6740"+in, nil))
		if rec.Code != 200 || rec.Body.String() != want {
			t.Errorf("%s: %d %q, want %q", in, rec.Code, rec.Body.String(), want)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:6740/sidekick?a=b", nil))
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/sidekick/?a=b" {
		t.Errorf("/sidekick: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}
