package main

// HTTPS only (Settings > Security). While it's on, Sidekick only answers through MPC Gateway
// (https://<device>/sidekick/, the gateway's password and certificate in front) and from the
// MPC itself, which includes SSH tunnels. A browser that comes straight to http://<device>:6740
// is sent to the gateway's address instead, and anything else from the network gets 403.
//
// It's the file https-only in the addin folder. It can only be turned on from a page that came
// through the gateway (so the gateway is proven to work), and it stands aside while the gateway
// isn't installed, so removing the gateway can't lock Sidekick out. The way back without the
// page: `sh /data/mpc-addins/sidekick/relay.sh https-off` over SSH, or uninstall Sidekick
// (the uninstaller removes the file) and install it again.

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type security struct {
	file       string // https-only in the addin folder
	gatewayDir string // MPC Gateway's addin folder, next to ours
}

func newSecurity(addinDir string) *security {
	return &security{
		file:       filepath.Join(addinDir, "https-only"),
		gatewayDir: filepath.Join(filepath.Dir(addinDir), "gateway"),
	}
}

func (s *security) gatewayInstalled() bool {
	_, err := os.Stat(filepath.Join(s.gatewayDir, "addin.manifest"))
	return err == nil
}

// httpsOnly: the setting is on and in force (the gateway is installed).
func (s *security) httpsOnly() bool {
	if _, err := os.Stat(s.file); err != nil {
		return false
	}
	return s.gatewayInstalled()
}

// viaGateway: this request came through MPC Gateway, over HTTPS. Only the gateway can send
// these headers from the MPC itself; anything from the network fails fromMPC.
func viaGateway(req *http.Request) bool {
	return fromMPC(req) && req.Header.Get("X-Forwarded-Proto") == "https" && req.Header.Get("X-MPC-Gateway-User") != ""
}

// gatewayURL: where the gateway serves this path for this browser. The host is the one the
// browser used, the port the gateway's (443 unless its settings say otherwise).
func (s *security) gatewayURL(req *http.Request) string {
	host := req.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if strings.Contains(host, ":") { // IPv6
		host = "[" + host + "]"
	}
	if p := s.gatewayPort(); p != "" && p != "443" {
		host += ":" + p
	}
	path := webPath + req.URL.Path
	if req.URL.RawQuery != "" {
		path += "?" + req.URL.RawQuery
	}
	return "https://" + host + path
}

func (s *security) gatewayPort() string {
	f, err := os.Open(filepath.Join(s.gatewayDir, "mpc_gateway_addin.conf"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "port="); ok {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// gate turns away requests from the network while HTTPS only is on. Pages are redirected
// (302, never 301: browsers would keep sending people there after it's turned off).
func (s *security) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if fromMPC(req) || !s.httpsOnly() {
			next.ServeHTTP(w, req)
			return
		}
		to := s.gatewayURL(req)
		if req.Method == http.MethodGet || req.Method == http.MethodHead {
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, req, to, http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprintf(w, `{"error":%q}`, "Sidekick is HTTPS only: open it through MPC Gateway at "+to)
	})
}

// routes serves GET /security and POST /security/https-only (on=1|0) in front of h. Mount it
// inside the pairing guard: while pairing is on, only a paired browser may change it.
func (s *security) routes(h http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/security", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, err := os.Stat(s.file)
		fmt.Fprintf(w, `{"httpsOnly":%t,"viaGateway":%t,"gatewayInstalled":%t}`, err == nil, viaGateway(req), s.gatewayInstalled())
	})
	mux.HandleFunc("/security/https-only", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		reply := func(code int, msg string) {
			w.WriteHeader(code)
			fmt.Fprintf(w, `{"error":%q}`, msg)
		}
		if req.Method != http.MethodPost {
			reply(http.StatusMethodNotAllowed, "POST only")
			return
		}
		switch req.FormValue("on") {
		case "1":
			if !viaGateway(req) {
				reply(http.StatusConflict, "open Sidekick through MPC Gateway (https://<device>/sidekick/) to turn this on")
				return
			}
			if err := os.WriteFile(s.file, []byte("1\n"), 0o600); err != nil {
				reply(http.StatusInternalServerError, err.Error())
				return
			}
			log.Printf("security: HTTPS only on (from %s)", req.Header.Get("X-MPC-Gateway-User"))
		case "0":
			if err := os.Remove(s.file); err != nil && !os.IsNotExist(err) {
				reply(http.StatusInternalServerError, err.Error())
				return
			}
			log.Printf("security: HTTPS only off")
		default:
			reply(http.StatusBadRequest, "on must be 1 or 0")
			return
		}
		fmt.Fprint(w, `{}`)
	})
	mux.Handle("/", h)
	return mux
}
