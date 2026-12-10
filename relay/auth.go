package main

// An optional password. Off until someone sets one from the page (Settings > Security); then
// the API needs a signed-in browser. Only over HTTPS, so the password never crosses the
// network in the clear. Kept as a salted PBKDF2 hash in auth.json in the addin folder (gone
// with an uninstall); `relay.sh password reset` deletes the file to recover a lost password.
//
// A sign-in is a cookie valid for 30 days: its expiry, signed with a secret that changes with
// the password, so changing or removing the password signs every browser out.

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookie = "sidekick_session"
	sessionLife   = 30 * 24 * time.Hour
	pbkdf2Iter    = 200_000
)

type authRecord struct {
	Salt   []byte `json:"salt"`
	Hash   []byte `json:"hash"`
	Iter   int    `json:"iter"`
	Secret []byte `json:"secret"` // signs sign-in cookies
}

type authStore struct {
	path string

	mu   sync.Mutex
	mod  time.Time
	size int64
	rec  *authRecord // nil: no password
}

// authPath: auth.json in the installed addin folder, else in the shared folder (development).
func authPath(shmDir string) string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "addin.manifest")); err == nil {
			return filepath.Join(dir, "auth.json")
		}
	}
	return filepath.Join(shmDir, "auth.json")
}

// record re-reads auth.json when it changed (a reset deletes it while the relay runs).
func (a *authStore) record() *authRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	fi, err := os.Stat(a.path)
	if err != nil {
		a.rec, a.mod, a.size = nil, time.Time{}, 0
		return nil
	}
	if fi.ModTime().Equal(a.mod) && fi.Size() == a.size {
		return a.rec
	}
	var rec authRecord
	b, err := os.ReadFile(a.path)
	if err != nil || json.Unmarshal(b, &rec) != nil || len(rec.Hash) == 0 || len(rec.Secret) == 0 {
		// Unreadable: keep the API closed rather than open it by accident.
		rec = authRecord{Hash: []byte{0}, Secret: random(32), Salt: random(16), Iter: pbkdf2Iter}
	}
	a.rec, a.mod, a.size = &rec, fi.ModTime(), fi.Size()
	return a.rec
}

func random(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func hashPassword(pw string, salt []byte, iter int) []byte {
	h, _ := pbkdf2.Key(sha256.New, pw, salt, iter, 32)
	return h
}

func (rec *authRecord) matches(pw string) bool {
	return subtle.ConstantTimeCompare(hashPassword(pw, rec.Salt, rec.Iter), rec.Hash) == 1
}

// set saves a new password ("" removes it) and returns the new record (nil when removed).
func (a *authStore) set(pw string) (*authRecord, error) {
	if pw == "" {
		if err := os.Remove(a.path); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return nil, nil
	}
	rec := &authRecord{Salt: random(16), Iter: pbkdf2Iter, Secret: random(32)}
	rec.Hash = hashPassword(pw, rec.Salt, rec.Iter)
	b, _ := json.Marshal(rec)
	tmp := a.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return nil, err
	}
	return rec, os.Rename(tmp, a.path)
}

func (rec *authRecord) sign(exp int64) string {
	m := hmac.New(sha256.New, rec.Secret)
	fmt.Fprint(m, exp)
	return strconv.FormatInt(exp, 10) + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// signedIn: no password set, or the request carries a valid, unexpired sign-in.
func (a *authStore) signedIn(req *http.Request) bool {
	rec := a.record()
	if rec == nil {
		return true
	}
	c, err := req.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	expStr, _, ok := strings.Cut(c.Value, ".")
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if !ok || err != nil || time.Now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(c.Value), []byte(rec.sign(exp)))
}

func setSession(w http.ResponseWriter, rec *authRecord) {
	exp := time.Now().Add(sessionLife)
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: rec.sign(exp.Unix()), Path: "/", Expires: exp, MaxAge: int(sessionLife.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
}

func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}

// guard lets everything through while there's no password. With one: the certificate, the
// sign-in endpoints and the page itself (it holds no data, and shows the sign-in) stay open;
// the page over plain HTTP redirects to HTTPS; the rest needs a sign-in (401).
func (a *authStore) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		p := req.URL.Path
		if p == "/ca.crt" || strings.HasPrefix(p, "/auth") || a.signedIn(req) {
			next.ServeHTTP(w, req)
			return
		}
		if p == "/" || p == "/index.html" {
			if req.TLS == nil {
				http.Redirect(w, req, "https://"+req.Host+req.URL.RequestURI(), http.StatusTemporaryRedirect)
				return
			}
			next.ServeHTTP(w, req)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":"sign in"}`)
	})
}

// handle serves GET /auth, POST /auth/login, /auth/logout and /auth/password.
func (a *authStore) handle(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	reply := func(code int, msg string) {
		w.WriteHeader(code)
		fmt.Fprintf(w, `{"error":%q}`, msg)
	}
	if req.URL.Path == "/auth" {
		fmt.Fprintf(w, `{"set":%t,"signed_in":%t,"secure":%t}`, a.record() != nil, a.signedIn(req), req.TLS != nil)
		return
	}
	if req.Method != http.MethodPost {
		reply(http.StatusMethodNotAllowed, "POST only")
		return
	}
	if req.URL.Path == "/auth/logout" {
		clearSession(w)
		fmt.Fprint(w, `{}`)
		return
	}
	if req.TLS == nil {
		reply(http.StatusForbidden, "open the page over HTTPS first: the password would cross the network in the clear")
		return
	}
	rec := a.record()
	switch req.URL.Path {
	case "/auth/login":
		if rec == nil {
			fmt.Fprint(w, `{}`)
			return
		}
		if !rec.matches(req.FormValue("password")) {
			time.Sleep(time.Second) // slows guessing
			reply(http.StatusUnauthorized, "wrong password")
			return
		}
		setSession(w, rec)
		fmt.Fprint(w, `{}`)
	case "/auth/password":
		if rec != nil && !rec.matches(req.FormValue("current")) {
			time.Sleep(time.Second)
			reply(http.StatusUnauthorized, "the current password is wrong")
			return
		}
		next, err := a.set(req.FormValue("new"))
		if err != nil {
			reply(http.StatusInternalServerError, err.Error())
			return
		}
		if next != nil {
			setSession(w, next)
		} else {
			clearSession(w)
		}
		fmt.Fprint(w, `{}`)
	default:
		reply(http.StatusNotFound, "not found")
	}
}
