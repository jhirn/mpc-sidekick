package main

// Pairing: a browser must be paired before it can see or move anything, like a controller
// that needs its cable. To pair, the browser asks for a code; the MPC shows a 6-digit code on
// its own screen (the controller script's popup), so only someone at the MPC can read it, and
// the browser sends it back. It then gets a long-lived token in a cookie. Only a hash of each
// token is kept, in pairs.json in the addin folder (gone with an uninstall);
// `relay.sh unpair-all` deletes the file. Requests from the MPC itself (an SSH tunnel) need no
// pairing.
//
// The page is plain HTTP, so someone capturing traffic on the same Wi-Fi could copy a token.
// Pairing stops scanners and passers-by, not that.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	pairCookie   = "sidekick_pair"
	pairCodeLife = 2 * time.Minute
	pairTries    = 5
	pairEvery    = 5 * time.Second // at most one new code this often (each one pops up on the MPC)
)

type pairedDevice struct {
	Label  string    `json:"label"`
	Paired time.Time `json:"paired"`
}

type pairStore struct {
	path string
	show func(code int) error // shows the code on the MPC
	done func()               // closes the code's popup

	mu      sync.Mutex
	mod     time.Time
	size    int64
	devices map[string]pairedDevice // by sha256(token), hex

	code    int
	expires time.Time
	tries   int
	issued  time.Time
}

// pairsPath: pairs.json in the installed addin folder, else in the shared folder (development).
func pairsPath(shmDir string) string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "addin.manifest")); err == nil {
			return filepath.Join(dir, "pairs.json")
		}
	}
	return filepath.Join(shmDir, "pairs.json")
}

// load re-reads pairs.json when it changed (unpair-all deletes it while the relay runs).
// Call with mu held.
func (p *pairStore) load() {
	fi, err := os.Stat(p.path)
	if err != nil {
		p.devices, p.mod, p.size = map[string]pairedDevice{}, time.Time{}, 0
		return
	}
	if p.devices != nil && fi.ModTime().Equal(p.mod) && fi.Size() == p.size {
		return
	}
	devices := map[string]pairedDevice{}
	if b, err := os.ReadFile(p.path); err == nil {
		json.Unmarshal(b, &devices)
	}
	p.devices, p.mod, p.size = devices, fi.ModTime(), fi.Size()
}

// save writes pairs.json (mode 0600). Call with mu held.
func (p *pairStore) save() error {
	b, _ := json.MarshalIndent(p.devices, "", "  ")
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, p.path); err != nil {
		return err
	}
	if fi, err := os.Stat(p.path); err == nil {
		p.mod, p.size = fi.ModTime(), fi.Size()
	}
	return nil
}

func tokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// fromMPC: the request comes from the MPC itself (an SSH tunnel, or tools on the MPC).
func fromMPC(req *http.Request) bool {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}

func (p *pairStore) paired(req *http.Request) bool {
	if fromMPC(req) {
		return true
	}
	c, err := req.Cookie(pairCookie)
	if err != nil || c.Value == "" {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.load()
	_, ok := p.devices[tokenKey(c.Value)]
	return ok
}

// guard lets paired browsers through. Others get the page (it holds no data, and shows the
// pairing screen) and the pairing endpoints; everything else answers 401.
func (p *pairStore) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		path := req.URL.Path
		if path == "/" || path == "/index.html" || strings.HasPrefix(path, "/pair") || p.paired(req) {
			next.ServeHTTP(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":"pair this device first"}`)
	})
}

func randomCode() int {
	var b [4]byte
	rand.Read(b[:])
	return int(binary.BigEndian.Uint32(b[:]) % 1_000_000)
}

// handle serves GET /pair and POST /pair/start, /pair/finish, /pair/forget.
func (p *pairStore) handle(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	reply := func(code int, msg string) {
		w.WriteHeader(code)
		fmt.Fprintf(w, `{"error":%q}`, msg)
	}
	if req.URL.Path == "/pair" {
		fmt.Fprintf(w, `{"required":true,"paired":%t}`, p.paired(req))
		return
	}
	if req.Method != http.MethodPost {
		reply(http.StatusMethodNotAllowed, "POST only")
		return
	}
	switch req.URL.Path {
	case "/pair/start":
		p.mu.Lock()
		if time.Since(p.issued) < pairEvery && time.Now().Before(p.expires) {
			p.mu.Unlock()
			fmt.Fprint(w, `{}`) // the code on screen still stands
			return
		}
		p.code, p.expires, p.tries, p.issued = randomCode(), time.Now().Add(pairCodeLife), 0, time.Now()
		code := p.code
		p.mu.Unlock()
		if err := p.show(code); err != nil {
			reply(http.StatusInternalServerError, "couldn't show the code on the MPC: "+err.Error())
			return
		}
		log.Printf("pairing: a code is on the MPC's screen for %s", req.RemoteAddr)
		fmt.Fprint(w, `{}`)
	case "/pair/finish":
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.code < 0 || time.Now().After(p.expires) {
			reply(http.StatusGone, "the code expired: ask for a new one")
			return
		}
		got := strings.TrimSpace(req.FormValue("code"))
		if subtle.ConstantTimeCompare([]byte(got), []byte(fmt.Sprintf("%06d", p.code))) != 1 {
			p.tries++
			if p.tries >= pairTries {
				p.code, p.expires = -1, time.Time{}
				p.done()
				reply(http.StatusGone, "too many wrong codes: ask for a new one")
				return
			}
			time.Sleep(500 * time.Millisecond)
			reply(http.StatusUnauthorized, fmt.Sprintf("wrong code (%d tries left)", pairTries-p.tries))
			return
		}
		p.code, p.expires = -1, time.Time{}
		tok := make([]byte, 32)
		rand.Read(tok)
		token := base64.RawURLEncoding.EncodeToString(tok)
		p.load()
		label := strings.TrimSpace(req.FormValue("label"))
		if len(label) > 80 {
			label = label[:80]
		}
		p.devices[tokenKey(token)] = pairedDevice{Label: label, Paired: time.Now().UTC()}
		if err := p.save(); err != nil {
			reply(http.StatusInternalServerError, err.Error())
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: pairCookie, Value: token, Path: "/", MaxAge: 10 * 365 * 24 * 3600,
			Expires: time.Now().AddDate(10, 0, 0), HttpOnly: true, SameSite: http.SameSiteStrictMode,
		})
		p.done()
		log.Printf("pairing: paired %q from %s", label, req.RemoteAddr)
		fmt.Fprint(w, `{}`)
	case "/pair/forget":
		if c, err := req.Cookie(pairCookie); err == nil {
			p.mu.Lock()
			p.load()
			if _, ok := p.devices[tokenKey(c.Value)]; ok {
				delete(p.devices, tokenKey(c.Value))
				p.save()
			}
			p.mu.Unlock()
		}
		http.SetCookie(w, &http.Cookie{Name: pairCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		fmt.Fprint(w, `{}`)
	default:
		reply(http.StatusNotFound, "not found")
	}
}

// withPairing wraps the relay's handler: pairing endpoints, then the guard. The codes go to
// the controller script, which shows them on the MPC's screen.
func (r *Relay) withPairing(h http.Handler, path string) http.Handler {
	p := &pairStore{
		path: path,
		code: -1,
		show: func(code int) error {
			_, err := r.Enqueue(fmt.Sprintf("pair %d %d %d", code>>16, (code>>8)&255, code&255))
			return err
		},
		done: func() { r.Enqueue("pairdone") },
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/pair", p.handle)
	mux.HandleFunc("/pair/", p.handle)
	mux.Handle("/", h)
	return p.guard(mux)
}
