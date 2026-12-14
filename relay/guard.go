package main

// Requests from other websites. With the page open to the network, a web page open on the
// same iPad could otherwise drive the MPC:
//   - a form on any site can POST to http://<local-ip>:6740/cmd, so every POST must carry the
//     header X-Sidekick: 1, which a browser only lets a page from another site send after the
//     relay agrees (and it never does);
//   - a site can point its own domain name at the MPC's address (DNS rebinding) and then read
//     the page as its own, so only requests addressed to an IP address, localhost, a .local name
//     or this MPC's host name are answered.

import (
	"net"
	"net/http"
	"os"
	"strings"
)

func protect(next http.Handler) http.Handler {
	host, _ := os.Hostname()
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if !localHost(req.Host, host) {
			http.Error(w, "unknown host name: open Sidekick at the MPC's IP address", http.StatusMisdirectedRequest)
			return
		}
		if req.Method == http.MethodPost && req.Header.Get("X-Sidekick") != "1" {
			http.Error(w, "missing X-Sidekick header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, req)
	})
}

// localHost: the Host header names this MPC, not some other site's domain.
func localHost(hostport, own string) bool {
	h := hostport
	if hh, _, err := net.SplitHostPort(hostport); err == nil {
		h = hh
	}
	h = strings.ToLower(strings.TrimSuffix(strings.Trim(h, "[]"), "."))
	own = strings.ToLower(own)
	return net.ParseIP(h) != nil || h == "localhost" || strings.HasSuffix(h, ".local") || (own != "" && (h == own || h == own+".local"))
}
