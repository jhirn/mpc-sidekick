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

	if get(stranger, "/state") != 401 || get(stranger, "/") != 200 {
		t.Fatal("unpaired: the page loads, the data doesn't")
	}
	if get(http.DefaultClient, "/state") != 200 {
		t.Fatal("from the MPC itself (an SSH tunnel) no pairing is needed")
	}
	if post(ipad, "/pair/start", nil) != 200 {
		t.Fatal("start")
	}
	if post(ipad, "/pair/finish", url.Values{"code": {"000000x"}}) != 401 {
		t.Fatal("a wrong code is refused")
	}
	if post(ipad, "/pair/finish", url.Values{"code": {code()}, "label": {"iPad"}}) != 200 {
		t.Fatal("the code from the MPC pairs")
	}
	if cmd, _ := os.ReadFile(filepath.Join(dir, "cmd")); !strings.Contains(string(cmd), " pairdone\n") {
		t.Fatal("the popup is closed after pairing")
	}
	if get(ipad, "/state") != 200 || get(stranger, "/state") != 401 {
		t.Fatal("paired: the iPad gets data, the stranger still doesn't")
	}
	if post(stranger, "/pair/finish", url.Values{"code": {code()}}) != 410 {
		t.Fatal("a used code doesn't pair a second device")
	}
	// Settings: pair again after every reboot. Turning it on unpairs everyone, the iPad too.
	if post(stranger, "/pair/settings", url.Values{"forget": {"1"}}) != 401 {
		t.Fatal("only a paired device changes it")
	}
	if post(ipad, "/pair/settings", url.Values{"forget": {"1"}}) != 200 || get(ipad, "/state") != 401 {
		t.Fatal("turning it on unpairs every device")
	}
	post(ipad, "/pair/start", nil)
	if post(ipad, "/pair/finish", url.Values{"code": {code()}}) != 200 {
		t.Fatal("pair again")
	}
	if _, err := os.Stat(filepath.Join(dir, "pairs.json")); err != nil {
		t.Fatal("now kept in the tmpfs folder")
	}
	if _, err := os.Stat(filepath.Join(keepDir, "pairs.json")); err == nil {
		t.Fatal("not in the addin folder")
	}
	if post(ipad, "/pair/settings", url.Values{"forget": {"0"}}) != 200 || get(ipad, "/state") != 200 {
		t.Fatal("turning it off keeps the devices paired now")
	}
	if _, err := os.Stat(filepath.Join(keepDir, "pairs.json")); err != nil {
		t.Fatal("moved back to the addin folder")
	}
	if post(ipad, "/pair/forget", nil) != 200 || get(ipad, "/state") != 401 {
		t.Fatal("unpairing")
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
