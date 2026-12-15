package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A fake /data/mpc-addins with sidekick/ and, if gateway, gateway/ (port 8443 when set).
func newTestSecurity(t *testing.T, gateway bool, port string) *security {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "sidekick"), 0o755)
	if gateway {
		gw := filepath.Join(root, "gateway")
		os.MkdirAll(gw, 0o755)
		os.WriteFile(filepath.Join(gw, "addin.manifest"), []byte("ADDIN_ID=gateway\n"), 0o644)
		if port != "" {
			os.WriteFile(filepath.Join(gw, "mpc_gateway_addin.conf"), []byte("bind=0.0.0.0\nport="+port+"\n"), 0o644)
		}
	}
	return newSecurity(filepath.Join(root, "sidekick"))
}

func secRequest(method, url, remote string, gateway bool) *http.Request {
	req := httptest.NewRequest(method, url, strings.NewReader("on=1"))
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.RemoteAddr = remote
	if gateway {
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-MPC-Gateway-User", "mpc")
	}
	return req
}

func serve(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHTTPSOnlyTurnsOnOnlyThroughTheGateway(t *testing.T) {
	s := newTestSecurity(t, true, "")
	h := s.routes(http.NotFoundHandler())
	if rec := serve(h, secRequest("POST", "http://192.168.1.196:6740/security/https-only", "192.168.1.20:5000", false)); rec.Code != http.StatusConflict {
		t.Fatalf("from the network: %d", rec.Code)
	}
	if rec := serve(h, secRequest("POST", "http://127.0.0.1:6740/security/https-only", "127.0.0.1:5000", false)); rec.Code != http.StatusConflict {
		t.Fatalf("SSH tunnel, plain HTTP: %d", rec.Code)
	}
	if rec := serve(h, secRequest("POST", "http://127.0.0.1:6740/security/https-only", "192.168.1.20:5000", true)); rec.Code != http.StatusConflict {
		t.Fatalf("forged gateway headers from the network: %d", rec.Code)
	}
	if s.httpsOnly() {
		t.Fatal("on after refusals")
	}
	if rec := serve(h, secRequest("POST", "http://127.0.0.1:6740/security/https-only", "127.0.0.1:5000", true)); rec.Code != 200 {
		t.Fatalf("through the gateway: %d %s", rec.Code, rec.Body)
	}
	if !s.httpsOnly() {
		t.Fatal("not on")
	}
	off := secRequest("POST", "http://127.0.0.1:6740/security/https-only", "127.0.0.1:5000", false)
	off.Body = http.NoBody
	off.Form = map[string][]string{"on": {"0"}}
	if rec := serve(h, off); rec.Code != 200 || s.httpsOnly() {
		t.Fatalf("turning off: %d, still on %t", rec.Code, s.httpsOnly())
	}
}

func TestHTTPSOnlyGate(t *testing.T) {
	s := newTestSecurity(t, true, "")
	os.WriteFile(s.file, []byte("1\n"), 0o600)
	h := s.gate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }))

	rec := serve(h, secRequest("GET", "http://192.168.1.196:6740/?theme=black", "192.168.1.20:5000", false))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://192.168.1.196/sidekick/?theme=black" {
		t.Fatalf("page from the network: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = serve(h, secRequest("GET", "http://mpc-live-iii.local:6740/state", "192.168.1.20:5000", false))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://mpc-live-iii.local/sidekick/state" {
		t.Fatalf("by name: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := serve(h, secRequest("POST", "http://192.168.1.196:6740/cmd", "192.168.1.20:5000", false)); rec.Code != http.StatusForbidden {
		t.Fatalf("command from the network: %d", rec.Code)
	}
	if rec := serve(h, secRequest("GET", "http://127.0.0.1:6740/state", "127.0.0.1:5000", true)); rec.Body.String() != "ok" {
		t.Fatalf("through the gateway: %d", rec.Code)
	}
	if rec := serve(h, secRequest("GET", "http://localhost:6740/state", "[::1]:5000", false)); rec.Body.String() != "ok" {
		t.Fatalf("SSH tunnel: %d", rec.Code)
	}
}

func TestHTTPSOnlyUsesTheGatewaysPort(t *testing.T) {
	s := newTestSecurity(t, true, "8443")
	os.WriteFile(s.file, []byte("1\n"), 0o600)
	rec := serve(s.gate(http.NotFoundHandler()), secRequest("GET", "http://192.168.1.196:6740/", "192.168.1.20:5000", false))
	if got := rec.Header().Get("Location"); got != "https://192.168.1.196:8443/sidekick/" {
		t.Fatalf("location %q", got)
	}
}

func TestHTTPSOnlyStandsAsideWithoutTheGateway(t *testing.T) {
	s := newTestSecurity(t, false, "")
	os.WriteFile(s.file, []byte("1\n"), 0o600)
	h := s.gate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }))
	if rec := serve(h, secRequest("GET", "http://192.168.1.196:6740/", "192.168.1.20:5000", false)); rec.Body.String() != "ok" {
		t.Fatalf("gateway gone, still gated: %d", rec.Code)
	}
}
