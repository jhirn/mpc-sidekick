package main

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestPasswordSignInOverHTTPS(t *testing.T) {
	dir := t.TempDir()
	ca, err := loadOrCreateCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	auth := &authStore{path: filepath.Join(dir, "auth.json")}
	mux := http.NewServeMux()
	mux.HandleFunc("/auth", auth.handle)
	mux.HandleFunc("/auth/", auth.handle)
	mux.HandleFunc("/ca.crt", ca.handleCA)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "page") })
	mux.HandleFunc("/state", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "data") })
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	go serveHTTPSOn(ln, ca, auth.guard(mux), false)
	base := "https://" + ln.Addr().String()
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(ca.pem)
	client := func() *http.Client {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	get := func(c *http.Client, u string) (int, string) {
		res, err := c.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(b)
	}
	post := func(c *http.Client, u string, v url.Values) int {
		res, err := c.PostForm(u, v)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	owner, other := client(), client()

	if code, _ := get(other, base+"/state"); code != 200 {
		t.Fatalf("open without a password: %d", code)
	}
	plainRes, err := http.PostForm("http://"+ln.Addr().String()+"/auth/password", url.Values{"new": {"x"}})
	if err != nil || plainRes.StatusCode != http.StatusForbidden {
		t.Fatalf("setting a password over plain HTTP must be refused: %v", plainRes.Status)
	}
	if code := post(owner, base+"/auth/password", url.Values{"new": {"s3cret"}}); code != 200 {
		t.Fatalf("set: %d", code)
	}
	if code, _ := get(owner, base+"/state"); code != 200 {
		t.Fatalf("the browser that set it stays signed in: %d", code)
	}
	if code, _ := get(other, base+"/state"); code != 401 {
		t.Fatalf("others need to sign in: %d", code)
	}
	if code, body := get(other, base+"/"); code != 200 || body != "page" {
		t.Fatalf("the page itself stays open for the sign-in: %d", code)
	}
	if code, _ := get(other, base+"/ca.crt"); code != 200 {
		t.Fatalf("the certificate stays open: %d", code)
	}
	if code, body := get(other, base+"/auth"); !strings.Contains(body, `"set":true,"signed_in":false`) || code != 200 {
		t.Fatalf("/auth: %s", body)
	}
	if code := post(other, base+"/auth/login", url.Values{"password": {"nope"}}); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	if code := post(other, base+"/auth/login", url.Values{"password": {"s3cret"}}); code != 200 {
		t.Fatalf("login: %d", code)
	}
	if code, _ := get(other, base+"/state"); code != 200 {
		t.Fatalf("signed in: %d", code)
	}
	if code := post(owner, base+"/auth/password", url.Values{"current": {"bad"}, "new": {"x"}}); code != 401 {
		t.Fatalf("change needs the current password: %d", code)
	}
	if code := post(owner, base+"/auth/password", url.Values{"current": {"s3cret"}, "new": {"n3w"}}); code != 200 {
		t.Fatalf("change: %d", code)
	}
	if code, _ := get(other, base+"/state"); code != 401 {
		t.Fatalf("a change signs other browsers out: %d", code)
	}
	if code := post(owner, base+"/auth/password", url.Values{"current": {"n3w"}, "new": {""}}); code != 200 {
		t.Fatalf("remove: %d", code)
	}
	if code, _ := get(other, base+"/state"); code != 200 {
		t.Fatalf("open again without a password: %d", code)
	}
}
