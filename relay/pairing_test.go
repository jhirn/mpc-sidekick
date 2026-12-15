package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPairingWithACodeShownOnTheMPC(t *testing.T) {
	dir := t.TempDir()
	r := NewRelay(dir)
	inner := http.NewServeMux()
	inner.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "page") })
	inner.HandleFunc("/state", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "data") })
	keepDir := t.TempDir()
	h := r.withPairing(inner, filepath.Join(keepDir, "pairs.json"), filepath.Join(dir, "pairs.json"))
	// httptest's client comes from 127.0.0.1, which counts as the MPC: pretend to be the iPad.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("X-Test-Remote") != "" {
			req.RemoteAddr = req.Header.Get("X-Test-Remote")
		}
		h.ServeHTTP(w, req)
	}))
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	ipad := &http.Client{Jar: jar, Transport: remote{"192.168.1.40:5000"}}
	stranger := &http.Client{Transport: remote{"192.168.1.66:5000"}}
	get := func(c *http.Client, path string) int {
		res, err := c.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	post := func(c *http.Client, path string, v url.Values) int {
		res, err := c.PostForm(srv.URL+path, v)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	code := func() string {
		b, _ := os.ReadFile(filepath.Join(dir, "cmd"))
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		var a, bb, c int
		for i := len(lines) - 1; i >= 0; i-- {
			var seq int64
			if n, _ := fmtSscanf(lines[i], "%d pair %d %d %d", &seq, &a, &bb, &c); n == 4 {
				break
			}
		}
		return pad6(a<<16 | bb<<8 | c)
	}

	// Never (the default): open to everyone; no codes.
	if get(stranger, "/state") != 200 {
		t.Fatal("pairing off by default: anyone can use the page")
	}
	if post(ipad, "/pair/start", nil) != 409 {
		t.Fatal("no codes while pairing is off")
	}
	if post(ipad, "/pair/mode", url.Values{"mode": {"sometimes"}}) != 400 {
		t.Fatal("unknown modes are refused")
	}
	// Turning it on pairs the browser that did it; everyone else is out.
	if post(ipad, "/pair/mode", url.Values{"mode": {"device"}, "label": {"iPad"}}) != 200 {
		t.Fatal("turn on")
	}
	if get(ipad, "/state") != 200 || get(stranger, "/state") != 403 || get(stranger, "/") != 200 {
		t.Fatal("on: the iPad stays in, the stranger gets the page but no data")
	}
	if get(http.DefaultClient, "/state") != 200 {
		t.Fatal("from the MPC itself (an SSH tunnel) no pairing is needed")
	}
	if post(stranger, "/pair/mode", url.Values{"mode": {"never"}}) != 403 {
		t.Fatal("only a paired device changes the mode")
	}
	// A second device pairs with the code from the MPC.
	jar2, _ := cookiejar.New(nil)
	phone := &http.Client{Jar: jar2, Transport: remote{"192.168.1.41:5000"}}
	if post(phone, "/pair/start", nil) != 200 {
		t.Fatal("start")
	}
	if post(phone, "/pair/finish", url.Values{"code": {"000000x"}}) != 403 {
		t.Fatal("a wrong code is refused")
	}
	if post(phone, "/pair/finish", url.Values{"code": {code()}, "label": {"Phone"}}) != 200 || get(phone, "/state") != 200 {
		t.Fatal("the code from the MPC pairs")
	}
	if cmd, _ := os.ReadFile(filepath.Join(dir, "cmd")); !strings.Contains(string(cmd), " pairdone\n") {
		t.Fatal("the popup is closed after pairing")
	}
	if post(stranger, "/pair/finish", url.Values{"code": {code()}}) != 410 {
		t.Fatal("a used code doesn't pair another device")
	}
	// Every reboot: everyone is unpaired, the one switching too, and pairs again (kept in tmpfs).
	if post(ipad, "/pair/mode", url.Values{"mode": {"reboot"}}) != 200 || get(ipad, "/state") != 403 || get(phone, "/state") != 403 {
		t.Fatal("switching to every reboot unpairs everyone")
	}
	post(ipad, "/pair/start", nil)
	if post(ipad, "/pair/finish", url.Values{"code": {code()}}) != 200 {
		t.Fatal("pair again")
	}
	if _, err := os.Stat(filepath.Join(dir, "pairs.json")); err != nil {
		t.Fatal("kept in the tmpfs folder")
	}
	if _, err := os.Stat(filepath.Join(keepDir, "pairs.json")); err == nil {
		t.Fatal("not in the addin folder")
	}
	// Back to once per device: the devices paired now stay paired.
	if post(ipad, "/pair/mode", url.Values{"mode": {"device"}}) != 200 || get(ipad, "/state") != 200 {
		t.Fatal("switching to once per device keeps the current pairings")
	}
	if _, err := os.Stat(filepath.Join(keepDir, "pairs.json")); err != nil {
		t.Fatal("moved to the addin folder")
	}
	if post(ipad, "/pair/forget", nil) != 200 || get(ipad, "/state") != 403 {
		t.Fatal("unpairing")
	}
	// Never again: pairing off, every pairing forgotten, open to everyone.
	if post(phone, "/pair/mode", url.Values{"mode": {"never"}}) != 403 {
		t.Fatal("the phone was unpaired by the switch to every reboot")
	}
	if post(http.DefaultClient, "/pair/mode", url.Values{"mode": {"never"}}) != 200 || get(stranger, "/state") != 200 {
		t.Fatal("never: open again")
	}
	if _, err := os.Stat(filepath.Join(keepDir, "pairs.json")); err == nil {
		t.Fatal("never forgets every pairing")
	}
}

// remote makes requests look like they come from addr (the test server reads X-Test-Remote).
type remote struct{ addr string }

func (r remote) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("X-Test-Remote", r.addr)
	return http.DefaultTransport.RoundTrip(req)
}

func fmtSscanf(s, f string, a ...any) (int, error) { return fmt.Sscanf(s, f, a...) }
func pad6(n int) string                            { return fmt.Sprintf("%06d", n) }

// Through MPC Gateway a device pairs like any other, and its cookie is Secure and kept to
// /sidekick/; an SSH tunnel (the MPC itself, no proxy headers) still needs no pairing.
func TestPairingAppliesThroughTheGateway(t *testing.T) {
	dir, keepDir := t.TempDir(), t.TempDir()
	r := NewRelay(dir)
	inner := http.NewServeMux()
	inner.HandleFunc("/state", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "data") })
	h := withWebPath(r.withPairing(inner, filepath.Join(keepDir, "pairs.json"), filepath.Join(dir, "pairs.json")))
	os.WriteFile(filepath.Join(keepDir, "pairing-mode"), []byte("device\n"), 0o600)

	viaGateway := func(method, path, body string) *http.Request {
		req := httptest.NewRequest(method, "http://127.0.0.1:6740"+path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:40000"
		req.Header.Set("X-Forwarded-For", "192.168.1.40")
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-MPC-Gateway-User", "mpc")
		if body != "" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		return req
	}
	if rec := serve(h, viaGateway("GET", "/sidekick/state", "")); rec.Code != http.StatusForbidden || rec.Header().Get("X-Sidekick-Pairing") != "required" {
		t.Fatalf("unpaired through the gateway: %d", rec.Code)
	}
	tunnel := httptest.NewRequest("GET", "http://localhost:6740/state", nil)
	tunnel.RemoteAddr = "127.0.0.1:40001"
	if rec := serve(h, tunnel); rec.Code != 200 {
		t.Fatalf("SSH tunnel: %d", rec.Code)
	}

	serve(h, viaGateway("POST", "/sidekick/pair/start", ""))
	b, _ := os.ReadFile(filepath.Join(dir, "cmd"))
	var seq int64
	var a, bb, c int
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		fmtSscanf(line, "%d pair %d %d %d", &seq, &a, &bb, &c)
	}
	rec := serve(h, viaGateway("POST", "/sidekick/pair/finish", fmt.Sprintf("code=%06d&label=iPad", a<<16|bb<<8|c)))
	if rec.Code != 200 {
		t.Fatalf("pairing through the gateway: %d %s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || cookies[0].Path != "/sidekick/" || !cookies[0].HttpOnly {
		t.Fatalf("cookie through the gateway: %+v", cookies)
	}
	paired := viaGateway("GET", "/sidekick/state", "")
	paired.AddCookie(cookies[0])
	if rec := serve(h, paired); rec.Code != 200 {
		t.Fatalf("paired through the gateway: %d", rec.Code)
	}
}
