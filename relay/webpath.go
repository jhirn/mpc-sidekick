package main

import (
	"net/http"
	"strings"
)

// webPath is where MPC Gateway mounts Sidekick: ADDIN_WEB_PATH=/sidekick/ in
// addin/addin.manifest, without the last slash. The gateway passes the path on as it is
// (https://<device>/sidekick/state reaches us as /sidekick/state), so the relay answers
// both there and at the root, where a direct http://<device>:6740/ request lands. The page
// only uses relative URLs, so it works under either.
const webPath = "/sidekick"

func withWebPath(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		p := req.URL.Path
		if p == webPath {
			// Relative URLs need the slash: /sidekick/state, not /state.
			to := webPath + "/"
			if req.URL.RawQuery != "" {
				to += "?" + req.URL.RawQuery
			}
			http.Redirect(w, req, to, http.StatusMovedPermanently)
			return
		}
		if strings.HasPrefix(p, webPath+"/") {
			r2 := req.Clone(req.Context())
			r2.URL.Path = p[len(webPath):]
			r2.URL.RawPath = ""
			h.ServeHTTP(w, r2)
			return
		}
		h.ServeHTTP(w, req)
	})
}
