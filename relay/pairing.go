package main

// Pairing (Settings > Security > Pairing): Never (the default: anyone who reaches the page can use it),
// Once per device, or Every reboot. While it's on, a browser must be paired before it can see
// or move anything, like a controller that needs its cable. To pair, the browser asks for a
// code; the MPC shows a 6-digit code on its own screen (the controller script's popup), so only
// someone at the MPC can read it, and the browser sends it back. It then gets a long-lived
// token in a cookie. Only a hash of each token is kept: in pairs.json in the addin folder for
// Once per device, in the tmpfs folder for Every reboot (so a reboot unpairs everyone). The
// mode is the file pairing-mode in the addin folder ("device" or "reboot"; none = Never).
// Everything goes with an uninstall; `relay.sh unpair-all` forgets every device. Requests from
// the MPC itself (an SSH tunnel) need no pairing, but requests through MPC Gateway do: the
// gateway's password says who knows it, pairing says which devices someone at the MPC approved.
//
// "Not paired" and "wrong code" answer 403 with X-Sidekick-Pairing: required, never 401: MPC
// Gateway's login is HTTP Basic auth, and a browser that gets a 401 back takes it as its gateway
// login failing and asks for the password again.
//
// Over plain HTTP, someone capturing traffic on the same Wi-Fi could copy a token. Through the
// gateway the cookie is Secure (HTTPS only) and kept to /sidekick/, so it can't be.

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
	keep     string               // pairs.json in the addin folder: survives reboots
	tmp      string               // pairs.json in the tmpfs folder: a reboot clears it
	modeFile string               // pairing-mode in the addin folder: "device", "reboot", or none
	show     func(code int) error // shows the code on the MPC
	done     func()               // closes the code's popup

	mu      sync.Mutex
	cur     string // the file devices was read from
	mod     time.Time
	size    int64
	devices map[string]pairedDevice // by sha256(token), hex

	code    int
	expires time.Time
	tries   int
	issued  time.Time
}

// notPaired answers 403 with the header the page looks for (never 401: see the top).
func notPaired(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Sidekick-Pairing", "required")
	w.WriteHeader(http.StatusForbidden)
	fmt.Fprintf(w, `{"error":%q}`, msg)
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

// Pairing modes, as Settings names them and pairing-mode stores them.
const (
	pairNever  = "never"  // no pairing (the default)
	pairDevice = "device" // pair once per device
	pairReboot = "reboot" // pair again after every MPC reboot
)

func (p *pairStore) mode() string {
	b, err := os.ReadFile(p.modeFile)
	switch m := strings.TrimSpace(string(b)); {
	case err != nil:
		return pairNever
	case m == pairDevice || m == pairReboot:
		return m
	default:
		return pairDevice // unreadable: stay closed rather than open by accident
	}
}

// path: where pairings are kept now.
func (p *pairStore) path() string {
	if p.mode() == pairReboot {
		return p.tmp
	}
	return p.keep
}

// load re-reads pairs.json when it changed (unpair-all deletes it while the relay runs).
// Call with mu held.
func (p *pairStore) load() {
	path := p.path()
	if path != p.cur {
		p.devices, p.cur = nil, path
	}
	fi, err := os.Stat(path)
	if err != nil {
		p.devices, p.mod, p.size = map[string]pairedDevice{}, time.Time{}, 0
		return
	}
	if p.devices != nil && fi.ModTime().Equal(p.mod) && fi.Size() == p.size {
		return
	}
	devices := map[string]pairedDevice{}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &devices)
	}
	p.devices, p.mod, p.size = devices, fi.ModTime(), fi.Size()
}

// save writes pairs.json (mode 0600). Call with mu held.
func (p *pairStore) save() error {
	b, _ := json.MarshalIndent(p.devices, "", "  ")
	path := p.path()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	p.cur = path
	if fi, err := os.Stat(path); err == nil {
		p.mod, p.size = fi.ModTime(), fi.Size()
	}
	return nil
}

func tokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// fromMPC: the request comes from the MPC itself (an SSH tunnel, MPC Gateway, or tools on the MPC).
func fromMPC(req *http.Request) bool {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}

// proxied: a proxy on the MPC (MPC Gateway) passed this request on from another device.
func proxied(req *http.Request) bool {
	return req.Header.Get("X-Forwarded-For") != "" || req.Header.Get("X-Forwarded-Proto") != "" || req.Header.Get("X-MPC-Gateway-User") != ""
}

// trustedLocal: someone on the MPC itself (an SSH tunnel), who needs no pairing. A device
// coming through MPC Gateway is not: it pairs like any other.
func trustedLocal(req *http.Request) bool {
	return fromMPC(req) && !proxied(req)
}

// pairCookieFor: the pairing cookie for this request. Through MPC Gateway (HTTPS) it's Secure
// and kept to the gateway's path, so it never travels unencrypted or to the gateway's other
// addins; straight to the relay (plain HTTP) it covers the whole site.
func pairCookieFor(req *http.Request, value string, maxAge int) *http.Cookie {
	c := &http.Cookie{Name: pairCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode}
	if fromMPC(req) && req.Header.Get("X-Forwarded-Proto") == "https" {
		c.Secure, c.Path = true, webPath+"/"
	}
	if maxAge > 0 {
		c.Expires = time.Now().Add(time.Duration(maxAge) * time.Second)
	}
	return c
}

// paired: this browser holds a pairing (the MPC itself always counts as paired).
func (p *pairStore) paired(req *http.Request) bool {
	if trustedLocal(req) {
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

// guard lets everything through while pairing is Never, and paired browsers otherwise. Others
// get the page (it holds no data, and shows the pairing screen) and the pairing endpoints;
// everything else answers 403 (notPaired).
func (p *pairStore) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		path := req.URL.Path
		if path == "/" || path == "/index.html" || path == "/favicon.svg" || path == "/apple-touch-icon.png" ||
			strings.HasPrefix(path, "/pair") || p.mode() == pairNever || p.paired(req) {
			next.ServeHTTP(w, req)
			return
		}
		notPaired(w, "pair this device first")
	})
}

func randomCode() int {
	var b [4]byte
	rand.Read(b[:])
	return int(binary.BigEndian.Uint32(b[:]) % 1_000_000)
}

// issue pairs the browser of this request: a new token, its hash saved, the cookie set.
// Call with mu held.
func (p *pairStore) issue(w http.ResponseWriter, req *http.Request, label string) error {
	tok := make([]byte, 32)
	rand.Read(tok)
	token := base64.RawURLEncoding.EncodeToString(tok)
	p.load()
	if len(label) > 80 {
		label = label[:80]
	}
	p.devices[tokenKey(token)] = pairedDevice{Label: label, Paired: time.Now().UTC()}
	if err := p.save(); err != nil {
		return err
	}
	http.SetCookie(w, pairCookieFor(req, token, 10*365*24*3600))
	return nil
}

// setMode switches the pairing mode; the caller has been allowed to. Call with mu held.
//   - Never: pairing off; every pairing is forgotten.
//   - Never -> on: the browser that turned it on is paired, so it isn't locked out.
//   - Once per device -> Every reboot: everyone is unpaired and pairs again.
//   - Every reboot -> Once per device: the devices paired now stay paired.
func (p *pairStore) setMode(w http.ResponseWriter, req *http.Request, next string) error {
	prev := p.mode()
	if next == prev {
		return nil
	}
	if next == pairNever {
		os.Remove(p.modeFile)
		os.Remove(p.keep)
		os.Remove(p.tmp)
		p.devices, p.cur = nil, ""
		log.Printf("pairing: off; every pairing forgotten")
		return nil
	}
	if err := os.WriteFile(p.modeFile, []byte(next+"\n"), 0o600); err != nil {
		return err
	}
	switch {
	case prev == pairNever:
		os.Remove(p.keep)
		os.Remove(p.tmp)
		p.devices, p.cur = nil, ""
		if !trustedLocal(req) {
			if err := p.issue(w, req, strings.TrimSpace(req.FormValue("label"))); err != nil {
				return err
			}
		}
	case next == pairReboot:
		os.Remove(p.keep)
		os.Remove(p.tmp)
		p.devices, p.cur = nil, ""
	default: // reboot -> device: keep the current pairings
		if _, err := os.Stat(p.tmp); err == nil {
			if err := os.Rename(p.tmp, p.keep); err != nil { // different filesystems: copy
				if b, err := os.ReadFile(p.tmp); err == nil && os.WriteFile(p.keep, b, 0o600) == nil {
					os.Remove(p.tmp)
				}
			}
		}
		p.devices, p.cur = nil, ""
	}
	log.Printf("pairing: %s (was %s) from %s", next, prev, req.RemoteAddr)
	return nil
}

// handle serves GET /pair and POST /pair/start, /pair/finish, /pair/forget, /pair/mode.
func (p *pairStore) handle(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	reply := func(code int, msg string) {
		w.WriteHeader(code)
		fmt.Fprintf(w, `{"error":%q}`, msg)
	}
	if req.URL.Path == "/pair" {
		fmt.Fprintf(w, `{"mode":%q,"paired":%t}`, p.mode(), p.paired(req))
		return
	}
	if req.Method != http.MethodPost {
		reply(http.StatusMethodNotAllowed, "POST only")
		return
	}
	if req.URL.Path != "/pair/mode" && p.mode() == pairNever {
		reply(http.StatusConflict, "pairing is off (Settings > Security > Pairing)")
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
			notPaired(w, fmt.Sprintf("wrong code (%d tries left)", pairTries-p.tries))
			return
		}
		p.code, p.expires = -1, time.Time{}
		label := strings.TrimSpace(req.FormValue("label"))
		if err := p.issue(w, req, label); err != nil {
			reply(http.StatusInternalServerError, err.Error())
			return
		}
		p.done()
		log.Printf("pairing: paired %q from %s", label, req.RemoteAddr)
		fmt.Fprint(w, `{}`)
	case "/pair/mode":
		// mode=never|device|reboot. While pairing is on, only a paired browser may change it.
		next := req.FormValue("mode")
		if next != pairNever && next != pairDevice && next != pairReboot {
			reply(http.StatusBadRequest, "mode must be never, device or reboot")
			return
		}
		if p.mode() != pairNever && !p.paired(req) {
			notPaired(w, "pair this device first")
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		if err := p.setMode(w, req, next); err != nil {
			reply(http.StatusInternalServerError, err.Error())
			return
		}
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
		http.SetCookie(w, pairCookieFor(req, "", -1))
		fmt.Fprint(w, `{}`)
	default:
		reply(http.StatusNotFound, "not found")
	}
}

// withPairing wraps the relay's handler: pairing endpoints, then the guard. The codes go to
// the controller script, which shows them on the MPC's screen.
func (r *Relay) withPairing(h http.Handler, keep, tmp string) http.Handler {
	p := &pairStore{
		keep:     keep,
		tmp:      tmp,
		modeFile: filepath.Join(filepath.Dir(keep), "pairing-mode"),
		code:     -1,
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
